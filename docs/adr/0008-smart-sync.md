# 0008. Sync by cadence, change detection and incremental rebuild

- **Status:** Accepted (in production since 2026-10-26)
- **Date:** 2026-10-26
- **Change:** [`app-1.0`](../changes/archive/2026-10-29-app-1.0/proposal.md)

## Context

[ADR 0007](0007-pages-cdn-phased-ingest.md) took public reads off the VPS, but kept an expensive premise: every phase, and even the "live" update every 10 minutes, redid the whole set.

What was measured on 10-26, on the VPS (4 vCPU, 16 GB) and on the Mac with the real data copied from there:

- **Live update.** It took 2 min 50 s on the VPS and 158 s on the Mac, with 2.9 GB of resident memory, to rewrite 5 files. Each run also built a new 783 MB release.
- **Phases.** `memoria` took 12 to 17 min and `camara` 30 min. Two runs died from memory (code 137).
- **Building the files.** `publicdata.Build` took 146 s, and 62% of that was theme classification: the same vote text was classified once per vote of each member of parliament (491 thousand times).
- **Assemblies.** Every phase re-read from the network the years of the Paraíba Assembly that never enter the cache, because they are over 100 pages on SAPL. About 25 min were lost in each phase on the Mac.
- **Memory (history).** The `history/*` files did not enter the `v2` site, so the app got a 404 on Pages.
- **Pages Free deploy limit.** The [official limits page](https://developers.cloudflare.com/pages/platform/limits/) says "500 builds per month" and describes the build by Git push. The [Direct Upload](https://developers.cloudflare.com/pages/get-started/direct-upload/) page does not mention a quota, and a summary from the documentation itself says "500 deploys per month". **It is not confirmed whether `wrangler pages deploy` counts.** Publishing every 5 minutes (about 288 a day, 8,900 a month) would only fit if it does not count.

## Decision

1. **Versioned cadence catalog** (`server/internal/ingest/cadence.go`, table in the [runbook](../server-runbook.md#5-cadence-per-source)).
   - Each job has a theme, sources, time or interval, calendar window, probe type, maximum age and the reason for the cadence in one line.
   - A single `fiscal-sync.timer` fires `fiscal-ingest -sync` every 5 min, which runs only what is due and then calls `fiscal-pages`.
   - The state lives in `DATA_DIR/sync-state.json`.
   - On the first run, the catalog assumes today's data is up to date and runs only the hot job.
2. **Change detection before downloading.**
   - **Files** (ANP, Receita, TSE ZIPs, IBGE, Memória ZIPs): `HEAD` with `ETag`, `Last-Modified` and size. Without a validator, the file comes through the conditional cache and the content hash is used.
   - **APIs** (Comprova, SIDRA): a minimal query, such as the last changed publication or the last period, and the hash of the response.
   - With a fingerprint equal to the last reading, the source is not read and nothing is rebuilt. The maximum age forces a reading from time to time, so a wrong validator does not hide a change.
   - Câmara, Senado and SAPL run on the cadence, with no probe: the Câmara regenerates all the yearly files every early morning, and the APIs have no validator. Their "no change" comes from the hash of the generated content (item 3).
3. **Incremental rebuild by partition, with output by hash.**
   - **Hot** (`hot`, every 5 min during a session). Reads only the agenda and today's votes. If the fingerprint did not change, it exits in seconds without writing anything. If it did, it builds only `today.json`, `agenda/today.json`, `votes/recent.json` and today's `votes/{id}.json`, from a small base (`hot-base.json`: the 60 most recent votes without the ballots, the laws, the sources and the key → slug map). It does not load the national set.
   - **Derived** (`destaques`, at most every 20 min and only with a new vote). Profiles, vote lists per person, facts, highlights and weight are recomputed from the national snapshot, without cities.
   - **Overlay sources** (Comprova, ANP, SIDRA, Receita, repercussion, cities and Memória). The snapshot is reused and only the source's part is swapped. There is no longer a restore of all the sources from the database.
   - **Link sources** (Câmara, Senado, assemblies and TSE). They change who is who, so they restore the rest from the database as before. The 75 thousand city files and the Memória stay as they are.
   - **Hash manifest** (`DATA_DIR/v1-manifest.json`). Keeps the path and hash of each staging file, without the `generatedAt`. Only what changed is written (with the `.gz`), and the list of what changed feeds the stager. Changes not yet published survive an outage.
   - **Delta release** (`site.StageDelta`). The packages that did not change become hard links of the previous release, and only the affected packages are rebuilt: person, municipality, city index, vote package and loose file. The validation re-reads only what was rewritten; the structural checks (index ⇄ profiles, `meta.counts`, file cap, drop lock) are still complete.
   - **Theme classification** with a prefix index and memory per text. `Build` dropped from 146 s to 13 s, with an identical result on 431,881 real texts.
   - **Weekly check** (`memoria`, Wednesday 00:20). Runs the incremental path first and then the full rebuild from the database, with a full release assembly. It compares the staging and the two releases file by file, without `meta.json` and `history/*`, and writes `DATA_DIR/consistency.json`. Any divergence logs `ALERT consistency` and exits with code 3. The staging and the release that is live stay as they were until someone checks the copy and publishes it with `-site publish-held`; `fiscal-pages` runs even with code 3.
4. **Publishing to Pages within a monthly budget.**
   - **Cap.** `PAGES_MAX_DEPLOYS_PER_MONTH` (default 450, below the 500 of Free, with room for rollback).
   - **Spacing.** Routine releases wait `tempo até o fim do mês ÷ deploys restantes` (about 96 min at the start of the month). Hot ones also wait `PAGES_DATA_INTERVAL`. `full`, `memoria`, rollback, `-force` and a change in the vote count go out immediately.
   - **Each deploy sends only the changed files.** `wrangler` deduplicates by hash, and the swap stays atomic and validated.
   - **The hot job straight from the origin.** `release.json` gets `origin: { first, onMissing, maxAge }`. The app reads `today.json`, `agenda/today.json` and `votes/recent.json` first from the VPS `api/v1` (Caddy, from disk, `max-age=30`) and falls back to Pages if the VPS fails. A vote from today that is not yet in the Pages package (404) comes from the origin. `HOT_FROM_ORIGIN=0` removes the field in the next deploy and gives everything back to Pages, with no new app version.
   - **Update of 2026-11-03 ([FSC-017](../../spdd/prompt/FSC-017-202611031133-[Feat]-current-party-and-load-alert.md)).** The hot job left the origin by the user's decision: the VPS could not handle 50 million active users, with about 17 thousand requests per second at peak (estimate). `HOT_FROM_ORIGIN` goes to 0 by default, and `PAGES_DATA_INTERVAL` becomes the hot job's delay, 10 minutes on the VPS. The app still turns to the VPS only if Pages fails.
   - **Update of 2026-11-07 ([FSC-020](../../spdd/prompt/FSC-020-202611042045-[Feat]-app-reads-only-from-cdn-and-local-alerts.md), [ADR 0028](0028-app-reads-only-from-cdn-and-local-alerts.md)).** The app reads only Pages, with no reserve on the VPS. The `origin` field of `release.json` and `HOT_FROM_ORIGIN` left the code; on the VPS, this holds after the FSC-020 deploy.
   - **If Direct Upload does not count against the limit.** With `PAGES_MAX_DEPLOYS_PER_MONTH=9000` and `PAGES_DATA_INTERVAL=10m`, Pages keeps up with the hot job by itself, and `HOT_FROM_ORIGIN` can go to 0.
5. **Systemd.** `fiscal-sync.timer` and `fiscal-sync.service` replace the 10 phase timers and `fiscal-live.timer`. `fiscal-phase@<trabalho>.service` now forces one job by hand (`-job`), and `fiscal-pages.timer` stays only for election day.

## Consequences

- **Measured on the Mac, with the database, snapshot and staging copied from the VPS on 10-26:**

  | Job | Before | After |
  | --- | --- | --- |
  | Hot tick with no news | 158 s and 2.9 GB (`-once live`), which rewrote 5 files and built a 783 MB release | 1.0 s and 26 MB, no write and no release |
  | Hot tick with a new fingerprint | — | 1.9 s and 98 MB |
  | `destaques` with a new vote of 404 ballots | — | 43 s and 3.2 GB (1.9 GB with `GOMEMLIMIT=1200MiB`, in 52 s); 780 staging files and 376 packages redone |
  | `checagens` | full phase, about 12 min | 25 s (overlay) |
  | `senado` (daily) | 19 min 13 s and 3.4 GB | 2 min 52 s and 2.9 GB, with the same 626 changed files |
  | `memoria` (weekly) | 12 min 33 s (rebuild only) | 2 min 24 s, with the incremental, the rebuild and the comparison |
  | Disk of 3 releases | 2.3 GB | 1.2 GB |

- **Bug found.** The check, on the very first run with real data, found 3,255 divergent files. The `gob` snapshot lost `false` and `0` behind a pointer, so the live update published a rejected vote with `approved: null` until the next phase. The snapshot became JSON (`live-snapshot.json`), and the second check gave zero divergences.
- **Easier.**
  - On a session day with no news, the 5 min tick costs a few API calls and no writes.
  - With news, only today's files change, and the new release is made of hard links.
  - A source with no change spends no CPU or deploy.
  - Old releases take up only what changed, not 783 MB each.
  - Memória is now in `v2`.
- **Obligations.**
  - **Check in the dashboard whether Direct Upload counts.** In Account Home › Workers & Pages › Plans, look at the build usage after a few deploys and adjust `PAGES_MAX_DEPLOYS_PER_MONTH` and `HOT_FROM_ORIGIN`.
  - **Caddy.** The `@hot` block (runbook, section 7) with `max-age=30` must go before `@data`.
  - **Peak on the VPS.** The hot job at the origin puts three small files back on the VPS; watch Caddy's load at peak. The way out is `HOT_FROM_ORIGIN=0`.
  - **Consistency alert.** Needs a human eye: `DATA_DIR/consistency.json`. Since 2026-11-08, the rebuild runs on a copy of the staging without moving `ready`; on a divergence, the copy is held, notifies the phone, and only `-site publish-held` publishes it.
- **Changing along with it.**
  - `PublicDataClient`/`PublicDataRoute` in the app (reading the `origin`).
  - `scripts/server-deploy.sh` (turns on `fiscal-sync.timer` and removes the old timers).
  - `compose.yaml` (`PAGES_MAX_DEPLOYS_PER_MONTH`).
  - ADR 0007 still holds for Pages, the `v2` layout, the validation and App Attest; its items 4 and 5 (phase calendar and publishing) become the ones of this ADR.
- **Pending.**
  - The years 2023 to 2025 of the Paraíba Assembly were left out because they are over 100 pages on SAPL (SAPL limits each page to 100 items, and 2023 has 15.5 thousand bills). The cap went up to 400 pages, and a year already closed is read from the cache for 30 days; only the current year is re-read every day.
  - The national snapshot (about 520 MB of heap) is still loaded by the derived jobs and the overlays. Splitting it by house is the next step, if memory gets tight.

## Alternatives considered

- **Per-entity dependency inside `Build` (only person X, only vote Y).** Discarded. Each profile depends on the peers' quartiles (benchmarks), on today's date (months in office, weight decay), on the `updatedAt` of each cited source and on matching fact-checks with all the people. Tracking that by hand would be fragile.
  - **The trade adopted.** Partitions with clean boundaries (hot, national, cities and Memória), a fast `Build` and output by hash give the same effect: only what changed is written and published. The weekly check catches whatever escapes.
- **Deploy to Pages every 5 min.** It fits only if Direct Upload does not count against the limit, which is not confirmed. The monthly budget with the hot job at the origin works in both cases.
- **R2 or KV for the hot job.** They require the domain's zone on Cloudflare, charge per operation or have a small daily quota on Free (100 thousand reads on Workers). The VPS already serves `v1` through Caddy.
- **Keep a long-running process with the set in memory.** It was the cause of the outage that led to ADR 0007.

# 0007. Public data on Cloudflare Pages, phased load on the current VPS and App Attest on registration

- **Status:** Accepted (2026-10-29); items 4 (phased load) and 5 (publishing) were superseded by [0008](0008-smart-sync.md); the reserve in item 1 (the VPS `v1` for the app), the pushes and the reading of `api/v1/races` in item 6 and item 7 (App Attest on registration) were superseded by [0028](0028-app-reads-only-from-cdn-and-local-alerts.md)
- **Date:** 2026-10-26
- **Change:** [`app-1.0`](../changes/archive/2026-10-29-app-1.0/proposal.md)

## Context

- **The problem.** Every load made the server unavailable.
- **The VPS.** It has 2 cores and 8 GB for ~28 containers. The idle `fiscal-ingest` held 3.3 GB (a long-running process with a `GOMEMLIMIT` of 3 GiB and 12 workers), and during the load the CPU saturated and Caddy got slow.
- **The deploy.** `docker compose up --build` compiled on the VPS and recreated the API and the load together, because both used the same image.
- **The publishing.** It swapped file by file, never the whole set.
- **What the user asked for on 2026-10-26.** An app for millions of people that does not go down, that only the app queries and that runs without processing per access.
- **His constraints.**
  - A fixed cost of US$ 0.
  - The DNS of `byescaleira.com` stays on Vercel.
  - No new VPS: everything runs on the current VPS, with phased processing and gradual publishing to the CDN.

Facts checked on 2026-10-26:

- **Pages Free, files.** Up to 20,000 files per site and 25 MiB per file. Requests to static files are free and unlimited on both plans; the limit of 10 million is only for Functions, which Fiscal does not use.
- **Pages, deploy limit.** The limits page mentions 500 builds per month on Free, but describes only the Git build and does not say whether Direct Upload (`wrangler pages deploy`) counts. **Not confirmed**: measure in the dashboard in the first days.
- **Paid plan.** The increase to 100,000 files (changelog of 2026-01-23) applies to "paid plans" without saying whether Workers Paid is included; that is why the budget aims at Free.
- **Published volume.** 93,408 JSON files in `v1`, ~1 GB with `.gz`, distributed as follows:
  - 71,626 profiles, of which 69,269 are of mayors, vice mayors and city councillors;
  - 5,571 municipality files;
  - 4,453 votes;
  - ~9,800 yearly lists per person.
- **Domain.** The `fiscal-dados` project exists, and `dados.fiscal.byescaleira.com` (a CNAME on Vercel to `fiscal-dados.pages.dev`) already answers through Cloudflare.

## Decision

1. **Public reads only through Pages.**
   - The public JSON files are a static site of the Pages project `fiscal-dados`, at `https://dados.fiscal.byescaleira.com/v2/…`.
   - The VPS does not serve public reads. Its Caddy keeps serving the `v1` layout only as a reserve and for old builds.
   - Cache through `_headers`:
     - vote count, 10 s;
     - indexes, `meta`, `today` and highlights, 60 to 300 s;
     - profiles, votes and municipalities, 1 h with `stale-while-revalidate`;
     - Pages' automatic `ETag`.
   - Do not upload `.gz`: Pages compresses by itself.
2. **Grouped `v2` layout, with a file budget.**
   - The stager (`internal/site`) turns `v1` into `v2` when assembling the site:
     - one file per politician, with the profile and all the lists: `people/{slug}.json` = `{ profile, files }`;
     - one per municipality, with all the office holders: `places/city/{ibge}.json` = `{ place, people }`;
     - 256 indexes `index/city-people/{bucket}.json` (slug → municipality);
     - 512 packages `votes/by-id/{bucket}.json`.
   - The bucket is the first 2 bytes of the SHA-256 of the key, modulo the number of packages.
   - Estimate: ~8,800 files (2,357 people, 5,571 municipalities, 256 + 512 packages and ~60 loose ones). The number stays stable: people and municipalities grow little, and the votes fall into a fixed number of packages.
   - The validation **fails above 18,000** (`SITE_MAX_FILES`, cap of 20,000 in the code), and the Pages job refuses more than 20,000.
3. **Validated release and atomic swap.**
   - Each load writes the local `v1` (staging area) and builds `site/sites/{stamp}-{fase}`.
   - Before swapping the `site/ready` link, it validates:
     - valid JSON;
     - required files present;
     - index ⇄ profiles;
     - `meta.counts`;
     - minimum people (500 on the national load);
     - a **20% drop lock** in files or people against the previous release (`-allow-drop` releases one run).
   - Keeps the last 3 releases, and `-site rollback` goes back to the previous one.
   - The Pages deploy swaps the whole site at once and has rollback in the dashboard.
4. **Phased load on the current VPS.**
   - Each phase is a job that runs and exits (`fiscal-ingest -phase <nome>`, systemd timer).
   - The phase reads only its sources and rebuilds the rest from SQLite (the same `restore` used when a source goes down), with no network for the others.
   - Phases: `senado`, `assembleias`, `checagens`, `indicadores`, `repercussao` and `camara` every day in the early morning; `cidades` (Saturday), `tse` (Sunday), `receita` (Monday) and `memoria` (Wednesday, a rebuild with no source at all).
   - Between 07:00 and 23:50, the live update (`-once live`) runs every 10 min, from the snapshot of the last phase.
   - **Global lock** (`DATA_DIR/ingest.lock`): two never run.
   - **Budget per job:**
     - 1 core (`cpus: 1`);
     - `Nice=19` and idle I/O (set by the process itself and by systemd);
     - `mem_limit` of 1.2 GB with `GOMEMLIMIT` of 900 MiB;
     - `oom_score_adj: 1000` (the kernel kills the load before any other service);
     - 3 workers and 300 ms between requests to the same host.
   - **Load guard:** with load above 2 or less than 1.5 GB available, the phase waits up to 20 min and skips to the next window.
5. **Gradual, serial publishing.**
   - At the end of each phase, `fiscal-pages` does the deploy (`wrangler pages deploy`, which only sends the files whose hash changed).
   - Deploys go one at a time (`pages.lock`), with 3 attempts and growing waits; if one fails, the previous site stays up.
   - The live update publishes at most once an hour (`PAGES_DATA_INTERVAL`).
   - There is a daily cap on deploys (`PAGES_MAX_DEPLOYS_PER_DAY`).
6. **Vote count.**
   - `fiscal-api` keeps reading the TSE, sending the pushes and writing `races*.json` in the staging area.
   - On election day, `fiscal-pages.timer` is turned on, which deploys every ~60 s only when the vote count files change.
   - The app reads `v2/races.json` on Pages and, without it, `api/v1/races` from the VPS.
7. **App Attest on registration.**
   - The two `POST`s that receive data (`live-activities` and `highlight-activities`) accept the App Attest assertion. It is verified with the standard library only:
     - a minimal CBOR of its own;
     - chain up to the embedded Apple App Attestation Root CA (SHA-256 `1cb9…c932`, valid until 2045);
     - nonce;
     - `rpIdHash`;
     - `aaguid`;
     - counter.
   - Challenges are valid for 5 minutes and single use.
   - `optional` mode by default: a device without support (simulator, Mac without a Secure Enclave) registers without an assertion, with a limit of 10 per minute per IP. `required` refuses what comes without an assertion.
8. **Deploy without downtime.**
   - The binaries are compiled on the Mac (linux/amd64) and go into three minimal images (`fiscal-api` and `fiscal-ingest` in distroless; `fiscal-pages` on Node 22 with `wrangler` 4.149.0 pinned). On the VPS there is only `COPY`, no compilation.
   - `scripts/server-deploy.sh` prints the plan and only acts with `--apply`, with the user's ok each time.
   - Swaps one service at a time, with a healthcheck and an automatic return to `:previous`.
9. **No dedicated VPS.** The recommendation of a VPS of its own falls: the VPS no longer serves the public, so slowness on it does not take the app down. A VPS of its own would only be justified for one of these reasons:
   - the phases not fitting in 1.2 GB;
   - the early-morning window not being enough;
   - the vote count needing more than one poller;
   - isolating APNs from the other 28 containers for security.

## Consequences

- **Easier.**
  - The app handles the peak without the VPS in the path: millions of reads go to Cloudflare's edge, at no cost.
  - A bad load never reaches the public: the validation blocks it before swapping `ready`, and the deploy is atomic.
  - A heavy load takes nothing down: the job has limited core, memory and priority, and dies first.
- **Obligations.**
  - Check in the dashboard whether Direct Upload counts against the limit of 500 builds. If it does, raise `PAGES_DATA_INTERVAL` (2 to 6 h) and lower `PAGES_MAX_DEPLOYS_PER_DAY`.
  - Measure the memory peak of the first phase (`docker stats`). If it goes above 1.2 GB, the job dies with no effect, and `INGEST_MEM_LIMIT` goes up.
  - Keep the budget of 18,000 files. The next lever, if needed, is grouping `places/{uf}` or the yearly lists into packages.
- **Changing along with it.**
  - App contract: `PublicDataClient` reads `FiscalDataURL` + `v2` when `v2/release.json` says `layout: v2`, and falls back to `FiscalAPIURL` + `v1` before that or with Pages down. Since [ADR 0028](0028-app-reads-only-from-cdn-and-local-alerts.md), the app reads only `FiscalDataURL` + `v2`, with no reserve.
  - ADR [0002](0002-static-first-server.md) (a CDN in front) is now fulfilled by this one.
- **Pending.**
  - The entitlement `com.apple.developer.devicecheck.appattest-environment` was not added. Without it, development builds use the `development` environment, which the server refuses by default (`APPATTEST_ALLOW_DEVELOPMENT=0`) and treats as "no assertion".
  - The TSE and the municipalities were not sliced by state: their aggregate stays in cache until the ZIP's `ETag` changes, so the weekly phase is only heavy when the TSE republishes.

## Alternatives considered

- **R2 with a manifest and a hash per file.** Requires moving the DNS of `byescaleira.com` to Cloudflare (R2's own domain) and a version manifest in the app. PUTs are charged per operation. Pages' atomic deploy already solves swapping the set.
- **`byescaleira.com` zone on Cloudflare, with a proxy in front of the VPS.** The user does not want to take the DNS off Vercel, and Pages with an external CNAME delivers the same edge cache.
- **Paid Pages plan (100,000 files).** The cost stops being zero, and it is unclear whether Workers Paid counts. Grouping the files leaves Free with room to spare.
- **Dedicated VPS (4 vCPU/8 GB).** Stops being needed once the VPS leaves the read path.
- **Own Direct Upload in Go.** The asset upload API is not documented and uses BLAKE3, which is not in the standard library. `wrangler` pinned in a separate container is the supported path.
- **Continuous load in a single process (as before).** It is the cause of the outage: memory held and CPU saturated for hours.

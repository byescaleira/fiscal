# Public data (historical)

Frozen on 2026-10-29; the current truth is in [`spdd/prompt/FSC-002-202610291700-[Codify]-public-data-api.md`](../../spdd/prompt/FSC-002-202610291700-[Codify]-public-data-api.md).

The static files the app reads for everything that is not the vote count: profiles, votes, agenda, money, places, Hoje, highlights, indicators and Memória. They come out of the load from the official sources on the VPS and live on the `dados.fiscal.byescaleira.com` CDN (Cloudflare Pages), with the day's files also on the VPS. The decisions are in [ADR 0002](../adr/0002-static-first-server.md), [0006](../adr/0006-ingest-sqlite-store.md), [0007](../adr/0007-pages-cdn-phased-ingest.md) and [0008](../adr/0008-smart-sync.md); what is left to do is in [backlog.md](../backlog.md).

## Principles

- **Nothing calculated per access.** The server prepares everything beforehand and publishes files; the app only does `GET`.
- **Always up.** Each release is validated and compared with the previous one before publishing; a bad release does not replace the good one.
- **With no network, what already came.** The app serves the stored copy and warns, never an empty screen without a reason.
- **Request without identity.** No public data request carries an account, token or device identifier.

## Where it lives

| Target | What lives in it |
| --- | --- |
| `FiscalDomain` (`PublicData/`) | Contract types (`PersonCard`, `Profile`, `VoteSummary`, `VoteDetail`, `MoneyOverview`, `TodayDigest`…), `PublicDataService` (paths), `PublicDataError`, `PublicFormat`, `OfflinePack` |
| `FiscalData` (`PublicData/`) | `PublicDataClient`, `PublicDataLayout` (`v2` and groupings), offline package (`OfflinePackPlan`, `OfflinePackStore`), `ShowcasePublicData` (Debug) |
| `AppShell` (`Offline/`) | `OfflineDataCenter` and the background task ([ADR 0015](../adr/0015-background-fetch-offline-pack.md)) |
| `server/` | `cmd/ingest` (`fiscal-ingest`), `cmd/pages` (`fiscal-pages`), `internal/ingest`, `internal/publicdata`, `internal/site`, `internal/pages` and `internal/sources/*` |

## Mechanics and rules

### Addresses and version

| `Info.plist` key | Value | Use |
| --- | --- | --- |
| `FiscalDataURL` | `https://dados.fiscal.byescaleira.com` | CDN, `v2` layout |
| `FiscalAPIURL` | `https://fiscal.byescaleira.com/api` | Day's files (origin) and the old `v1` layout |

- The app reads `v2/release.json` (8 s limit) and uses `v2` only with a 200 response and `layout == "v2"`; the result is valid for 600 s when the release is live and 120 s when it is not, stored in `PublicDataLayoutLive`. Without `v2`, it falls back to `FiscalAPIURL/v1/<caminho>`.
- The release's `origin` block lists the hot files (`today.json`, `agenda/today.json`, `votes/recent.json`) and `onMissing` (`votes/`), read first on the VPS with a 6 s limit and `maxAge` of 30 s (`HOT_FROM_ORIGIN=1`).
- In `v2`, profiles come grouped in `people/{slug}.json` (`{profile, files}`), cities in `places/city/{ibge}.json` (`{place, people}`), the index of people by city in 256 buckets and the votes by id in 512 buckets (first 2 bytes of the SHA-256, modulo the number of buckets).

### Files

| Family | Paths |
| --- | --- |
| Indexes | `meta.json`, `index/people.json`, `index/places.json`, `index/facts.json` |
| Places | `places/{uf}.json`, `places/city/{ibge}.json` |
| People | `people/{slug}.json` and, per year, `votes-`, `proposals-`, `speeches-`, `expenses-{ano}.json`; `checks.json`, `actions.json`, `context.json` |
| Votes and agenda | `votes/recent.json`, `votes/{id}.json`, `agenda/today.json` |
| Money | `money/overview.json`, `money/mandate-cost.json`, `money/places.json` |
| Hoje and method | `today.json`, `highlights.json`, `method/weight.json` |
| Indicators | `indicators/index.json`, `indicators/{id}.json` |
| Memória | `history/elections/index.json`, `history/elections/{id}.json`, `history/periods.json`, `history/study.json` |
| Vote count | `races.json` ([live-results.md](live-results.md)) |

### Cache

- `URLCache` of 8 MB in memory and 128 MB on disk (`Caches/PublicData`), 20 s limit per request and `If-None-Match` with the `ETag`; 12 recent responses stay 30 s in memory.
- CDN headers (`_headers`): `races` 10 s; `meta`, `today`, `highlights`, `status` and `release` 60 s; indexes and agenda 300 s; people, votes, places, money, method and indicators 3,600 s; Memória 86,400 s.

### Errors

| `PublicDataError` | When | What the person reads |
| --- | --- | --- |
| `notFound` | HTTP 404 or 410 | "Este dado ainda não foi publicado." |
| `rejected` | Another 4xx, except 429 | "Não foi possível falar com o servidor de dados públicos. Tente de novo daqui a pouco." |
| `unavailable` | 429, 5xx or network failure with no copy | same as the previous one |
| `offline` | No network and outside the offline package | "Isso não está salvo para uso offline. Conecte-se à internet para ver." |
| `invalidData` | A format the app cannot read | "Os dados públicos chegaram num formato que o Fiscal não consegue ler." |

- With a failure and a stored copy, the app shows the copy and marks the offline notice (`OfflineNotice`); the screen uses `PublicDataContent` for loading, error with "Tentar novamente" and empty.

### Offline package

- On open, it refreshes if the last time is more than 600 s ago; in the background, `BGAppRefreshTask` `com.byescaleira.fiscal.offline-refresh` with a start after at least 4 h.
- It carries meta, people and places indexes, Hoje, agenda, highlights, recent votes and `races.json`; the home state and city; up to 40 people (followed, supported in the Lens and up to 12 representatives); budget of 12 MiB.
- It lives in `Application Support/OfflinePack`, outside the backup; an identical release reuses the files.

### Load and publishing

- Cadences (`internal/ingest/cadence.go`, Brasília time):

| Job | When |
| --- | --- |
| `hot` (the day's agenda and votes) | Every 5 min from Monday to Friday, from 9 h to 24 h; hourly outside that |
| `destaques` | Every 20 min, only when a new vote arrives |
| `checagens` (Comprova) | Every 45 min, from 7 h to 24 h |
| `repercussao` | Every 3 h |
| `senado`, `assembleias`, `camara`, `sidra` | Every day, 01:10, 02:00, 05:00 and 03:30 |
| `anp`, `receita` | Monday, 03:20 and 03:40 |
| `cidades`, `tse` | Saturday 00:20 and Sunday 00:20 |
| `memoria` (full rebuild) | Wednesday, 00:20 |
| `historia` | 1st of each month, 03:50 |
| `apuracao` | Every 20 s, only on election days |

- Each source is only downloaded when it changes; SQLite keeps the history and the files come out of it ([ADR 0008](../adr/0008-smart-sync.md)).
- `fiscal-pages` publishes to Pages at most once an hour (`PAGES_DATA_INTERVAL`), up to 400 deploys per day and 450 per month, with 3 attempts and 30 s between them.
- The Pages Free plan accepts 20,000 files; the site stays at up to `SITE_MAX_FILES` (18,000 by default, from 100 to 20,000), with 9 live files per release. A drop of 20% or more in the number of files blocks publishing, and `meta.json`, `index/people.json` and `today.json` are required.

## Build

1. **Domain:** `PublicDataDecodingTests`, `PublicFormatTests`, `VoteSummaryRelatedTests` in `FiscalDomainTests`.
2. **Data:** `PublicDataClientTests`, `PublicDataLayoutTests`, `PublicDataOriginTests`, `OfflinePackTests`, `PublishedContractTests`, `PublishedCompletenessTests` and `ShowcasePublicDataTests` in `FiscalDataTests`.
3. **Debug:** `-FiscalDataScenario normal|empty|offline|longNames|unavailable` swaps the client for `ShowcasePublicData`.
4. **Server:** `internal/ingest`, `internal/publicdata`, `internal/site`, `internal/pages` and `internal/sources/*`, with `go test ./...` (in `scripts/verify.sh`).

## What is left to you

- Deploy of the load and of `fiscal-pages` on the VPS and the Cloudflare token ([runbook](../server-runbook.md)).
- The DNS of `dados.fiscal.byescaleira.com` (CNAME on Vercel to Pages).

## History

| Date | Change or ADR |
| --- | --- |
| 2026-10-29 | [`app-1.0`](../changes/archive/2026-10-29-app-1.0/proposal.md), with the original `v1` [contract](../changes/archive/2026-10-29-app-1.0/contract.md) |
| 2026-10-26 | [0008](../adr/0008-smart-sync.md), [0007](../adr/0007-pages-cdn-phased-ingest.md) |
| 2026-10-25 | [0006](../adr/0006-ingest-sqlite-store.md), [0005](../adr/0005-data-ingest-process.md), [0002](../adr/0002-static-first-server.md) |

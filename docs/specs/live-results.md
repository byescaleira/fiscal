# Live vote count (historical)

Frozen on 2026-10-29; the current truth is in [`spdd/prompt/FSC-001-202610291700-[Codify]-live-results.md`](../../spdd/prompt/FSC-001-202610291700-[Codify]-live-results.md).

The election vote count with the TSE's official numbers: the Apuração screen (in Fiscalizar › Eleições and in the Hoje card) and the Live Activity of each race on the lock screen and in the Dynamic Island, updated by the server through push. The decisions are in [adr/](../adr/README.md); what is left to do is in [backlog.md](../backlog.md).

## Principles

- **Only the official number.** The app shows what the TSE published, with the file's time; no projection, poll or "trend" ("sem projeções nem pesquisas").
- **Same color for each candidate, for everyone.** The color is the party's (`PartyPalette`), never the Lens's.
- **The server only publishes and pushes.** The TSE is read once on the server; the app reads static files and receives push, and never queries the TSE ([ADR 0002](../adr/0002-static-first-server.md)).
- **Nothing about the person goes along.** The Live Activity registration carries only the push token, the race and the environment, protected by App Attest.

## Where it lives

| Target | What lives in it |
| --- | --- |
| `FiscalDomain` (`LiveResults/`) | `Race`, `RaceCandidate`, `Race+Decision` (rule for decided and winner), `RaceActivity` (state and relevance of the Activity) |
| `FiscalData` (`LiveResults/`) | `LiveResultsClient` (reading and token registration), `AppAttestor` |
| `FeatureLiveResults` | `LiveResultsModel`, `LiveResultsScreen`, `RaceDetailScreen`, `RaceActivities` (start, end and tokens) |
| `Fiscal/FiscalWidgets` | `RaceLiveActivity`, `RaceWinnerLockScreen`, `RaceBoard` |
| `AppShell` | `Route.races` in Fiscalizar; `fiscal://races` |
| `server/` (`cmd/server`, `fiscal-api` image) | TSE reading, `v1/races*.json` files, token registration, App Attest and APNs push |

## Mechanics and rules

### Races and TSE reading

- The 2026 election has 7 races in the 2nd round: `presidente-br` and governor of AC, AM, DF, ES, RN and TO.
- The server reads `https://resultados.tse.jus.br/oficial/ele2026` every 20 s (`POLL_INTERVAL`, from 5 s to 10 min), with a 10 s limit per request, and writes `PUBLIC_DIR/v1/races.json` and `races/{id}.json`, with `.gz`. It only sends push when the scoreboard changes and stops after the end.
- In the data load, the `apuracao` job runs every 20 s only on election days (2026-10-04 and 2026-10-25).

### What the app reads

1. `v2/races.json` on the data CDN, used only if it was fetched at most 300 s ago or if no race is live.
2. Otherwise, `GET /api/v1/races` at `FiscalAPIURL` (`https://fiscal.byescaleira.com/api`), with a 15 s limit.
3. With no network, the `races.json` from the offline package, with the notice "Sem conexão. Mostrando os últimos números recebidos."

- The screen refreshes every 15 s while it is open and on pull down. `GET /api/v1/races/{id}` answers 503 `not_ready` with `Retry-After: 20` before the first file.

### Screen

- The main card is the president's; the other races are grouped by region (N, NE, CO, SE, S), with filters by region and by status (todas, apurando, decididas).
- The detail has Candidatos, Votos e eleitores and Apuração. In the 1st round, when it is not a two-way duel, a dashed line marks 50% of the valid votes.
- When a race becomes final with the screen open, VoiceOver announces it.

### Decided and winner

| Situation | Result |
| --- | --- |
| Race `final`, 100% counted or some candidate elected | decided |
| Candidate marked elected by the TSE | winner |
| Decided with no one elected, in the 2nd round or with up to 2 candidates | winner = the first |
| Decided with no one elected, in the 1st round with more than 2 candidates | no winner (goes to the 2nd round) |

- A race with a winner becomes the victory card in sharing ([share-cards-and-art.md](share-cards-and-art.md)).

### Live Activity

- The person follows a race on the screen; the app starts the Activity with `pushType: .token` and, if the system refuses, without push.
- It becomes stale (`staleDate`) 600 s after the last update; relevance 100 for president and 50 for governor.
- Update by push: low priority and `stale-date` of now + 10 min. End: `event: end`, high priority, alert "Resultado" / "<Nome> foi eleito(a)" (or "Apuração encerrada") and `dismissal-date` of now + 4 h (14,400 s).
- Unfollowing ends the Activity at once and removes the token.

### Token registration

- The token (hex) waits in a queue and goes in `POST /api/v1/live-activities` with `{raceId, pushToken, environment, challenge}`; the environment is `development` in Debug and `production` otherwise. On ending, `DELETE /api/v1/live-activities` with the same body.
- The server accepts a body of up to 4 KiB and a token of 32 to 400 hex characters; it stores race, token, environment and date in `registrations.json`, for up to 12 h, with at most 50,000 records and 20 per origin (IP with hash and salt, not stored). Errors: 409 `token_bound_to_other_race`, 429 `too_many_registrations`, 507 `capacity_reached`.
- A token that APNs refuses (`BadDeviceToken`, `Unregistered`, `ExpiredToken`) is deleted.
- Limits per IP: 120 reads and 120 writes per minute; without App Attest, 10 per minute.

### App Attest

- The app asks for a challenge (`POST /api/v1/attest/challenge`, valid for 2 min, up to 8 open per client), attests the key once (`POST /api/v1/attest/keys`) and stores the key id; each registration carries `X-Fiscal-Attest-Key` and `X-Fiscal-Attest-Assertion`.
- With `401 attest_unknown_key`, the app forgets the key and tries again once.
- Server modes: `off`, `optional` (default when there is an app id) and `required` (on the VPS since 2026-10-26). The development environment only with `APPATTEST_ALLOW_DEVELOPMENT=1`. A key unused for 400 days leaves `attest-keys.json`.
- The app uses App Attest's `production` environment (`com.apple.developer.devicecheck.appattest-environment`).

## Build

1. **Domain:** `RaceTests`, `RaceScenarioTests` and `RaceActivityPlanTests` in `FiscalDomainTests`.
2. **Data:** `LiveResultsClientTests` and `ShowcaseLiveResultsTests` in `FiscalDataTests`; screen scenarios with `-FiscalLiveScenario` in Debug.
3. **Feature:** `LiveResultsModelTests`; `TodayRaceBoardTests` for the Hoje card.
4. **Server:** `internal/tse`, `internal/live`, `internal/store`, `internal/apns`, `internal/appattest` and `internal/httpapi`, with `go test ./...`.
5. **Texts:** pt-BR in the app catalog and in the widgets catalog.

## What is left to you

- APNs key at `/opt/fiscal-api/secrets/apns.p8` and the `fiscal-api` deploy on the VPS ([runbook](../server-runbook.md)).
- End-to-end test on a physical iPhone before each election ([backlog](../backlog.md)).

## History

| Date | Change or ADR |
| --- | --- |
| 2026-10-29 | [`app-1.0`](../changes/archive/2026-10-29-app-1.0/proposal.md) |
| 2026-10-26 | [0007](../adr/0007-pages-cdn-phased-ingest.md) |
| 2026-10-25 | [`live-results`](../changes/archive/2026-10-29-live-results/proposal.md) |
| 2026-10-25 | [0002](../adr/0002-static-first-server.md) |

# Fiscal server

Go 1.26.10 with the standard library; the only external dependency is `modernc.org/sqlite` (pure Go), used only by the ingest ([ADR 0006](../docs/adr/0006-ingest-sqlite-store.md)). The publishing architecture is in [ADR 0007](../docs/adr/0007-pages-cdn-phased-ingest.md), and operation is in the [runbook](../docs/server-runbook.md).

Public reads do not go through the VPS: the JSON files are a static Cloudflare Pages site (`fiscal-dados`, at `https://dados.fiscal.byescaleira.com/v2/…`). The VPS is the back office and runs three binaries, each in its own minimal image (`deploy/docker/`), built on the Mac:

| Binary | What it does |
| --- | --- |
| **`liveresults-server`** (`cmd/server`, image `fiscal-api`) | Reads the live vote count. Reads the TSE files for the 2nd round (president and governor of AC, AM, DF, ES, RN and TO) and writes the scoreboard to `PUBLIC_DIR/v1/races*.json`, which `fiscal-pages` publishes to Pages. It has no public route: it only answers health checks, listening on `127.0.0.1`. No APNs, App Attest or token registration since [FSC-020](../spdd/prompt/FSC-020-202611042045-[Feat]-app-reads-only-from-cdn-and-local-alerts.md) ([ADR 0028](../docs/adr/0028-app-reads-only-from-cdn-and-local-alerts.md)); on the VPS, this holds after this change is deployed, which has not happened yet |
| **`fiscal-ingest`** (`cmd/ingest`, image `fiscal-ingest`) | The 1.0 data ingest, in phases that run and exit (`-phase <nome>`) or in a single run (`-once full` or `-once live`). Reads the sources, stores them in SQLite, writes the local `v1` (staging area) and builds the validated `v2` site in `PUBLIC_DIR/site/ready`. Details in [Data ingest](#data-ingest-fiscal-ingest) |
| **`fiscal-pages`** (`cmd/pages`, image `fiscal-pages`, with `wrangler` pinned) | Deploys `site/ready`, together with the vote count files and `status.json`, to Pages. One deploy at a time, only when something changed, with 3 attempts |

## Live vote count (`liveresults-server`)

The app does not call this process: it reads `v2/races.json` on the CDN. The server only reads the TSE and writes the files that `fiscal-pages` publishes.

### Variables

| Variable | Default | Use |
| --- | --- | --- |
| `HOST` | `127.0.0.1` (`0.0.0.0` in the container, published only on `127.0.0.1:3130` by `compose.yaml`) | Listen address |
| `PORT` | `3130` | Port |
| `DATA_DIR` | `./data` (`/data` in the container) | `state.json` (the races and the finished ones), folder `0700`, file `0600` |
| `PUBLIC_DIR` | `./public` (`/public` in the container) | Where the poller writes `v1/races.json` and `v1/races/<id>.json`; with `SIMULATE=1` nothing is written |
| `TSE_BASE_URL` | `https://resultados.tse.jus.br/oficial/ele2026` | Base of the TSE files; `https://` only (`http://` only with `SIMULATE=1`) |
| `POLL_INTERVAL` | `20s` | TSE read interval (`20s` or `20`; from 5 s to 10 min) |
| `SIMULATE` | empty | `1` replaces the TSE with synthetic data that moves for about 10 min and ends with one winner in each race; the simulated data stays in memory only and is not published, so it never reaches the app |

No variable is a secret. An invalid configuration brings the process down at boot.

### Routes

| Route | Response |
| --- | --- |
| `GET /api/health` | `{"ok":true,"version":"1.0.0+<sha>"}`: the version comes from the binary (`-ldflags "-X main.version=…"`, which `scripts/server-deploy.sh` fills in with the commit's `vX.Y.Z` tag or the app's `MARKETING_VERSION` and the sha); `dev` in a local build. This is what the container healthcheck (`-check`) queries |
| any other | `404 not_found` |

All responses carry `Cache-Control: no-store`. The old routes (`/api/v1/races`, `/api/v1/live-activities`, `/api/v1/highlight-activities`, `/api/v1/attest/*` and `/api/v1/admin/push-test`) are gone and answer 404.

Ids: `presidente-br`, `governador-ac`, `governador-am`, `governador-df`, `governador-es`, `governador-rn`, `governador-to`.

Static files (`PUBLIC_DIR/v1`, the staging area): at boot in TSE mode only `races.json` and the `races/` folder are deleted and republished from `state.json`; the rest of `v1/` belongs to the data ingest and is not touched. On each read, the race files are written only when the content changes; `races.json` is rewritten only when some race changes, so its `fetchedAt` is the time of the last change.

### Run locally

```sh
cd server
go build ./... && go vet ./... && go test -race ./...
SIMULATE=1 POLL_INTERVAL=5s go run ./cmd/server
curl -s http://127.0.0.1:3130/api/health
```

## Deploy

Only with the user's ok, asked for each time. The step by step is in the [runbook](../docs/server-runbook.md):

- **The plan.** `scripts/server-deploy.sh` shows the plan without `--apply`.
- **No build on the VPS.** The binaries are built on the Mac and sent to `/opt/fiscal-api/builds/<sha>`, and the images are assembled there with `COPY` only.
- **The API.** It swaps on its own (`docker compose up -d --no-deps fiscal-api`), with a healthcheck and an automatic return to `:previous`.
- **`:previous` preserved.** `deploy/promote-image.sh` (run on the VPS) only moves `:current` to `:previous` when the sha changes; the images carry the `fiscal.sha` label, and repeating the deploy of the same sha does not erase the rollback target.
- **The phases.** The systemd units (`deploy/systemd/`) schedule each one.

`.env`, `secrets/`, `data/`, `ingest-data/`, `ingest-backups/`, `pages-data/` and `public/` never leave the VPS and are never overwritten. The CPF pseudonym key (`secrets/pseudonym-key`, `openssl rand -hex 32`) must exist before the `fiscal-ingest` image is deployed; the step by step is in the runbook.

The container has `pids_limit: 128` and a `json-file` log with 3 files of 10 MB. Health is checked on the VPS itself: `curl -s http://127.0.0.1:3130/api/health`.

## Caddy

The app reads nothing from the VPS ([ADR 0028](../docs/adr/0028-app-reads-only-from-cdn-and-local-alerts.md)). The `fiscal.byescaleira.com` block that is on the VPS today is still the old one: `@races` and `@data` serve the `v1` from `/opt/fiscal-api/public`, and `/api/*` goes to `127.0.0.1:3130`. The app in this version uses neither of them. After the new server is deployed, the Go process only answers `GET /api/health` and 404; as long as Caddy forwards `/api/*`, health also answers from outside. Removing those blocks (and `@hot`, if it is there) is a separate Caddy edit, only with the user's ok, with the steps in the [runbook](../docs/server-runbook.md#7-caddy). The access log (`/var/log/fiscal-access.log`) remains the way to confirm that the app does not call the VPS.

## Data ingest (`fiscal-ingest`)

Runs as a job that exits (image `fiscal-ingest`, profile `jobs` of `compose.yaml`, `restart: "no"`), with no port and no HTTP route. On the VPS, the systemd timers call it (schedule in the [runbook](../docs/server-runbook.md)):

| Mode | What it does |
| --- | --- |
| `-sync` | The 5 min tick (`fiscal-sync.timer`): runs only the jobs in the cadence catalog that are due, with the change probe before downloading ([ADR 0008](../docs/adr/0008-smart-sync.md), table in the [runbook](../docs/server-runbook.md#5-cadence-per-source)). A mismatch in the weekly check exits with code 3 |
| `-plan` | Lists each job, whether it is due and why, the cadence, the last run and the result; runs nothing |
| `-job <nome>` | Runs one job from the catalog now (`hot`, `destaques`, `checagens`, `senado`, `assembleias`, `camara`, `anp`, `sidra`, `receita`, `tse`, `cidades`, `historia`, `repercussao`, `memoria`), without looking at cadence or the probe. `-phase <trabalho>` does the same |
| `-phase <nome>` | Reads only the sources of the phase (`camara`, `senado`, `assembleias`, `tse`, `cidades`, `checagens`, `indicadores`, `receita`, `repercussao`; `memoria` reads none). The rest comes from SQLite by the same path used when a source is down (state `skipped` in `sources_runs`), and the assemblies come from `DATA_DIR/cache/assembleias`. The phase rebuilds everything, builds the site, saves the snapshot (`DATA_DIR/live-snapshot.json`, as JSON: gob lost `false` and `0` behind a pointer) and makes the day's backup |
| `-once live` | The `hot` and `destaques` jobs in sequence, from the snapshot of the last phase. Without a snapshot (or with one of a version before 2, from before the keyed pseudonym), it skips until the next phase |
| `-once` or `-once full` | Full load of all sources in one run (first load or maintenance) |
| no mode | The old long-running scheduler, for development only |
| `-site status`, `-site rollback [-to <nome>]`, `-site publish-held` | Shows the ready release and the paths held by the check, points `site/ready` to the previous one or publishes the held copy. The rollback takes `ingest.lock` (waits up to `INGEST_LOCK_WAIT`, then exits with 75 without changing anything); status does not wait |
| `-allow-drop` | Accepts, in this run, a release with more than `SITE_MAX_DROP` fewer files or people |
| `-config-check` | Validates the configuration and exits |

What holds in every run:

- **Global lock.** Two loads never run at once: there is an exclusive lock at `DATA_DIR/ingest.lock`. Phases wait up to `INGEST_LOCK_WAIT` and exit with code 75; `live` mode skips right away.
- **Low priority.** The process lowers its own priority (`INGEST_NICE`; idle I/O class on Linux).
- **Load guard.** With load above `INGEST_MAX_LOAD` or less than `INGEST_MIN_AVAILABLE_MB` free (`/proc/loadavg` and `/proc/meminfo`), the phase waits up to `INGEST_CAPACITY_WAIT` and exits without doing anything.

**`v2` site (`internal/site`).** The stager builds `PUBLIC_DIR/site/sites/<stamp>-<fase>` from `v1`. The layout the app reads:

- `people/{slug}.json` = `{ profile, files: { "votes-2026.json": …, "context.json": … } }`;
- `places/city/{ibge}.json` = `{ place, people: { slug: perfil } }`;
- `index/city-people/{bucket}.json` = `{ items: { slug: ibge } }` (256 packs);
- `votes/by-id/{bucket}.json` = `{ items: { id: votação } }` (512 packs);
- the rest the same as `v1`, including the Memory (`history/*`);
- plus `release.json` (with `base`, the release the delta came from, and `rebuilt`, the packs that were rebuilt), `_headers` (Cache-Control by type) and `404.html`.

The bucket is the first 2 bytes of the SHA-256 of the key, modulo the number of packs, in hexadecimal.

The release only becomes `site/ready` (atomic symbolic link swap) after validation:

- every JSON valid;
- `meta.json`, `index/people.json` and `today.json` present;
- each person in the index with their own file and profile;
- `meta.counts.people` equal to the index;
- `today.date` present;
- at least `SITE_MIN_PEOPLE` people;
- at most `SITE_MAX_FILES` files;
- no file above 25 MiB;
- at most `SITE_MAX_DROP` fewer logical files or people than the previous release.

The last `SITE_KEEP` are kept.

With no changed file, no new release is created.

**Incremental ([ADR 0008](../docs/adr/0008-smart-sync.md)):**

- **Hot (`hot`).** Reads the Plenary agenda of both houses, today's votes (Chamber API and the Senate's `/votacao`), the next session and the vote count card (from `PUBLIC_DIR/v1/races.json`, when it is from today). With the same fingerprint as the last read (`DATA_DIR/hot-today.json`), it exits without writing anything. Otherwise, it builds only `today.json`, `agenda/today.json`, `votes/recent.json` and today's `votes/{id}.json` from `DATA_DIR/hot-base.json` (the 60 most recent votes without ballots, the laws, the sources and the key → slug map, written by every national rebuild), without loading the snapshot. A new vote marks `destaques` in the queue.
- **Derived (`destaques`).** The snapshot plus today's agenda and votes, with the national `Build` without cities: profiles, `votes-{ano}`, facts, highlights and weight.
- **Overlay** (`checagens`, `anp`, `sidra`, `receita`, `repercussao`, `cidades`, `historia`). The snapshot with only the job's source replaced; no other source is restored from the database.
- **Link sources** (`camara`, `senado`, `assembleias`, `tse`). They restore the rest from the database as before, but keep the city files (`DATA_DIR/city-paths.json`) and the Memory. Assembly years outside the cache are not fetched by these jobs.
- **Manifest** (`DATA_DIR/v1-manifest.json`). Keeps the path and hash of each staging file, ignoring `generatedAt`. Only what changed is rewritten, and the list of what changed (`pending`, which survives a crash) goes to the stager.
- **Delta release.** `site.StageDelta` hard-links the packs of the previous release that did not change and reassembles only the affected person, municipality, city index, vote pack or single file. Validation rereads only what was rewritten, but the structural checks remain complete. With a freshly created manifest, the first release is a full one.
- **Weekly check (`memoria`).** Runs the incremental path and then the full rebuild from the database (cities and Memory included, full release), and compares the staging area and the two releases. The result goes to `DATA_DIR/consistency.json`; the rebuild runs on a copy of the staging area (`public/check`) and builds the release without moving `ready`. A mismatch logs `ALERT consistency`, keeps the paths in `held` and exits with code 3, which sends a phone alert; nothing from the copy goes out before `-site publish-held`.

Everything that is read is kept in the SQLite database (`STORE_PATH`), with history, and the files are generated from it; details in [Load database](#load-database-fiscaldb).

Each file is written with its `.gz` beside it, by atomic write (`internal/publish`, the same code as the vote count), and is only rewritten when the content changes. Each source's `updatedAt` only moves when that source's data changes (`DATA_DIR/sources.json`), so Caddy's `ETag` holds across loads with no news. Files of people and votes that left the scope are deleted (`people/`, `votes/`, `places/`, `index/`, `agenda/`, `money/`, `method/`, `indicators/`); `races*` never.

### Ingest variables

| Variable | Default | Use |
| --- | --- | --- |
| `PUBLIC_DIR` | `./public` (`/public` in the container) | Public root; the files go to `PUBLIC_DIR/v1` |
| `DATA_DIR` | `./data` (`/data` in the container, volume `./ingest-data`) | `fiscal.db` (the database, with `-wal` and `-shm`), `backups/` (volume `./ingest-backups`), `slugs.json`, `sources.json`, `ingest-status.json`, `comprova.json` (fact checks read), `checks-review.json` (internal review list), `cities-review.json` (TSE ↔ IBGE matching of municipalities, internal), `repercussion.json` (only GDELT and Wikipedia counts, no third-party text), `indicators.json` (last good read of ANP and SIDRA) and `cache/` (conditional downloads and TSE aggregates); folder `0700`, files `0600` |
| `INGEST_YEARS` | from `2023` to the current year (the legislature) | Activity years of the Chamber, the Senate and the assemblies: `2026`, `2023-2026` or `2025,2026` |
| `TSE_YEARS` | `2022,2026` | Elections read in full (candidacies, assets, votes by municipality and accounts). The second to last is the current mandate's, the last is that of those elected awaiting inauguration |
| `TSE_CANDIDATE_YEARS` | `2018` | Elections read only for candidacies and assets (link of the senators elected in 2018 and timeline) |
| `INGEST_UFS` | empty (all) | Limits the load to states (`ac,sp`). The president and vice president are always included. The Chamber's annual files are national and are downloaded whole anyway |
| `INGEST_SOURCES` | empty (all) | Subset of `camara,senado,tse,ibge,receita,assembleias,comprova,cidades,repercussao,anp,sidra,historia` |
| `TSE_CITY_YEAR` | `2024` | Municipal election read for mayors, vice mayors and councillors (`2016`, `2020`, `2024`…; never in the future) |
| `INGEST_FULL_AT` | `06:30` | Time (Brasília) of the daily full load; the Chamber regenerates the annual files between 00h and 04h |
| `INGEST_LIVE_INTERVAL` | `10m` | Live update interval (from 2 min to 1 h) |
| `INGEST_WORKERS` | `4` | Parallel requests to the APIs (1 to 16) |
| `COMPROVA_SINCE` | `2022-01-01` | Start of the Comprova fact-check window (`AAAA-MM-DD`, from 2018 to today) |
| `NEWS_BUDGET` | `120` | GDELT queries per full load (1 to 600), one every 6 seconds; the rest uses the counts kept in `DATA_DIR/repercussion.json` for up to 3 days |
| `INGEST_REQUEST_GAP` | `150ms` | Minimum interval between requests to the same host (the Senate returns 429 above 10 per second) |
| `STORE_PATH` | `DATA_DIR/fiscal.db` (`/data/fiscal.db` in the container) | The ingest's SQLite database; must end in `.db` |
| `BACKUP_KEEP` | `14` | How many daily backups to keep in `DATA_DIR/backups` (1 to 365) |
| `HISTORY_YEARS` | `1989,1990,1994,1998,2002,2006,2010,2014,2018,2022` | Elections of the Memory (`historia`): 1989 and general-election years from 1990, always in the past |

| `SITE_MIN_PEOPLE` | `500` in the national load, `1` with `INGEST_UFS` or `INGEST_SOURCES` | Minimum number of people for the release to count |
| `SITE_MAX_DROP` | `0.2` | Maximum drop in files or people against the previous release |
| `SITE_MAX_FILES` | `18000` | Site file ceiling (from 100 to 20,000, the Pages Free limit) |
| `SITE_KEEP` | `3` | Releases kept in `PUBLIC_DIR/site/sites` |
| `INGEST_LOCK_WAIT` | `20m` | How long a phase waits for the global lock |
| `INGEST_NICE` | `19` | Process priority (`0` turns it off) |
| `INGEST_MAX_LOAD`, `INGEST_MIN_AVAILABLE_MB`, `INGEST_CAPACITY_WAIT` | `2`, `1536`, `20m` | Load guard before each phase (`0` turns each limit off) |
| `PSEUDONYM_KEY_FILE` | `/run/fiscal/pseudonym-key` (mounted from `secrets/pseudonym-key`) | HMAC-SHA256 key for the CPF: 64 hexadecimal characters (`openssl rand -hex 32`). Required in every mode, including `-config-check` |

An invalid configuration brings the process down at boot (fails closed). No variable is a secret; the pseudonym key lives in a file outside the repository.

### Deploy to Pages (`fiscal-pages`)

Each run does one cycle:

1. **Reads `PUBLIC_DIR/site/ready`.**
2. **Builds `PUBLIC_DIR/deploy/<release>`.** These are hard links of the release, plus `v1/races.json`, `v1/races/*.json` and `v1/status.json` copied to `v2/`, without `.gz`.
3. **Runs `wrangler pages deploy … --project-name=$PAGES_PROJECT --branch=$PAGES_BRANCH`.** The token goes only in the process environment, and the log masks it. The state is only written with "Deployment complete" in the output.

The highlight alert no longer goes through the server: the app reads `v2/highlights.json` on the CDN and schedules the Activity and the notification on the device itself ([FSC-020](../spdd/prompt/FSC-020-202611042045-[Feat]-app-reads-only-from-cdn-and-local-alerts.md)).

When a deploy happens:

- **`full`, `memoria`, rollback or `-force` release:** right away.
- **Other releases** (source jobs, `hot`, `destaques`): wait `tempo até o fim do mês ÷ deploys restantes` (`PAGES_MAX_DEPLOYS_PER_MONTH`); the hot ones (`hot`, `destaques`, `live`) also wait `PAGES_DATA_INTERVAL`.
- **Vote count changed:** right away.
- **Only `status.json` changed:** waits for the next one.

Limits:

- up to `PAGES_MAX_DEPLOYS_PER_DAY` per day and `PAGES_MAX_DEPLOYS_PER_MONTH` (default 450) per month, both as a hard ceiling;
- refuses more than 20,000 files;
- one deploy at a time (`DATA_DIR/pages.lock`);
- 3 attempts with 30 s and 60 s waits.

Variables: `PAGES_PROJECT` (`fiscal-dados`), `PAGES_BRANCH` (`main`), `CLOUDFLARE_ACCOUNT_ID` (32 hexadecimal characters) and `CLOUDFLARE_API_TOKEN_FILE` (`/run/fiscal/cloudflare-pages-token`, only the Pages:Edit token, mounted read-only from `secrets/`). Flags: `-dry-run` builds and counts without sending; `-force` ignores the interval; `-config-check` checks the configuration.

### Sources and what each becomes

| Source | What is read | Goes to |
| --- | --- | --- |
| Chamber, API v2 | `/deputados`, `/deputados/{id}`, `/historico`, `/discursos` (by year; if the API returns 500, month by month), `/eventos` and `/eventos/{id}/pauta` of the Plenary, today's `/votacoes` with `/votos` and `/orientacoes` | profile, contact, mandate, attendance (only in periods in office), speeches, agenda, today's votes |
| Chamber, annual files | `proposicoesAutores`, `proposicoes`, `votacoes`, `votacoesVotos`, `votacoesOrientacoes`, `votacoesProposicoes`, `eventos`, `eventosOrgaos`, `eventosPresencaDeputados`, `orgaosDeputados-L57` and the CEAP (`Ano-{ano}.csv.zip`) | bills, votes, party guidance, attendance, committees, spending, `money/overview.json`, laws of the day |
| Senate | `/senador/lista/atual`, `/senador/{c}`, `/mandatos`, `/comissoes?ativo=S`, `/discursos`, `/processo?codigoParlamentarAutor`, `/votacao`, `/plenario/agenda/dia` and `/mes`; CEAPS through the administrative API (with `codSenador`). No discontinued service | profile, mandate, committees, bills, speeches, votes, spending, agenda |
| TSE | `consulta_cand`, `bem_candidato`, `votacao_candidato_munzona` and `prestacao_de_contas_eleitorais_candidatos` (contracted revenue and expenses). Reads only the CSVs of the requested states (plus `BR`, never `BRASIL`) from inside the ZIPs by HTTP Range, filters offices 1 to 8, in Latin-1 with `;`. The aggregate stays in cache until the ZIP's `ETag` changes | governors, vice governors, state and district deputies, president and vice president, 2026 winners, assets, campaigns, timeline |
| IBGE | municipalities (`view=nivelado`) | `index/places.json` |
| TSE, municipal election (`cidades`) | `consulta_cand_2024.zip` (offices 11, 12 and 13, only those elected: `ELEITO`, `ELEITO POR QP`, `ELEITO POR MÉDIA`, with the mayor's 2nd round), `bem_candidato_2024.zip` and `votacao_candidato_munzona_2024.zip`, at `https://cdn.tse.jus.br/estatistica/sead/odsele/…`, through the same ZIP reader by HTTP Range, only for the requested states | `places/city/{ibge}.json` and the light profile `people/{slug}.json` of each mayor, vice mayor and councillor |
| Receita | `arrecadacao-estado.csv` (last year with 12 months; the detail columns replace the totals) | `money/overview.json` › `revenue`, or `null` |
| Assemblies (SAPL) | AC, AM, PB, PI and RO: members, current legislature and mandates, authors, types and bills of each year | who is in office (with substitutes in the seat), bills, contact and photo. In the other states the coverage is `notPublished` |
| ANP, Fuel Price Survey Historical Series (`anp`) | the monthly spreadsheets `shlp/2001-2012/mensal-brasil-2001-a-2012.xlsx`, `mensal-estados-2001-a-2012.xlsx`, `shlp/mensal/mensal-brasil-desde-jan2013.xlsx` and `mensal-estados-desde-jan2013.xlsx` at `https://www.gov.br/anp/pt-br/assuntos/precos-e-defesa-da-concorrencia/precos/precos-revenda-e-de-distribuicao-combustiveis/`, read by our own XLSX reader (`internal/sources/xlsx`); the month's average resale price of regular gasoline, hydrous ethanol, diesel S10 and LPG (13 kg), in Brazil and the 27 states | `indicators/{gasolina,etanol,diesel-s10,glp}.json` |
| IBGE, SIDRA (`sidra`) | `https://apisidra.ibge.gov.br/values`: table 1737 (IPCA index number, Brazil, since 1995) and the monthly change (variable 63) of tables 2938 (Jul 2006 to Dec 2011), 1419 (2012 to 2019) and 7060 (since 2020), in Brazil, the 11 metropolitan regions and the 5 IPCA capitals, for the general index (7169), food at home (7171), residential rent (7448), residential electricity (7485) and gasoline (7657). Outside Brazil's general index, the index is chained from the monthly changes (base 100 in the month before the first following data point) | `indicators/ipca*.json` |
| Mandate cost | fixed values checked at the source on 2026-10-25 (Legislative Decree No. 172/2022, the Chamber's Guide for journalists with the quota by state, Acts of the Board No. 243/2026 and No. 3/2015, Decree No. 12,797/2025) and, with `sidra`, table 5436 of SIDRA (variable 5933, last quarter, kept in `labor-income.json` for when the API fails) | `money/mandate-cost.json` |
| Projeto Comprova (CC BY-ND 4.0) | public WordPress API, `/wp-json/wp/v2/publicacoes` (100 per page, up to `X-WP-TotalPages`, only the fields used). The first load reads the whole window; the following ones ask only for what changed (`modified_after`, with 1 h of slack) and every 7 days the whole window is reread, to remove what went offline | `people/{slug}/checks.json` (title, seal, date and link; the body of the check is neither stored nor published) |
| Memory (`historia`) | TSE: `votacao_candidato_uf` and `detalhe_votacao_uf` (1989 and 1990, TXT without header), `votacao_candidato_munzona` and `detalhe_votacao_munzona` (1994 to 2022; the `BRASIL` CSV when it exists, otherwise those of the states and `BR`) and, when the votes file comes without the candidate's status (president in 2006 and 2010), `consulta_cand`. Ipeadata: `SCN10_PIBG10` (GDP, IBGE), `PRECOS_IPCAG` (IPCA, IBGE), `IGP_IGPDIG` (IGP-DI, FGV) and `PNADC12_TDESOC12` (unemployment, IBGE). Curated content in `internal/history/content/` (periods, guides and the source catalog), embedded in the binary and validated on each load | `history/elections/index.json`, `history/elections/{ano}-{presidente\|governador\|senador}-{br\|uf}.json`, `history/periods.json` and `history/study.json` |
| Repercussion (`repercussao`) | GDELT DOC 2.0 (`mode=timelinevolraw`, 30 days, `sourcelang:portuguese`, one query every 6 s, up to `NEWS_BUDGET` per load) by bill and by name; Portuguese Wikipedia (`action=query` with redirect, in batches of 50) and Wikimedia Pageviews (`per-article`, `user`, 30 days) of the politician's and the topic's article. Bluesky is left out: `searchPosts` answers 403 without authentication | `people/{slug}/actions.json`, `highlights.json` and `method/weight.json` (counts only; rule in `docs/changes/archive/2026-10-29-app-1.0/weight.md`) |

### Rules

- **Links:** federal deputy ↔ TSE by CPF; senator ↔ TSE by full or ballot name + state + office 5 + year before the start of the mandate (only with a single result); after that, all the person's candidacies by CPF. The CPF is never published or stored in the clear: the internal key is a hash.
- **Who is in office:** the house's own list for the Chamber and the Senate; deputies who appear in the year's votes and are on leave enter as `onLeave`. President, vice president, governor and vice governor come from those elected in 2022; whoever ran for another office in 2026 resigned (Constitution, art. 14, § 6), and the vice takes over, with no vice in their place. State deputies come from those elected in 2022; in assemblies with SAPL, the mandates of the current legislature say who is in office (substitutes in the seat enter; those elected who are off the list become `onLeave` when the list covers at least 80% of the seats). Those elected in 2026 enter as `electedAwaiting`.
- **Mandates:** dates from the Constitution (president until 2027-01-05 and governor until 2027-01-06, per EC 111/2021; Chamber and Senate on February 1). State deputy is `null`.
- **Salary:** R$ 46,366.19 for president, vice president, senator and federal deputy (Legislative Decree No. 172/2022); the other offices are `null`.
- **Allowance of the Chamber (CEAP):** the amount is `vlrLiquido` with the sign of `vlrDocumento`, because the Chamber now writes the net value of most purchases as negative. A canceled air ticket has a negative document and lowers the total. Money the deputy paid back (`vlrRestituicao`) is not subtracted, as in the total on the Chamber's own page. A file without `vlrDocumento` is refused. In both houses, a year with 100 rows or more that adds up to less than zero stops the load of that house (`internal/ingest/spending.go`).
- **New year at the Chamber:** the yearly files only exist after the Chamber opens the year. While any file of the current year answers 404 and the year was never read, the year is left out with a warning, never published as zero. The votes of that year already in the store stay. `money/overview.json` uses the last year both houses have, with its own `year`, and the two totals are never `null` in that case, because the app needs both. Any other error, a past year or a year already read still fails, and the last good read stays.
- **Votes on the same bill on the same day (`internal/publicdata/vote_groups.go`):** the Chamber and the Senate record several votes on the same bill in a day (motions, amendments, highlights, main text, final wording). They become one group per house, bill and day (`group`, stable id such as `camara-2026-10-15-pl-1123-2025`); a PEC with a 1st and 2nd round on the same day gets one group per round, because each round is a deliberation with its own quorum. The group's main vote is the one on the merits (bill, substitute, substitute sub-amendment, MP text, PEC in a round, Senate amendments), then text amendment, and last the procedural ones (motion, final wording, "text kept", highlight, MP prerequisites); on a tie, the roll-call one and then the latest. `votes/recent.json` has one row per group (the 60 most recent groups) with `relatedCount` and `related` (up to 10, with a short summary); `today.json` lists only the main vote of each group; `votes/{id}.json` still exists for each vote, with the `group` and the others in the group. The new fields are optional and the ids do not change. Contract in `docs/changes/archive/2026-10-29-app-1.0/contract.md`.
- **Topics and plain language:** stems written for Fiscal (`internal/publicdata/themes.go`) and own rules (`internal/publicdata/plain.go`); the official summary always goes beside it.
- **Slugs:** ballot name in kebab-case, with `-uf` only when the name repeats in more than one state; the record in `DATA_DIR/slugs.json` keeps each person's slug across loads and never gives it to someone else.
- **Neutrality and absence:** lists in alphabetical order, no ranking; data that the source does not publish or that was not loaded is `null`, with the reason in `coverage`. Spending on an individual supplier comes out without a document (only the CNPJ is published).
- **Municipalities:**
  - **Who is included:** those elected in `TSE_CITY_YEAR` by municipality and office. When the same file carries a supplementary election with a winner (Oiapoque, 2026), the most recent one counts. With no winner in the open data (annulled election, sub judice, recount), the group disappears and the file gives the reason in `note`; nothing is invented.
  - **TSE ↔ IBGE:** the TSE code (`SG_UE`) is matched to IBGE by name within the state, in steps and only with a single candidate on both sides: name without accents and punctuation; without particles (`d'`, `de`, `do`, `dos`…: "Espigão do Oeste" ↔ "Espigão D'Oeste"); spelling (`th`→`t`, `z`→`s`, `y`→`i`, doubled letter, final nasal: "São Thomé" ↔ "São Tomé", "Camacã" ↔ "Camacan"); prefix ("São Luiz" ↔ "São Luiz do Anauá"); and a short table of renamings (Boa Saúde ↔ Januário Cicco, RN). What is left goes to `DATA_DIR/cities-review.json` (`unmatchedUnit`), together with the municipalities with no election (`noElection`: Brasília and Fernando de Noronha) and each match that was not exact.
  - **Every IBGE municipality gets `places/city/{ibge}.json`**, including those with no election, with the reason in `note`.
  - **Light profile:** ballot name, civil name, party, office, mandate (2025-01-01 to 2028-12-31; `null` at the start when the election was supplementary), birth, education, assets and 2024 votes. Campaign and salary stay `notLoaded`; photo `null`. The voter registration number only serves as an internal key, as a hash (`titulo:…`), like the CPF.
  - **Outside the index:** mayors, vice mayors and councillors do not enter `index/people.json`, `meta.json › counts` or `places/{uf}.json`.
  - **Live update:** reuses the municipality files from the last full load (does not rewrite them every 10 min), and cleanup does not delete them.
  - **Failure:** the source is optional. If the TSE fails, the load uses the last good read in `DATA_DIR/cache/tse`; with no previous read, it exits without municipality files and with a warning in the log.
- **Prices and indices (`indicators/`):**
  - **Files:** `indicators/index.json` (`{ items: [{ id, name, unit, kind, scope, scopes, start, latest, latestDate, change12m }], sources }`, with the latest value and the 12-month change for Brazil) and `indicators/{id}.json` (`{ id, name, unit, kind (price | index), scope (br | uf), areas: [{ scope, name, series: [{ date, value }] }], sources }`), on a monthly basis (`date` is the 1st of the month).
  - **Before and during the mandate:** `people/{slug}/context.json` for every federal and state politician in office with an inauguration date (a state deputy with no date uses February 1 of the year after the election): `{ mandateStart, scope, indicators: [{ id, name, unit, kind, scope, area, atStart, atStartDate, latest, latestDate, months, changeDuring, beforeDate, changeBefore, series }], sources }`. The inauguration value is that of the month before the inauguration month; `changeDuring` is the change from it to the last published month (`months` months) and `changeBefore` the change over the same `months` months before; `series` carries the cut of `2 × months` months. The jurisdiction is Brazil for president and vice president and the state for the others; with no series for the state (the IPCA only covers 16 states), Brazil's applies, and the item says which (`scope`, `area`). Mayors, vice mayors and councillors get no file (it would be 69,000 copies of the same cut per state); the app does the same calculation from `indicators/{id}.json`. Those elected awaiting inauguration do not get the file either. No cause text: only values and changes.
  - **Failure:** both sources are optional. If ANP or SIDRA fail (or come with fewer than 100 months for Brazil, or ANP without the 27 states), the load goes on with the last good read of `DATA_DIR/indicators.json`; with no previous read, it exits without these files.
- **Facts per person (`index/facts.json`):** compact index for the Fiscalizar tab and the on-device AI search, generated in the full load and in the live update, with no per-request calculation: `{ generatedAt, items: [{ slug, house (camara | senado | assembleia | null), guidance: { followed, against, other, first, last } | null, checks, themes }], sources }`, one item per person in `index/people.json`, in the same order. `guidance` counts only the roll-call votes in which the person's own party guidance was Yes or No: `followed` voted the same, `against` voted the opposite (Yes against No), `other` abstained, obstructed or recorded another vote; `first` and `last` are the dates of the first and last of those votes. The Senate does not publish guidance, so senators get `null`. `checks` is the number of Comprova checks linked to the person (the same as in `people/{slug}/checks.json`) and `themes` are up to 3 topics with the most bills and speeches (estimated by keywords, as in the profile). No ranking: the app never sorts by these numbers, it only shows them beside what the person chose to investigate.
- **Failure:** if the Chamber lists fewer than 400 deputies, the Senate fewer than 70 senators, IBGE fewer than 5,000 municipalities, or a required source (Chamber, Senate, full-election TSE, IBGE) fails, the load uses the last read of that source kept in the database (state `fallback`, `updatedAt` kept); with no stored read, it stops without publishing. Receita and assemblies that fail become `null` or `notLoaded`, with a warning in the log. If Comprova fails, the load goes on with the checks from the last good read (`DATA_DIR/comprova.json`), and the published files stay the same.

### Memory (`historia`)

- **Votes:** sum by candidate, round and state from the files by municipality and zone; president in the national total (with abroad and in-transit votes) and by state for the map. The percentage is over the sum of valid votes given to candidates, as the TSE reports it. In years without the `QT_VOTOS_NOMINAIS_VALIDOS` column (2002 to 2014), the vote of someone who was `APTO` or `DEFERIDO` counts; the rest goes into `annulled`. The load compares the sum with the `QT_VOTOS_NOMINAIS_VALIDOS` of the detail and only warns in the log when it differs.
- **Turnout:** eligible voters, turnout, abstention, blank and null votes from the detail file of the same year.
- **Senate:** `seats` is 2 in 1994, 2002, 2010 and 2018 (renewal of two thirds) and 1 in the other years.
- **Cache:** each year is kept in `DATA_DIR/cache/history/elections-{ano}.json`, with the ZIPs' `ETag`; with no change at the TSE, the load only does `HEAD`. If the TSE fails, the last read counts; with no read, the year becomes an item of `gaps`.
- **Indicators:** annual series in `DATA_DIR/history-indicators.json` (last good read). Annual unemployment is the average of the four calendar quarters of the continuous PNAD, calculated by Fiscal.
- **Curated content:** each item of the periods and guides references a source from the catalog (`content/sources.json`); an unknown source, invalid date or test answer outside the options brings down only the affected file, with a warning in the log.

### Checks (Projeto Comprova)

Pilot of the "Checks on the profile" item of the brief (`docs/brief.md`), with the research in `docs/research/2026-10-25-fact-checks.md`. License CC BY-ND 4.0, checked in the [methodology](https://projetocomprova.com.br/about/metodologia/) on 2026-10-25: the title goes as Comprova wrote it, with credit and a link to the license on each item.

- **Seal:** the agency's label as it came, never one of ours. Signals read from each publication: the tag (`tags[].tag`), the definition sentence in the text ("Enganoso, para o Comprova, é…"), the section header (`<b>Contextualizando</b>:`, `<b>Comprova Explica</b>:`) and the seal image file name (`02-Site-FALSO-…` in `image-masked` and `og:image`). Labels found: Falso, Enganoso, Comprovado, Verdadeiro, Sátira, Contextualizando, Comprova Explica and Golpe. With no signal, or with signals that disagree, the seal is `null` (and the disagreement goes to review).
- **Out:** institutional publications (announcements, launches, reports, image `01-Site-…`) and links outside `https://projetocomprova.com.br`.
- **Association** (`internal/publicdata/checks.go`): the ballot name or the full civil name, without accents and case, by whole words, in the title or in the tag's explanation, written with a capital initial and identifying a single person in scope. A single-word name links only when it is the exact and unique ballot name (Lula). Those that do not link go to `DATA_DIR/checks-review.json`, which is not published:
  - `ambiguousName`: namesakes in scope;
  - `partOfLongerName`: the name attached to another capitalized name ("ACM Neto", "Comando Vermelho", "Forte do Pinheirinho", "Governo Lula"), except names of three words or more;
  - `surnameOnly`: only the surname ("Bolsonaro" does not link to Flávio Bolsonaro);
  - `officeMismatch`: an office before the name that the person does not hold ("o ministro da Economia, Paulo Guedes" for deputy Paulo Guedes); "ex-", "então" and "pré-" cancel the office, and "presidente da/do …" does not count;
  - `possibleHomonym`: the other checks of someone who had a contradictory office and no confirmation (right office before the name or party in parentheses after it);
  - `verdictConflict`: seals that disagree.
- **Publication:** `people/{slug}/checks.json` only when there is at least one check, in descending date order; someone cited by name in several checks gets all of them, with no count or ranking.

### Load database (`fiscal.db`)

SQLite in WAL mode, opened only by `fiscal-ingest` (package `internal/datastore`, one connection). The schema is versioned (`schema_migrations`) and migrates at boot. No public request reads the database: it feeds the static files.

**History.** Every data table has `source`, `key`, `hash`, `payload` (the source's JSON already converted), `valid_from`, `valid_to`, `first_run` and `seen_run`. An equal read only updates `seen_run`; new content closes the current version (`valid_to`) and opens another; what disappears from a full read is closed, never deleted. The current version is `valid_to IS NULL`.

| Table | Source (`source`) | Key | What it holds |
| --- | --- | --- | --- |
| `people` | `camara`, `senado` (the house's read) and `fiscal` (person already linked and published, with `slug`) | `camara:<id>`, `senado:<código>` or `cpf:<hash>` | name, office, state, party, status; the payload carries candidacies, committees, speeches and attendance |
| `mandates` | `fiscal` | person + office + state + start | each office with party, status and dates |
| `votes`, `ballots` | `camara`, `senado` | vote id; vote + person | votes (without the ballots) and each roll-call ballot |
| `propositions` | `camara`, `senado`, `assembleia-<uf>` | person + year + id | authored bills |
| `expenses` | `camara`, `senado` | person + year + id | quota spending |
| `places` | `ibge` | `municipality:<código>` | municipalities |
| `city_officials` | `tse-cidades` | municipality + person | mayors, vice mayors and councillors |
| `snapshots` | per source | free (`quota`, `laws`, `candidacies:<ano>`, `campaigns`, `revenue`, `check:<id>`, `city:<código>`, `agenda:<data>`) | the rest of what the source delivers, with the `fetched_at` of the last read |
| `series` | per source | series + scope + date | `quota.total` (house, year), `revenue.total` (state or `br`, year), `checks.published` (`br`, month); prices, indicators and repercussion signals go here |
| `sources_runs` | | | one row per run (`source = 'all'`, `kind` `full`, `live` or `backup`) and one per source: start, end, state (`ok`, `failed`, `fallback`, `skipped`), counts (`inserted`, `changed`, `unchanged`, `closed`) and error |

The CPF does not enter in the clear: it becomes `cpf:<HMAC-SHA256 com a chave de PSEUDONYM_KEY_FILE, 16 bytes em hex>` before being written and before the link between databases. The pseudonym is internal only (database, `slugs.json`, snapshot): no public file carries the CPF or the pseudonym, and the public slug does not depend on it. The old pseudonyms (SHA-256 with no secret, 10 bytes) are replaced in `slugs.json` and in the data restored from the database as soon as the CPF is read in the clear in a load, keeping the same slug.

**Source down.** Chamber, Senate, TSE, IBGE and Receita come back from the database when the read fails; municipalities and checks, when the read and their own cache fail. The stored agenda of the day covers the first load after a restart. The assemblies follow the earlier flow.

**Public status.** `PUBLIC_DIR/v1/status.json`, rewritten on each run: `full`, `live` and `backup` (start, end, state and counts of the last one), `lastFullOk` and, per source, the last run and the last `ok` read. No error messages, paths or secrets.

**Backup.** After the first successful full load of each day (Brasília time), `VACUUM INTO` writes `DATA_DIR/backups/fiscal-AAAA-MM-DD.db` (`0600`), a consistent copy made with the database open, and those older than the newest `BACKUP_KEEP` are deleted. In the container the folder is the volume `./ingest-backups`; copy it off the VPS from time to time.

**Restore.** With the timers stopped:

```sh
cd /opt/fiscal-api
systemctl stop fiscal-sync.timer
docker compose --profile jobs run --rm --no-deps -T fiscal-ingest -restore /data/backups/fiscal-2026-10-25.db
systemctl start fiscal-sync.timer
```

`-restore` checks the backup's `PRAGMA integrity_check`, swaps `fiscal.db` by atomic write and deletes `fiscal.db-wal` and `fiscal.db-shm`. On the next load the sources are reread and the history continues from the backup. To look at the database without stopping anything, open a backup (`sqlite3 ingest-backups/fiscal-AAAA-MM-DD.db`), never the `fiscal.db` in use.

### Run the ingest locally

```sh
cd server
gofmt -l . && go vet ./... && go test -race -count=1 ./...
PUBLIC_DIR=/tmp/fiscal/public DATA_DIR=/tmp/fiscal/data INGEST_UFS=ac INGEST_YEARS=2026 INGEST_NICE=0 go run ./cmd/ingest -once full
PUBLIC_DIR=/tmp/fiscal/public DATA_DIR=/tmp/fiscal/data INGEST_UFS=ac INGEST_YEARS=2026 INGEST_NICE=0 go run ./cmd/ingest -phase memoria
PUBLIC_DIR=/tmp/fiscal/public DATA_DIR=/tmp/fiscal/pages PAGES_PROJECT=fiscal-dados go run ./cmd/pages -dry-run
```

The commands do, in order:

1. **`-once full`** does the full load, builds the site and saves the snapshot and the day's backup (code 1 if it fails).
2. **`-phase memoria`** rebuilds the site from the database, with no network.
3. **`fiscal-pages -dry-run`** shows what would go to Pages, without sending.

`-restore <arquivo>` swaps the database for a backup and exits. With no mode, the process stays in the old scheduler (for development only), and `-check` is its healthcheck.

Real limited load of 2026-10-25 (AC, year 2026, TSE 2018, 2022 and 2026): 2 min 44 s, 51 people, 974 votes, 1,127 files, 7.8 MiB of JSON and 1.6 MiB in `.gz`; repeated with no change in the sources, it rewrote only `meta.json`. The national load downloads about 100 MiB of Chamber files per year and a few hundred MiB of TSE ZIPs (only the CSVs needed), which stay in `DATA_DIR/cache` and are only downloaded again when they change.

Real checks of 2026-10-25, with the 513 federal deputies, the 81 senators and the president and vice president in scope: the first 4 pages (400 publications from 2022 to March 2023) gave 396 checks, 174 linked to 20 people (187 links) and 122 cases in review, in 3 s of reading; the whole window (12 pages, 1,152 checks) linked 404 checks to 37 people (424 links), with 269 cases in review and 112 checks with no seal.

### Ingest deploy

The systemd units are in `deploy/systemd/`:

- **`fiscal-sync.service` and `fiscal-sync.timer`** run `fiscal-ingest -sync` every 5 min and then `fiscal-pages`.
- **`fiscal-phase@.service`** forces a job by hand (`systemctl start fiscal-phase@camara`, which runs `-job camara` and then `fiscal-pages`).
- **`fiscal-pages.service` and `fiscal-pages.timer`** handle the vote count and are on only on election day.

```
	@data {
		method GET HEAD
		path_regexp data ^/api/v1/((meta|today|status)|(index|places|people|votes|agenda|money|history)/[a-z0-9/-]+)\.json$
	}
	handle @data {
		root * /opt/fiscal-api/public
		rewrite * /v1/{re.data.1}.json
		header Cache-Control "public, max-age=300, stale-while-revalidate=3600"
		file_server {
			precompressed gzip
		}
	}
```

Limits of the job containers in `compose.yaml`:

- `cpus: 1` and `cpu_shares: 128`;
- `mem_limit`/`memswap_limit` of `1200m`, with `GOMEMLIMIT` of 900 MiB;
- `oom_score_adj: 1000` (the kernel kills the load before any other service);
- I/O weight 10;
- `read_only`, no capabilities;
- 3 workers and 300 ms between requests to the same host.

The units give the Docker client `Nice=19`, `IOSchedulingClass=idle` and `CPUQuota=100%`. The limits that count are the container's.

The VPS Caddy still has the `@data` block, which serves the `v1` from `/opt/fiscal-api/public`. The app no longer uses it; removing it is the Caddy edit described in [Caddy](#caddy), only with the user's ok.

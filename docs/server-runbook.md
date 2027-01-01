# Server runbook

The decisions are in [ADR 0007](adr/0007-pages-cdn-phased-ingest.md) (Pages, layout `v2`, validation), [ADR 0008](adr/0008-smart-sync.md) (cadence per source, change detection, incremental rebuild and deploy budget) and [ADR 0028](adr/0028-app-reads-only-from-cdn-and-local-alerts.md) (the app only reads the CDN, and the VPS only feeds it); the details of each process are in [server/README.md](../server/README.md).

The VPS addresses stay out of the repository. In the commands below, `<vps-ipv4>` and `<vps-ipv6-prefix>` stand for them; take the real values from the password manager.

Summary:

- **Public reading.** All of it goes through Cloudflare Pages (`fiscal-dados`, at `https://dados.fiscal.byescaleira.com/v2/…`), on the free plan.
- **The current VPS only feeds the CDN.** It holds:
  - the cadence sync (a tick every 5 min that runs only what is due and exits);
  - the vote-count poller, which reads the TSE and writes `races.json`;
  - the publishing to Pages.
- **The app does not call the VPS.** There is no push, App Attest, token registration or public `/api/v1` route. In the code this has held since `ba5e576` (FSC-020); on the VPS it holds after that server is deployed, which has not happened yet and will go together with the spending fix, with the user's ok. Until then, the VPS still runs the previous version, with APNs, App Attest and the routes.
- **Nothing here runs by itself.** Deploy, writes on the VPS and a real deploy to Pages only with the user's ok, asked each time.

```text
fiscal-sync.timer (5 min) ─▶ fiscal-ingest -sync: catálogo ─▶ sonda ─▶ só a fonte que mudou
            │ SQLite/snapshot ─▶ public/v1 (preparo, manifesto de hashes) ─▶ site/sites/<stamp> (delta + links físicos) ── valida ──▶ site/ready
            ▼
          fiscal-pages (orçamento mensal, wrangler só o que mudou) ─▶ Pages fiscal-dados ─▶ app (milhões)
fiscal-api (só o TSE; saúde em 127.0.0.1) ─▶ public/v1/races*.json ─┘
```

## 1. What the user does on Cloudflare (once)

The `fiscal-dados` project and the `dados.fiscal.byescaleira.com` domain already exist. The DNS of `byescaleira.com` stays on Vercel, with the `dados.fiscal` CNAME pointing to `fiscal-dados.pages.dev`.

1. **Check the domain.** In Workers & Pages › `fiscal-dados` › Custom domains, `dados.fiscal.byescaleira.com` must show as **Active**. If it shows as pending, check on Vercel the CNAME `dados.fiscal` → `fiscal-dados.pages.dev`, with no proxy or redirect.
2. **Save the Account ID.** It is in Workers & Pages › the right-hand panel, "Account ID": 32 hexadecimal characters.
3. **Create the API token.** In My Profile › API Tokens › Create Token › Custom token:
   - **Name:** `fiscal-pages-deploy`.
   - **Permission:** Account · **Cloudflare Pages** · **Edit**. Cloudflare does not restrict this permission to one project: it applies to the account's Pages projects.
   - **Account Resources:** Include · only your account.
   - **Client IP Address Filtering:** Allow · `<vps-ipv4>` and `<vps-ipv6-prefix>::/64` (only the VPS uses the token). The VPS reaches the internet over IPv6; with IPv4 only, the Pages API answers `Authentication error` (10000), even though `/user/tokens/verify` says the token is active.
   - **TTL:** no date, or one year with a reminder.
   - **The token is shown only once.** Do not paste it in the chat or in the repository.
4. **Pages project panel:**
   - **Settings › Builds:** no Git integration (the project is Direct Upload only).
   - **Settings › Functions:** nothing. Fiscal does not use Functions, so nothing is billed per request.
5. **Protection on the free plan.** Pages static files have no request limit and already go through Cloudflare's DDoS protection. WAF and rate limit rules need the domain's zone on Cloudflare, which is not the case. After the new server is deployed, the VPS receives nothing from the app.

## 2. What the user does on the VPS (once, with their ok)

Store the token without going through the chat. The way that worked: leave the command below typed in the Mac's terminal, click the token's copy button on Cloudflare and only then press Enter (copying the command itself replaces the clipboard content):

```sh
pbpaste | tr -d ' \r\n' | ssh root@<vps-ipv4> 'cat > /opt/fiscal-api/secrets/cloudflare-pages-token && chmod 600 /opt/fiscal-api/secrets/cloudflare-pages-token && wc -c < /opt/fiscal-api/secrets/cloudflare-pages-token'
```

Alternative inside the VPS (`read -rs` may not receive a paste in some terminals):

```sh
ssh root@<vps-ipv4>
cd /opt/fiscal-api
install -m 600 -o 1000 -g 1000 /dev/null secrets/cloudflare-pages-token
read -rs TOKEN && printf '%s' "$TOKEN" > secrets/cloudflare-pages-token && unset TOKEN
echo "CLOUDFLARE_ACCOUNT_ID=<o Account ID>" >> .env && chmod 600 .env
mkdir -p pages-data && chown 1000:1000 pages-data && chmod 700 pages-data
```

CPF pseudonym key (`secrets/pseudonym-key`). `fiscal-ingest` stores the CPF only as an HMAC-SHA256 with this key and **does not start without it** (`-config-check` fails with `PSEUDONYM_KEY_FILE: ... (create it once with openssl rand -hex 32 ...)` and `compose run` refuses the mount). Create it before the first deploy of the new image, once only:

```sh
ssh root@<vps-ipv4>
cd /opt/fiscal-api
install -m 600 -o 1000 -g 1000 /dev/null secrets/pseudonym-key
openssl rand -hex 32 > secrets/pseudonym-key
wc -c < secrets/pseudonym-key   # 65 (64 caracteres hexadecimais e a quebra de linha)
```

- **Keep a copy** in the password manager (`ssh root@<vps-ipv4> cat /opt/fiscal-api/secrets/pseudonym-key | pbcopy`). Do not paste it in the chat or in the repository.
- **Do not change or lose the key.** It is internal only: the public slugs stay in `ingest-data/slugs.json`, which links each slug to the person's internal keys. With another key, the CPF from the sources stops matching what is in the database and in the slugs file, and people who only have a CPF (governors, state deputies) would get a new slug.
- **Automatic migration.** On the first load with the key, each CPF read in clear text (Câmara, Senado, TSE) also computes the old pseudonym, which has no secret, and `slugs.json` swaps the old one for the new one with the same slug. People not yet read in clear text keep the old one until the next `tse` phase (Sunday). The database and the old backups still hold the old pseudonym in the historical rows.
- **Live update.** The load snapshot moved to version 2: after the deploy, `fiscal-live` skips ("no full load yet") until the first phase finishes.

Optional:

| Variable | Default | What for |
| --- | --- | --- |
| `INGEST_MEM_LIMIT` / `INGEST_GOMEMLIMIT` | `1200m` / `900MiB` | Phase ceiling; raise both together if the job is killed for memory. On the current VPS (4 vCPU and 16 GB) it ended up at `8192m` / `7GiB`, with `INGEST_CPUS=3`, `INGEST_WORKERS=8` and `INGEST_REQUEST_GAP=150ms` (10-26, the user lifted the limits after the upgrade). With 1.2 GB and with 2 GB the full site build was killed (137) |
| `INGEST_MAX_LOAD` / `INGEST_MIN_AVAILABLE_MB` | `2` / `1536` | Load guard: above the load or below the free memory, the phase waits and skips. On the current VPS (4 vCPU and 16 GB since 10-26) it ended up at `INGEST_MAX_LOAD=6` |
| `PAGES_DATA_INTERVAL` | `1h` | Minimum interval between deploys of hot releases (`hot`, `destaques`) |
| `PAGES_MAX_DEPLOYS_PER_DAY` | `400` | Daily deploy ceiling |
| `PAGES_MAX_DEPLOYS_PER_MONTH` | `450` | Monthly deploy ceiling; routine releases are spread over what is left of the month (section 6) |

## 3. Deploying the images (with the user's ok each time)

```sh
scripts/server-deploy.sh                      # só imprime o plano
scripts/server-deploy.sh --apply              # api, ingest, pages e units
scripts/server-deploy.sh --apply --only api   # só a API, com volta automática
```

What the script does:

1. **Builds on the Mac** (`GOOS=linux GOARCH=amd64`) the three binaries.
2. **Sends** binaries, Dockerfiles, `compose.yaml` and units to `/opt/fiscal-api/builds/<sha>`. It does not touch `.env`, `secrets/`, `data/`, `ingest-data/` or `public/`.
3. **Builds the images on the VPS** with `nice -n 19 ionice -c3`. There are only `COPY` steps, no compilation. The `fiscal-pages` image installs `wrangler@4.149.0` the first time.
4. **Promotes `:current`**, keeping the previous one as `:previous` only when the sha changes. Each image carries the `fiscal.sha` label; running the same sha again (`server/deploy/promote-image.sh` checks it) does not erase the rollback target. The API is swapped with `docker compose up -d --no-deps fiscal-api`. If it does not become `healthy` in 90 s, the script rolls back to `:previous` by itself.
5. **Units.**
   - Installs the units, removes the old long-running `fiscal-ingest` container, turns off and deletes the old timers (`fiscal-phase-*.timer`, `fiscal-live.*`) and turns on `fiscal-sync.timer`.
   - `fiscal-pages.timer` stays **off**.

To roll an image back by hand, run `docker tag fiscal-<api|ingest|pages>:previous fiscal-<…>:current`. For the API, also run `docker compose up -d --no-deps fiscal-api`.

The app neither reads from nor writes to the VPS, so swapping the API does not affect anyone using it. A TSE read lost during the swap comes back at the next `POLL_INTERVAL`.

## 4. First data deploy (the coordinator does it)

```sh
cd /opt/fiscal-api
docker compose --profile jobs run --rm --no-deps -T fiscal-ingest -job memoria
docker compose --profile jobs run --rm --no-deps -T fiscal-ingest -site status
docker compose --profile jobs run --rm --no-deps -T fiscal-pages -dry-run
docker compose --profile jobs run --rm --no-deps -T fiscal-pages
curl -sI https://dados.fiscal.byescaleira.com/v2/release.json
```

Each command:

1. **`-job memoria`** rebuilds the site from the current database, reading no source, validates it and compares it with the incremental path.
2. **`-site status`** shows the ready release, the number of files (target ≤ 15,000; fails above 18,000) and the people.
3. **`fiscal-pages -dry-run`** assembles the deploy folder and says how many files would go, without sending.
4. **`fiscal-pages`** does the real deploy.
5. **The `curl`** checks the result: `v2/release.json` answers with `"layout":"v2"`. The app reads the `v2` folder directly, without consulting `release.json`; the offline package uses its own `release` to know whether anything changed.

## 5. Cadence per source

The sync follows the versioned catalog in `server/internal/ingest/cadence.go` ([ADR 0008](adr/0008-smart-sync.md)). `fiscal-sync.timer` fires `fiscal-ingest -sync` every 5 min, and the catalog decides what runs. Each job only rebuilds its own part, and the rest comes from the previous release by hard link.

Times are Brasília time.

| Job | What it reads | When | Probe before downloading | Why |
| --- | --- | --- | --- | --- |
| `hot` | today's agenda and votes (Câmara and Senado) | every 5 min, Mon–Fri from 9h to 0h; otherwise hourly | the read itself: fingerprint of the agenda and the votes | The floor sets its agenda and votes on weekdays; outside that the agenda barely changes |
| `destaques` | profiles, votes per person, facts, highlights and weight (from the snapshot) | at most every 20 min, only with a new vote | — | Follows the session without rebuilding profiles every 5 min |
| `checagens` | Projeto Comprova | every 45 min, from 7h to 0h | the last changed publication (1 query) | Few fact-checks per day, in business hours |
| `senado` | senators, votes, bills, speeches and CEAPS | every day 01:10 | none (API with no validator) | Attendance, allowance and speeches change at most once a day |
| `assembleias` | SAPL of AC, AM, PB, PI and RO | every day 02:00 | none | Bills come in on weekdays |
| `anp` | average fuel prices | Monday 03:20 | `HEAD` of the 4 spreadsheets | Monthly series, no fixed date |
| `sidra` | IPCA and income | every day 03:30 | the last period of table 1737 | The IPCA comes out once a month, around the 10th, on the IBGE calendar |
| `receita` | revenue collection by state | Monday 03:40 | `HEAD`; with no validator, the CSV hash | Published once a month, no fixed day |
| `camara` | deputies, votes, attendance, bills, speeches and CEAP | every day 05:00 | none: the Câmara regenerates the yearly files every night and `Last-Modified` changes with no new content | Daily read after the regeneration (0h–4h) |
| `tse` | candidacies, assets, votes and accounts of the general elections | Sunday 00:20 | `HEAD` of the ZIPs (`ETag` and size) | Only changes when the TSE republishes |
| `cidades` | IBGE municipalities, mayors, vice mayors and councillors | Saturday 00:20 | `HEAD` of the 2024 ZIPs and hash of the IBGE list | Only rebuilds the ~75 thousand city files when the source changes |
| `historia` | Memória (elections from 1989 to 2022 and indicators) | 1st of the month, 03:50 | `HEAD` of the ZIPs and version of the curated content | Closed results; the content changes with the deploy |
| `repercussao` | GDELT and Wikipedia counts | every 3 h | none | 30-day windows worth 72 h; GDELT refuses bursts (429), so each read measures at most 15 min, waits 20, 45 and 90 s between refusals and stops after two refused queries in a row |
| `memoria` | nothing: full rebuild from the database and verification | Wednesday 00:20 | — | Compares the incremental with the full one; a divergence becomes an alert |
| `apuracao` | live TSE (`fiscal-api` poller, 20 s) | only on election day | — | `fiscal-pages.timer` turned on by hand (section 6) |

Rules:

- **Probe with no change.** The source is not read and nothing is rebuilt. Each job with a probe has a maximum age (35 to 180 days) after which it reads anyway.
- **A probe that fails** (network) does not block: the job runs.
- **Missed time.** A daily or weekly job that did not run (VPS down, lock busy, high load) runs at the next tick. If it failed, it tries again after 30 min.
- **First run.** With no `sync-state.json`, the catalog assumes today's data is current and runs only `hot`.
- **Global lock.** A tick that finds another one running exits at once and tries at the next one.
- **Load guard.** Before each heavy job (sources, `destaques`, `memoria`), with no waiting: with load above `INGEST_MAX_LOAD`, the job is left for the next tick. `hot` does not wait.
- **Overlap.** `checagens`, `anp`, `sidra`, `receita`, `repercussao`, `cidades` and `historia` reuse the snapshot and swap only their own part. `camara`, `senado`, `assembleias` and `tse` restore the rest of the database, but keep cities and Memória as they are.
- **Deploy.** After each tick, `fiscal-pages` publishes within the monthly budget (section 6).
- **Highlight alert.** It does not go through the server: the app reads `v2/highlights.json` on the CDN and schedules the Activity and the notification on the device. A highlight only reaches the device after it is on Pages.

## 6. Operation

- **Status:**
  - `docker compose --profile jobs run --rm --no-deps -T fiscal-ingest -plan` lists each job, whether it is due and why, the cadence, the last run, the result and the error;
  - `systemctl list-timers 'fiscal-*'`;
  - `journalctl -u fiscal-sync --since today` shows one `job <nome>: <resultado> (changed=N, release=…)` line per job;
  - `docker compose --profile jobs run --rm --no-deps -T fiscal-ingest -site status`.
- **Force a source now** (ignores cadence and probe):
  - `systemctl start fiscal-phase@camara`, which runs the job and then `fiscal-pages`;
  - or `docker compose --profile jobs run --rm --no-deps -T fiscal-ingest -job camara`;
  - in the first run after the allowance fix (January 2027), run `senado` before `camara`, and publish only after both: the old load may have stored the Senate's 2027 as zero.
  - to publish without waiting for the budget, run `fiscal-pages -force` right after.
- **See what changed:**
  - the `job …` line in the log carries how many files changed and the release;
  - `release.json` carries `base` (the previous release) and `rebuilt` (rebuilt packages);
  - `ingest-data/v1-manifest.json` › `pending` lists what has not been published yet;
  - `ingest-data/sync-state.json` keeps, per job, the last run, the probe fingerprint and the result.
- **Consistency alert** (`ALERT consistency` or `ALERT store` in the log; `fiscal-ingest -sync` exits with code 3, or 4 when another job also failed; the notice arrives at once, and `fiscal-sync.service` moves on to `fiscal-pages` anyway):
  - **At once:** the `memoria` rebuild runs on a copy of the staging area (`public/check`, with hard links) and builds the release without moving `ready`. With a divergence, the staging area and the site stay as they were, and the paths stay in `ingest-data/consistency.json` › `held`. `-site status` warns about it. A source job that later produces the same content publishes through the normal path.
  - **Find the cause:** compare the copy (`public/check/v1/<caminho>`) with the staging area (`public/v1/<caminho>`). After a deploy with a new linking rule, the divergence is expected until a linking job runs. `ALERT store` means a source repeated a key with other content and the database lost rows: the release with what the source read has already gone out, and the key must be fixed in the code.
  - **To publish the copy**, after checking it is right: `docker compose --profile jobs run --rm --no-deps -T fiscal-ingest -site publish-held`. It brings to the staging area the paths that did not change again since the check (the others keep the new content, and the log says how many), builds the whole release, clears `held` and deletes the copy. The next `fiscal-pages` publishes.
  - **Fix source and copy in one go**, with the user's ok: `systemctl stop fiscal-sync.timer`; `fiscal-ingest -job camara`, which does not publish by itself; `fiscal-ingest -site publish-held`; `fiscal-pages`; `systemctl start fiscal-sync.timer`.
  - **Only `-sync` and `-job` warn.** `-once` and `-phase` only record `ALERT store` in the log.
- **Load alert** (`fiscal-load-alert.sh`, in `ExecStopPost` of `fiscal-sync.service`):
  - warns once, through a private ntfy topic, after 6 failed runs in a row or with the `public/v1/meta.json` data unchanged for more than 48 hours;
  - warns again when a run ends well with the data up to date. The state is kept in `/var/lib/fiscal-load-alert`;
  - a divergence warns at once, once per run, and tries again on the next run if ntfy does not answer. Code 3 does not count as a failure; 4 does;
  - the notice about unchanged data may come from a period with no news in the sources, so check `-plan` before treating it as a failure;
  - the notice carries nobody's data, and no failure of the script changes the service result. A missing topic or ntfy being down only stay in the log, and it tries again on the next run;
  - **Create or change the topic:** in the Mac's Terminal app, outside Claude Code, so the name does not go through the chat: `ssh root@<vps-ipv4> 'umask 077; openssl rand -hex 16 > /opt/fiscal-api/secrets/ntfy-topic; cat /opt/fiscal-api/secrets/ntfy-topic'`. Subscribe to the name in the ntfy app;
  - **Test:** `/opt/fiscal-api/fiscal-load-alert.sh --test`. The script uses the host's `curl` and `python3`, without which the notice does not go out and the load carries on as normal;
  - **Check:** `journalctl -u fiscal-sync --since today | grep fiscal-load-alert`.
- **Images disappearing:** on 2026-11-03, the daily Docker cleanup had deleted the `fiscal-ingest` and `fiscal-pages` images, which have no running container, and the data stood still since 10-28. `/etc/cron.d/docker-image-prune` now uses `--filter "label!=fiscal.sha"`. If `fiscal-sync` fails with a missing image, check that filter and redo the deploy.
- **Check the published data:** `python3 scripts/party-check.py --published` compares the party between the index and the lists per state, and `python3 scripts/portrait-check.py --published` looks for people with no traits.
- **Pause everything:** `systemctl stop fiscal-sync.timer`. To resume, use `start`.
- **Roll back the published data:**
  1. **At once:** Pages panel › `fiscal-dados` › Deployments › the good deploy › **Rollback**.
  2. **So the next deploy does not bring the bad release back:** `docker compose --profile jobs run --rm --no-deps -T fiscal-ingest -site rollback` (or `-to <nome>`). Delta releases use hard links, and rolling back copies nothing. The rollback takes `ingest.lock`: with a job running, it waits up to `INGEST_LOCK_WAIT` (20 min) and, if the job does not finish, exits with code 75 without changing anything. `-site status` does not wait.
  3. **Pause the timer** until the source is fixed.
- **Legitimate volume drop** (change of legislature, for example): `-job camara -allow-drop` once.
- **Job killed for memory** (`journalctl` shows `OOMKilled` or code 137):
  - the live site does not change;
  - raise `INGEST_MEM_LIMIT` and `INGEST_GOMEMLIMIT` in `.env` and force the job again.
- **Election day:**
  1. Turn on the timer: `systemctl enable --now fiscal-pages.timer`. A change in the vote count goes out at once and counts toward the budget.
  2. Raise `PAGES_MAX_DEPLOYS_PER_MONTH` only if the panel shows that Direct Upload does not count toward the limit. There is no reserve on the VPS: if the ceiling is reached, the vote count in the app stays stuck at the last deploy.
  3. After the final result, turn it off with `systemctl disable --now fiscal-pages.timer`.
- **Pages deploy limit:**
  - **What Cloudflare says** (checked on 2026-10-26):
    - the [limits page](https://developers.cloudflare.com/pages/platform/limits/) gives 500 builds per month on Free and describes the build from a Git push;
    - the [Direct Upload](https://developers.cloudflare.com/pages/get-started/direct-upload/) page does not mention a quota;
    - both limit to 20,000 files and 25 MiB per file.
    - **It is not confirmed whether `wrangler pages deploy` counts.**
  - **What Fiscal does.** `PAGES_MAX_DEPLOYS_PER_MONTH=450` is a hard ceiling. Routine releases wait `tempo até o fim do mês ÷ deploys restantes`, about 96 min at the start of the month. Hot ones also wait `PAGES_DATA_INTERVAL`. `full`, `memoria`, rollback, `-force` and a change in the vote count go out at once.
  - **Check.** In Account Home › Workers & Pages › Plans, see whether the month's build usage follows the direct deploys.
  - **If it does not count:** `PAGES_MAX_DEPLOYS_PER_MONTH=9000` and `PAGES_DATA_INTERVAL=10m`.
  - **In production (2026-10-26).** After about 12 direct deploys, the panel showed no Pages build counter and the "Workers build mins" stayed at 0. The VPS `.env` uses `PAGES_MAX_DEPLOYS_PER_MONTH=4500` (about one deploy every 10 min) and `PAGES_DATA_INTERVAL=10m`. If a deploy is refused for quota, the release that is live keeps serving and the hot data stays stuck until the next deploy; set the ceiling back to 450.
  - **Hot data comes from Pages (since 2026-11-03).** `today.json`, `agenda/today.json`, `votes/recent.json` and today's votes reach the app at the next deploy, within `PAGES_DATA_INTERVAL`. The app has no reserve on the VPS: with Pages down, it uses the cache, then the offline package and then shows the error.

## 7. Caddy

The app reads nothing from the VPS ([ADR 0028](adr/0028-app-reads-only-from-cdn-and-local-alerts.md)). The `fiscal.byescaleira.com` block that is on the VPS is still the one from before this change, with these parts for Fiscal:

- `@data` (and `@hot`, if it was added), which serves the `v1` from `/opt/fiscal-api/public` with a short cache;
- `@races`, which serves `races.json` and `races/<id>.json` from the same place;
- `/api/*`, forwarded to the Go service at `127.0.0.1:3130`, with `/api/v1/admin/*` answering 404.

None of them is used by the app in this version. After the new server is deployed, the Go service only answers `GET /api/health` and 404; while Caddy forwards `/api/*`, the health check also answers from outside.

Removing these parts from the block is a separate edit, only with the user's ok, after the deploy. Check the real block first, because this text is not a copy of what is on the VPS, and follow the four steps: backup `.bak.<epoch>`, edit only this block, `caddy validate` and `systemctl reload caddy`. The block's `log` stays, because it is how you check that the app does not call the VPS. The Apple association file (`/.well-known/apple-app-site-association`) and the site belong to section 9.

## 8. After the FSC-020 deploy (with the user's ok)

The server deploy of `ba5e576` goes together with the spending fix, through `scripts/server-deploy.sh` (section 3), with the user's ok. After it, each step below also asks for the ok, each time:

1. **Check the load and the publishing (scenario 33 of [FSC-020](../spdd/prompt/FSC-020-202611042045-[Feat]-app-reads-only-from-cdn-and-local-alerts.md)).** With the Mac's VPN off:
   - `journalctl -u fiscal-sync --since today` shows the jobs and `fiscal-pages` publishing;
   - `curl -sI https://dados.fiscal.byescaleira.com/v2/races.json` answers 200;
   - `curl -s http://127.0.0.1:3130/api/health`, on the VPS, answers `{"ok":true,…}`;
   - the access log (`/var/log/fiscal-access.log`) has no request with the `Fiscal/` agent after the new app is installed.
2. **Delete what the previous version left on the VPS.** In `/opt/fiscal-api/data`: `highlight-registrations.json`, `highlight-alerts.json`, `registrations.json` and `attest-keys.json`. In `/opt/fiscal-api/public`, the `published/` folder. Check the real names before deleting.
3. **Revoke the APNs key (recommended).** The new server does not read the key, and it can still push to all the app's devices. The recommendation is to revoke it in the Apple Developer portal and delete `secrets/apns.p8` from the VPS, with the user's ok. If another app uses the same key, record here the reason for keeping it. iCloud sync does not depend on it.
4. **Clean the VPS `.env`.** The new `compose.yaml` passes no service the variables `APNS_*`, `APNS_DISABLED`, `APPATTEST_*`, `ADMIN_TOKEN`, `HIGHLIGHT_ALERTS` and `HOT_FROM_ORIGIN`, and `fiscal-api` no longer mounts `secrets/`. They can leave the `.env`.
5. **Caddy.** The edit in section 7.
6. **Only then, privacy and label.** The new policy ("Dados que coletamos: Nenhum") and the "Dados não coletados" label only hold after steps 2 and 4. Publishing the site with the new policy and changing the label in App Store Connect come after them, each with the user's ok.

## 9. The site leaves the VPS ([FSC-025](../spdd/prompt/FSC-025-202611081040-[Feat]-site-and-universal-links-on-cloudflare-pages.md))

The site does not stay on the VPS: it goes to the `fiscal-site` project on Cloudflare Pages ([ADR 0030](adr/0030-site-on-cloudflare-pages.md), publishing in [docs/web.md](web.md#publishing)). Today the `fiscal.byescaleira.com` block ends in `handle { respond 404 }`, and `/` and the Apple association file answer 404 (checked from outside on 2026-11-07). The order below holds after the FSC-020 deploy and the VPS cleanup (section 8), and each step asks for the ok, each time:

1. **Check scenario 33 of FSC-020** through the access log, before anything else: after the DNS swap, this log stops seeing the domain.
2. **Project and first publish.** The user logs in to `wrangler` in the Terminal app. With the ok, `npx --yes wrangler@4.149.0 pages project create fiscal-site --production-branch main` and `scripts/site-publish.sh --apply`. **Note the `*.pages.dev` subdomain that Pages prints**: the expected one is `fiscal-site.pages.dev`, but if that name already belongs to another account, it gets a suffix, and the printed subdomain is the one that counts from here on. Check the routes on it with the recipe in `docs/web.md`.
3. **Domain.** The user adds `fiscal.byescaleira.com` in Workers & Pages › `fiscal-site` › Custom domains. Note the current TTL of the `fiscal` record on Vercel and the IP it points to.
4. **DNS.** With the ok, on Vercel, the `fiscal` record goes from A to CNAME with the subdomain noted in step 2, with no proxy, like `dados.fiscal`. The other records of `byescaleira.com` stay as they are. Wait for the domain to show as **Active** inside the `fiscal-site` project of the same account and check the routes at `https://fiscal.byescaleira.com`.
5. **Caddy.** With the ok, the whole `fiscal.byescaleira.com` block comes out, in the usual four steps: backup `.bak.<epoch>`, edit only this block, `caddy validate` and `systemctl reload caddy`. The other blocks stay. After that, `curl -s http://127.0.0.1:3130/api/health` on the VPS answers `{"ok":true,…}`, and the Caddy log shows no certificate renewal failure for this domain.

**Never delete the `fiscal-site` project with the CNAME live.** First remove the `fiscal` record from Vercel (or put the VPS's A record back); a CNAME pointing to a deleted project lets another account recreate the name and serve content and an Apple file at `fiscal.byescaleira.com`.

**DNS rollback:** the previous A record, with the IP noted in step 3. The Caddy block comes back from the backup. With the domain back on the VPS, the site answers 404 again.

**Admin and bridge:** when they arrive, they live on their own host pointing to the VPS (for example, `admin.fiscal.byescaleira.com`), because `fiscal.byescaleira.com` now belongs to Pages. The admin passkey uses the RP ID `fiscal.byescaleira.com`, which stays valid on a subdomain of it.

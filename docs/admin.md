# Fiscal Admin

Panel at `https://fiscal.byescaleira.com/admin` to control the app without shipping a version: remote flags, version policy and the Fiscal Web bridge. Full recipe in the `byescaleira-sdd` skill (`admin-and-remote-config.md`); code and runbook in `admin/` and `admin/README.md`.

## Why this way

- **Flags and versions live in the public CloudKit** of the `iCloud.fiscal` container. The app reads them without login at launch (`CloudKitFlagSource`); the load is Apple's. The admin only **writes** to those records.
- **The VPS only serves what has no other way** (the Fiscal Web bridge). Under load, the first lever is the rollout of the `web` flag, then pausing the bridge.

## Service

- Container `fiscal-admin` (Node 22, only `@simplewebauthn/server` with a pinned version and `package-lock.json`) on `127.0.0.1:3120`, `read_only`, user `node`, no capabilities, behind `handle /admin*` in Caddy.
- Folder `/opt/fiscal-admin`; only `secrets/` (`cloudkit.pem`, `auth.json`) and `data/` (`audit.log`) are writable.
- Talks to the bridge over the Docker network `fiscal-control` at `http://fiscal-bridge:3111`, with `BRIDGE_ADMIN_TOKEN`. The bridge starts first, because it creates the network.
- `.env` (chmod 600): `BRIDGE_ADMIN_TOKEN`, `CLOUDKIT_KEY_ID_DEVELOPMENT` and `CLOUDKIT_KEY_ID_PRODUCTION` (one server-to-server key per environment, same public key). `CLOUDKIT_KEY_ID` applies to both when the specific ones are empty.
- Tests: `cd admin && npm ci && npm test` (real bridge from `../bridge/server.mjs` and a fake CloudKit that checks the signature).

## Access

- **First access:** one-time setup code in the log (`docker compose logs fiscal-admin | grep "setup code"`), valid for 30 minutes. At `/admin/setup` the user types the code, creates the password (14+ characters, scrypt) and registers the passkey (RP ID `fiscal.byescaleira.com`). After that `/admin/setup` answers 404.
- **Sign in:** password **and** passkey. Five errors per IP in 15 minutes block for 15 minutes.
- **Session:** cookie `fiscal_admin` `HttpOnly; Secure; SameSite=Strict; Path=/admin`, 12 hours, in memory. Every write checks `Origin`.
- Claude brings up the service and Caddy; the password, passkey, keys in the Console and Deploy Schema Changes stay with the user.

## Screens

1. **Overview:** bridge state, stored sessions, reads and writes per minute, `429` and `503` per minute, memory, uptime and the last-hour chart.
2. **Flags:** the catalog from `admin/src/flags.mjs` with the app's default and the remote value in Development and in Production, switch, rollout from 0 to 100% and "voltar ao padrão".
3. **Versions:** the `AppRelease` policy per platform (`ios`, `macos`, `visionos`) in Development and in Production: minimum and recommended version and build, recommended ≥ minimum. "Remover política" deletes the record and the app stops asking for an update.
4. **Bridge:** pause and resume, limit of sessions, reads and writes per minute per IP, maximum package size and validity (up to 24 h).
5. **Log:** the admin's latest actions, with no user data.

## Flag catalog

`admin/src/flags.mjs` mirrors the `enum FeatureFlag` (`FiscalKit/Sources/FeatureCore/Flags/FeatureFlag.swift`): same name, title in pt-BR and same default. A new flag in the app goes in the same commit in the admin; the admin rejects names it does not know.

| Flag | Title | Default |
| --- | --- | --- |
| `guides` | Guias | on |
| `partyIcons` | Ícones de partido | off |
| `liveResults` | Apuração ao vivo | on |
| `highlightAlerts` | Alertas do destaque | on |
| `intelligence` | Explicações no aparelho | on |

## Schema in the CloudKit Console (Public database)

The server-to-server key **does not create a schema**. The user creates it in **Development** and publishes it to **Production** with **Deploy Schema Changes** (irreversible).

**`FeatureFlag`** (one record per flag, `recordName` = name):

| Field | Type | Index |
| --- | --- | --- |
| `recordName` | system | Queryable (the app queries with `TRUEPREDICATE`) |
| `name` | String | Queryable |
| `isOn` | Int64 | — |
| `rollout` | Int64 | — |

**`AppRelease`** (one record per platform, `recordName` = `ios`, `macos` or `visionos`):

| Field | Type | Index |
| --- | --- | --- |
| `recordName` | system | Queryable |
| `platform` | String | Queryable |
| `minimumVersion` | String | — |
| `minimumBuild` | Int64 | — |
| `recommendedVersion` | String | — |
| `recommendedBuild` | Int64 | — |

- Permissions of both types: `World` and `Authenticated` only **Read**; the admin's key does the writing.
- With no record in the environment, the code's default applies (flags) or no policy (versions).

## Capacity

- Average summary package of 20 to 80 KB; with the default limit of 5,000 sessions, the bridge stays under ~400 MB (`mem_limit` 768 MB).
- The page waits for the QR with one request every 2 s (up to 10 minutes) and then every 30 s; the app only sends when the data changes.
- Under load: 1) lower the rollout of the `web` flag in Production; 2) pause the bridge; 3) only then touch limits or the machine.

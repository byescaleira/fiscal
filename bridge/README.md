# Fiscal Web bridge

A minimal service that keeps, for up to 24 hours, the **encrypted** summary the app sends to Fiscal Web (`docs/web.md`). It cannot read the content: it only stores the package, checks the owner (hash of the `ownerToken`) and hands it to the browser.

- Code: `server.mjs` (Node 22, no dependencies) and `package.json` with the version (SemVer, `0.1.0` until launch), which `/bridge/health` returns: `{"ok":true,"version":"0.1.0"}`. Tests: `node --test server.test.mjs`.
- Production: VPS at `/opt/fiscal-bridge`, `docker compose up -d --build`, listening only on `127.0.0.1:3110`, published by Caddy at `https://fiscal.byescaleira.com/bridge/` (site block, `handle /bridge/*`). The site's `Cache-Control` is conditional (`?Cache-Control`) so it does not overwrite the bridge's `no-store`.
- Update: copy `package.json`, `server.mjs`, `Dockerfile` and `compose.yaml` to `/opt/fiscal-bridge` and run `docker compose up -d --build`. Sessions are kept in memory: restarting wipes the sessions, and the app resends on the next cycle.

## Settings without a restart

| Field | Default | Does |
| --- | --- | --- |
| `enabled` | `true` | `false` pauses: `PUT`, `GET` and `DELETE` answer `503 {"error":"paused"}` with `Retry-After: 60`; `/bridge/health` still answers `200` with the version and `"paused": true`. |
| `maxSnapshots` | `5000` | Above this, new sessions get `503 {"error":"full"}`. |
| `readPerMinute` | `120` | `GET` per IP per minute. |
| `writePerMinute` | `60` | `PUT` and `DELETE` per IP per minute. |
| `maxBody` | `1048576` | Bytes per package (`413` above). |
| `ttlHours` | `24` | Validity (up to 24), also applied to sessions already stored. |

The configuration lives in `/data/config.json` (volume `data`) and comes back after a restart.

## Control port

- `0.0.0.0:3111` **inside** the container, only on the Docker network `fiscal-control` (alias `fiscal-bridge`); it is not published on the host or in Caddy.
- Starts only with `BRIDGE_ADMIN_TOKEN` (32+ characters) in `/opt/fiscal-bridge/.env` (chmod 600). Every call uses `Authorization: Bearer <token>`.
- `GET /internal/stats`: stored sessions, approximate bytes, per-minute counters for the last hour (`reads`, `writes`, `deletes`, `notFound`, `rateLimited`, `unavailable`), totals, memory, uptime and configuration.
- `GET /internal/config` and `PUT /internal/config` (partial JSON; `400 {"error":"invalid_value","field":…}` if something is out of bounds).

See it from inside the VPS:

```bash
cd /opt/fiscal-bridge && set -a && . ./.env && set +a
docker compose exec bridge wget -qO- --header "Authorization: Bearer $BRIDGE_ADMIN_TOKEN" http://127.0.0.1:3111/internal/stats
```

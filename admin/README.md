# Fiscal Admin

Panel at `https://fiscal.byescaleira.com/admin` for remote flags (public CloudKit) and for the Fiscal Web bridge. Spec: `docs/admin.md`.

- Code: `src/` (Node 22, only `@simplewebauthn/server` as a dependency, version pinned with `package-lock.json`). Tests: `npm test` (needs `../bridge/server.mjs` alongside, used as the real bridge in the tests).
- Screens: Overview (bridge state and the last-hour chart), Flags (Development and Production), Versions (`AppRelease` per platform, Development and Production; schema in `docs/admin.md`), Bridge (pause and limits), Log.
- Look: uses the site's `/style.css` and only adds `public/admin.css`.
- Flag catalog: `src/flags.mjs` mirrors the app's `enum FeatureFlag` (`FiscalKit/Sources/FeatureCore/Flags/FeatureFlag.swift`), with the same name, a title and a description in pt-BR and the same default: `guides`, `partyIcons` (off), `liveResults`, `highlightAlerts` and `intelligence`. A new flag in the app goes in the same commit here; the admin rejects names it does not know. The template's `web` flag comes back together with Fiscal Web, after 1.0.

## How it runs on the VPS

- Folder `/opt/fiscal-admin` with `Dockerfile`, `compose.yaml`, `package.json`, `package-lock.json`, `src/`, `public/`.
- Container `fiscal-admin` on `127.0.0.1:3120`, `read_only`, user `node` (uid 1000), no capabilities. Only `secrets/` and `data/` are writable (host folders, owner 1000, `chmod 700`).
- `.env` (chmod 600): `BRIDGE_ADMIN_TOKEN` (the same as in `/opt/fiscal-bridge/.env`), `CLOUDKIT_KEY_ID_DEVELOPMENT` and `CLOUDKIT_KEY_ID_PRODUCTION` (CloudKit creates one server-to-server key per environment; both use the same public key). `CLOUDKIT_KEY_ID` applies to both if the specific ones are empty.
- `secrets/cloudkit.pem`: the CloudKit P-256 private key (chmod 600, never leaves the VPS). `secrets/auth.json`: the scrypt hash of the password and the passkey.
- `data/audit.log`: the log of the admin's actions, one JSON line per action.
- Talks to the bridge over the Docker network `fiscal-control` at `http://fiscal-bridge:3111` (the bridge's internal port, never published on the host or in Caddy). The bridge has to start first, because it creates the network.
- Caddy, in the `fiscal.byescaleira.com` block, before the `file_server`:

```
handle /admin* {
	reverse_proxy 127.0.0.1:3120
}
```

## Runbook

Update (after copying the files):

```bash
cd /opt/fiscal-admin && docker compose up -d --build
docker compose logs --tail=50 fiscal-admin
```

First access:

1. `cd /opt/fiscal-admin && docker compose logs fiscal-admin | grep "setup code"` shows the one-time code (valid for 30 minutes and shown only once per service start). If it expires: `docker compose restart fiscal-admin` and read it again.
2. Open `https://fiscal.byescaleira.com/admin/setup`, type the code, create the password (at least 14 characters) and register the passkey.
3. After that `/admin/setup` answers 404 and the login asks for the password **and** the passkey.

Changing the password or losing the passkey: `rm /opt/fiscal-admin/secrets/auth.json && docker compose restart fiscal-admin` and repeat the first access.

CloudKit key:

1. Generated on the VPS: `openssl ecparam -name prime256v1 -genkey -noout -out secrets/cloudkit.pem`, `chmod 600`, owner 1000.
2. Public key for the CloudKit Console: `openssl ec -in secrets/cloudkit.pem -pubout`.
3. In the CloudKit Console, container `iCloud.fiscal` › API Access › Server-to-Server Keys › new key with that public key. Copy the Key ID to `CLOUDKIT_KEY_ID` in `.env` and run `docker compose up -d`.
4. The server key does not create a schema: in the Console (Development), create the `FeatureFlag` type with `name` (String), `isOn` and `rollout` (Int64) and the queryable indexes of `name` and `recordName`. Production only after **Deploy Schema Changes** (irreversible).

Security:

- Five errors per IP in 15 minutes block the IP for 15 minutes (setup code, password or passkey).
- In-memory session: cookie `fiscal_admin` `HttpOnly; Secure; SameSite=Strict; Path=/admin`, 12 hours, renewed on each use. Restarting the service ends the sessions.
- Every request that writes needs `Origin: https://fiscal.byescaleira.com`. CSP without inline script.

Under load: lower the rollout of the `web` flag in Production; if that is not enough, pause the bridge on the Bridge screen.

# Site and Fiscal on the Web

The public site at `fiscal.byescaleira.com` (landing, privacy, terms and support) exists to sell Fiscal, **in Brazilian Portuguese only** ([ADR 0003](adr/0003-portuguese-only.md)). **Fiscal on the Web** (`/app`, a read-only version of the app on a computer, paired with the iPhone by QR code) is **for after 1.0**: the files stay in the repository, but the site has no link to it and does not announce it. Full recipe in the `byescaleira-sdd` skill (`launch-site-and-support.md` and `web-companion.md`); the flags and versions panel is in `docs/admin.md`.

## Where each piece is

| Path | What it is |
| --- | --- |
| `site/index.html`, `site/style.css`, `site/app.js` | Landing with the app's design system in CSS (tokens, the kit's light and dark palette, Bricolage for emphasis, iPhone in CSS) and the feature tabs |
| `site/privacy.html`, `site/terms.html`, `site/support.html` | Privacy Policy with every network call the app makes, Terms of Use on top of Apple's EULA and Support with the real questions |
| `site/fonts/BricolageGrotesque.woff2`, `site/fonts/OFL.txt` | The app's emphasis font ([ADR 0009](adr/0009-bricolage-emphasis-font.md)), local, with the license next to it |
| `site/assets/` | Light and dark icon (`FiscalIcon.imageset`) and a 64 px favicon |
| `site/llms.txt` | The same summary as the landing in plain Markdown, in Portuguese, for agents and AI search engines |
| `site/link.html`, `site/.well-known/apple-app-site-association` | Universal links: `/link` (with the page for people who do not have the app) and the root `/` with `?person=`, `?vote=`, `?expenses=`, `?compare=`, `?place=`, `?race=` or `?highlight=`, the links that the share cards print |
| `site/package.json` | Only the site version (SemVer, `0.1.0` until launch); it does not go to the server |
| `site/app.html`, `site/web*.js`, `site/web.css`, `site/vendor/` | Fiscal on the Web, parked until after 1.0 |
| `bridge/` | Bridge on Node 22 with no dependencies (`bridge/README.md`), also for after 1.0 |
| `scripts/site-server.mjs` | Site and bridge in the same process at `127.0.0.1:4173` (the `site` preview in `.claude/launch.json`), with URLs without `.html` and `.woff2` as `font/woff2` |
| `scripts/site-i18n.py` | `check` verifies the site's rules in pt-BR; `extract` lists the texts of each page for review |

## What to keep up to date

1. **Nothing made up.** The mockups reproduce screens that exist, with the texts and data the app shows (Votações tab, Região of Campo Grande, Dinheiro of Mato Grosso do Sul, the 2nd round vote count with no names). Replace them when the screens change. No testimonial, rating, platform or feature that the app does not have.
2. **No Pro and no Web.** Fiscal is free, with no subscription and no in-app purchases. The site does not link to `/app` and does not talk about Fiscal on the Web until it comes back.
3. **Privacy:** each new network call of the app gets an item in `site/privacy.html` before going to the store (today: public data on the CDN and the API, settings in the iCloud public database, Live Activity token for the vote count and the highlights, App Attest, Apple notifications and source links).
4. **App Store:** the buttons point to `https://apps.apple.com/app/id6826982117`, the same `FiscalAppStoreID` as in `Info.plist`.
5. **`site/llms.txt`** changes together with the landing and the policy.
6. **Measured contrast.** Every text color passes 4.5:1 in both schemes: orange `#af5626`, mustard `#906716` and olive `#5c762d` in light (the kit's), text over the highlight in `--on-tint` (white in light, 5.02:1; black in dark, 7.45:1), chips with the text mixed 72% with `--label` (worst case 4.70:1) and notes inside the tinted media in `--secondary-strong`.
7. **Accessibility.** `:focus-visible` on every control, a "Pular para o conteúdo" link, tabs with arrows, Home and End, and all content visible without JavaScript.

New text on the site goes out only in pt-BR, straight in the HTML. Before the commit, `python3 scripts/site-i18n.py check` verifies: `lang="pt-BR"` on each page, no translation attribute or link, no link to `/app`, App Store links with the right id, local links that exist and no leftovers from the template (Pro, "Fiscal na Web", sample texts).

## Local development and verification

- `node scripts/site-server.mjs` (or the `site` preview) serves the site and the bridge at `http://127.0.0.1:4173`; `/`, `/privacy`, `/terms`, `/support`, `/link` and `/bridge/health` respond as in production.
- `node --test bridge/server.test.mjs site/web-crypto.test.mjs` and `python3 scripts/site-i18n.py check` before each commit that touches the site or the bridge.
- Open the page in light and dark and at phone width (375 px), with no horizontal scroll.

## Publishing

The site lives in the `fiscal-site` project on Cloudflare Pages, with the domain `fiscal.byescaleira.com` ([ADR 0030](adr/0030-site-on-cloudflare-pages.md), [FSC-025](../spdd/prompt/FSC-025-202611081040-[Feat]-site-and-universal-links-on-cloudflare-pages.md)). Publish only with the user's ok, asked each time, from the integration worktree (`development`), never from a `feature/*`:

```sh
cd /Users/rafael.escaleira/Documents/projects/lab-vibecode/politico-monitor/.claude/worktrees/integration && scripts/site-publish.sh
```

- **Without `--apply`, it is only the plan.** The script checks the branch, the clean tree in `site/` and in the site scripts, and `site-i18n.py check`. Then it builds the site in a temporary folder with `scripts/site-build.mjs` and lists what would go up. With `--apply`, it publishes with `npx --yes wrangler@4.149.0 pages deploy` and deletes the folder at the end.
- **`wrangler` login.** It belongs to the user, once, in the Terminal app: `npx --yes wrangler@4.149.0 login`. The script never reads or asks for a token.
- **What goes up.** `index`, `privacy`, `terms`, `support` and `404`, `llms.txt`, `style.css`, `assets/`, `fonts/` and `.well-known/apple-app-site-association`, plus a generated `_headers`. The list is fixed in `scripts/site-build.mjs` and has a test.
- **Fiscal on the Web stays out until after 1.0** ([ADR 0016](adr/0016-web-companion-after-1-0.md)): `app.html`, `app.js`, `link.html`, `web.css`, the `web*.js` files and `vendor/` stay in the repository and do not go up.
- **`_headers`.** Apple's file goes out as `application/json`, because Pages serves a file with no extension as binary. All pages carry `Strict-Transport-Security`, `X-Content-Type-Options`, `Referrer-Policy` and `Cache-Control: public, max-age=300`.
- **Pages without `.html`.** Pages serves `/privacy` from `privacy.html` and redirects `/privacy.html` to `/privacy`, which is the address the app opens. An unknown path answers 404 with `404.html`; without it, Pages would deliver the home page with 200.
- **Universal links.** The app has the entitlement `com.apple.developer.associated-domains` with `applinks:fiscal.byescaleira.com`, and the AASA lists one `components` entry per key at the root (`{"/": "/", "?": {"person": "*"}}` and so on), plus `/link`. The app's `DeepLink` opens each key at the same destination as `fiscal://` (`person` on the profile, `vote` on the vote, `expenses` in `<slug>-<ano>` on the spending, `compare` in `a,b` on the side by side, `race` on the race); `place` and `highlight`, which have no screen of their own, open the share card of who represents the state and of the highlight. An unknown key or another path of the site opens the app on Today; another domain stays with the browser. `/link` has no page until Fiscal on the Web comes back: with the app, it opens the app; without the app, it answers 404. The new AASA only counts after it is published and iOS downloads it again through Apple's CDN, which takes up to a day.
- **Rolling back.** Pages panel › `fiscal-site` › Deployments › the good deploy › **Rollback**.

After publishing, check each route (swap the domain for `fiscal-site.pages.dev` before the DNS switch):

```sh
for u in / /privacy /terms /support /llms.txt /style.css /fonts/BricolageGrotesque.woff2 /assets/icon.png /.well-known/apple-app-site-association /api/v1/races /app /link; do curl -s -o /dev/null -w "$u %{http_code} %{content_type}\n" https://fiscal.byescaleira.com$u; done
curl -sI https://fiscal.byescaleira.com/.well-known/apple-app-site-association
curl -s https://app-site-association.cdn-apple.com/a/v1/fiscal.byescaleira.com
```

The pages and the AASA answer `200`, with no redirect, the AASA with `application/json`; `/api/v1/races`, `/app` and `/link` answer `404`. Apple's CDN returns the same `appIDs` and `components`, sometimes only the next day.

## Fiscal on the Web (after 1.0)

A **read-only** version of the app on a computer. The iPhone builds a summary, encrypts it for that browser and sends it through a minimal bridge on the VPS that stores a package it cannot open. None of this is in the 1.0 app or site; when it comes back, the `/app` page and the `site/web*.js` files will go out in pt-BR only, like the rest of the site, and the policy gets the bridge item.

### How the person uses it

1. On the computer, `/app` shows a QR code and "Aguardando o iPhone…".
2. The iPhone reads the QR through the Camera (universal link `https://fiscal.byescaleira.com/link?s=…&k=…`) or in Ajustes › Fiscal na Web › Ler QR code. The app asks whether it may show the data on this computer.
3. Within 2 seconds the page swaps the QR for the panel. Nothing is typed.
4. While the session is valid (24 hours), the app resends when the data changes and the page fetches the new version every 30 seconds.
5. "Desconectar" in the app deletes the package on the bridge; "Sair" on the page deletes the browser key and goes back to the QR.

### Encryption (version 2)

- **Page:** ECDH P-256 pair from Web Crypto, non-exportable private key in IndexedDB (`fiscal-web`), 16-byte session ID (base64url). The QR carries `https://fiscal.byescaleira.com/link?s=<sessão>&k=<chave pública bruta>`.
- **App:** ephemeral ECDH P-256 pair per session; secret = x coordinate.
- **Key:** `HKDF-SHA256(segredo, sal = bytes da sessão, info = "fiscal-web:v2", 32 bytes)`.
- **Cipher:** AES-256-GCM, 12-byte nonce on each send, AAD = UTF-8 of the session ID; package `{"v":2,"appKey","nonce","ciphertext"}` in base64.
- **Owner:** 32-byte `ownerToken` per session; the bridge keeps only the SHA-256.
- **Shared vector:** `docs/web-test-vector-v2.json`, generated by `node scripts/web-vector.mjs`. Read by `site/web-crypto.test.mjs` and by the Swift test of the `FiscalWeb` target. If the cipher changes: raise the `v` and the `info`, and generate the vector again.

### Summary contract

The app encrypts a JSON with sorted keys. The summary's `v` is `1` and only gains new fields. Everything except `v` is optional: the page hides whatever is missing. **The web never recalculates anything:** the numbers and the ready-made texts (`title`, `label`, `detail`) come from the app.

- `format`: `number`, `percent` (0–1), `currency` (in the currency of `currency`) or text when the value is a string.
- `tone`: `positive`, `warning`, `negative` or `neutral`; colors by the palette names (`olive`, `rust`, `mustard`, `teal`, `denim`, `plum`, `brown`, `orange`).
- `metrics`: up to 4 KPIs at the top; `ratio` draws the bar and `elapsed` the period mark.
- `groups`: bars of `value` over `target`; without `groups`, the tab goes away.
- `items`: the table with search, filter and sorting; up to 300, the most recent.
- A section with no data is left out, never empty or zeroed.
- When specializing Fiscal on the Web, swap `items`, `groups` and the navigation texts (`site/web-strings.js`) for Fiscal's domain (votes, spending, followed people) and keep the vector and the tests on both sides up to date.

### The bridge

`bridge/server.mjs` at `127.0.0.1:3110`, published by Caddy at `https://fiscal.byescaleira.com/bridge/` (`handle /bridge/*`). Everything in memory, owner by hash, 24 h, per-IP limits, CORS only for the site, pause `503 {"error":"paused"}`, internal control port `3111` only on the Docker network `fiscal-control` with `BRIDGE_ADMIN_TOKEN`. `/bridge/health` returns `{"ok":true,"version":"0.1.0"}`, the version from `bridge/package.json`. Details and runbook in `bridge/README.md`.

### In the app (when the feature comes in)

- Service target `FiscalWeb` (link, cipher, package, summary, bridge client, sessions in the Keychain) and a screen in `FeatureSettings/Web`, only on iPhone and iPad.
- Remote flag `web` (`FeatureFlag.web`) in the app and in `admin/src/flags.mjs`, and the key `FiscalWebsiteURL` in `Info.plist`. The key `FiscalWebBridgeURL` left the app with [FSC-020](../spdd/prompt/FSC-020-202611042045-[Feat]-app-reads-only-from-cdn-and-local-alerts.md) and comes back together with Fiscal on the Web.
- Entitlement `com.apple.developer.associated-domains` with `applinks:fiscal.byescaleira.com`, which has been in the app since the share card links (FSC-010); all that is left is handling `/link` in `DeepLink`, which today opens the Feed.
- Swift test of the vector (`FiscalKit/Tests/FiscalWebTests/WebVector.swift`) reading `docs/web-test-vector-v2.json`.
- With the feature on, a summary leaves the device end-to-end encrypted for the browser whose QR the iPhone read, stays up to 24 hours on the bridge and only opens in that browser. The App Store label stays the one from [ADR 0017](adr/0017-app-store-privacy-label.md).

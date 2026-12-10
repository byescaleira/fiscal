# 0030. The site and the universal links on Cloudflare Pages

- **Status:** Accepted (2026-11-08)
- **Date:** 2026-11-08
- **Change:** [FSC-025](../../spdd/prompt/FSC-025-202611081040-[Feat]-site-and-universal-links-on-cloudflare-pages.md)

## Context

The site for `fiscal.byescaleira.com` (`site/`) was never published. The Caddy block on the VPS ends in `respond 404`, and the universal links file (`/.well-known/apple-app-site-association`) also answers 404. So the links that the share cards print open the browser, not the app. Apple's crawler has received 404 since at least 2026-11-01. With [ADR 0028](0028-app-reads-only-from-cdn-and-local-alerts.md), the VPS is left only to feed the CDN. The public data already goes out through Cloudflare Pages, in the `fiscal-dados` project.

## Decision

1. The static site and the universal links file live in a project of their own on Cloudflare Pages, `fiscal-site`, with the domain `fiscal.byescaleira.com`. User's decision on 2026-11-07.
2. Publishing is by Direct Upload, from the Mac, in the integration worktree. A script assembles the folder and by default only shows the plan; with `--apply`, it publishes with `wrangler` at a pinned version. The `wrangler` login is the user's, in the Terminal app. User's decision on 2026-11-08.
3. The public pages, their files and the Apple file go up. Fiscal on the Web stays out until after 1.0 ([ADR 0016](0016-web-companion-after-1-0.md)). A `_headers` gives the Apple file the `application/json` type and the security and cache headers. A `404.html` makes an unknown path answer 404.
4. On Vercel, the `fiscal` record stops being an A record to the VPS and becomes a CNAME to the project's `*.pages.dev` subdomain (the expected one is `fiscal-site.pages.dev`; whatever Pages prints on creation applies), like `dados.fiscal`. After that, the Caddy block for this domain leaves.
5. The first publication comes after the deploy and the VPS cleanup of FSC-020, so that the published privacy policy is true. User's decision on 2026-11-08.

## Consequences

- The VPS stops receiving any traffic from `fiscal.byescaleira.com`, including requests from old builds on `/api/*`, which now receive the 404 from Pages.
- The VPS access log stops seeing this domain. The check that the app does not call the VPS (scenario 33 of FSC-020) comes before the DNS switch.
- The admin and the bridge, when they come in, need a host of their own pointing to the VPS (for example, `admin.fiscal.byescaleira.com`). The admin passkey uses the RP ID `fiscal.byescaleira.com`, which stays valid on a subdomain.
- Rollback: the previous A record on Vercel, with the TTL noted before the switch.
- Deleting the project requires removing the `fiscal` CNAME from Vercel first, so no other account takes the domain.
- `npx --yes wrangler@4.149.0` pins the top-level version, but its dependencies arrive without a lockfile, and the install scripts run on the Mac that holds the Cloudflare login. The risk is accepted, as it already is in `fiscal-pages` on the VPS, which installs the same version; if it weighs, `wrangler` moves to a tool `package.json` with a lockfile, outside `site/`.
- The Pages Free plan accepts the extra project. A static site changes little, and the deploy budget of `fiscal-dados` is not affected.

## Alternatives considered

- **Site on the VPS Caddy:** keeps public traffic on the VPS, against ADR 0028.
- **Pages Git integration:** would publish with no request on every push and create public branch previews.
- **Publish through the VPS, with the token already there:** puts the site in the server's cycle.
- **Same project as `fiscal-dados`:** the 20 thousand file limit and the deploy budget would be shared, and the data would appear at `fiscal.byescaleira.com/v2/…`.

# 0016. Fiscal Web only after 1.0

- **Status:** Accepted
- **Date:** 2026-10-29
- **Change:** [`align-workspace`](../changes/archive/2026-10-29-align-workspace/proposal.md)

## Context

The template brings Fiscal Web at `/app` (`site/app.html`, `site/web*.js`): a read-only version on a computer, paired with the iPhone by QR, with the encrypted summary passing through a bridge on the VPS (`bridge/`). In Fiscal, the bridge is not published (`FiscalWebBridgeURL` empty in `Info.plist`, no service in the [runbook](../server-runbook.md); since [FSC-020](../../spdd/prompt/FSC-020-202611042045-[Feat]-app-reads-only-from-cdn-and-local-alerts.md), the key does not even exist in the app), the app does not build the summary for the web and the feature's contract does not exist. The [roadmap](../roadmap.md) puts Fiscal Web in "After 1.0", and the site's rule is never to announce a feature that does not exist.

## Decision

- Fiscal Web is left for after 1.0. Until then, the site has no link to `/app`, no `#web` section, no policy item about the bridge, and the store page and the README do not mention the feature.
- The bridge (`bridge/`) is not published on the VPS and the app has no `FiscalWebBridgeURL` (it left with FSC-020); the template's code stays in the repository, tested by `verify.sh`, to serve as a base.
- The feature comes back through a change of its own in `docs/changes/<id>/`, with the summary contract, the security review of the cipher and the bridge, and the deploy asked of the user.

## Consequences

- The app does not offer "Abrir no computador" or QR pairing; the bridge and cipher tests stay in `verify.sh`.
- The privacy policy does not need the bridge while it does not exist; when the feature comes in, the policy and the store label change along with it.
- The item "Fiscal Web contract" stays in the [backlog](../backlog.md).

## Alternatives considered

- **Launch the web together with 1.0:** adds a server, a cipher and a security review to a version that already has the vote count, data load and store; the user put the web after.
- **Delete the template's code:** would lose the tested base of cipher v2 and of the bridge that the feature will use.

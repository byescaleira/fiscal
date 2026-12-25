# Architecture decisions (ADRs)

Each decision that shapes Fiscal beyond a single change gets a short record here: the context, what was decided, the consequences and the alternatives. The decisions from before the ADRs are in [decisions.md](../decisions.md), as history.

## When to write one

- Architecture, targets and the dependencies between them; a new external dependency.
- Data: schema, migration, CloudKit, backup, what leaves the device.
- Platform, minimum version, system integration, monetization.
- A lint or audit exception (`.byescaleira-sdd.json › allow`).
- Any rule that goes against the [constitution](../constitution.md) or the `byescaleira-sdd` skill (the constitution changes in the same commit).

## How to write one

1. Copy [0000-template.md](0000-template.md) to `NNNN-<titulo-em-kebab-case>.md`, with the next free four-digit number and the title in English.
2. Fill it in English, short: one decision per ADR.
3. Status: **Proposed** while it waits for the user; **Accepted** with the ok; **Superseded by NNNN** when another ADR replaces it (the old one is neither deleted nor rewritten, it only gets the new status).
4. Add the row to the index below, in the same commit.

## Index

| ADR | Title | Status |
| --- | --- | --- |
| [0001](0001-record-architecture-decisions.md) | Record decisions in ADRs | Accepted |
| [0002](0002-static-first-server.md) | Static-first server: everything ready, nothing computed per request | Accepted; channel push and token registration superseded by [0028](0028-app-reads-only-from-cdn-and-local-alerts.md) |
| [0003](0003-portuguese-only.md) | Fiscal is only in Brazilian Portuguese | Accepted |
| [0004](0004-lens-on-device-store.md) | The Lens lives in a device-only database; followed people in private iCloud | Accepted |
| [0005](0005-data-ingest-process.md) | Data load in its own process, with links and slugs kept on the server | Accepted |
| [0006](0006-ingest-sqlite-store.md) | The load keeps everything in a SQLite with history, and the public files come out of it | Accepted |
| [0007](0007-pages-cdn-phased-ingest.md) | Public data on Cloudflare Pages, phased load on the current VPS and App Attest on registration | Accepted; calendar and publishing superseded by [0008](0008-smart-sync.md); VPS fallback, pushes and App Attest superseded by [0028](0028-app-reads-only-from-cdn-and-local-alerts.md) |
| [0008](0008-smart-sync.md) | Sync by cadence, change detection and incremental rebuild | Accepted |
| [0009](0009-bricolage-emphasis-font.md) | Bricolage Grotesque as the emphasis font, SF Pro for body text | Accepted |
| [0010](0010-byescaleira-kit.md) | Design, components and language come from byescaleira-kit | Accepted |
| [0011](0011-free-app-noncommercial-license.md) | Free app without StoreKit and code under PolyForm Noncommercial | Accepted |
| [0012](0012-constitution-version-and-facts.md) | Constitution: version and "fact, not opinion" | Accepted |
| [0013](0013-party-symbol-icons.md) | Alternate party icons with generic symbols, behind a flag | Accepted |
| [0014](0014-settings-in-today-toolbar.md) | Settings in the Today toolbar, not in a tab | Accepted |
| [0015](0015-background-fetch-offline-pack.md) | Background `fetch` mode for the offline pack | Accepted |
| [0016](0016-web-companion-after-1-0.md) | Fiscal on the Web only after 1.0 | Accepted |
| [0017](0017-app-store-privacy-label.md) | Store privacy label with the tokens and keys kept on the server | Superseded by [0028](0028-app-reads-only-from-cdn-and-local-alerts.md) |
| [0018](0018-widgets-read-public-data.md) | Widgets read the public data directly, with no snapshot written by the app | Proposed |
| [0019](0019-spdd-process.md) | SPDD process in place of specs and changes | Accepted |
| [0020](0020-share-to-social-networks.md) | Share to social networks without a third-party SDK | Accepted |
| [0021](0021-end-of-lens-support-on-device.md) | The end of the Lens: support only on the device, with no effect on screen order | Accepted |
| [0022](0022-feed-first-tab-and-region.md) | The Feed is the first tab, and Region keeps the place and who the person follows | Accepted |
| [0023](0023-politician-page-chapters-and-item-cards.md) | The politician page in chapters, a gesture without data and single-item cards | Accepted |
| [0024](0024-reveal-bar-following-and-ballots-screens.md) | The bar on scroll, who you follow in the Feed and the ballots on their own screen | Accepted |
| [0025](0025-portrait-by-slug-and-hero-cards-follow-the-mode.md) | The portrait comes from the identifier, and the black cards follow the mode | Accepted |
| [0026](0026-shader-effects-never-carry-data.md) | A shader effect never carries data | Accepted |
| [0027](0027-private-likes-on-device.md) | Liking is private and stays only on the device | Accepted |
| [0028](0028-app-reads-only-from-cdn-and-local-alerts.md) | The app only reads the CDN, and the highlight alerts are local | Accepted |
| [0029](0029-current-party-and-load-alert.md) | The office in exercise uses the most recent party, and the load warns when it fails | Accepted |
| [0030](0030-site-on-cloudflare-pages.md) | The site and the universal links on Cloudflare Pages | Accepted |
| [0031](0031-result-first-and-every-merge-with-an-ok.md) | The user sees the result before the deep validation, and decides every merge | Accepted |

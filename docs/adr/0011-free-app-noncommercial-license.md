# 0011. Free app without StoreKit and code under PolyForm Noncommercial

- **Status:** Accepted
- **Date:** 2026-10-29
- **Change:** [`align-workspace`](../changes/archive/2026-10-29-align-workspace/proposal.md)

## Context

The workspace template is born with a subscription (`Fiscal.storekit`, group "Fiscal Pro", `FiscalStoreTests`, `scripts/store-test.sh`, `subscription-sandbox.md`) and with the monetization rule of the `byescaleira-sdd` skill. Fiscal is a political transparency app: charging for public data or hiding part of it behind a paywall removes the credibility and reach the product needs. The user decided on 2026-10-25 that the app is free, with no subscription, Pro, paywall or StoreKit ([1.0 contract](../changes/archive/2026-10-29-app-1.0/contract.md)), and on 2026-10-26 put the code public under PolyForm Noncommercial 1.0.0 (`LICENSE.md`, commit `45fd416`).

## Decision

- Fiscal is free: no subscription, in-app purchase, paywall, ads or StoreKit. There is no `ProAccess`, `FeatureStore`, `.storekit`, `FiscalStoreTests` or `scripts/store-test.sh`, and no document in the repository asks for them.
- The code is under [PolyForm Noncommercial 1.0.0](../../LICENSE.md): reading, study, modification and personal, educational, research and nonprofit use; commercial use prohibited.
- The data shown keeps the license of each official source; the poster artworks, the license of each work (`art-credits.json`).

## Consequences

- The store page, the site and the review notes say "free, no subscription and no in-app purchases"; the free apps agreement is enough in App Store Connect.
- Validation scripts and the spec model have no purchase or sandbox steps.
- Charging for something in the future calls for a new ADR that supersedes this one, the return of StoreKit and a review of the license.
- External contributions come in under the same license; whoever wants commercial use needs another license from the author.

## Alternatives considered

- **The template's Pro subscription:** charges for public data and splits the audience; discarded by the user.
- **Permissive open license (MIT, Apache):** would allow reselling the app or the server as a product; the user chose to prohibit commercial use.

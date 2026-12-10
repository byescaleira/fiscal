# 0010. Design, components and language come from the byescaleira-kit

- **Status:** Accepted
- **Date:** 2026-10-29
- **Change:** [`kit-adoption`](../changes/archive/2026-10-29-kit-adoption/proposal.md)

## Context

`FiscalDesignSystem` and part of `FeatureCore` were copies of the byescaleira-workspace template, and each app diverged in its own copy. The `byescaleira-kit` (Swift package `byescaleira`, private repository `byescaleira/byescaleira-kit`) became the code reference for the design, platform and accessibility guidelines of all the apps.

## Decision

- `FiscalKit` depends on the kit by version (`from: "0.5.1"`, since 2026-10-29): `ByescaleiraDesign`, `ByescaleiraCharts`, `ByescaleiraAccessibility` and `ByescaleiraPlatform` re-exported by `FiscalDesignSystem`; `ByescaleiraUI` by `FeatureCore`; `ByescaleiraFoundation` by `FiscalDomain`.
- Only what belongs to Fiscal stays in Fiscal: parties, scoreboard, portraits, Lens, share cards and their tokens. A new generic piece or a fix to a kit piece goes to the kit, in a PR there, and not in a copy here.
- The language is fixed to pt-BR by `FiscalLanguage.install()` at the start of the app and of the widgets ([ADR 0003](0003-portuguese-only.md)), because the kit's `AppLanguage.system` follows the device language.
- The kit stays private (the user's decision on 2026-10-29). The scripts load `scripts/kit-access.sh`, which passes the `byescaleira` account `gh` only in the command's environment and uses `-scmProvider system` in `xcodebuild`.
- Minimum 26 on iOS, iPadOS, macOS and visionOS, with what belongs to 27 behind `#available` and a fallback on 26.

## Consequences

- Component fixes reach Fiscal in a new kit version, without copying code.
- Whoever clones Fiscal (public) without access to the kit cannot build; Xcode Cloud needs access to the kit repository.
- Updating the kit means changing the version in `FiscalKit/Package.swift`, resolving (`xcodebuild -resolvePackageDependencies`) and passing the full verification.
- The tests of the pieces that moved to the kit leave Fiscal and now live there.

## Alternatives considered

- **Keep the copies:** it is what made the apps diverge.
- **Public kit:** the user preferred to keep it private.
- **Kit copied as a subfolder:** builds anywhere, but goes back to diverging.

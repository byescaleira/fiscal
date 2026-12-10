# Decisions (history)

History of the decisions made before the ADRs, in order. This file receives no new entries: each new decision becomes an ADR in [adr/](adr/README.md) ([0001](adr/0001-record-architecture-decisions.md) explains why). The entries below remain valid until an ADR replaces them.

## 2026-10-25: creation of Fiscal

- **Structure of the `byescaleira-sdd` template.** Thin Xcode project with a synchronized folder, `FiscalKit` package with one target per feature (`FeatureHome`, `FeatureGuides`, `FeatureSettings`), `FeatureCore` for what is shared and `AppShell` as the only point that knows all of them. It is Cashly's shape, so that each new app comes out the same.
- **iOS, iPadOS, macOS and visionOS 27** with the same code, Swift 6 and `ENABLE_DEBUG_DYLIB = NO` (App Intents register in Debug).
- **Data in SwiftData with CloudKit** in the `iCloud.fiscal` container, off in the simulator; App Group `group.com.byescaleira`.
- **Complete design system** copied from Cashly, with tokens required by the lint; no circular rings, toolbar without `.fill`, `.fontDesign(.rounded)`.
- **Ten languages** (en, pt-BR, es, de, fr, it, ja, ko, zh-Hans, ru) in a single catalog, all translated.
- **`Item` as a vertical example** (domain, data, Home, editor and tests) to show the full path; it is replaced by the first real entity.
- **No widget, subscription or onboarding at the start.** They come in when the product asks for them, following the skill's references (`platform-integrations.md`, `monetization.md`, `onboarding-and-guides.md`).
- **Store-ready from the start.** Mandatory update (`AppRelease` in the public CloudKit database, `AppUpdateModel`, `UpdateHoldModel`, lock screen with Atualizar and Exportar dados, `app-release.json` cache; see `force-update.md`), what's new in Ajustes › Sobre (`ReleaseNote`, `WhatsNewScreen`), showcase mode `-fiscal.developer.showcase YES` only in Debug, CloudKit schema initializer (`-FiscalInitializeCloudSchema`, device only) and the "New Item" shortcut with the phrases in `AppShortcuts.xcstrings`.
- **Store prepared, with no subscription code.** `Fiscal.storekit` with the "Fiscal Pro" group (monthly and annual, annual at level 1, 7 days free) tied to the `Production` scheme; `Sandbox` scheme without it; `FiscalStoreTests` target hosted by the app, with the `StoreKit` plan, checking the catalog (`scripts/store-test.sh`). `FeatureStore` comes in following `monetization.md`.
- **UI tests in XCTest** in the `FiscalUITests` target (`nonisolated` isolation, the only place without Swift Testing), with a launch test; `scripts/ui-test.sh`.
- **`scripts/audit.sh` skips** while the package does not have the `FiscalAudit` executable (recipe in `tooling-and-ci.md`).
- **Audit exceptions (`.byescaleira-sdd.json › allow`).** `literal-color` applies in `FiscalDesignSystem`, where the colors are defined, and in `FiscalDesignSystemTests`, which tests `Color(hex:)` with color strings; `foreign-localization` applies in `FiscalDomain/Localization`, which implements `String(appLocalized:)`.

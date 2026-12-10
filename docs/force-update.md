# Mandatory and recommended update

Fiscal reads a per-platform version policy from public CloudKit and decides on its own whether it is up to date, whether to recommend updating or whether to block. The admin (`admin/`) edits the policy; the app only reads. The decisions are in [decisions.md](decisions.md) (history) and in the [ADRs](adr/README.md); the manual script is in [validation.md](validation.md#mandatory-update).

## Rule

An `AppRelease` record per platform (`ios` applies to iPhone and iPad, `macos`, `visionos`) with minimum version, minimum build, recommended version and recommended build. The app compares with its own `CFBundleShortVersionString` and `CFBundleVersion` (`InstalledApp`):

| `UpdateState` | When | What happens |
| --- | --- | --- |
| `required` | installed version < minimum version **or** installed build < minimum build | lock screen in place of the whole app |
| `recommended` | not blocked, but version < recommended **or** build < recommended | dismissible notice, once per recommended version (`1.2.0 (80)`) |
| `current` | the rest, including no record for the platform | nothing |

- Versions compare by number, part by part (`AppVersion`: `1.10.0` > `1.9.2`, `1.0` = `1.0.0`). The app accepts 1 to 3 parts; the admin requires `x.y.z`.
- No free text: title and message are fixed, with the pt-BR translation in the catalog ([ADR 0003](adr/0003-portuguese-only.md)).
- The app never blocks if it cannot read its own version and build, and treats a recommended version below the minimum as equal to the minimum.

## Where it lives

| Target | File | What it does |
| --- | --- | --- |
| `FiscalDomain` | `Update/` | `AppVersion` (comparison), `AppRelease` (policy and `state(for:)`), `UpdateState`, `AppPlatform` (`ios`, `macos`, `visionos`, `current`), `InstalledApp` (bundle version and build), `AppReleaseSource` protocol, `AppReleaseStore` and `AppReleaseCache` (cache file) |
| `FiscalData` | `Services/CloudKitAppReleaseSource.swift` | reads the record from the public database of the `iCloud.fiscal` container |
| `FeatureCore` | `Update/AppUpdateModel.swift` | effective state, reads, interval, recommended notice and simulation |
| `FeatureCore` | `Update/UpdateHoldModel.swift` | turns connections on and off when the block arrives or leaves with the app open |
| `AppShell` | `Update/UpdateRequiredScreen.swift` | lock screen with **Atualizar** and **Exportar dados** |

## Schema in CloudKit

`AppRelease` type in the **public database** of the `iCloud.fiscal` container, one record per platform, with `recordName` equal to the platform (`ios`, `macos`, `visionos`):

| Field | Type | Example |
| --- | --- | --- |
| `minimumVersion` | String | `1.0.0` |
| `minimumBuild` | Int(64) | `1` |
| `recommendedVersion` | String | `1.1.0` |
| `recommendedBuild` | Int(64) | `12` |

- The type is created in the **CloudKit Console** (public database, Development environment), with `recordName` queryable and read permission for everyone; the app does not create the type.
- **Deploy Schema Changes to Production belongs to the user.** It is irreversible; without it, TestFlight and the App Store do not see the type and stay at `current`.
- The records are written by the admin (`admin/`), in the right environment: Development for builds installed by Xcode, Production for TestFlight and the App Store.

## Reading and cache

- The app fetches the record by the platform's `recordName` (`CKDatabase.record(for:)`), with no query. A missing record (`unknownItem`) means "no policy". A record with invalid fields counts as a read failure.
- The last policy read is kept in `app-release.json` in the `group.com.byescaleira` App Group (`fiscal` folder), so widgets and intents can see it. Without an App Group, it falls back to Application Support.
- **Without network, the cache holds.** A read failure never erases the stored policy, so airplane mode does not escape the block.
- It reads on opening and on returning to the foreground, with a minimum interval of **15 minutes** between reads (**1 minute** while blocked, to release soon after the admin lowers the minimum). If the stored policy already blocks, the opening waits for the read before deciding.
- In the simulator there is no CloudKit read (same as the flags); only the simulation holds.

## What stops at the block

- **The interface:** `UpdateRequiredScreen` replaces the whole app (and the Settings window on Mac), enters and leaves with a fade (`.opacity`) and uses the opening animation in a loop. The title is "Atualize o Fiscal"; the text cites the versions ("A versão 1.0.0 não tem mais suporte. Atualize para a 1.1.0 ou mais nova. Você ainda pode exportar seus dados."); with no policy in the cache, it reads "Esta versão não tem mais suporte. Atualize para continuar usando o Fiscal. Seus dados continuam no aparelho e você pode exportá-los agora."
- **Buttons:** **Atualizar** opens `https://apps.apple.com/app/id<FiscalAppStoreID>`, with the id read from `Info.plist` (`6826982117`); **Exportar dados** generates a `DataArchive` (`FeatureCore/Export`: the Lens and the followed people, in JSON) through `DataExportModel` and opens the file picker (`fileExporter`). The data never gets trapped. In the simulation, **Parar simulação** also appears.
- **Siri, Shortcuts and App Intents:** the three shortcuts ("Como meu deputado votou", "Abrir o perfil de…", "Ver a apuração") run in the foreground and open the app, which shows the block. "Como meu deputado votou" still answers with the latest vote before opening: refusing at the block goes into the `align-workspace` change (step A.12). No intent writes data.
- **Widgets:** they only read the last data written; tapping opens the app, which shows the block.

## Block with the app open

`UpdateHoldModel` turns connections on and off according to `isRequired`: it receives the list when the database is opened (`attach`) and calls `apply()` on each state change; the transitions run in a queue and, if the state flips again in the middle, the model ends in the current state.

- Today the composition still delivers no connection: the highlight on the lock screen, the Live Activities of the count and the offline package update in the background keep running with the app blocked. Wiring them to `UpdateHoldModel` is step A.12 of the `align-workspace` change.
- A blocked opening turns nothing on; if the block leaves later, everything turns on as in a normal opening.
- SwiftData sync continues until the app closes: it does not turn off CloudKit of an open `ModelContainer`, and during the block nothing writes to the database.

## Development

- A Debug build never blocks: it reads and shows the real policy, but the effective state is the simulated one.
- Simulation through the launch argument `-fiscal.developer.update required` (or `recommended`), read by `AppUpdateModel` only when it does not enforce the policy (Debug). **Stop Simulating** writes the end of the simulation to the cache; the argument simulates again on the next opening.
- To see the text with versions, write a policy to the cache together with the simulation, for example `{"release":{"minimumVersion":"1.1.0","minimumBuild":1,"recommendedVersion":"1.2.0","recommendedBuild":1},"simulated":"required"}`.

## How to test

1. **Tests:** `AppReleaseTests` (`FiscalDomainTests`: version comparison, the three-state rule, cache), `AppReleaseRecordTests` (`FiscalDataTests`: record reading) and, in `FeatureCoreTests`, `DataExportModelTests` (export and errors), `AppUpdateModelTests` (fake sources: block, offline cache, 15- and 1-minute interval, notice once per version, simulation) and `UpdateHoldModelTests` (free and blocked opening, block and release with the app open, airplane mode, state that flips in the middle of the transition).
2. **Debug:** open with `-fiscal.developer.update required` and then `recommended`; check the screen, **Exportar dados** and the "Ver a apuração" shortcut opening the app at the block.
3. **Real block:** needs a Release configuration. Installed by Xcode (development signing) it reads the Development environment; TestFlight and the App Store read Production. In the admin, in the right environment, write the minimum above the installed build; open the app and see the block; turn on airplane mode and reopen (still blocked); remove the policy and return to the foreground after 1 minute (it releases). Repeat with only the recommended above to see the notice a single time.

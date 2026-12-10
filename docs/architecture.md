# Architecture

Fiscal follows the standard architecture of Rafael's apps (skill `byescaleira-sdd`, `references/architecture.md`): a thin Xcode project that opens the database and hands the window to the `FiscalKit` package, with one target per feature. Features do not import each other; they navigate by asking the `Route` for a `AppShell`. `@MainActor @Observable` models reach the screens through the `Environment`. The app is pt-BR only ([ADR 0003](adr/0003-portuguese-only.md)); design, components and language come from `byescaleira-kit` ([ADR 0010](adr/0010-byescaleira-kit.md)).

## Repository

```text
fiscal/
├── Fiscal.xcworkspace          projeto + pacote; scheme compartilhado FiscalKitTests
├── Fiscal/
│   ├── Fiscal.xcodeproj        targets Fiscal, FiscalWidgets e FiscalUITests (pastas sincronizadas); scheme Production
│   ├── Fiscal/                 FiscalApp.swift, FiscalShortcuts.swift, Info.plist, entitlements, PrivacyInfo.xcprivacy, ícones, catálogos de texto
│   └── FiscalWidgets/          widgets e Atividades ao Vivo, com Info.plist, entitlements e PrivacyInfo.xcprivacy próprios
├── FiscalKit/                  Package.swift, Sources/<Target>, Tests/<Target>Tests
├── server/                     Go: fiscal-ingest, fiscal-api e fiscal-pages
├── site/, bridge/, admin/      site público, ponte do Fiscal na Web (não publicada) e painel na VPS
├── scripts/                     build, lint, format, test, verify, strings, icons, animations, art, simulator, deploy do servidor
├── ci_scripts/                  Xcode Cloud
├── spdd/                        índice, análises, canvases (prompt/) e revisões do SPDD
└── docs/                        constitution, adr/, specs/ e changes/ (histórico congelado), este arquivo, design-system, backlog, roadmap
```

## Targets

| Target | Responsibility | Depends on |
| --- | --- | --- |
| `FiscalDomain` | Values (`CalendarDay`; `YearMonth`, `GregorianCalendar` and the language come from `ByescaleiraFoundation`, re-exported, with pt-BR fixed by `FiscalLanguage.install()`), repository protocols (`LensRepository`, `FollowRepository`), `FiscalError`, `RemoteFlag`; in `PublicData/`, the types of the [public data](specs/public-data-api.md) (`PersonCard`, `Profile`, `VoteSummary`, `VoteDetail`, `MoneyOverview`, `TodayDigest`…), `Theme`, `Lens`, `PublicDataService`, `PublicDataError` and `PublicFormat` (cents in reais, "—" for missing data); in `LiveResults/`, `Race` and the highlight Live Activity; in `PublicData/`, also the rule, the plan and the habit of the highlight alerts (`HighlightAlertRule`, `HighlightAlertPlan`, `HighlightAlertHabit`); in `Integrations/`, what widgets and intents share | `ByescaleiraFoundation` |
| `FiscalData` | `FiscalDatabase` (SwiftData in two configurations: `Fiscal` with CloudKit `iCloud.fiscal` for followed people and investigations, and `Device`, device-only, for support; [ADR 0004](adr/0004-lens-on-device-store.md)), `FiscalStore` (`@ModelActor`), `@Model` entities, versioned schema, repositories, `CloudKitFlagSource`; in `PublicData/`, the `PublicDataClient`, the `PublicDataLayout` (`v2`), the offline pack and, in Debug, the `ShowcasePublicData` with `-FiscalDataScenario normal\|empty\|offline\|longNames\|unavailable`; in `LiveResults/`, the `LiveResultsClient`, which reads only `v2/races.json` on the CDN | Domain |
| `FiscalDesignSystem` | Re-exports `ByescaleiraDesign`, `ByescaleiraCharts`, `ByescaleiraAccessibility` and `ByescaleiraPlatform` and keeps only what belongs to Fiscal: parties, scoreboard, portraits and poster tokens | byescaleira-kit |
| `FiscalResource` | Lottie animations (`FiscalResourceAnimation`), art collection (`art-credits.json`, `Art.xcassets`), maps of Brazil, portrait mold and features, party badge and the showcase test data | nothing |
| `FeatureCore` | `SessionModel`, navigation (`Route`, `AppSection`, `FiscalNavigation`, `\.open`, `\.close`), `FeatureFlag`/`FeatureFlags`, forced update, export, on-device explanations (`Explain/`), public data components (`SourceFootnote`, `PeerBadge`, `PublicDataContent`), portraits and `FiscalAnimationView`; re-exports `ByescaleiraUI` | Domain, DesignSystem, Resource, `ByescaleiraUI`, Lottie |
| `FeatureGuides` | `GuideScreen` and the tutorial pages | Domain, DesignSystem, FeatureCore |
| `FeatureFeed` | Feed tab: vote count and highlight of the moment at the top, list by date with the filters All, Following and Relevant, news badge, widget portrait and the buttons for "My support" and Settings ([ADR 0022](adr/0022-feed-first-tab-and-region.md)) | Domain, DesignSystem, FeatureCore |
| `FeatureRegion` | Region tab: home place, who governs the city, the state and the country, and caucuses. Also the screen of who the person follows (`Route.following`), with suggestions and a share invitation ([ADR 0024](adr/0024-reveal-bar-following-and-ballots-screens.md)) | Domain, DesignSystem, FeatureCore |
| `FeatureProfile` | Profile (`Route.person(slug:)`), opened from any tab: chapters by office, pinned header with the portrait and receipts through `Route.expenses` | Domain, DesignSystem, FeatureCore |
| `FeatureVotes` | Votes tab: recent, next-session row, agenda (`Route.agenda`), detail (`Route.vote(id:)`) and list of ballots (`Route.voteBallots`) | Domain, DesignSystem, FeatureCore |
| `FeatureMoney` | Money tab and receipts (`Route.expenses`) | Domain, DesignSystem, FeatureCore |
| `FeatureSearch` | Oversee tab (`Tab(role: .search)`): index search, Compare (`Route.compare(slugs:)`), Elections and investigations | Domain, DesignSystem, FeatureCore |
| `FeatureMemory` | Memory, in Oversee: elections since 1989, political periods and study guides (`Route.memory`, `pastElection`, `period`, `studyGuide`) | Domain, DesignSystem, FeatureCore |
| `FeatureSupport` | "My support" (`Route.support`): timeline by date, filters, editor of people and causes and delete ([`FSC-012`](../spdd/prompt/FSC-012-202611012040-[Feat]-end-of-lens-my-support.md)) | Domain, DesignSystem, Resource, FeatureCore |
| `FeatureShare` | Share posters and artists gallery (`Route.artists`) ([`FSC-005`](../spdd/prompt/FSC-005-202610291700-[Codify]-share-cards-and-art.md)) | Domain, DesignSystem, Resource, FeatureCore |
| `FeatureLiveResults` | Vote count (`Route.races`), read from the CDN, and the scheduling of the highlight Live Activity ([`FSC-001`](../spdd/prompt/FSC-001-202610291700-[Codify]-live-results.md), [`FSC-007`](../spdd/prompt/FSC-007-202610291700-[Codify]-notifications.md)) | Domain, DesignSystem, FeatureCore |
| `FeatureSettings` | Settings: Your Fiscal, Appearance, Your data and privacy, Sources and method, About and Developer | Domain, DesignSystem, Resource, FeatureCore |
| `AppShell` | `FiscalWindow`, `MainScreen`, `SectionStack`, `SectionScreen`, `RouteScreen`, `InspectorScreen`, `SplashScreen`/`LaunchProgress`, `DeepLinks`, `FiscalServices`, `OfflineDataCenter`, App Intents, Spotlight and the highlight alerts (`HighlightAlertCenter`, `HighlightNotifications`, [FSC-020](../spdd/prompt/FSC-020-202611042045-[Feat]-app-reads-only-from-cdn-and-local-alerts.md)) | all features |

The tab and route models receive the `PublicDataService` from `FiscalServices.publicData()` (the `PublicDataClient`, or the `ShowcasePublicData` when the app opens with `-FiscalDataScenario <nome>` in Debug) and the repositories from the `SessionModel`. Each one keeps the phase (`PublicDataPhase`: loading, loaded or the `PublicDataError`) and the screen uses the `PublicDataContent` to show loading, an error with "Try again" or the honest empty state.

## Widgets

The `FiscalWidgets` extension (iOS only) uses the `FiscalWidgetKit` product of the package (`FiscalDomain`, `FiscalData` and `FiscalDesignSystem`), without the features. It brings the representatives, vote and highlight widgets and the highlight Live Activity, with the little figure written by the app to the App Group. The race Activity left until the next election ([ADR 0028](adr/0028-app-reads-only-from-cdn-and-local-alerts.md)). It reads the `group.com.byescaleira` App Group (home place, version policy, portraits) and the public data through the same CDN as the app (`FiscalDataURL`); the language is fixed to pt-BR by `FiscalLanguage.install()`.

## Server and public data

```text
fontes oficiais ─▶ fiscal-ingest (cadência, SQLite) ─▶ release v2 ─┐
TSE ao vivo ─▶ fiscal-api (races.json) ─────────────────────────────┴▶ fiscal-pages ─▶ Cloudflare Pages (dados.fiscal.byescaleira.com/v2) ─▶ app
```

- Nothing is computed per request: the server prepares and publishes static files ([ADR 0002](adr/0002-static-first-server.md)); each source is read at its own pace and only when it changes ([ADR 0008](adr/0008-smart-sync.md)), with the history in a SQLite ([ADR 0006](adr/0006-ingest-sqlite-store.md)) and the CDN on Pages ([ADR 0007](adr/0007-pages-cdn-phased-ingest.md)).
- The app only reads the CDN: the only data address is `FiscalDataURL`, in the `v2` folder, with no fallback on the VPS. If the CDN goes down, the app uses the HTTP cache, then the offline pack and then shows the error ([ADR 0028](adr/0028-app-reads-only-from-cdn-and-local-alerts.md)).
- No data leaves the device for the server: there is no token registration, App Attest or push. The VPS only feeds the CDN, with `fiscal-ingest` (load), `fiscal-api` (TSE reading, publishes `races.json` and answers health only on `127.0.0.1`) and `fiscal-pages` (publishing). The server without push holds on the VPS after the deploy of this change, which has not happened yet.
- The highlight alerts are scheduled on the device: on each launch, the app reads `highlights.json` on the CDN and schedules the next Live Activity and, if the person turned on "Highlight notification", a local notification with the second highlight. The time is the one the device learns from the launch habit, with 08:00 and 19:00 only with no history. The launch history, the plan and the ids already shown stay in the App Group, outside iCloud, and never leave the device ([FSC-020](../spdd/prompt/FSC-020-202611042045-[Feat]-app-reads-only-from-cdn-and-local-alerts.md)).
- The details are in [`FSC-002`](../spdd/prompt/FSC-002-202610291700-[Codify]-public-data-api.md), [`FSC-001`](../spdd/prompt/FSC-001-202610291700-[Codify]-live-results.md), in `server/README.md` and in the [runbook](server-runbook.md).

## Links

| Link | Opens |
| --- | --- |
| `fiscal://feed`, `votes`, `money`, `region`, `search` | The tab (Feed, Votes, Money, Region, Oversee) |
| `fiscal://today`, `mine` | Old aliases: Feed and Region |
| `fiscal://following` | Who you follow, in the Feed |
| `fiscal://person/<slug>` | Profile, in the Region tab |
| `fiscal://vote/<id>` | Vote, in the Votes tab |
| `fiscal://expenses/<slug>?year=<ano>` | Receipts, in the Money tab |
| `fiscal://compare?slugs=<a>,<b>` | Compare, in Oversee |
| `fiscal://races` | Vote count, in Oversee |
| `fiscal://memory`, `election/<ano>`, `period/<id>`, `study/<id>` | Memory, in Oversee |
| `fiscal://support` (and the old `fiscal://lens`), `fiscal://artists` | "My support" and artists, in the Feed |
| `fiscal://settings` | Settings, in the Feed |

A link with an unknown host opens the Feed.

## Recipe: new feature

Follow `references/architecture.md › Receita: adicionar uma feature` of the `byescaleira-sdd` skill: domain, data, a `Feature<Nome>` target with model and screens, `Package.swift`, `Route`/`AppSection`, a flag if it is not ready, tests and `TestableReference` in the `FiscalKitTests` scheme, texts in pt-BR (`scripts/strings.sh`). The change starts in `docs/changes/<id>/`, ends with the capability spec in `docs/specs/` and the decisions in `docs/adr/`.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/readme/header-dark.svg">
  <img src="docs/readme/header-light.svg" alt="Fiscal. Brazilian politics in official data" width="100%">
</picture>

<p align="center">
<img alt="Status" src="https://img.shields.io/badge/status-under%20construction-6941D9?labelColor=232227">
<img alt="Platforms" src="https://img.shields.io/badge/platforms-iOS%20%7C%20iPadOS%20%7C%20macOS%20%7C%20visionOS-6941D9?labelColor=232227">
<img alt="Swift" src="https://img.shields.io/badge/swift-6-F05138?labelColor=232227&logo=swift&logoColor=white">
<img alt="Go" src="https://img.shields.io/badge/go-1.26-00ADD8?labelColor=232227&logo=go&logoColor=white">
<img alt="License" src="https://img.shields.io/badge/license-PolyForm%20Noncommercial%201.0.0-62626a?labelColor=232227">
</p>

<p align="center">
Fiscal shows Brazilian politics in official data: votes, spending and elections, from city councillor to president.<br>
Each number comes with its source and date. The app is free, with no account and no ads.
</p>

<p align="center">
<a href="#-status">Status</a> · <a href="#-features">Features</a> · <a href="#-getting-started">Getting started</a> · <a href="#-documentation">Documentation</a> · <a href="#-license">License</a>
</p>

## <picture><source media="(prefers-color-scheme: dark)" srcset="docs/readme/mark-dark.svg"><img src="docs/readme/mark-light.svg" alt="" width="24"></picture> Status

Under construction. Not on the App Store yet.

| | |
| --- | --- |
| Platforms | iOS, iPadOS, macOS and visionOS 26, with iOS 27 features where the device has them. The first release is planned for iPhone and iPad |
| Built with | SwiftUI, SwiftData with CloudKit sync, Swift Charts, WidgetKit, ActivityKit, Foundation Models; a Go server with SQLite that publishes static JSON to Cloudflare Pages |
| Data | Chamber of Deputies, Federal Senate, Superior Electoral Court (TSE), IBGE, Federal Revenue Service, ANP, Ipeadata, Planalto, the state assemblies of AC, AM, PB, PI and RO, Projeto Comprova, Wikipedia and GDELT |
| Language | The app and its site are in Brazilian Portuguese only |

## <picture><source media="(prefers-color-scheme: dark)" srcset="docs/readme/mark-dark.svg"><img src="docs/readme/mark-light.svg" alt="" width="24"></picture> Features

- **Feed.** What the people you follow did and what is relevant, by date: votes, bills, speeches, spending and fact checks, each row with the reason it is there.
- **Região (Region).** Who governs your city, your state and the country, the seats of each party, and how your deputies and senators voted.
- **A page for each politician.** Chapters that depend on the office and on the data: how they vote, what they propose, how much they spend, where they come from, and fact checks from Projeto Comprova. A receipt, a vote or a bill can be shared as a card with Brazilian artwork in the public domain or under CC BY-SA 4.0, always credited.
- **Votações and Dinheiro (Votes and Money).** What was decided and the scoreboard by party; what a mandate costs in each state, where the parliamentary allowance goes, and who funds the campaigns.
- **Fiscalizar (Search).** Search by person, vote, theme or city, investigations saved in your iCloud, and Memória (Memory), with past elections since 1989 and guides to Brazilian political history.
- **Private by default.** No account. Likes and Meu apoio (My support) stay on the device. Apple Intelligence writes plain explanations on the device, from the official facts only.

## <picture><source media="(prefers-color-scheme: dark)" srcset="docs/readme/mark-dark.svg"><img src="docs/readme/mark-light.svg" alt="" width="24"></picture> Getting started

The server builds on its own. The app needs access to the private `byescaleira-kit` package.

1. Server: with Go 1.26, run the checks and the live count with synthetic data.

   ```sh
   cd server
   go vet ./... && go test ./...
   SIMULATE=1 POLL_INTERVAL=5s go run ./cmd/server
   ```

2. App: open `Fiscal.xcworkspace` in Xcode 27. The `Production` scheme runs the app, `FiscalKitTests` runs the package tests and `FiscalUITests` runs the interface tests.
3. Before a commit, run the quick check: a build, the affected tests and the web checks.

   ```sh
   scripts/verify.sh --quick
   ```

## <picture><source media="(prefers-color-scheme: dark)" srcset="docs/readme/mark-dark.svg"><img src="docs/readme/mark-light.svg" alt="" width="24"></picture> Documentation

| Document | What it holds |
| --- | --- |
| [Documents](docs/README.md) | The index of everything in `docs/` |
| [Brief](docs/brief.md) | The problem, the audience and the promise |
| [Roadmap](docs/roadmap.md) | The phases up to 1.0 |
| [Architecture](docs/architecture.md) | The thin Xcode project, the `FiscalKit` package and its targets |
| [Server](server/README.md) | The data load, the live count and the publishing to Cloudflare Pages; operations in the [runbook](docs/server-runbook.md) |
| [Decisions](docs/adr/README.md) | Architecture decision records |
| [Changes](spdd/README.md) | Analyses, canvases and reviews |
| [Agents](AGENTS.md) | Rules and commands for coding agents |

The documents in `docs/` and `server/` are in English. The change history in `spdd/` and `docs/changes/`, the research and evidence records and `AGENTS.md` stay in Portuguese, as they were written.

## <picture><source media="(prefers-color-scheme: dark)" srcset="docs/readme/mark-dark.svg"><img src="docs/readme/mark-light.svg" alt="" width="24"></picture> License

The code is under the [PolyForm Noncommercial License 1.0.0](LICENSE.md). You can read, study, change and use it for personal, educational and research purposes, and nonprofit organizations can use it too. Commercial use is not permitted. The data shown is public and comes from the official sources named on each screen. The artwork on the share cards is in the public domain or under CC BY-SA 4.0 ([credits](FiscalKit/Sources/FiscalResource/art-credits.json)).

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/readme/footer-dark.svg">
  <img src="docs/readme/footer-light.svg" alt="byescaleira" width="100%">
</picture>

<p align="center"><sub>Part of <a href="https://byescaleira.com">byescaleira</a></sub></p>

# Living spec template (historical)

Frozen on 2026-10-29: new specs are no longer written. The truth of each capability lives in the REASONS Canvas in [spdd/prompt/](../spdd/README.md) ([ADR 0019](adr/0019-spdd-process.md)).

Copy this file to `docs/specs/<capacidade>.md` (e.g. `docs/specs/reminders.md`) when archiving the first change of a Fiscal capability, and add the row to the [spec index](specs/README.md). The spec keeps only the current truth; the proposal, design and steps of each change stay in `docs/changes/<id>/`, from [changes/_template/](changes/README.md), and decisions go in [adr/](adr/README.md). What falls outside the capability goes in [backlog.md](backlog.md). Delete the italic instructions when filling it in. When the new spec replaces an old one, delete the old one.

---

# <Area name>

_One or two sentences: what the area delivers to the person and where it shows up in the app. End by linking the neighbors, for example: "The decisions are in [adr/](../adr/README.md); what is left to do is in [backlog.md](../backlog.md)."_

## Principles

_Three to six product rules that hold for the whole area and serve as the criterion when a new case comes up. Each in one sentence, with the reason._

- **<Rule in bold, ending in a period.>** _Why it exists._
- **Data is never trapped.** _Example of a principle that holds for every app: reading and exporting stay free in any state._

## Where it lives

_The targets and types involved. No file that does not exist yet without saying it is planned._

| Target | What lives in it |
| --- | --- |
| `FiscalDomain` | _Entities, values and pure rules of the area_ |
| `FiscalData` | _`@Model` models, repository, external services_ |
| `Feature<Area>` | _`@MainActor @Observable` model, screens and `<Area>Model+<Assunto>.swift`_ |
| `AppShell` | _Routes, deep links (`fiscal://<area>`) and composition_ |

## Mechanics and rules

_The full behavior, with exact numbers: limits, ranges, deadlines, prices, intervals, quantities, fixed texts. The code reads these numbers and the tests check them; if a number changes, it changes here first._

### <Mechanic 1>

- _When it happens, what changes, what the person sees._
- _Edge cases: empty, offline, no permission, invalid data, another device._

| <Input> | <Result> |
| --- | --- |
| _e.g.: 0 items_ | _e.g.: empty state with example and guide_ |

### <Mechanic 2>

- _..._

## Build

_How the area is assembled in layers and how it is tested. Cite types and tests by name._

1. **Domain:** _types and pure rules; `<Assunto>Tests` tests in `FiscalDomainTests`._
2. **Data:** _models, schema migration (if any) and repository; tests with an in-memory database._
3. **Feature:** _model with the logic and the texts; the view only draws. Model tests with fake sources._
4. **Integrations:** _widgets, Live Activities, App Intents, flags (`FeatureFlag` and remote flags from the admin), server (`server/`)._
5. **Texts:** _English keys in `Localizable.xcstrings`, with only the pt-BR translation ([ADR 0003](../adr/0003-portuguese-only.md))._

## What is left to you

_Tasks only the user can do: App Store Connect, CloudKit Console (Deploy to Production), Apple portal, VPS deploy, visual direction approvals. One line per task, with where to do it._

- _e.g.: create the `<Registro>` type in the CloudKit Console (public database, Development) and publish to Production._

## History

_The links of the archived changes and of the ADRs that formed the capability, newest to oldest. The steps of each change stay in its `tasks.md`, not here._

| Date | Change or ADR |
| --- | --- |
| _YYYY-MM-DD_ | _[`<id>`](../changes/archive/AAAA-MM-DD-<id>/proposal.md)_ |
| _YYYY-MM-DD_ | _[NNNN](../adr/NNNN-<titulo>.md)_ |

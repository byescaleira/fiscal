# Fact-checks (historical)

Frozen on 2026-10-29; the current truth is in [`spdd/prompt/FSC-006-202610291700-[Codify]-fact-checks.md`](../../spdd/prompt/FSC-006-202610291700-[Codify]-fact-checks.md).

The Projeto Comprova fact-checks that cite a politician by name, linked to the person only when the name leaves no doubt. Today they appear in the Fiscalizar investigations; the profile section exists, but is turned off. The choice of source is in the [fact-check research](../research/2026-10-25-fact-checks.md); what is left to do is in [backlog.md](../backlog.md).

## Principles

- **The verdict belongs to the checked content, not to the person.** A fact-check that cites someone is not always about something the person said.
- **When in doubt, leave it out.** A homonym, partial name or more than one possible person is not published.
- **As the agency published it.** Title, seal, date and link without rewriting, with the credit and the CC BY-ND 4.0 license.
- **No count of "lies".** All fact-checks, not only the false ones, in date order and with the same rule for everyone.

## Where it lives

| Target | What lives in it |
| --- | --- |
| `server/` (`internal/sources/comprova`) | Reading the Comprova API and the verdict of each publication |
| `server/` (`internal/publicdata/checks.go`, `build.go`) | Name → person linking, internal review list and `people/{slug}/checks.json` |
| `FiscalDomain`, `FiscalData` | Fact-check type and reading of `checks.json` |
| `FeatureSearch` | The investigation "Houve checagens sobre {nome}?" (`InvestigationLinks+People`) |
| `FeatureProfile` | Fact-check section, turned off (`ProfileModel.showsFactChecks = false`) |

## Mechanics and rules

### Reading

- Source: `https://projetocomprova.com.br/wp-json/wp/v2/publicacoes`, CC BY-ND 4.0 license, with the license link.
- 100 publications per page, up to 200 pages, by id, starting at `COMPROVA_SINCE` (default 2022-01-01). After the first load, only what changed (`modified_after`, with 1 h of overlap); the whole window is read again every 7 days.
- `checagens` job: every 45 min, from 7 h to 24 h, every day, checking only the last changed publication, with a maximum age of 24 h.
- Institutional publications, those from outside the site and those with no title are dropped.
- Verdict by the tag, the definition sentence, the section header or the seal image name: Falso, Enganoso, Comprovado, Verdadeiro, Sátira, Contextualizando, Comprova Explica, Golpe. Conflicting seals go to review.

### Linking to the person

- The searched text is the title plus the tag explanations.
- Indexed names: the ballot name and the civil name, without accents or case. A one-word name only counts if it is the ballot name and has at least 4 letters.
- The matched stretch is the longest sequence of whole words, all with a capital initial.
- It links only when the name identifies a single person among all those in scope and is not part of a longer name. The rest goes to the internal review list, which is not published:

| Reason | When |
| --- | --- |
| `ambiguousName` | More than one person has this name |
| `partOfLongerName` | The name is stuck to another capitalized name (except with 3 words or more) |
| `surnameOnly` | Only the surname appears |
| `officeMismatch` | There is an office before the name that the person does not hold |
| `possibleHomonym` | Contradictory office with no confirmation |
| `verdictConflict` | The publication's seals do not match |

### Published file

- `people/{slug}/checks.json` only exists with at least 1 fact-check; each item has id, title, verdict, date, link, editor, license and license link, newest to oldest, with no item limit since 2022-01-01.

### In the app

- **Investigation in Fiscalizar:** "Houve checagens sobre {nome}?", with "O Projeto Comprova publicou N checagens que citam {nome}." (or that there is none), the first 3 with title, verdict, date and link, the source "Fonte: Projeto Comprova · CC BY-ND 4.0" and the notice "Uma checagem que cita alguém nem sempre é sobre algo que essa pessoa disse."
- **Profile:** the section is turned off in the code; when turned on, it shows today only a generic item ("Checagens publicadas por agências de checagem."), without the list.

## Build

1. **Data:** `FactCheckTests` in `FiscalDataTests`.
2. **Server:** `internal/sources/comprova` and `internal/publicdata` (linking by name and review reasons), with `go test ./...`.
3. **Texts:** pt-BR in the catalog; the section never uses "Fato ou Fake", a g1 brand.

## What is left to you

- Written authorization before any other agency (Lupa, Aos Fatos) or the Google API.
- Read the internal review list from time to time.

## History

| Date | Change or ADR |
| --- | --- |
| 2026-10-29 | [`app-1.0`](../changes/archive/2026-10-29-app-1.0/proposal.md) |
| 2026-10-25 | [Fact-check research](../research/2026-10-25-fact-checks.md) |

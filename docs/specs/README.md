# Specs (historical)

Frozen on 2026-10-29. The current truth of each capability is in its `[Codify]` canvas in [spdd/prompt/](../../spdd/README.md) ([ADR 0019](../adr/0019-spdd-process.md)). These specs receive no new changes.

The living specs of Fiscal: one file per capability, with the **current** truth of the app. Whoever wants to know how something works today reads here; the path to get there is in the archived changes ([changes/archive/](../changes/README.md)) and the why is in the [ADRs](../adr/README.md).

## Rules

- **One file per capability**, in `docs/specs/<capacidade>.md`, with an English kebab-case name (`reminders.md`, `item-editor.md`). A capability is what the person can do, not a target or a screen.
- **Only what is true now.** No plan, open step or history; that stays in the change (`docs/changes/<id>/`) and in the ADR.
- **Changes together with the code.** A spec is only edited when archiving the change that alters it, in the same commit; an outdated spec is a bug.
- **Exact numbers.** Limits, deadlines, prices, intervals and fixed texts are written here; the code reads these numbers and the tests check them.
- **Format:** the sections of [spec-template.md](../spec-template.md) (Principles, Where it lives, Mechanics and rules, Build, What is left to you), without the italic instructions.

## Index

| Capability | Spec |
| --- | --- |
| Live vote count and the race's Live Activity | [live-results.md](live-results.md) |
| Public data: files, CDN, cache, errors, offline package and load | [public-data-api.md](public-data-api.md) |
| Lens: who you support, themes and look, on the device only | [lens.md](lens.md) |
| Credibility: source, "—", comparison with peers, weight, "Estimado" and explanations | [credibility.md](credibility.md) |
| Share cards, art collection and credits | [share-cards-and-art.md](share-cards-and-art.md) |
| Projeto Comprova fact-checks | [fact-checks.md](fact-checks.md) |
| Alerts: highlight of the moment and race result | [notifications.md](notifications.md) |
| Mandatory or recommended update | [../force-update.md](../force-update.md) |
| Public site and Fiscal on the Web | [../web.md](../web.md) |
| Admin, remote flags and versions | [../admin.md](../admin.md) |

The specs that were born with the template stay in `docs/` so links do not break; new capabilities come in here and in the table. Test and operation scripts (`validation.md`, `app-store/`) are not specs.

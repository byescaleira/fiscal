# 0019. SPDD process in place of specs and changes

- **Status:** Accepted
- **Date:** 2026-10-29
- **Change:** none (process migration, canvases `FSC-001` to `FSC-007` in [spdd/](../../spdd/README.md))

## Context

Fiscal followed the old workspace cycle: living specs in `docs/specs/`, one folder per change in `docs/changes/<id>/` with `proposal.md`, `design.md` and `tasks.md`, criteria in EARS and an archiving step that rewrote the spec. On 2026-10-29 the user replaced that cycle, across the whole `byescaleira-workspace` workspace (PR byescaleira/byescaleira-workspace#9), with the SPDD of [open-spdd](https://github.com/gszhangwei/open-spdd) ([article](https://martinfowler.com/articles/structured-prompt-driven/)). The user also decided to migrate right away the projects that used the old format, Fiscal among them. User rule: where the workspace process and open-spdd differ, open-spdd wins.

## Decision

- Follow SPDD (skill `sdd`, `references/process.md`, and skill `byescaleira-sdd`, `references/process.md`):
  - analysis in `spdd/analysis/`;
  - REASONS Canvas in `spdd/prompt/`, with the user's ok before code;
  - `spdd-prompt-update` before code when behavior changes;
  - `spdd-sync` after refactoring;
  - review against the canvas by the `spec-reviewer`;
  - index in `spdd/README.md`.
- The project code is `FSC`. IDs are `FSC-<NNN>`.
- Each living spec becomes a `[Codify]` canvas per capability (`FSC-001` to `FSC-007`):
  - the canvas records the code as it is;
  - divergences stay in "Known divergences", with no fix.
- `docs/specs/` is frozen as history, as are `docs/changes/` (with the `kit-adoption` and `align-workspace` changes archived on 2026-10-29) and `docs/decisions.md`. None of the three gets new entries.
- Rule 2 of the constitution and the "Where everything lives" table now describe this flow. The other rules do not change, including rule 9: pushing to `development` still asks for the user's ok.

## Consequences

- What the code does and why lives in the capability's canvas, which the next change in the area updates through `spdd-prompt-update` or `spdd-sync`. The canvas is not archived.
- Every M or L change gets an analysis and a canvas with its own ID, and every commit of it carries `Canvas: spdd/prompt/<arquivo>.md` in the body.
- The divergences of the `[Codify]` canvases become items in the [backlog](../backlog.md). Each fix is a change or an S.
- `docs/spec-template.md` and `docs/changes/_template/` stay only as a history reference.
- The links in `docs/architecture.md` now point to the canvases.

## Alternatives considered

- **Keep the old cycle in Fiscal:** goes against the user's decision for the whole workspace and would leave Fiscal with a different process from the rest.
- **Delete `docs/specs/` and `docs/changes/`:** loses the history and breaks the links in the ADRs. Freezing costs little.

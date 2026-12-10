# 0001. Record decisions in ADRs

- **Status:** Accepted
- **Date:** 2026-10-25
- **Change:** none

## Context

Fiscal was born from the `byescaleira-workspace` plugin template, which came with a single `docs/decisions.md` in chronological order. In a single file, decisions get mixed together, grow long and do not say which ones still hold; agents without context have to read everything to find the current rule. The repository's flow now separates the current truth (`docs/specs/`), the changes (`docs/changes/`) and the why.

## Decision

- Record each decision about architecture, data, dependencies, platform, monetization or audit exception in an ADR at `docs/adr/NNNN-<titulo>.md`, from the [0000-template.md](0000-template.md) model, and add the line to the [index](README.md).
- One ADR per decision, short, in English, title included. Until 2026-12-10 they were written in pt-BR; those were translated.
- An accepted ADR is not rewritten: when the decision changes, a new ADR supersedes it and the old one gets the status **Superseded by NNNN**.
- `docs/decisions.md` stays as the history of what was decided before this ADR and receives no new entries.

## Consequences

- Each decision has a stable link, citable in proposals, specs, commits and reviews.
- The state of each decision (proposed, accepted, superseded) is explicit.
- Every change with a decision that outlasts it includes the ADR in the same commit; the closing step of `tasks.md` checks this.

## Alternatives considered

- **Keep only `docs/decisions.md`:** simple, but it mixes live and superseded decisions and grows without an index.
- **Decisions only in commit messages or proposals:** they vanish from the path of whoever reads the code and have no state.

# 0031. The user sees the result before the deep validation, and decides every merge

- **Status:** Accepted
- **Date:** 2026-12-25
- **Change:** none

## Context

Rule 2 of the [constitution](../constitution.md) and [ADR 0019](0019-spdd-process.md) stopped every behavior change at the canvas: no code before the user's ok on a plan. The result, which is what the user can judge, came last. Rule 9 asked for an ok on a push to `development` and on a merge into `main`, and did not name the merge into `development`, although `AGENTS.md` already did.

The `byescaleira-workspace` plugin changed this cycle in version 0.9.0. Its `sdd` skill keeps the old stop in force in each project until the project changes its own constitution.

## Decision

1. **No stop at the canvas.** A behavior change still gets an analysis and a REASONS Canvas in `spdd/`, with each decision and its reason. The agent goes on without a stop, up to a result the user can see.
2. **The result is the phase pull request.** It opens when there is something to see. Its text is the report of the work: what was asked, what was delivered, the decisions and what was not verified yet. This repository is public, so the text carries only what can be public.
3. **The deep validation comes after the user's ok on that result,** once, in the same pull request: the whole suite, the reviewers and the evidence. Rule 11 asked for the design reviewer's approval before an interface commit too. The result is made of commits, so the approval now comes before the merge. The plugin's hook already works this way: it leaves commits in `feature/*` free.
4. **Every merge waits for the user's ok,** asked each time, the phase pull request included. The agent opens the pull request and does not merge it alone. A push to `development` or `main` needs its own ok too.

An ADR born with a canvas becomes Accepted with the ok on the result, no longer with the ok on the canvas.

## Consequences

- The user is asked twice in a change: about the result and about the merge.
- A wrong direction shows up later, with the code already written. Redoing a branch costs less than waiting at every plan.
- An open pull request is not a validated one: its text says what was not verified yet.
- Only the line of ADR 0019 that asked for the user's ok before code stops being valid. The rest of it stays.
- Rules 2, 9 and 11 of the constitution, `AGENTS.md`, `CLAUDE.md` and the [roadmap](../roadmap.md) change in the same commit.

## Alternatives considered

- **Keep the stop at the canvas:** the user would go on deciding about something not visible yet.
- **Change only the stop at the canvas:** the constitution would still not say who decides the merge into `development`.

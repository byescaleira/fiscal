# 0012. Constitution: version and "fact, not opinion"

- **Status:** Accepted
- **Date:** 2026-10-29
- **Change:** [`align-workspace`](../changes/archive/2026-10-29-align-workspace/proposal.md)

## Context

The constitution had 12 rules and two of the user's decisions were outside it:

- **Version:** on 2026-10-28 the user decided, for all his code, professional versioning always and Apple apps from 26 on with everything from 27 (skill `sdd`, `references/versioning.md`). Fiscal already runs from 26 (`IPHONEOS_DEPLOYMENT_TARGET = 26.0`, `MARKETING_VERSION = 1.0.0` in all targets) and already has `CHANGELOG.md`, but no rule required `Unreleased` in every PR or asked for an ok for the tag.
- **Credibility:** on 2026-10-26 the user asked for "only facts" ([brief](../brief.md), "Credibility: facts only"; README, "Principles"): official numbers and texts as they came, source and date in each block, "—" for missing data, no value adjective and no attributed cause, and the explanation of why in everything that is estimated. The rule lived only in the brief and in the specs, and an agent that did not read them could break it.

## Decision

- Add rule 13, **Version**, the same as the workspace template's: minimum 26, everything from 27 behind `#available` with a fallback on 26, SemVer `MARKETING_VERSION` equal in all targets, `CHANGELOG.md` with `Unreleased` in every PR and tag `vX.Y.Z` for each store version only with the user's ok.
- Add rule 14, **Fact, not opinion; uncertainty explained**, specific to Fiscal: source and date on each number, "—" in place of missing data, no value adjective, attributed cause, grade or ranking of people, the same rule for everyone, and a line "Estimado: …" next to everything that is not an official number, saying what was left unmeasured.

## Consequences

- The code reviewer demands the `CHANGELOG` in every PR; the tag and the release go on `AGENTS.md`'s human approval list.
- Text, generated explanation and poster that qualify a person, a vote or a party are review blockers, even outside Fiscal Web or the site.
- Rule 14 is the one that [credibility.md](../specs/credibility.md) details; changing the spec cannot loosen the rule.

## Alternatives considered

- **Leave credibility only in the brief:** the brief is product vision, not a rule; agents on parallel fronts do not read all of it.
- **Version rule only in `AGENTS.md`:** the constitution is what beats any other text and what the hook and the reviewers check.

# 0013. Alternate party icons with generic symbols, behind a flag

- **Status:** Accepted
- **Date:** 2026-10-29
- **Change:** [`align-workspace`](../changes/archive/2026-10-29-align-workspace/proposal.md)

## Context

The user asked, on 2026-10-25, for alternate icons with each party's colors ([brief](../brief.md), "App icon"). A party's logo, number and mascot are trademarks (Law 9.279/1996), and App Store guideline 5.2.1 rejects an app that uses third-party intellectual property without authorization. A party icon can also make the app look like campaign material, against Fiscal's neutrality. The user accepted the 5.2.1 risk with the rules below.

## Decision

- Offer 30 party icons (all those registered with the TSE, in alphabetical order) in Ajustes › Aparência › Ícone do app, behind the `partyIcons` flag, **off by default**.
- Each icon uses stripes with the party's colors (`PartyPalette`) and a generic symbol drawn in Fiscal's style (star, toucan, flame and the like); a party that only has lettering gets a seal with its acronym.
- Never use the official logo, the party number, an L-shaped hand, a weapon, fingers, a flag or a coat of arms (Law 5.700/1971). The same rule holds for everyone, with no party highlighted.
- If Apple's review cites 5.2.1, keep the flag off in the submitted build and answer that the symbols are generic and drawn by Fiscal; if the rejection continues, remove the party icons from the version.

## Consequences

- The main icon (Amazon with Brazil in glass), the 2 Amazon ones, the 8 theme ones and the 6 fauna ones do not depend on this decision.
- The `partyIcons` flag has to exist in the app and in the admin's flag catalog with the same name and the same default.
- A new party icon follows the design of the approved round (`docs/changes/archive/2026-10-29-app-1.0/icon/`) and goes through the design reviewer.

## Alternatives considered

- **Official logos:** trademark; a sure rejection under 5.2.1 and a campaign look.
- **No party icons:** safer, but the user wanted to offer the choice with the neutrality rule.
- **Icons on by default:** exposes every user and the review to the risk; the flag allows turning them off without a new version.

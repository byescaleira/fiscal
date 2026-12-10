# 0024. The bar on scroll, who you follow in the Feed and the ballots on their own screen

- **Status:** Accepted
- **Date:** 2026-11-02
- **Change:** [FSC-015](../../spdd/prompt/FSC-015-202611021500-[Feat]-sticky-bar-votes-region-tabs.md)
- **Amendment:** decision 6 of [ADR 0022](0022-feed-first-tab-and-region.md)

## Context

The user approved the bar that appears at the top of the politician page and asked for more use of it, only where something needs to stay visible. He got lost in the vote detail, with nine sections and hundreds of votes at the end. And he found it odd that Region opened with who the person follows.

## Decision

1. The bar on scroll is a pattern: a layer over the scroll that only changes opacity. It goes where something needs to stay visible: vote, race, receipts and politician. It does not go in tab lists, such as Votes and Feed.
2. The bar and the shortcuts live in `byescaleira-kit`, and the content of each bar lives in the app.
3. The list of ballots of a vote goes to its own screen, with search and filters. On the Mac, the table stays next to the detail.
4. A symbolic vote shows the result and explains that the house did not record each person's vote, with no dash and no zero.
5. Who you follow, the suggestions and the share invitation go to their own screen, opened by the Following filter of the Feed. Region keeps only the place. This changes decision 6 of ADR 0022.
6. The agenda becomes a row in Votes, with the next session, and opens on its own screen. An expired agenda does not appear.

## Consequences

- The kit gains a piece and a version, and the app depends on it.
- Seeing a specific vote takes one more tap, in exchange for a page that can be read.
- `fiscal://following`, the "Who I follow" widget and Siri now open the new screen.
- Whoever looked for the list in Region has to learn the new path; the Feed invitation helps.

## Alternatives considered

- **Bar on every screen:** more uniform, but the user asked that it not be on all of them, and it would take space where nothing needs to stay visible.
- **Insert the bar in the layout:** it is the simplest path, but it made the content jump in `FSC-014`.
- **Ballots at the end of the page:** everything in one place, but the page stays long and the jump between parts is uncertain in a lazy list.
- **Who-you-follow button in the Feed bar:** easier to find, but the bar would get fuller. **Inside Settings:** it is far from whoever wants to follow someone.
- **Agenda with the first items at the top:** more in view, but it still pushes the votes down.

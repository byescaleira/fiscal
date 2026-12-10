# 0022. The Feed is the first tab, and Region keeps the place and who the person follows

- **Status:** Accepted (2026-11-01)
- **Date:** 2026-11-01
- **Change:** [FSC-013](../../spdd/prompt/FSC-013-202611012300-[Feat]-feed-first-tab-and-region.md)
- **Corrects:** [ADR 0014](0014-settings-in-today-toolbar.md) and the brief, which had Today as the first tab
- **Amended by:** [ADR 0024](0024-reveal-bar-following-and-ballots-screens.md), which removes who the person follows and the suggestions from the Region tab (decision 6)

## Context

The app opened on Following, with a list of people and the region, and what was happening was split between Today and Following. The user asked for a feed as the first tab, focused on who the person follows and on what is relevant.

## Decision

1. The tabs are Feed, Votes, Money, Region and Oversee, in that order. The app opens on the Feed. Today stops being a tab.
2. The top of the Feed has the live vote count, when there is one, and the highlight of the moment. The list comes after, by date only, with the filters All, Following and Relevant.
3. Each row says why it is there. Nothing reorders the list: no weight, no support, no algorithm.
4. The Feed is built in the app, from the public files, with no new server. It loads one year at a time, back to 2023, and shows clearly where the data ends.
5. Settings and "My support" stay in the Feed bar. The agenda stays only in Votes.
6. The Region tab keeps who the person follows, the suggestions, who governs and the caucuses.

## Consequences

- The first screen shows what is happening, instead of a list of people.
- The "infinite" feed has a real end: whoever follows few people reaches it quickly.
- Proposals with no date do not enter the list; only those from `actions.json`, up to 40 per person.
- Internal links change, with the old ones kept as aliases.

## Alternatives considered

- **Pages published by the server:** the feed would be long for everyone, but would need a deploy and more files near the 18 thousand ceiling. The user chose to build it only in the app.
- **Order by relevance:** would put the heaviest first, but the order would be hard to explain, against the app's credibility.
- **Keep Today and Feed as separate tabs:** would preserve what exists, but the two tabs would repeat each other.

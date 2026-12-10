# 0023. The politician page in chapters, a gesture without data and single-item cards

- **Status:** Accepted
- **Date:** 2026-11-02
- **Change:** [FSC-014](../../spdd/prompt/FSC-014-202611020300-[Feat]-politician-page-and-share-an-item.md)

## Context

The politician page had 16 sections in a list, with dashes where data was missing, the little figure only at the top and the notes hidden. The user asked for an instructive page that varies by person, with the little figure present while scrolling and the chance to share one specific item. The app only publishes facts, and the portrait cannot suggest a judgment about anyone.

## Decision

1. The page is a single scroll, in chapters with plain titles. The order is fixed by office and only chapters with data appear. No value reorders anything.
2. The portrait stays in a header that is pinned while scrolling and makes one neutral gesture per chapter. The gesture is computed only from the chapter, so no value changes the face. `sad`, `thumbsUp`, `shakeNo` and `celebrate` do not appear on this page. With Reduce Motion or low energy, the portrait stays still.
3. Missing data does not appear. One sentence at the end says what the source does not cover for that office.
4. Sharing gains a receipt, a month, one person's vote and a proposal. The receipt always says "One of N receipts from <year>, total R$ X". The vote carries the proposal. The cards stay without the little figure and use site keys that already exist.
5. A receipt without a CNPJ does not become a card, because the card circulates outside the app and would expose the name of an ordinary person.
6. Fact-checks enter the page as "What circulated about <name>", with a coverage notice and credit, by date only. Without a fact-check, there is no chapter and no sentence.
7. The context from before and during the term leaves the page, by the user's decision on seeing the component on the iPhone. The published files and the Investigation do not change.
8. Every card or row has a main destination, the most important content. When it opens another screen, the small arrow stays on the right, with padding. The person can have a button of their own on top. An external link keeps its own symbol, and small blocks in a grid or carousel have no small arrow.

## Consequences

- The page differs by office, and the test script needs to cover all offices.
- A vote or a receipt can circulate alone. The card carries the context and the source to reduce the risk of being read out of context.
- The page stops using `List`, and takes care of groups, separators and accessibility itself.
- Whoever shares a proposal lands on the person's page, because there is no key of its own on the site.
- The brief asks for a mark on the portrait; the 72-hour rule on candidate cards stays in the backlog, because these cards have no portrait.

## Alternatives considered

- **Tabs inside the page:** each would be shorter, but would separate the little figure from the story, and hide the rest. The user chose the scroll.
- **Order by relevance of the data:** would put the most eye-catching first, but the order would stop being explainable and would look like judging the person.
- **Expression tied to the data:** would be more expressive, but goes against the brief and the app's neutrality.
- **Only the month on the expense card:** would have less context risk, but does not meet the request for a specific expense. The user chose the receipt and the month.
- **Receipt from an individual on the card:** it is official data, but would expose an ordinary person outside the app.

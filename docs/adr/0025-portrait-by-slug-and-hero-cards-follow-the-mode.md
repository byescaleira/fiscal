# 0025. The portrait comes from the identifier, and the black cards follow the mode

- **Status:** Accepted
- **Date:** 2026-11-02
- **Change:** [FSC-016](../../spdd/prompt/FSC-016-202611021923-[Feat]-light-cards-and-portraits.md)

## Context

The user saw politicians taking office in 2027 with the generic face, such as Eduardo Riedel, and dark cards in light mode, such as the vote scoreboard. All 2,356 published people have features, but the app required the same party in the features and in the data, and the same person appears with different parties in 264 cases. And 4 cards have a black background in light mode.

## Decision

1. A person's features are found only by the identifier. The portrait's clothes and background use the party that the data carries. Whoever has no features keeps the neutral face.
2. A script checks that each identifier points to the same name in the features: in the test data, on every full verification, and in the published data, at closing and after a load.
3. The 4 cards with a black background (scoreboard, "In your region now", investigation conclusion and compare) follow the device mode. In light, a light surface with the soft color on the sides, a neutral center, dark text and the strong color only on the signals. In dark, as today. The cards with the party or theme color do not change, by the user's decision.
4. The share posters, the widgets and the Live Activity do not change.

## Consequences

- A party switch no longer erases anyone's face.
- An identifier reused for another person would show the wrong face if nobody checked. The script replaces the same-party requirement, and the `--published` mode is manual: it runs before each release and after each load.
- A contrast check per surface enters the tests, with all party colors.
- The party that differs between files stays visible until a separate server change.

## Alternatives considered

- **Update the party in the features:** solves it today, but comes back at each party switch, and the same data carries two parties for the same person.
- **Check by name in the app:** the app's features do not keep the name, and the file would grow to 8,055 people.
- **All cards follow the mode:** it was the first version. The user saw it and asked not to touch the politician's card and only remove the black.
- **Vivid color with dark text:** more striking, but contrast gets hard with the party colors, and the user chose the light surface.

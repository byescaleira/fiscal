# 0009. Bricolage Grotesque as the emphasis font

- **Status:** Accepted by the user on 2026-10-26, after seeing it on the iPhone
- **Date:** 2026-10-26
- **Change:** [`app-1.0`](../changes/archive/2026-10-29-app-1.0/proposal.md)

## Context

The constitution asked for `.fontDesign(.rounded)` at the root of each screen, so almost all text in the app came out in SF Pro Rounded: body, titles and numbers. The rounded design was the way to give emphasis, but, applied to the whole screen, it did not tell emphasis apart from reading. Rafael decided to switch the emphasis of all byescaleira-workspace projects to Bricolage Grotesque and to test it first in Fiscal. He saw the test on the device and approved ("it's going to be this, for sure").

## Decision

- Use **Bricolage Grotesque** (Google Fonts, SIL OFL 1.1 license) only for emphasis:
  - large screen titles, through `emphasisTitle(_:)`, which puts the title in a `ToolbarItem(placement: .largeTitle)` on iOS 26+;
  - section titles, with `sectionTitle()`;
  - main buttons, with `primaryButton()`;
  - names and numbers in highlight, with the tokens `titleLarge`, `titleMedium`, `amount*` and `caseQuestion`, or `Font.emphasis(_:weight:)`.
- **One typeface for numbers and highlight titles** (decision of 2026-10-28): scoreboard, hero, posters, widgets and Live Activities use Bricolage, through `Font.emphasis(_:weight:)`, through the tokens or through `Font.emphasis(fixed:weight:)` when the size follows the area and not the text. No condensed SF, rounded, mono, nor SF heavy or black at a fixed size, not even inside the design system. Aligned digits use `.monospacedDigit()`. The widgets extension registers the font in the `init()` of the `WidgetBundle`, because the registration holds per process.
- Use **SF Pro** (the system font) for everything else. Never `.fontDesign(.rounded)` at a screen root.
- The font is the variable `BricolageGrotesque.ttf` (axes opsz, wdth and wght), in the byescaleira-kit's `ByescaleiraDesign` with the `OFL.txt` (since [ADR 0010](0010-byescaleira-kit.md); before that it was in `FiscalDesignSystem/Fonts/`). It is registered once, at app start, by `FiscalAppearance.install()`, which calls `EmphasisFont.register()`. `Font.emphasis` uses `relativeTo:`, so it follows Dynamic Type.
- Exceptions:
  - screens with `.searchable` and inline-title screens keep `navigationTitle`, because the custom title squeezes the search field on iOS 27 and does not apply to inline mode;
  - the small title, after scrolling, stays in the system font;
  - the small text of the posters (source, credit, labels, address) stays in fixed-size SF Pro, without rounded design.

## Consequences

- **What improves:** the emphasis becomes clear, because only what matters changes font, and the body gets more readable.
- **Weight:** the app gains a font of about 400 KB.
- **Obligation:** the OFL license ships in the bundle.
- **On iOS 27:** the navigation bar ignores `UINavigationBar.appearance()` and `UINavigationBarAppearance` on the large title; `ToolbarItem(placement: .title)` duplicates the title and must not be used.
- **Constitution:** rule 5 changes in this same commit.
- **App Store media:** the captures assembled in `docs/app-store/media/source/style.css` need to swap SF Pro Rounded for Bricolage in the titles before submission.
- **Workspace:** the `byescaleira-sdd` skill rule changes in `byescaleira-workspace`, on the branch `feature/bricolage-emphasis-font`.

## Alternatives considered

- **Keep SF Pro Rounded:** it does not tell emphasis from reading, and Rafael wanted another voice for emphasis.
- **Bricolage across the whole app, body included:** the font is a display face and tires the eye in long text.
- **Change the bar font through `UINavigationBarAppearance`:** it does not work on SwiftUI's large title on iOS 27.

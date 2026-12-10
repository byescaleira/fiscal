# 0026. A shader effect never carries data

- **Status:** Accepted
- **Date:** 2026-11-05
- **Change:** [FSC-023](../../spdd/prompt/FSC-023-202611052151-[Feat]-plenary-and-holographic-card.md)

## Context

The user asked to explore Metal further. The research of 2026-11-05 ([report](../research/2026-11-05-swiftui-shaders.md)) and four prototypes on the iPhone showed three things. `ImageRenderer` carries the shader into the exported image. A shader does not pass over a UIKit view, such as the Lottie animated portrait, which becomes the 🚫 symbol. And no source measured the GPU and battery cost of SwiftUI shaders. The user chose the plenary in dots, the like ripple and the holographic politician card, like a collectible card.

## Decision

1. **Data is drawn in Canvas or in SwiftUI shapes, never in a shader.** The plenary uses `Canvas`, with one dot per member of parliament. The color, order and size of each dot come only from the vote.
2. **Shader only for decorative effect, and the same for everyone.** Holographic and ripple have the same parameters for every politician, party, side and result. No effect varies with data, and no "rarity" is given by office, result or popularity.
3. **The effect stays outside the content.** The effect enters as a background layer or on top, never wrapping text, a number or an animated portrait.
4. **One degradation rule.** With Reduce Motion or the kit's light mode (`LiteMode.reducesMotion`: Low Power, a hot device or the person's choice), the effect stays still and the motion sensor does not turn on. VoiceOver reads the numbers either way.
5. **The shader only runs when needed.** With `isEnabled` off outside the animation, the sensor on only while the screen is in view and the shader compiled before first use.
6. **The generic piece goes to the kit.** Holographic, ripple and tilt reading live in a `ByescaleiraEffects` module of `byescaleira-kit`, with its own canvas there. The plenary belongs to Fiscal and stays in `FiscalDesignSystem`.

7. **Exception for the like confetti** (2026-11-06, user's decision): the like heart confetti ([FSC-024](../../spdd/prompt/FSC-024-202611061418-[Feat]-feed-like-with-ripple.md)) uses the party colors of the card's person, and red when there is no party. The mechanics, quantity, timing and drawing are the same for every item; only the color follows the party, as the card background already does. There is no different confetti by office, result or popularity.

## Consequences

- A new effect goes through the six rules above before entering the canvas.
- The app gains a `.metal` file through the kit dependency. Fiscal itself has no shader.
- Cards with an animated portrait only receive a layered effect, never a `layerEffect` around them.
- Battery and frames per second are measured on the iPhone before taking an effect to another screen.

## Alternatives considered

- **Plenary in a shader:** gives the same drawing, but the color resolved in the shader may come out different from the view (FB21877364), and the gain was not measured.
- **Holographic that changes with the politician:** looks like a "rarer" card for some and becomes a value judgment. It stays forbidden.
- **Shaders in Fiscal:** faster today, but the workspace rule sends the generic piece to the kit.
- **Paper on the posters:** works on export, but the user did not choose it.

# 0027. Liking is private and stays only on the device

- **Status:** Accepted (2026-11-06)
- **Date:** 2026-11-06
- **Change:** [FSC-024](../../spdd/prompt/FSC-024-202611061418-[Feat]-feed-like-with-ripple.md)

## Context

The user asked for the like with the ripple chosen in FSC-023. Liking a vote, a proposal or an expense can be read as political opinion, which is sensitive data under the LGPD (Art. 5, II, and Art. 11). "My support" already stays only on the device for the same reason ([ADR 0021](0021-end-of-lens-support-on-device.md)). Fiscal shows facts, and a like count on a vote would be read as public approval. On 2026-11-06, the user chose the private like, with no count, only on the device and with the "Likes" list in the Feed.

## Decision

1. **The like is a private mark.** The app never shows how many people liked, and no like count exists outside the device.
2. **Likes stay in `Device.store`,** without CloudKit and outside the backup, like support. `FiscalSchemaV5` adds the entity in a lightweight migration.
3. **Likes never leave the device for:**
   - a server;
   - telemetry;
   - a notification;
   - Spotlight;
   - a widget;
   - Siri;
   - a share poster.

   They only leave in the data export the person asks for.
4. **Liking changes nothing in the app.** It does not change the order, the filter, the highlight, the suggestions or what Fiscal shows another person.
5. **Confetti in place of the ripple.** After seeing it on the iPhone, on 2026-11-06, the user swapped the strip with the ripple for a heart that bursts into heart confetti, in the card's party colors or in red, through the kit 0.12.0 `View.likeBurst(trigger:colors:)` ([FSC-024](../../spdd/prompt/FSC-024-202611061418-[Feat]-feed-like-with-ripple.md), Approach 17; [ADR 0026](0026-shader-effects-never-carry-data.md), rule 7).

## Consequences

- The like does not appear on the person's other devices and disappears when changing iPhone without exporting.
- The App Store privacy label does not change.
- A public count in the future needs a new ADR, a server and a security review.

## Alternatives considered

- **Public count:** needs a server, an identifier, fraud protection and moderation, and keeps political opinion off the device.
- **Private iCloud, like following:** would give the like on all devices, but takes political opinion off the device.
- **"Save" in place of "Like":** removes the tone of approval, but is not what the user asked for.

# 0021. The end of the Lens: support only on the device, with no effect on screen order

- **Status:** Accepted (2026-11-01)
- **Date:** 2026-11-01
- **Change:** [FSC-012](../../spdd/prompt/FSC-012-202611012040-[Feat]-end-of-lens-my-support.md)
- **Supersedes:** the Lens part of [ADR 0004](0004-lens-on-device-store.md) and the passage about it in ADR 0014

## Context

The Lens gathered who the person supports, the themes, the screen order, the art, the palette and a first-time setup. The user decided to end it: the concept no longer makes sense in the app. Support is still useful as a way to keep up, and it is still sensitive data under the LGPD (Art. 5, II, and Art. 11).

## Decision

1. The Lens ceases to exist. Support becomes an optional choice of up to 5 people and up to 5 causes, shown only on the "My support" page.
2. Support does not change the order, the filter or the highlight of any other screen. The only other screen that uses it is the vote screen, in "How the people you support voted", which shows fact.
3. A cause is a subject, not a position. The app never says that someone voted for or against a cause, does not compute alignment and does not compare supported people.
4. People and causes stay in `Device.store`, without CloudKit and outside the backup. They never go to a server, telemetry, a notification, Spotlight, a widget, Siri or a poster. They only leave in the export the person asks for. Supporting does not follow: followed people go to iCloud and Spotlight, so following is a separate choice, with the "Also follow" switch in the editor, off by default and with the notice.
5. `FiscalSchemaV4` is lightweight: it adds `SupportEntity` and keeps `LensEntity`. On first read, `FiscalStore` copies supported people and themes and deletes the old row. `LensEntity` leaves the schema in a future version.
6. The app opens with no setup. The accent color and the icon stay only in Appearance.

## Consequences

- The first experience gets shorter, and no political question appears on opening.
- The app is the same for everyone outside that page, which reinforces neutrality.
- Whoever wanted to see first what matters to them loses the personalized order; the Feed and followed people cover keeping up.
- The chosen palette and art disappear; testers go back to the current accent color.
- `LensEntity` stays in the schema until a future version.

## Alternatives considered

- **Custom stage in `FiscalMigrationPlan`:** copies during migration, but brings risk in a container that also has CloudKit, with no gain for an app that has not yet reached the store.
- **Keep support ordering the screens:** preserves part of the Lens and keeps the problem the user wants to remove.
- **Store in private iCloud:** would give support on all devices, but political opinion would leave the device, against the brief.

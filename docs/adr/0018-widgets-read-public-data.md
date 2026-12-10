# 0018. Widgets read the public data directly, with no snapshot written by the app

- **Status:** Proposed
- **Date:** 2026-10-29
- **Change:** [`align-workspace`](../changes/archive/2026-10-29-align-workspace/proposal.md)

## Context

The `byescaleira-sdd` skill pattern (`platform-integrations.md`) tells the widget to read only a snapshot (`WidgetSnapshot`) that the app writes to the App Group; without a snapshot, the widget asks to open the app. This exists because in the other apps the widget shows the person's data, kept in the app's database.

In Fiscal, the Votes, Highlight of the moment and Your representatives widgets show only public data: the same static CDN files that the app downloads ([ADR 0002](0002-static-first-server.md), [ADR 0007](0007-pages-cdn-phased-ingest.md)). Today each timeline provider builds a `WidgetFeed` on top of `PublicDataClient.fromBundle()` and fetches the files on the spot, on the `WidgetSchedule` schedule (hourly for sessions, every 30 minutes for the highlight, every 12 hours for representatives). From the App Group the widget reads only the chosen state (`HomePlace`) and the portraits already downloaded (`PortraitShelf`). No widget opens SwiftData.

## Decision

1. The Fiscal widgets fetch the public data directly from the CDN through `WidgetFeed`, with no snapshot written by the app.
2. What comes from the App Group is only what the person chose or what was already downloaded: the state (`HomePlace`, `UserDefaults` of the `group.com.byescaleira` suite) and the portraits (`PortraitShelf`). Nothing from the app's database.
3. The widgets never open SwiftData or CloudKit, and never read the person's data beyond the state.
4. The response stays in the HTTP cache of `PublicDataClient` (`URLCache`, with `ETag`) inside the widget process; without a network, the state becomes `WidgetState.unavailable(offline: true)` and the widget says so and tries again at the next `WidgetSchedule` time.
5. The vote-count Live Activity keeps receiving the numbers by push, fetching nothing.
6. Exception for the "Who I follow" widget ([FSC-009](../../spdd/prompt/FSC-009-202610312200-[Feat]-following-tab-and-follow-everywhere.md)): it reads `fiscal/following.json`, a snapshot that the app writes to the `group.com.byescaleira` App Group with up to 6 followed people (name, office, party, state and the latest public news item of each). The App Group is shared by all byescaleira apps, but only the Fiscal widget reads this file; the app rewrites it on every load of the Following tab and removes the person the moment they are no longer followed (through the app, Siri or Shortcuts).
7. The Following tab fetches from the CDN the public files of each followed person (votes, expenses and fact-checks). The CDN sees the device IP and the set of people requested, as with any profile opened in the app; Fiscal keeps none of this on its own server.

## Consequences

- The widget stays correct even if the app has not been opened for days: last night's vote shows up in the morning without depending on the app in the background.
- The app does not need to write a snapshot on every load or keep a versioned snapshot format.
- Each widget makes its own request: more CDN hits (absorbed by the static cache, with no per-hit cost on the server) and the WidgetKit refresh budget becomes the limit.
- The two processes may show numbers from different times for a few minutes; the source line with the file time ("TSE file from …", "updated …") makes this clear.
- With no network and no cache, the widget shows the offline state instead of the app's last snapshot.
- Anyone who follows someone leaves in the shared App Group the list of up to 6 followed people; any byescaleira app with the same App Group could read the file, although only the Fiscal widget reads it.
- The plugin audit and `.byescaleira-sdd.json` need to accept this exception to the `WidgetSnapshot` pattern, citing this ADR.

## Alternatives considered

- **`WidgetSnapshot` written by the app to the App Group (the skill pattern):** the widget would stay frozen until the next app launch or background task, which does not work for votes and highlights that change during the day, and would duplicate, in its own format, data that is already public and versioned on the CDN.
- **App snapshot refreshed by the widget:** two write paths for the same data and version conflicts between app and extension, with no gain for users.
- **Shared cache in the App Group:** keeping the CDN responses in an App Group directory would have app and widget read the same file, but it needs write coordination between processes; it stays for later, if the WidgetKit refresh budget or data usage show a need.

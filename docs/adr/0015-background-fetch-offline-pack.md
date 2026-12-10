# 0015. Background `fetch` mode for the offline pack

- **Status:** Accepted (2026-10-29)
- **Date:** 2026-10-29
- **Change:** [`align-workspace`](../changes/archive/2026-10-29-align-workspace/proposal.md)

## Context

Without a network, Fiscal shows an offline pack with the minimum for recent lookups (README, "Always up"). The pack is only useful if it is fresh when the network goes away, and updating it only with the app open leaves days-old data for whoever opens it rarely. `Info.plist` already declares `UIBackgroundModes › fetch` and `BGTaskSchedulerPermittedIdentifiers › com.byescaleira.fiscal.offline-refresh`, and Apple's review asks why the app runs in the background.

## Decision

- Use the `fetch` mode with a single `BGAppRefreshTask`, `com.byescaleira.fiscal.offline-refresh`, only for the offline pack (`OfflineDataCenter`, `OfflinePackCoordinator`).
- On open, update the pack if the last update is more than 600 s old; in the background, ask for the next run at least 4 h from now (`earliestBeginDate`) and let the system decide when.
- The pack carries the base files (meta, indexes of people and places, Hoje, agenda, highlights, recent votes and vote count), the home state and city and up to 40 people (followed ones and up to 12 representatives; never the ones supported in the Lens), on a budget of 12 MiB, in `Application Support/OfflinePack`, outside the backup. An equal release (`v2/release.json`) reuses the stored files.
- Nothing else runs in this mode: no processing, no upload, no notification.

## Consequences

- The review notes explain the `fetch` mode (offline pack) and `remote-notification` (iCloud sync), and the script in [validation.md](../validation.md) tests `BGAppRefresh` on the device.
- The pack's requests are anonymous `GET`s of public files on the CDN. The CDN sees the IP and the paths (followed profiles, representatives, region), as in any profile opening, and never the people supported in the Lens: they were left out of the request in the `align-workspace` security review, so the privacy policy holds in the background too.
- The system may postpone or not run the task (low battery, Low Power Mode, a little-used app); opening the app stays the guaranteed path.
- The mandatory update also applies here: with the app blocked, the task downloads nothing (`align-workspace` change, step A.12).

## Alternatives considered

- **Update only on open:** simpler, but the pack ages precisely for whoever needs it without a network.
- **Silent push from the server to trigger the update:** requires storing every device's token on the server and contradicts the static server ([ADR 0002](0002-static-first-server.md)).
- **`BGProcessingTask`:** meant for long work with the device charging; the pack is small and fits in `BGAppRefresh`.

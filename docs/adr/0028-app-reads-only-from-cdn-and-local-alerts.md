# 0028. The app only reads the CDN, and the highlight alerts are local

- **Status:** Accepted
- **Date:** 2026-11-05
- **Change:** [FSC-020](../../spdd/prompt/FSC-020-202611042045-[Feat]-app-reads-only-from-cdn-and-local-alerts.md)

## Context

The highlight went out by push from the VPS, with a code per device kept on the server. The estimate of 2026-11-03 in the backlog says that 50 million devices would take days to receive one send, and the list does not fit on the VPS. The user asked to trigger on the iPhone, once a day, with one time for the Live Activity and another for a notification. Then he asked to remove every direct call from the app to the VPS, which now only feeds the CDN, because the next election is still far off.

Measured on 2026-11-04: iOS accepts scheduling an Activity with the app in the foreground, refuses it in the background (`visibility`) and refused after 5 scheduled on the iPhone (`targetMaximumExceeded`). Updating a pending one had no effect. In the simulator, it appeared up to about 40 s from the time, with the app closed and the screen locked. None of this measures real use, because the app has not shipped yet.

## Decision

1. On each launch, the app reads the highlights from the CDN and schedules only the next time for the Activity and for the notification. Each one goes out at the time the device learns from the app's launch habit, kept only on the device; with 08:00 and 19:00, on the device clock, only with no history. A fixed per-device delay of up to 10 minutes is added. The user chose the habit on 2026-11-05 ("By the person's habit"), and no text in the app mentions the time.
2. The Activity carries the highest-weight highlight that is still valid at its time. The notification carries the next one; with a single highlight, no notification goes out. With Activities off, the notification carries the first.
3. The notification has its own switch, off by default, and the iOS prompt only appears when the person turns it on. This ends the rule "only through Live Activities, never through an ordinary notification" of `FSC-007`, for this notification only.
4. Opening the app no longer starts the Activity right away.
5. The app only knows `FiscalDataURL`. The fallback read on the VPS, the registration, App Attest and the race Activity leave the app; the vote count stays on the screens, through the CDN. The race Activity returns through git when the next election gets close.
6. The choice only uses weight, date and what has already appeared on the device; nothing about who the person follows or supports.
7. The VPS only feeds the CDN: the load, the TSE reading with no public route and the publishing to Pages stay. APNs, App Attest, the routes and the registration files leave.
8. With no device code on the server, the proposed store label is "Data Not Collected", in place of [ADR 0017](0017-app-store-privacy-label.md).
9. The app keeps `aps-environment` and `remote-notification` only for the silent notices of iCloud sync ([ADR 0015](0015-background-fetch-offline-pack.md)), by the user's decision on 2026-11-07. The notice is Apple's, through CloudKit, and no token goes to a Fiscal server. Without them, what the person follows would only reach the other devices when the app was opened on each one.

## Consequences

- The VPS stops receiving the app, and no device code stays on the server.
- If the CDN goes down, there is no fallback: the app uses the cache and the offline pack, and then shows the error.
- Until the next election, the vote count does not appear on the lock screen.
- Whoever does not open the app stops receiving from the next time with no plan.
- The Activity stays frozen since the last launch, and the content can be up to a day old.
- There is no longer an urgent highlight alert with the app closed.
- Taps on the alerts may reach the CDN together; the delay reduces this peak, in an estimate with no measurement.

## Alternatives considered

- **Keep the VPS as a fallback for reading:** it is what the user asked to remove, and it would not withstand all the traffic if the CDN went down (estimate).
- **Keep the push with one send every 8 hours:** still depends on a code per device and a list that does not scale.
- **Apple broadcast channel:** the channel updates an Activity that has already started, but starting it still requires a code per device.
- **Schedule several days:** the content ages, and the measured limit is 5.
- **Notification as a question on first launch:** reaches more people, but arrives before the person knows the app. The user chose only when turning on the switch.

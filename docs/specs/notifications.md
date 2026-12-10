# Alerts (historical)

Frozen on 2026-10-29; the current truth is in [`spdd/prompt/FSC-007-202610291700-[Codify]-notifications.md`](../../spdd/prompt/FSC-007-202610291700-[Codify]-notifications.md).

Fiscal alerts the person only through Live Activities: the result of a race they follow and the highlight of the moment with the greatest weight. There is no ordinary notification or notification permission request. Alerts are rare and the same for everyone: the server does not know who the person is or whom they support. What is left to do is in [backlog.md](../backlog.md).

## Principles

- **Rare.** Only when the data calls for it: the end of a followed race or a highlight with weight 85 or more from the last day, never a daily routine.
- **Same for everyone.** The highlight is the same for any person; the Lens never chooses or changes the alert.
- **Only an anonymous code leaves the device.** The registration carries Apple's push token and the environment, protected by App Attest; nothing about the Lens, the place or the followed people.
- **Turning it off is easy.** The highlight is turned off in Ajustes; the race, by unfollowing it.

## Where it lives

| Target | What lives in it |
| --- | --- |
| `FiscalDomain` | `HighlightAlertRule` (minimum weight, window, ids already shown, preference), `HighlightActivityAttributes`, `VoteBoard` (links) |
| `FeatureLiveResults` | `HighlightActivities` (push-to-start token, local start, one at a time), `HighlightAlertCenter` (registration and removal), `RaceActivities` |
| `FeatureSettings` | "Destaques de maior peso na tela de bloqueio" switch in Seus dados e privacidade (iOS only) |
| `AppShell` | `SystemIntegrations` (activates the center on open and on return to the foreground) |
| `Fiscal/FiscalWidgets` | `HighlightLiveActivity`, `RaceLiveActivity` |
| `server/` (`internal/highlightalert`, `internal/apns`, `internal/store`) | `highlights.json` watcher, registrations and APNs sending |

## Mechanics and rules

### Highlight of the moment

- Eligible: weight 85 or more and up to 24 h after the end of the item's day, in Brasília time. The app may receive another rule through the published `method.alertRule`.
- The server checks `PUBLIC_DIR/published/highlights.json` every 1 min and picks at most one item at a time; each item goes out only once (the sent ones stay for 14 days). The app remembers the last 60 ids shown.
- Sending: push-to-start of the highlight's Live Activity, title "Destaque do momento", body of up to 140 characters, payload of up to 4,000 bytes; one push per token, with 8 sends in parallel. There is no daily limit beyond the rule.
- The app also starts the Activity locally when it finds an eligible highlight; only one runs at a time and never the same item twice. The Activity lasts 8 h.
- Tapping opens `fiscal://person/{slug}` for an action, `fiscal://vote/{id}` for a vote and Hoje otherwise.
- The server only turns the routes on with `HIGHLIGHT_ALERTS=1` (default); with 0, they answer 404.

### Preference

- "Destaques de maior peso na tela de bloqueio", in Ajustes › Seus dados e privacidade, with the text "Só peso 85 ou mais, do último dia. O Fiscal envia só um código anônimo da Apple." It comes **on** and depends on Live Activities being allowed on the device.
- Turning it off ends the running Activity and removes the token from the server.

### Highlight registration

- `POST` and `DELETE /api/v1/highlight-activities` with the token and the environment, under App Attest ([live-results.md](live-results.md#app-attest)).
- The server stores token, environment and date in `highlight-registrations.json`, without IP; it is valid for 30 days and renews at each registration. At most 200,000 records and 100 per origin.

### Race result

- The person follows the race in Apuração; the server sends the updates and the end with the "Resultado" alert ([live-results.md](live-results.md#live-activity)). Tapping the Activity opens the app on Hoje (`fiscal://home`, which the app treats as Hoje; see the [backlog](../backlog.md)).

### What does not exist

- Ordinary notification, `UNUserNotificationCenter` and notification permission request.
- APNs broadcast channel; sending is by token.
- Alert by topic or by followed person.

## Build

1. **Domain:** `RaceActivityPlanTests` in `FiscalDomainTests` for the race Activity. The highlight rule (`HighlightAlertRule`) and `HighlightAlertCenter` do not have tests yet ([backlog](../backlog.md)).
2. **Feature:** `LiveResultsModelTests`; `SettingsModelTests` for Ajustes.
3. **Server:** `internal/highlightalert`, `internal/apns`, `internal/store` and `internal/httpapi`, with `go test ./...`.
4. **Texts:** pt-BR in the app, in the widgets and in the push body.

## What is left to you

- The APNs key on the VPS and the `fiscal-api` deploy ([runbook](../server-runbook.md)).
- The privacy label with the stored tokens ([ADR 0017](../adr/0017-app-store-privacy-label.md)).

## History

| Date | Change or ADR |
| --- | --- |
| 2026-10-29 | [0017](../adr/0017-app-store-privacy-label.md) |
| 2026-10-29 | [`app-1.0`](../changes/archive/2026-10-29-app-1.0/proposal.md), with the [weight](../changes/archive/2026-10-29-app-1.0/weight.md) rule |
| 2026-10-25 | [`live-results`](../changes/archive/2026-10-29-live-results/proposal.md) |

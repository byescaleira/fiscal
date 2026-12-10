# Validation

How to verify Fiscal before a release, from the automatic checks to what depends on devices, the server and real data. The path to the store is in [app-store/README.md](app-store/README.md); the mandatory update, in [force-update.md](force-update.md). The app is free ([ADR 0011](adr/0011-free-app-noncommercial-license.md)): there are no purchases to validate. The launch is iOS only (iPhone and iPad) and pt-BR only ([ADR 0003](adr/0003-portuguese-only.md)).

## Automatic

Run before each commit; Xcode Cloud repeats the build and the tests.

```sh
scripts/verify.sh --quick
scripts/verify.sh --full
scripts/ui-test.sh
```

- `--quick`: platform build, tests of the affected targets, web bridge and cipher and, if `server/` changed, `go build`, `go vet` and `go test` with the Go version from `server/go.mod`.
- `--full`: `scripts/lint.sh` (formatting and strict SwiftLint, with the `emphasis_font` rule), build of the three platforms, the whole suite, web, admin, Go server, `python3 -I scripts/art.py check` (art licenses on Commons, needs network) and `scripts/audit.sh`.
- Zero warnings on iOS, macOS, visionOS and in the package tests.
- `scripts/test.sh` picks an available iPhone on its own (preferably one already booted, on the newest runtime); for the sim-monitor simulator, `FISCAL_TEST_DESTINATION="platform=iOS Simulator,id=<udid>"` after `scripts/simulator.sh acquire`, and `release` at the end.
- `scripts/ui-test.sh` checks the layout on large screens (iPad).
- `scripts/audit.sh` only runs when the package has the `FiscalAudit` target.
- Tests that depend on the system language model fail on the simulator; run them on the device and do not count them as a regression.

## Before distributing

Manual checklist for each candidate build. Check each item on the build that goes to review and write down the build number.

Build: `____` · Date: `__/__/____`

### Devices

- [ ] Physical iPhone with the TestFlight build (Release, CloudKit production environment).
- [ ] Physical iPad or iPad simulator, with the same build.
- [ ] Second device with the same iCloud account, for the followed people and the investigations.
- [ ] Real captures of each size sent ([app-store/media/README.md](app-store/media/README.md)).

### Vote count

The race Live Activity and the follow button are out until the next election ([ADR 0028](adr/0028-app-reads-only-from-cdn-and-local-alerts.md)). The vote count stays on the screens, read from `v2/races.json` on the CDN.

- [ ] In Debug, `-FiscalLiveScenario close`, `decided` and `waiting`: the numbers show as before, with no follow button.
- [ ] Offline: the screen uses the `races.json` from the offline package or shows "Sem conexão. Mostrando os últimos números recebidos."
- [ ] On election day, with `fiscal-pages.timer` on ([runbook](server-runbook.md)): the screen follows `v2/races.json`, with the time of the TSE file. The server's `SIMULATE=1` mode publishes nothing, so it does not show in the app.

### Politician page and single-item cards

- [ ] Deputy, senator, governor, mayor and city councillor, including anyone who left office: only the chapters with data, no dash, with the sentence about what the source does not publish.
- [ ] Scroll: the header appears when the top leaves, the portrait makes one gesture per chapter and stays still with Reduce Motion and low power.
- [ ] Share a receipt, a month, a vote and a proposal; a receipt without a CNPJ has no button.
- [ ] A card that opens another screen shows the little arrow; in the Feed, the person opens the profile, and the rest opens the content.

### Lock screen highlight and notification

Both alerts are scheduled on the device itself, with no server ([FSC-020](../spdd/prompt/FSC-020-202611042045-[Feat]-app-reads-only-from-cdn-and-local-alerts.md)). The last run on the iPhone is in [evidence/FSC-020/qa.md](evidence/FSC-020/qa.md).

- [ ] Fresh install: "Destaques de maior peso na tela de bloqueio" on and "Notificação de destaque" off (Ajustes › Geral › Notificações); the iOS notifications prompt does not appear on opening or on navigating.
- [ ] DEBUG build launched with `-FiscalAlertTestSeconds` (test times ahead) and `-fiscal.highlightAlerts.shown "()"`, with the app closed and the screen locked: the highlight Activity appears with the little figure, the Feed title and the subtitle, plays the default sound and stays on the screen.
- [ ] Turn on "Notificação de destaque": the iOS prompt appears only at that moment. Accept: the notification arrives after the Activity, silent, with the next highlight. Decline: the switch goes back, "As notificações do Fiscal estão desligadas nos Ajustes." appears and the button opens Settings.
- [ ] Tap the Activity and the notification, with the app closed and open: it opens the right profile, vote or Feed.
- [ ] Turn off each switch: the pending Activity or the scheduled notification goes away.
- [ ] No Settings or method text mentions a time.
- [ ] Live Activities off in the iOS Settings: the notification, if on, carries the first highlight.

### Public data and offline package

- [ ] First open with network: Feed, Votações, Dinheiro, Região and Fiscalizar load from the CDN (`dados.fiscal.byescaleira.com`), with source and date in each block.
- [ ] With the VPS access log open (read only, with the user's ok): opening Feed, Região, Pessoa, Votações, Apuração and Ajustes generates no request with the `Fiscal/` agent.
- [ ] Ajustes › Seus dados e privacidade › Dados offline shows the downloaded package and its size.
- [ ] Airplane mode and reopen: the Feed, the home city, the followed people and the supported people open from the package; the rest shows "Isso não está salvo para uso offline."
- [ ] `BGAppRefresh`: with the app in the background, force the `com.byescaleira.fiscal.offline-refresh` task through the debugger (`e -l objc -- (void)[[BGTaskScheduler sharedScheduler] _simulateLaunchForTaskWithIdentifier:@"com.byescaleira.fiscal.offline-refresh"]`) and check the package's new date.

### Scroll bar and new screens

- [ ] Vote, race, receipts and politician: when scrolling, the bar appears without the content jumping, and goes away on returning to the top; pull to refresh keeps working.
- [ ] With Reduce Motion, the bar appears without sliding, and the shortcuts jump without animating.
- [ ] Votações on a day with a session and on a day without one: the row says "Em sessão" or the next date, and the agenda of a past date does not appear.
- [ ] The Seguindo filter, the "Quem eu sigo" widget and Siri open the screen of who you follow; following and unfollowing there change the Feed.
- [ ] Mac, iPad and open Duo: the column stays readable, and what is opened goes to the other side.

### Portraits and cards

- [ ] Whoever takes office in 2027 appears drawn, even with another party in the data: check Eduardo Riedel and run `python3 -I scripts/portrait-check.py --published` after each load.
- [ ] In light mode, the scoreboard, "Na sua região agora", the investigation conclusion and compare have no black background; in dark, they stay as before.
- [ ] The politician card and the other colored cards look the same in both modes.
- [ ] The Appearance and Increase Contrast settings apply to these four cards.

### My support and privacy

- [ ] A fresh install opens straight in, with no setup and no political question.
- [ ] The support does not appear in iCloud on the second device and does not come back after restoring a backup.
- [ ] "Apagar meu apoio" deletes people and causes and keeps who the person follows.
- [ ] No card, notification, Live Activity or Spotlight result shows who the person supports.
- [ ] Exporting data generates the JSON with the support and the followed people.

### On-device explanations

- [ ] Device with Apple Intelligence: the explanation appears with the badge "Explicação gerada pela Apple Intelligence no seu iPhone · pode errar; vale o texto oficial".
- [ ] Device without Apple Intelligence (or with it off): the fixed text stays, with no badge and no error.
- [ ] Airplane mode: the explanation continues (it runs on the device).

### Interface by platform

- [ ] iPhone portrait and landscape on all tabs, on the profile, on Apuração, on "Meu apoio" and on share.
- [ ] iPad: sidebar, inspector, Split View and Stage Manager; rotation with a sheet open.
- [ ] Light and dark theme, each palette and accent color; white or black background on all screens.
- [ ] pt-BR texts with no clipping, with long politician, party and city names (`-FiscalDataScenario longNames`).
- [ ] Empty and error states with a message and a way out (`-FiscalDataScenario empty`, `offline`, `unavailable`).

### Accessibility

Checklist from the `byescaleira-sdd` skill (`accessibility.md`, section 7), adapted to Fiscal:

- [ ] Text size at AX3 and at xSmall: nothing clipped, values shrink, rows stack, grids change columns, guides fit (at AX3, they open at full height and scroll down to the buttons).
- [ ] VoiceOver on each screen: one focus per row or card, nothing decorative read, icon buttons named, selection announced, charts and bars with a summary; all visible text is also reachable (nothing hidden inside a single button).
- [ ] Reduce Motion on: nothing moves on its own, Lottie and portraits still, transitions swapped for a fade.
- [ ] Dark mode with the dark palette and with the light palette: chips, selections and previews legible; increased contrast and Differentiate Without Color: the state does not depend on color alone (label next to the comparison badge).
- [ ] Voice Control and Full Keyboard Access: targets of at least 44 pt, no action by gesture only (swipe has an equivalent in the `contextMenu`).
- [ ] iPad in two columns: choosing another item in the list announces the reading column (the inspector announces the content change).

### On-device integrations

- [ ] App Shortcuts in pt-BR in Siri and in the Shortcuts app: "Como meu deputado votou no Fiscal", "Abrir o perfil de … no Fiscal", "Ver a apuração no Fiscal".
- [ ] Widgets for representatives, the vote and the highlight, in each size, with real data, tapping to open the right screen.
- [ ] Spotlight: searching for a politician opens the profile.
- [ ] `fiscal://` links from the [architecture](architecture.md#links) and the site's universal link `/link`.

### Mandatory update

Details in [force-update.md](force-update.md#how-to-test).

- [ ] An `AppRelease` policy with the minimum above the installed build blocks the app on open.
- [ ] Airplane mode and reopen: it stays blocked (the cache holds).
- [ ] **Exportar dados** works on the block screen; **Atualizar** opens the app page on the App Store.
- [ ] Lower the minimum in the admin and return to the foreground after 1 minute: the block goes away.
- [ ] Only the recommended one above: the notice appears just once for that version.
- [ ] The final policy in Production leaves the review build in `current`.

On the simulator the app uses the local database with CloudKit off; on devices, the `iCloud.fiscal` container and the App Group need the capabilities and the signing. The app uses no push and no App Attest.

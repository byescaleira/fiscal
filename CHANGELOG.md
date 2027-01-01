# Changelog

All notable changes to Fiscal. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses [semantic versioning](https://semver.org/): the app's `MARKETING_VERSION` (the same in every target) is the version in this file, and each version sent to the App Store gets the tag `vX.Y.Z`.

Screen and label names stay as the app shows them, in Brazilian Portuguese, with an English gloss the first time they appear.

## [Unreleased]

First version, 1.0.0.

### Added

- Public site and the universal links file ready for Cloudflare Pages, in the `fiscal-site` project: a 404 page, a build with a test (`scripts/site-build.mjs`) and publishing with a plan and `--apply` (`scripts/site-publish.sh`). Publishing and the DNS switch of `fiscal.byescaleira.com` come after the FSC-020 deploy, with the user's ok ([ADR 0030](docs/adr/0030-site-on-cloudflare-pages.md)).
- Feed, Votações (Votes), Dinheiro (Money), Região (Region) and Fiscalizar (Search) with official data from the Chamber of Deputies, the Senate, the TSE (Superior Electoral Court), the Portal da Transparência and the municipalities.
- Live election count, with the TSE numbers.
- Meu apoio (My support): a private page with the people and the causes you choose, in a timeline by date, facts only, stored only on the device and erasable. The rest of the app is the same for everyone.
- Share cards with freely licensed Brazilian art, and what circulated about each politician according to Projeto Comprova.
- Widgets, Siri shortcuts and Spotlight search.
- An icon of the Amazon at dawn seen from above, with alternate icons for themes, fauna and parties. The main icons and the themes show places in Brazil seen from above, each theme named after its place: Cataratas do Iguaçu, Jalapão, Pantanal, Ipês em flor, Chapada dos Veadeiros, Fernando de Noronha, Pão de Açúcar and Lençóis Maranhenses ([FSC-022](spdd/prompt/FSC-022-202611051909-[Feat]-icons-aerial-brazil-landscapes.md)).
- Runs on iOS, iPadOS, macOS and visionOS 26 and later, with what belongs to 27 when the device has it.
- Colors with checked text contrast, opaque buttons and surfaces with Reduce Transparency, and progress bars read by VoiceOver.
- White background in light mode and black in dark mode on every screen, with the cards in system gray.
- Ajustes (Settings) with the iCloud sync switch, Notificações (Notifications) and Privacidade (Privacy) on their own pages, and the full Desenvolvedor (Developer) section in development builds.
- Filters for receipts and for the Região list of representatives in the toolbar, with the scope written under the title.
- Monthly spending chart on the profile with the average and each month's value on tap.
- Site in Portuguese only, with what the app really does, the Bricolage typeface and the real list of what leaves the device.
- On a foldable iPhone half open, every tab keeps the list on one side of the fold and what opens from it on the other (upright, side by side; lying flat, the detail on top), with an empty state per tab ([FSC-008](spdd/prompt/FSC-008-202610311530-[Feat]-shell-fold-mac-vision-developer.md)).
- On the Mac, a source list with Acompanhar (Follow), Congresso (Congress) and Explorar (Explore), a Go menu with ⌘1 to ⌘5, receipts, votes and representatives in sortable tables, and cards in `GroupBox`.
- On visionOS, the route opened beside becomes a neighboring window.
- Desenvolvedor page with three-state flags, an event log without personal data, diagnostics and the screen measurement.
- Upload of the App Store screenshots through the App Store Connect API (`scripts/store-media.py`).
- Feed is the first tab and the app opens on it: what the people you follow did and what is relevant, by date only, with the filters Tudo (All), Seguindo (Following) and Relevante (Relevant) and the reason for each row. At the top, the live count and the Destaque do momento (Highlight of the moment). The list grows as you scroll, back to the 2023 data, and says where it ends ([FSC-013](spdd/prompt/FSC-013-202611012300-[Feat]-feed-first-tab-and-region.md)).
- The politician page became a scroll in chapters that depend on the office and on what exists (Como vota, O que propõe, Quanto gasta, De onde vem, O que circulou, Quem é: how they vote, what they propose, how much they spend, where they come from, what circulated, who they are), with a summary at the top, without dashes, and a sentence saying what the source does not publish. On scroll, a sticky header shows the little figure, which makes a neutral gesture per chapter, and the shortcuts ([FSC-014](spdd/prompt/FSC-014-202611020300-[Feat]-politician-page-and-share-an-item.md)).
- Quanto gasta opens on the most recent year with spending, switches years and leads to all the receipts. O que circulou shows the Projeto Comprova fact checks on the page, by date only.
- Share a receipt, a month, a person's vote or a bill. The receipt says how many it belongs to and the year's total, and a receipt from an individual (not a company) never becomes a card.
- Cards and rows that open another screen show the chevron on the right, and the main tap opens the content. In the Feed, the person opens their own profile.
- The Região tab keeps who you follow and up to eight suggestions among who represents your place, who governs and the party delegations ([FSC-009](spdd/prompt/FSC-009-202610312200-[Feat]-following-tab-and-follow-everywhere.md)).
- Follow and unfollow on any person row (a button next to the name and a context menu), on the profile and in the Mac tables.
- Siri and Shortcuts follow and unfollow a politician without opening the app, with the device unlocked, and "Quem eu sigo" (Who I follow) opens the Região tab.
- A screen of its own for bills and highlights: tapping "Destaque do momento", "Na sua região agora" (In your region now) and the bills on the profile opens the content, with the plain text, the official summary, the stage, the date and the source, and the author becomes a separate button.
- Every external link opens inside the app on iPhone, iPad and visionOS, and shows the arrow that warns it goes to the web.
- "Quem eu sigo" widget, with the latest news from up to six followed people, and the number of new items on the Feed tab.
- Share became a studio: the card is large at the top, with the styles Folha, Dados and Pôster in a carousel, and the controls in a separate panel: art, network and placement (Instagram, TikTok, Facebook, WhatsApp and others) and facts to show or hide, with an editable caption and the post button in the top bar.
- A 5 s animated video for Stories, Reels, TikTok and Status: backgrounds and blocks appear in sequence and the numbers roll up to the real value, with progress and cancel.
- Direct sharing to Instagram and Facebook Stories with the Meta App ID; TikTok through Photos, opening the app.
- Site links open the app on the content, through universal links, as soon as the new AASA is published.
- A dismissible invitation on the Região tab to share who you follow, with the new "Quem eu sigo" card.

- Plenary in the vote detail: one dot per seat (513 in the Chamber, 81 in the Senate), with yes on the left, no on the right, who did not vote in the middle, and the quorum line for constitutional amendments (PEC). The count animates once and stays still with Reduce Motion ([FSC-023](spdd/prompt/FSC-023-202611052151-[Feat]-plenary-and-holographic-card.md)).
- The politician card became a collectible card, the same for everyone: a metallic frame, the portrait in a holographic window with sparkles, and the card turning with the iPhone's tilt.
- Like in the Feed: a heart in the header of each item, next to the date, and in the highlight at the top, which bursts into heart confetti in the party colors, or in red, with a haptic tap. Likes are private, without a count, stay only on the device, out of iCloud and the backup, and appear in "Curtidas" (Likes), in the heart menu of the Feed bar ([FSC-024](spdd/prompt/FSC-024-202611061418-[Feat]-feed-like-with-ripple.md)).
- Highlight notification, in Ajustes › Notificações: off by default, it brings the next highlight by weight, without sound. The iOS prompt only appears when you turn the switch on ([FSC-020](spdd/prompt/FSC-020-202611042045-[Feat]-app-reads-only-from-cdn-and-local-alerts.md)).
- The highlight Live Activity shows the politician's little figure on the Lock Screen and in the expanded Dynamic Island.

### Changed

- The app reads the public data and the election count only from Cloudflare and no longer calls the Fiscal server. Without Cloudflare, it uses the stored copy and the offline pack.
- The highlight Live Activity is scheduled on the device itself, once a day, at a time the device learns from your use of the app. Opening the app no longer starts it right away. The history of app opens stays only on the device, out of iCloud, and never leaves it.
- Nothing leaves the device for the Fiscal server: the push token, App Attest and the registration are gone. The server only loads the sources, reads the TSE and publishes to Cloudflare.
- The agenda, the recent votes and today's summary now come only from Cloudflare, so the VPS is not on the path of every app open. This data can be up to about 10 minutes late.
- The highlight Live Activity now accepts weight 70, on the server and in the app. With the limit at 85, no highlight got in during the 30 days measured.
- The Feed became a continuous list, with dividers between items instead of cards. The highlight and the count at the top stay as cards.
- Projeto Comprova fact checks in the Feed show the publication's own image, whole and credited, fetched on the device.
- Everyone with drawn features always appears drawn, even when the party in the data changes; before, Eduardo Riedel and others fell back to the generic face ([FSC-016](spdd/prompt/FSC-016-202611021923-[Feat]-light-cards-and-portraits.md)).
- The vote scoreboard, "Na sua região agora", the investigation conclusion and the comparison no longer have a black background in light mode. In dark mode and on colored cards, nothing changes.
- The bar that appears on scroll now also applies to the vote detail (bill, scoreboard and shortcuts), the race detail (race and counted) and the receipts (name, year and total) ([FSC-015](spdd/prompt/FSC-015-202611021500-[Feat]-sticky-bar-votes-region-tabs.md)).
- The vote detail got shorter: the scoreboard in circles, what changes before the explanation, and the list of votes on a screen of its own, with search and filters. A symbolic vote says what the house recorded, without dashes.
- Votações starts with what was voted, with shorter rows. The next session sits in one row that opens the agenda, and an agenda from a past date does not appear.
- Região starts with the place. Who you follow, the suggestions and the share invitation moved to a screen of their own, opened by the Feed's Seguindo filter, by `fiscal://following`, by the "Quem eu sigo" widget and by Siri.
- New symbols on the tabs: two people on Feed, the pin with a circle on Região and the binoculars on Fiscalizar.

- On-screen scoreboards follow the device's text size; the fixed size stays in the widgets, the Live Activity and the cards.
- "Como medimos" (How we measure) and the confirmation to erase the offline data became short sheets.
- Every animation stops with Reduce Motion or with Low Power Mode (low battery or a hot device).
- Changes coming from iCloud reach the screen without reopening the app, and each data load ignores a late response.
- All share cards use the same block system end to end, without a portrait, with the party colors in the area the networks cover. The victory and investigation cards now use this system.
- The card does not show missing data: it also disappears from the caption and the options, a zero is never the main number, and without data or without a source there is no card.
- The card shows the colleagues' median instead of "Melhor" or "Pior que a média" (Better or Worse than average), which stays only on the profile.
- byescaleira-kit 0.7.2; the full verification runs the server with `-race` and `govulncheck`.

### Removed

- The Live Activity for the election count and the button to follow a race, until the next election. The count stays on the screens.

### Fixed

- Deputies' office allowance no longer shows as negative. The Chamber now writes the net value of most expenses with a minus sign, so the sign comes from the value of the document, and a canceled air ticket still lowers the total. A house whose year adds up to less than zero is not loaded, and the last good data stays.
- The data of the Chamber no longer stops on January 1. Until the Chamber publishes the files of the new year, that year stays out and the previous years keep updating. Votes already published in the new year stay.
- The allowance total of the Money screen now carries the year it belongs to. In January it showed the total of the previous year under the new one.
- Deputies' expenses no longer lose rows when the Chamber repeats the document number, as with a ticket and its cancellation.
- The weekly data check runs on a copy, alerts on the phone when it diverges, and only publishes what diverged with an explicit command.
- The same person as mayor and councillor in the same city no longer loses one of the offices.
- The same person no longer appears with two parties: governor, vice governor and sitting state deputy use the party of the most recent candidacy, and the history of each election stays as it was.
- Eliane Leal, Gustavo Rocha, Jessica Sales and Larissa got their own portrait.
- The data load alerts on the phone when it fails or when the data gets old, and the Docker cleanup no longer deletes the load images.
- The Mac app loads the data: the sandbox got outgoing network access.
- With the mandatory update, shortcuts, highlight alerts and background refresh also stop.
- Counts with the right plural, zero included.
- Development now follows SPDD (open-spdd): analyses and canvases in `spdd/`, one `[Codify]` canvas per capability, and the old specs and changes frozen as history ([ADR 0019](docs/adr/0019-spdd-process.md)).

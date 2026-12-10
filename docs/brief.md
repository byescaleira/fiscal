# Fiscal brief

- **Date:** 2026-10-25
- **State:** proposal for the user's approval
- **Base:** [Politicômetro research](research/2026-10-25-pesquisa-politicometro.md) and [mapped API](research/2026-10-25-api-politicometro.md)

## In one sentence

Fiscal shows what your representatives do with your vote, starting from what matters to you, with the same official facts for everyone.

## Problem

- Voters do not know what the elected official did after taking office. The information exists, but it is scattered across ten official portals, in official-gazette language.
- The apps and sites that try to solve this fall into two holes:
  - they look like activism for one side, and the other side stops trusting them;
  - they become a neutral encyclopedia that nobody opens twice.
- Brazil is split into two large publics with different priorities, and both want to oversee their representatives. The right usually looks at public spending, taxes, security, corruption and freedom. The left usually looks at inequality, social programs, the environment, rights and public services. Both look at corruption, politicians' privileges and amendments.

## Meu apoio (user's decision on 2026-11-01; replaces the Lens, [ADR 0021](adr/0021-end-of-lens-support-on-device.md))

- **The Lens goes away:** the app is the same for everyone. No screen changes order, filter or highlight because of the support, and the app opens with no setup and no political question.
- **What it is:** a private page, "Meu apoio", with up to 5 people of any office and up to 5 causes, all optional.
- **What it shows:** a timeline by date, with person and cause filters: votes, proposals, speeches and highlights, with a source. A vote in which two supported people voted differently is a single line, with each one's vote.
- **A cause is a subject, not a position:** the app never says someone voted for or against a cause, does not calculate alignment, does not give a grade and does not compare supported people.
- **Votes:** the vote screen keeps showing "how the people you support voted". It is a fact, and only the person sees it.
- **Supporting and following are separate:** following is keeping up with anyone, and followed people go to iCloud and Spotlight. Supporting does not follow, unless the person turns on "Também seguir" in the editor, with that notice; ceasing to support does not cease to follow.
- **Privacy:** political support is sensitive data under the LGPD (art. 5, II). It stays only on the device, in a separate database, outside iCloud and the backup. It does not go to a server, telemetry, notification, Spotlight, widget, Siri or poster. It only leaves in the export the person asks for. "Apagar meu apoio" really deletes, and the people the person follows remain followed.
- **Notifications are not personalized** (user's decision on 2026-10-25): they are per feature, the same for everyone, and the support never becomes an alert.
- **Visual:** the accent color and the icon stay in Aparência and never come from someone's party color, because that would become campaign material.

## Aparência

The app has the person's look; the data keeps the look of the facts.

- **Palettes:** each one has an accent color, a card background and a pair of colors for sharing. There are palettes inspired by the imagery of each public, always in mirrored pairs, neutral palettes and palettes taken from the works of partner artists, with credit. No palette presents itself as "the neutral one", and green-and-yellow is not left without a counterpart, because both camps dispute those colors. The positioning suggests a palette, but anyone can choose any one.
- **Flag and coats of arms:** never recolored, inscribed or used as a product (Lei 5.700/1971; Lei 9.279/1996, art. 191).
- **Symbols:** a set of SF Symbols per theme and per style, used in the chips and cards. No official party logo, which is a registered trademark; the party icons use generic symbols drawn by Fiscal (see "Ícone do app").
- **App icon** (user's request on 2026-10-25: "icon design following the project's identity"; chosen by the user on the iPhone the same day, after seven rounds in `docs/changes/archive/2026-10-29-app-1.0/icon/`):
  - **Main:** the Amazon at dawn seen from above, with a winding river, water lilies and an empty canoe, and the map of Brazil in glass on top. The template star is gone.
  - **Landscapes seen from above** (user's request on 2026-11-05, [FSC-022](../spdd/prompt/FSC-022-202611051909-[Feat]-icons-aerial-brazil-landscapes.md)): each icon of "Ícone do app" and of "Temas" is a real place in Brazil in a caricature illustration, with one element that names the place by itself and the same glass map in the center. No person, building, sign or text in the scene.
  - **Alternates, in Ajustes › Aparência › Ícone do app:**
    - Dia na Amazônia (with a pink river dolphin) and Encontro das Águas (Rio Negro and Solimões side by side);
    - Temas: one place per color (8): Cataratas do Iguaçu (green), Jalapão (annatto), Pantanal (indigo, with a jabiru), Ipês em flor (pink), Chapada dos Veadeiros (gold), Fernando de Noronha (turquoise, with a turtle), Pão de Açúcar (graphite, with a sailboat) and Lençóis Maranhenses (sand);
    - Fauna do Brasil (6);
    - Partidos (30, all those registered with the TSE, in alphabetical order), behind the `partyIcons` flag, off by default.
  - **Party icons** (user's decision, who accepted the risk of App Store rule 5.2.1 on third-party intellectual property):
    - stripes with the party's colors and a generic symbol drawn in Fiscal's style (star, toucan, flame and the like), never the official logo;
    - for a party that only has a wordmark, a seal with the acronym;
    - the same rule for all and no party highlighted.
  - **Still forbidden outside the party icons:** party number, L-shaped hand, weapon or fingers, flag or coat of arms (Lei 5.700/1971).
- **Animated portraits and marks (user's request on 2026-10-25):** candidates and parties appear with an image drawn in Fiscal's style, in Lottie, never with the official photo or logo:
  - **Portrait of each politician:**
    - assembled from a single avatar skeleton (face, eyes, mouth, hair, beard, glasses, clothes), with each person's features in a data file;
    - the public photo serves only as a reference; nothing is traced or generated by AI from it;
    - animates in a loop with blinking, breathing, a slight head turn and expressions;
    - the clothes and background use the party color (`PartyPalette`).
  - **Same rules for everyone:**
    - the same skeleton, the same expressions and the same rhythm for everyone, regardless of whom the person supports;
    - the expressions are neutral or friendly (blink, slight smile, wave), with no anger, crying or mockery;
    - the expression never changes according to the data (spending, absence, vote);
    - no speech bubble and no sentence the person did not say;
    - the name always appears next to it, and the portrait is marked "Ilustração do Fiscal".
  - **Party mark:** a seal of its own with the party's acronym and colors, with simple motion (pulse, wave). The shape of the logo (star, toucan, number, mascot) is not recreated or redone "in our style": it remains the party's registered trademark and would make the app look like campaign material.
  - **Scale:** the portrait comes from the person's identifier, with the party color that the data carries ([ADR 0025](adr/0025-portrait-by-slug-and-hero-cards-follow-the-mode.md)); anyone without registered features yet appears with a generic portrait (silhouette, initials and party color). The registration order is president and candidates, governors, senators and deputies.
  - **Publication:** the portraits leave the server as a static file (`v1/avatars/{slug}.json`), so they can grow without updating the app.
  - **On the cards:** the animated portrait becomes a still image when shared, with the mark "Ilustração do Fiscal". In the 72 hours before and the 24 hours after a vote, candidate cards go out without a portrait (TSE resolution on synthetic content; confirm with the legal research).
- **What the palette never touches:** charts, scoreboards and lists of politicians. In them the color marks each candidate's party (`PartyPalette`) or the data (yes, no, absent), and never follows the person's palette. The same chart has the same color for everyone.

## Compartilhar com arte

The social part is the main growth channel: Fiscal becomes the place where the beautiful, trustworthy card that circulates on WhatsApp, Instagram and X comes from.

- **Ready-made cards** for Stories (9:16), feed (4:5) and message (1:1):
  - how your deputy voted;
  - how much he spent;
  - vote scoreboard;
  - live count;
  - comparison between politicians;
  - "meus representantes".
- **Each card carries:**
  - the data with the official source and the date;
  - an artist's artwork, with name and @, and the license;
  - the QR code or link to the profile in the app.
- **The art is the poster's choice:** the person picks the work from the gallery, on each poster. The data does not change.
- **Artist gallery** inside the app: who each artist is, the works, the license and the link to the portfolio. Credit always visible, including in the exported image, with no way to remove it.
- **No deceptive editing:** the card never puts words in a politician's mouth and never crops the scoreboard. The data goes out whole or not at all.

### Rights to the works (applies to everything)

Credit does not authorize use. Lei 9.610/98 requires the author's authorization, and the App Store requires the app to have the rights to what it shows. Each work only enters the app on one of these bases:

| Basis | Example | What to keep |
|---|---|---|
| Public domain | Author dead for more than 70 years (Lei 9.610, art. 41), such as Pedro Américo and Victor Meirelles | The author's date of death and the image source (public collection) |
| Compatible open license | CC BY or CC BY-SA, checked file by file; Câmara photos only after confirming the license on the official page (Agência Brasil and Agência Senado do not qualify: journalistic use only and a ban on commercial or political use) | License link and version |
| Written authorization | Digital and social media use license, with term and scope | Signed contract |
| Commissioned work | Collection made for Fiscal by artists from both sides | Assignment or license contract |

### Where the art comes from in 1.0 (user's decision on 2026-10-25)

The user wants contemporary art, by artists of today. The research on [trending artists](research/2026-10-25-contemporary-artists.md) showed that no current artist publishes an open license on these themes and that the trending posts with an author are from one side only. So 1.0 uses only what is free, at no cost:

1. **Fiscal's own art:**
   - maps of Brazil and of the states generated from the IBGE meshes;
   - compositions with the parties' colors;
   - the animated portraits and seals in Lottie.
2. **Recent photos with an open license:** forests, landscapes and conservation units of each state from Wiki Loves Earth Brasil 2026 (CC BY-SA 4.0), checked file by file and used without cropping or new color, so as not to create a derivative work.
3. **Historical collection** in the public domain: the 20 works already checked, as a reserve collection.

Commissioning current artists (3 to 6 names balanced among right, center and left, with a contract) is left for after 1.0, in the roadmap.

The `art-credits.json` manifest ships with the app and lists, per work: author, @, title, year, legal basis, license link and where the work may appear. A work with no line in the manifest does not appear.

## Publics

| Public | What it looks for | What Fiscal delivers first |
|---|---|---|
| Those who see themselves on the right | Public spending, taxes, privileges, security, corruption, STF activism, freedom | Allowance and salaries, amendments, security and tax votes, attendance |
| Those who see themselves on the left | Inequality, social programs, the environment, rights, public health and education | Social and environmental votes, budget, campaign financing, caucuses |
| Those who do not define themselves | "What has my deputy been up to?" | My representatives, attendance and latest votes |

## Principles (inherited from the research, with what changes)

1. **Same fact for everyone.** The same order, the same filters and the same texts, with or without support.
2. **Source and date in each block.** "—" when the data does not exist, never 0.
3. **No grade and no ranking.** Each candidate and each party always has the same color (the party's own, `PartyPalette`), the same for everyone; the support and the appearance never change a candidate's color. User's decision on 2026-10-25, after seeing the Live Activity.
4. **Plain language.** The official summary becomes "what changes for you", always with the original text one tap away.
5. **Privacy as a feature.** No account to use the app; the support stays only on the device, and following can sync through private iCloud; iCloud is optional.
6. **Native Apple.** Live Activities, widgets, App Intents with Siri, Spotlight, on-device Apple Intelligence, VoiceOver on the charts and layouts for iPad, Mac and visionOS.

## The 5 tabs

| # | Tab | Icon | What it is |
|---|---|---|---|
| 1 | **Feed** | `person.2` | What happened, by date, with the reason for each line: what the people you follow did and what is relevant, with the live count and the highlight of the moment at the top ([ADR 0022](adr/0022-feed-first-tab-and-region.md)). Through the Seguindo filter, it opens the screen of whom you follow, with the suggestions ([ADR 0024](adr/0024-reveal-bar-following-and-ballots-screens.md)) |
| 2 | **Votações** | `checkmark.square` | What Congress voted on, with the next session on a line that opens the agenda: the scoreboard by party and by state, who voted how and "what changes for you". Includes the Live Activity of the important vote |
| 3 | **Dinheiro** | `brazilianrealsign` | Where public money goes: allowance, salaries and benefits, amendments (including the "emendas Pix"), campaign financing, declared assets and revenue collection |
| 4 | **Região** | `mappin.and.ellipse` | Your representatives by place (from city councilor to president). Each profile has attendance, votes, proposals, spending and assets |
| 5 | **Fiscalizar** (prominent) | `binoculars` | The universal search: person, party, bill, city, supplier CNPJ. It is also the door to Comparar and Eleições. It is the tab with `Tab(role: .search)`, which iOS 26+ shows highlighted, separate from the others in the Liquid Glass bar |

- **Checks on the profile** (user's request on 2026-10-25, in place of showing posts from social networks; pilot with Projeto Comprova only, user's decision the same day, after the [fact-check research](research/2026-10-25-fact-checks.md)):
  - **Source:** Comprova publishes under CC BY-ND 4.0 (checked on the methodology page on 2026-10-25: commercial use allowed, with credit, a link to the license and no change to the content). The load reads the site's public API (`/wp-json/wp/v2/publicacoes`), without scraping HTML. Lupa, Aos Fatos and the Google API stay out until there is written authorization.
  - **What Comprova checks:** almost always content that circulates about a politician (post, video, edited montage), and not what the politician said. So the section is called "O que circulou sobre <nome>" and says that the verdict applies to the checked content, not to the person. Never "what he said is false".
  - **Each item:**
    - the title of the check as Comprova wrote it, without rewriting;
    - the agency's seal as it came (Falso, Enganoso, Comprovado, Sátira, Contextualizando), with no grade of our own;
    - the date and the link;
    - the credit "Projeto Comprova · CC BY-ND 4.0", with the license link.
  - **Association with the person:** only with the exact full name (ballot or civil) in the title or in the explanation of the check, unique among the people in scope. A namesake, a partial name or more than one possible person stays out (goes to an internal review list, not published).
  - **Neutrality:**
    - all the checks in the window, not just the false ones, in date order and with the same rule for everyone;
    - no count of "lies" and no ranking;
    - a coverage notice: the list shows only what the agency chose to check, and the absence of a check says nothing about the person;
  - **Name:** the section does not use "Fato ou Fake", which is the brand of the g1 section.
- **Ajustes** leave the tab bar and become a button in the Feed toolbar, next to the "Meu apoio" heart.
- **Eleições** (live count, results and government proposals) appear at the top of the Feed during the election period and stay always accessible in Fiscalizar.
- **Recommendation for the prominent tab:** use Fiscalizar because it is the native pattern (`role: .search`) and the verb that names the app. The alternative, a central "Ao vivo", only makes sense on an event day and would be empty the rest of the year.

## Highlight of the moment, before and during the term, and the weight of what each one does (user's request on 2026-10-25)

- **Highlight of the moment at the top of the Feed, always present:** the subject, the money figure or the data of greatest weight right now. It does not have to be from today: "moment" depends on the weight and on how much the subject is talked about. One example is the rise in the price of gasoline with the historical series. When there is nothing new, the one of greatest recent weight stays, and the section never disappears.
- **Prices and consumer goods with a historical base:**
  - **Sources:** gasoline, diesel, ethanol and LPG from the ANP, and the basket and the IPCA items from the IBGE (SIDRA), by state and for Brazil.
  - **On screen:** always with the long series.
- **Before and during the term, for everyone:**
  - **Comparison:** for each politician, the same indicator in the period before taking office and during the term, in their jurisdiction (Brazil for president and vice president; the state for governor, senator and deputies; the municipality for mayor and city councilors, when there is data), with the date of taking office marked on the chart.
  - **No causality:** the text says what changed, not that it was because of the politician.
  - **Where it appears (user's decision on 2026-11-02):** it left the politician's page, because the component did not fit the app, even though the data matters. It stays in the Investigação, and rethinking its form is in the [backlog](backlog.md).
- **What each politician is doing and the weight of it:**
  - **What goes in:** bills introduced, votes, speeches and offices, all with the official text (the summary, with no opinionated abstract).
  - **How the weight is calculated:** the repercussion (volume on social networks and in the press) added to the social impact (reach of the measure, type of bill, theme).
  - **Single rule:** the same rule, public and explained in the app, applies to all politicians and themes.
  - **User's example:** a bill about the use of restrooms by trans women weighs through repercussion and impact.
  - **Neutrality:** the weight orders and highlights, never qualifies (no "controversial", "good" or "bad").
- **Repercussion sources:**
  - **Free and open:** press volume (GDELT), Wikipedia pages, Bluesky and YouTube, and search interest.
  - **Paid:** X, Instagram and TikTok have no free open search. Adding one of them is the user's decision, because it has a cost.

## Credibility: facts only (user's request on 2026-10-26)

- **Facts only:** the app shows official numbers and official texts as they came. No opinion, value adjective or attributed cause.
- **When there is an estimate, say why:** everything that is not an official number (weight of actions, repercussion, generated explanation) shows next to it, in one line, why it is estimated and what was left unmeasured. Example: "Repercussão medida só pela Wikipédia; notícias indisponíveis nesta carga".
- **A missing signal does not count as zero:** if a repercussion source fails, the formula uses only the measured signals and warns which ones were missing.
- **Sharing is the engine:** well-worked, well-interpreted data, in beautiful cards, makes people share. The social side and the design are what attract.

## Classifying the numbers (user's decision on 2026-10-26)

- **Why classify:** for the reader, a loose number says nothing. Each indicator gets a classification with a public rule, explained in "Como medimos", and the number stays next to it.
- **Performance compared with colleagues of the same office and house:**
  - **With a clear direction for the citizen:**
    - **Attendance:** higher is better.
    - **Allowance spending:** lower is better.
    - **Labels and colors:** "Melhor que a média" in green, "Na média" in gray, "Pior que a média" in red.
    - **Bands:** by the house's quartile.
  - **Without a clear direction (proposals, speeches):** only the position, such as "Mais ativo que a média", "Na média" or "Menos ativo que a média", with no good-or-bad color. More bills does not mean better bills.
- **Weight of actions:**
  - **Bands:** "Alta relevância" (70 or more), "Média relevância" (from 40 to 69) and "Baixa relevância" (less than 40).
  - **The number:** stays in the detail.
- **Content:** bills and votes are never called good or bad. That is opinion, and the credibility rule still applies.

## Apple Design Award: where we compete

| Category | What Fiscal brings |
|---|---|
| Social Impact | Oversight for all publics, with the same facts for everyone and official data without bias |
| Visuals and Graphics | Collections by Brazilian artists from both sides, with credit, and shareable cards with data and art |
| Interaction | Live Activity for the count and for votes, App Intents ("Siri, como meu deputado votou hoje?"), interactive widgets and Spotlight |
| Inclusivity | VoiceOver on the charts (Audio Graphs), Dynamic Type up to the accessibility sizes, plain language, read aloud and Reduce Motion |
| Innovation | Bill summaries with Foundation Models, on the device and sending nothing, always next to the official text; private support on the device |

## Architecture

- **App:** SwiftUI and the `FiscalKit` package, with one target per tab (`FeatureFeed`, `FeatureRegion`, `FeatureVotes`, `FeatureMoney`, `FeatureSearch`), plus `FeatureSupport` (the "Meu apoio" page) and `FeatureLiveResults`.
- **Server** (`server/`, Go, on the VPS):
  - daily load of the official files from the Câmara, the Senado and the TSE;
  - the `/api/v1` API mapped in the research;
  - the push for the Live Activities.
  - No data about the person: only anonymous push tokens.
- **Data on the device:** SwiftData with the support, whom the person follows and the cache of the latest responses. Private CloudKit is optional.

## Risks

| Risk | How to handle |
|---|---|
| Looking like one side | The app is the same for everyone: same fact, same order, no adjective |
| Electoral law in an election year | No poll, no projection, no survey and no voting recommendation; in the 2nd round, candidates in order of votes or alphabetical |
| LGPD (political opinion) | The support is optional, stays only on the device and can be deleted at any time |
| App Store review | Source on each screen, not presenting itself as a government app, no coat of arms |
| Unstable sources | A load that stops and warns instead of writing wrong data; "—" and the date of the last load |
| A drawn portrait read as mockery or propaganda | Same skeleton, expressions and rhythm for everyone, no expression tied to data, "Ilustração do Fiscal" mark and name always visible; no portrait on cards near the vote |
| AI summary being wrong | Generated only from the official text, marked as the device's summary, with the original alongside; can be turned off |

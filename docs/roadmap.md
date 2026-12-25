# Roadmap

What Fiscal will gain, by phase, up to 1.0. The vision, the publics, "Meu apoio" and the tabs are in the [brief](brief.md). Each phase becomes one or more changes in [spdd/](../spdd/README.md), each with its own analysis, canvas and `FSC-<NNN>` ID ([ADR 0019](adr/0019-spdd-process.md)). The changes from before SPDD are in the frozen history in [changes/archive/](changes/README.md); the technical prerequisites stay in the [backlog](backlog.md).

## How to size

- **S:** one session; a small change, with no new data or new screen. Goes straight to code, with no analysis or canvas; if it changes a behavior described in a canvas, `spdd-prompt-update` first.
- **M:** two or three steps; a new screen or entity with tests, with no delicate migration. Analysis and canvas, with the user's ok on the result before the deep validation.
- **L:** four or more steps; new data with migration, external service, new platform or a whole flow. An L phase that can be split becomes two Ms. An L phase that cannot be split becomes stories (`spdd-story`), with one canvas per story.
- **Keep 1.0 to about 8 phases.** Beyond that, cut scope to after 1.0 before starting; groundwork or alignment work enters as a step of the phase in which it happens, not as a new phase.

## Phases up to 1.0

| Phase | Delivery | Technology | Size | State |
| --- | --- | --- | --- | --- |
| 0 | Base: structure by feature, design system, Ajustes, guides, flags, deep links, lint, scripts, CI, site, bridge and admin | `byescaleira-workspace` template | S | ready |
| 1 | **Live count of the 2nd round** (2026-10-25), with the Live Activity updated by push | TSE `resultados`, Go server, ActivityKit, APNs | L | delivered ([`live-results`](changes/archive/2026-10-29-live-results/proposal.md)) |
| 2 | **Public data on the server:** scheduled load from the Câmara, the Senado, the TSE, the IBGE, the Receita, the ANP, the assemblies and Comprova; static `v2` files on the CDN | Go, SQLite on the VPS, Cloudflare Pages | L | delivered ([`app-1.0`](changes/archive/2026-10-29-app-1.0/proposal.md)) |
| 3 | **Region, profile and Fiscalizar:** who governs each place, following on the device, profile with attendance, votes, proposals, spending, assets and campaigns, search, Comparar, investigations and Memória, in the 5 tabs | SwiftData, IBGE, `Tab(role: .search)` | L | delivered (`app-1.0`) |
| 4 | **Lens and Aparência:** "whom you support", themes, Today and lists in the person's order, "Outra lente" on the Lens screen, palettes and alternate icons | SwiftData on the device only, Lottie, alternate icons | M | delivered (`app-1.0`) |
| 5 | **Votações:** agenda and calendar, scoreboard by party, votes on the same bill grouped, "what changes in practice" and the highlight on the lock screen | Server (agenda of the day), ActivityKit | L | partly delivered (`app-1.0`); alerts by theme in the backlog |
| 6 | **Dinheiro:** allowance and receipts, cost of the term against the minimum wage, campaign financing, declared assets and federal revenue | Swift Charts, Receita, TSE | M | partly delivered (`app-1.0`); amendments in the backlog |
| 7 | **Sharing with art:** posters for Stories, feed and message, artist gallery with credit and license, `art-credits.json` | `ImageRenderer`, `ShareLink`/`Transferable`, deep links | M | delivered (`app-1.0`); redone as a flow by network, with video, in [FSC-010](../spdd/prompt/FSC-010-202610312345-[Feat]-share-flow-by-network.md); commissioned art after 1.0 |
| 8 | **Integrations and polish for the store:** widgets, Live Activities, App Intents, Spotlight, on-device explanations, complete accessibility, neutrality review, App Store and TestFlight | WidgetKit, App Intents, Core Spotlight, Foundation Models; reviewers; `app-store-release.md` | L | in progress |

Phase 8 runs in steps:

| Step | Delivery | State |
| --- | --- | --- |
| 8.1 | Integrations: widgets, Live Activities, App Intents, Spotlight, Foundation Models and offline package | delivered (`app-1.0`) |
| 8.2 | [`kit-adoption`](changes/archive/2026-10-29-kit-adoption/proposal.md): design, components and language of the byescaleira-kit ([ADR 0010](adr/0010-byescaleira-kit.md)), minimum system 26 with 27 through `#available`, `MARKETING_VERSION` 1.0.0 and `CHANGELOG.md` | done (2026-10-29, PR #3) |
| 8.3 | [`align-workspace`](changes/archive/2026-10-29-align-workspace/proposal.md): white or black background, accessibility, architecture, publishing, site, server and process to the workspace standard | done (2026-10-29, PR #4) |
| 8.3.1 | Migration to SPDD ([ADR 0019](adr/0019-spdd-process.md)): `spdd/` with the `FSC` code, `[Codify]` canvases `FSC-001` to `FSC-007`, specs and changes frozen | delivered on the `feature/spdd-migration` branch; [PR #5](https://github.com/byescaleira/fiscal/pull/5) into `development` |
| 8.3.2 | [`FSC-008`](../spdd/prompt/FSC-008-202610311530-[Feat]-shell-fold-mac-vision-developer.md): kit 0.7.2, every tab on the iPhone Duo fold, Mac and visionOS recipe, Developer with the kit's tools | delivered (2026-10-31, [PR #6](https://github.com/byescaleira/fiscal/pull/6)) |
| 8.3.3 | [`FSC-009`](../spdd/prompt/FSC-009-202610312200-[Feat]-following-tab-and-follow-everywhere.md): Seguindo as the first tab (news, whom you follow, suggestions and Sua região), follow from any row, Siri and Shortcuts, "Quem eu sigo" widget | in review, branch `feature/following-core` |
| 8.3.4 | [`FSC-010`](../spdd/prompt/FSC-010-202610312345-[Feat]-share-flow-by-network.md): sharing as a complete flow, by social network | delivered ([PR #8](https://github.com/byescaleira/fiscal/pull/8)) |
| 8.3.5 | [`FSC-011`](../spdd/prompt/FSC-011-202611011855-[Feat]-navigation-links-charts-refinements.md): content screen, in-app links with icon, "Quem governa" and charts | delivered ([PR #9](https://github.com/byescaleira/fiscal/pull/9)) |
| 8.3.6 | `FSC-012`: end of the Lens and the "Meu apoio" page, with people and causes, on the device only ([canvas](../spdd/prompt/FSC-012-202611012040-[Feat]-end-of-lens-my-support.md)) | delivered ([PR #10](https://github.com/byescaleira/fiscal/pull/10)) |
| 8.3.7 | `FSC-013`: Feed tab as the first, absorbing Hoje, with the feed assembled in the app, and Região tab ([canvas](../spdd/prompt/FSC-013-202611012300-[Feat]-feed-first-tab-and-region.md)) | delivered ([PR #11](https://github.com/byescaleira/fiscal/pull/11)) |
| 8.3.8 | `FSC-014`: new politician page, with the little figure in the header, sharing a specific item and one main destination per card ([canvas](../spdd/prompt/FSC-014-202611020300-[Feat]-politician-page-and-share-an-item.md)) | delivered ([PR #12](https://github.com/byescaleira/fiscal/pull/12)) |
| 8.3.9 | `FSC-015`: the bar that appears at the top on scroll, on the screens where something needs to stay visible | delivered ([PR #13](https://github.com/byescaleira/fiscal/pull/13)), canvas approved by the user on 2026-11-02 |
| 8.3.10 | `FSC-016`: little figure of those taking office in 2027 and the end of the black background in light mode ([canvas](../spdd/prompt/FSC-016-202611021923-[Feat]-light-cards-and-portraits.md)) | delivered ([PR #14](https://github.com/byescaleira/fiscal/pull/14)), canvas approved by the user on 2026-11-02 |
| 8.3.11 | `FSC-023`: plenary in dots on the vote detail and the politician's card as a collectible card, with `byescaleira-kit` 0.11.0 ([canvas](../spdd/prompt/FSC-023-202611052151-[Feat]-plenary-and-holographic-card.md), [ADR 0026](adr/0026-shader-effects-never-carry-data.md)) | delivered ([PR #18](https://github.com/byescaleira/fiscal/pull/18)) |
| 8.3.12 | `FSC-024`: liking in the Feed, private and on the device only, with the kit's heart confetti in the party colors and the "Curtidas" list ([canvas](../spdd/prompt/FSC-024-202611061418-[Feat]-feed-like-with-ripple.md), [ADR 0027](adr/0027-private-likes-on-device.md)) | delivered ([PR #19](https://github.com/byescaleira/fiscal/pull/19)) |
| 8.3.13 | `FSC-017`: current party on all screens, portraits of the four vice presidents, load alert and Live Activity with weight 70 ([canvas](../spdd/prompt/FSC-017-202611031133-[Feat]-current-party-and-load-alert.md)) | delivered ([PR #16](https://github.com/byescaleira/fiscal/pull/16)) |
| 8.4 | Store: script in [validation.md](validation.md) on the physical iPhone, privacy label ([ADR 0017](adr/0017-app-store-privacy-label.md)), screenshots, TestFlight and submission for review | — |

- **Launch on iOS only (iPhone and iPad).** Mac and visionOS compile in the same project, but the Mac's own recipe and the submission of those platforms stay in the [backlog](backlog.md).
- **Commissioned art:** licensing with current artists follows the [artist research](research/README.md) and is left for after 1.0; the posters use the collection with a checked license.

## Design of each section

Each tab and each visible piece (Feed, Votações, Dinheiro, Região, Fiscalizar, setup, cards, widgets) goes through the `byescaleira-sdd` skill cycle (`design-principles.md` §4.1), the same one that took the count's Live Activity to the approved version:
1. real visual reference (official App Store screenshots, HIG, Dribbble);
2. version with test data of all states, on the iPhone;
3. review with the user;
4. repeat until the "now it's right".

Being correct in the HIG is not enough: the section must not look generic.

## Done criterion for 1.0

- A person from either side installs, opens the app and, on the first screen, sees what their representatives did, with source and date.
- The 513 deputies, the 81 senators and the president with a complete profile; Live Activity for the count and for an important vote.
- Zero personal data on the server; the support only on the device.
- VoiceOver, Dynamic Type at the accessibility sizes and Reduce Motion on all screens, on the iPhone and the iPad.

## After 1.0

- Governors, assemblies and city councils, where there is open data (SAPL, transparency portals).
- STF: agenda, judgments and the justices' votes.
- 2028 municipal elections: count by city, mayors and city councilors.
- Live Activity push-to-start (the count starts by itself on the lock screen).
- Apple Watch (complication with the vote of the day), the Mac recipe and Fiscal on the Web ([ADR 0016](adr/0016-web-companion-after-1-0.md)).

### User's requests for later (2026-10-25)

- **Price tracking:** monitor over time the prices of what weighs on the whole population, in Brazil and by state, and link each series to the government and the period. Items:
  - gasoline and other fuels;
  - the real against the dollar;
  - the basket of common foods, for example the items that appear in the media when they rise (rice, beans, meat, coffee, milk, eggs).

  Official sources to research: ANP (fuels), Banco Central (exchange rate, via SGS/PTAX), IBGE (IPCA by item) and DIEESE (basic basket by capital).
- **Notifications per feature, the same for everyone** (today the highlight and the count arrive by Live Activity, one push per token; see [`FSC-007`](../spdd/prompt/FSC-007-202610291700-[Codify]-notifications.md)):
  - they are not personalized by person;
  - everyone receives the same ones, by feature channel (APNs broadcast), for example "votação importante", "resultado da apuração", "variação forte de preço";
  - rare: only when there is a need or a significant variation in the data, never a daily routine.
- **Comparisons as a central feature:**
  - research what is trending on the internet in the political arguments of both sides (comparisons of governments, prices, spending, votes, promises against deliveries);
  - turn each recurring argument into a comparison with official data and a source, with no ranking and no ready-made conclusion;
  - the research comes before the design of each comparison (skill `research`).
- **Historical base of everything:**
  - all the counts of past elections: president, governor, senator, deputies, mayor and city councilor, by round, state, municipality and zone, since the start of the TSE digital series;
  - the other relevant historical data, with the same rule of official source and static file:
    - candidacies, assets and accounts of each election (TSE);
    - terms, roll-call votes, bills, speeches and spending of previous legislatures (Câmara and Senado);
    - composition of the houses and caucuses over time;
    - presidents, governors and terms (who governed what, and when);
    - revenue and indicators (IBGE, Receita, Banco Central), to serve the comparisons and the price tracking;
  - each politician's profile gains the full timeline, and each place its electoral history;
  - before loading, research what each source has in series and format (skill `research`) and measure the published size, because the VPS is small (ADR 0002).
- **Art commissioned from artists of today:** 3 to 6 current artists balanced among right, center and left, for maps, states, forests and party colors, with a written contract listing app, store, site and promotion. The list, the contacts and the draft message come out first, and no contact is sent without the user's ok ([research](research/2026-10-25-contemporary-artists.md)).

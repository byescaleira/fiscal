# Backlog

What is missing, by priority. Finished items leave here; the reason for the decisions lives in [adr/](adr/README.md) and the per-phase plan in the [roadmap](roadmap.md).

## Before distributing

- **[P1] Server deploy for the CDN only.** The server from `ba5e576` ([FSC-020](../spdd/prompt/FSC-020-202611042045-[Feat]-app-reads-only-from-cdn-and-local-alerts.md)) is not on the VPS yet. It goes with the expenses fix, with the user's ok, through the [runbook](server-runbook.md) (sections 3 and 8), with the scenario 33 check afterwards.
- **[P1] Delete on the VPS what the push kept.** With the user's ok, after the deploy: `highlight-registrations.json`, `highlight-alerts.json`, the registrations (`registrations.json`) and the App Attest keys (`attest-keys.json`); and decide about the APNs key, which the new server does not read ([runbook](server-runbook.md), section 8).
- **[P1] Privacy label and policy.** Declare "Data Not Collected" in App Store Connect, as [ADR 0028](adr/0028-app-reads-only-from-cdn-and-local-alerts.md) proposes (filling it in is the user's job), and publish the new site policy, with the ok.
- **[P1] App portraits.** The "Fiscal Illustration" mark entered the large profile portrait in [FSC-014](../spdd/prompt/FSC-014-202611020300-[Feat]-politician-page-and-share-an-item.md). Still missing: the mark on the other large portraits and the rule of not generating a candidate poster with a portrait in the 72 h before and the 24 h after a vote ([brief](brief.md), "Animated portraits and marks").
- **[P1] Publish the AASA for the site links.** With the user's ok. On 2026-11-07, `https://fiscal.byescaleira.com/` and the Apple association file (`/.well-known/apple-app-site-association` and `/apple-app-site-association`) answered 404 on the VPS, and the log shows 404 on that file since 11-01 ([FSC-020 QA](evidence/FSC-020/qa.md)). Without it, universal links do not open the app, and the links printed on the cards open the site ([docs/web.md](web.md)).
- **[P1] Delete the Lens choice.** The "Delete my choice" confirmation exists in `LensScreen`, but no button opens it; the brief asks for the button.
- **[P1] Capabilities in the Apple portal.** Check on the App ID `com.byescaleira.fiscal`: iCloud (`iCloud.fiscal`), App Group `group.com.byescaleira`, Associated Domains and Background Modes (`fetch`), and the App Group on the widgets extension. The app stopped using App Attest and push in [FSC-020](../spdd/prompt/FSC-020-202611042045-[Feat]-app-reads-only-from-cdn-and-local-alerts.md); check whether those capabilities still need to stay on in the App ID.
- **[P1] Store screenshots through the pipeline.** Generate the screenshots in [app-store/media/](app-store/media/README.md) with `launch.sh` and `compose.py` after the final site text, swapping the SF Pro Rounded in `style.css` for Bricolage in the titles ([ADR 0009](adr/0009-bricolage-emphasis-font.md)), checked on the physical iPhone.

- **[P2] "How we measure" on the "In your region now" card.** The button appears with only the icon, without the text, on the dark background. Seen in the simulator in `FSC-011`, outside its canvas.
- **[P2] "Worse than average" badge cut to "Worse than the av...".** On the "Who Spends the Most and on What" card, at narrow width. Also check whether the word "worse" fits the facts-only rule.
- **[P2] Cloudflare at high volume.** Check whether the Free plan covers about 18 TB per month (estimate for 50 million users). If Pages goes down, the app has no fallback: it uses the cache, then the offline pack and then shows the error ([ADR 0028](adr/0028-app-reads-only-from-cdn-and-local-alerts.md)).
- **[P2] Largest text size on older screens.** In the race, the candidate name is cut to "L..." and the percentage breaks in the middle ("50,0 / 4%"). In the monthly receipts chart, the month initials overlap and the axis value disappears. Seen in [FSC-015](../spdd/prompt/FSC-015-202611021500-[Feat]-sticky-bar-votes-region-tabs.md), outside its canvas.
- **[P2] Rethink the before and during the term.** It left the politician page in [FSC-014](../spdd/prompt/FSC-014-202611020300-[Feat]-politician-page-and-share-an-item.md), because the user felt the component does not fit the app, although the data matters. The files are still published and the Investigation still reads them. A new form is missing.
- **[P3] Folded Duo: space above the Feed filters.** When scrolling up, the system gives back the navigation bar area and the pinned filters drop 58 pt, with a blank space above ([`FSC-013` QA](evidence/FSC-013/qa.md)).
- **[P2] README and store screenshots.** `01-hoje.png` and the others still show the old tabs; redo before publication.
- **[P3] "In your region now" card with the official text.** The one in the Feed already uses the plain text, and so does the content screen.

- **[P2] Validate the URL scheme at publication.** The server passes along what the sources send. The content screen already refuses what is not `http` or `https`; the other points in the app and `server/internal/publicdata` do not yet. Needs a deploy, with the user's ok.

- **[P2] Auxiliary files of the device database.** The backup exclusion marks `-wal` and `-shm` only if they already exist at open, and the `groupContainer` of `Device.store` was not checked. Worth checking with the app running, because support lives in this database.

- **[P2] Validate the collectible card on the iPhone.** The "Card" variant was chosen without testing on the device ("I can't validate it now, let's keep going", 2026-11-06). Still missing: the tilt, the spin with the buttons and the frame measurement when opening the page; an adjustment changes only the kit tokens ([FSC-023](../spdd/prompt/FSC-023-202611052151-[Feat]-plenary-and-holographic-card.md)). On the like ([FSC-024](../spdd/prompt/FSC-024-202611061418-[Feat]-feed-like-with-ripple.md)): the confetti with Reduce Motion (should only fill the heart), the lightened confetti on the top highlight and the red on an item with no party.
- **[P2] Secondary text on the PSB background.** The office, the term and the status sit near 2.9:1 on the PSB `PartyBackdrop` (measured in [FSC-023](evidence/FSC-023/qa.md)), below 4.5:1. It predates the card; review the background of light parties.
- **[P2] Clean up `server/.env.example`.** Remove the `APNS_*`, `ADMIN_TOKEN` and `APNS_DISABLED` keys, which the server from `ba5e576` no longer reads ([FSC-020](../spdd/prompt/FSC-020-202611042045-[Feat]-app-reads-only-from-cdn-and-local-alerts.md)).
- **[P2] Measured cost of the effects.** Instruments (SwiftUI and Metal System Trace) and the Power Profiler on an older iPhone, with the plenary and the card, before taking a shader to another screen ([ADR 0026](adr/0026-shader-effects-never-carry-data.md)).

## After 1.0 or undated

- **[P2] Host for the admin and the bridge.** With the site on Cloudflare Pages ([ADR 0030](adr/0030-site-on-cloudflare-pages.md)), `fiscal.byescaleira.com/admin` and `/bridge/` no longer reach the VPS. When the admin or Fiscal on the Web come in, they get a host of their own (for example, `admin.fiscal.byescaleira.com`), with the admin `ORIGIN` and the bridge CORS adjusted; the passkey keeps the RP ID `fiscal.byescaleira.com`.
- **[P3] Like the vote count.** The vote count card comes ready-made from `FeatureLiveResults`, with no free corner for the heart; it stayed out of [FSC-024](../spdd/prompt/FSC-024-202611061418-[Feat]-feed-like-with-ripple.md) (Approach 13).
- **[P2] Quorum line for the PLP and the simple majority.** A complementary law needs an absolute majority (Art. 69 of the Constitution: 257 in the Chamber, 41 in the Senate), but the same bill also has request and highlight votes, where the rule is different. The line only enters when the data says the type of each vote.
- **[P2] Mac: dashboard grid.** Money in `CardGrid` with cards of different sizes (hero in two columns, small metrics); the source list, the tables, the `GroupBox` and the Go menu came in with `FSC-008`.
- **[P2] iPhone Duo screenshots.** Open, half open upright and flat, and AX in the simulator, with the posture changed by hand in the Device Hub (skipped in `FSC-008` at the user's request; the logic is covered by `FoldNavigationTests`).
- **[P3] Workspace: stricter `asc.py`.** Accept only Apple API URLs in `call` and in `links.next`, and replace the DER `assert`s with an exit with error (in the workspace template, security review of `FSC-008`).
- **[P2] Targets `FiscalMock`, `FiscalPreview` and `FiscalAudit`.** Shared fake data, previews per screen and the package audit (migration, preview and volume), so `scripts/audit.sh` stops skipping.
- **[P2] Fiscal on the Web contract.** Encrypted summary, bridge and QR pairing in a change of their own ([ADR 0016](adr/0016-web-companion-after-1-0.md)).
- **[P2] Branch `feature/news-webngrams`.** Four commits outside `development` that swap the GDELT DOC API repercussion for the Web NGrams files; decide between integrating in a change of its own or discarding. Recommended: keep the branch until the decision.
- **[P2] Little figure in the widgets.** The highlight Activity already shows the little figure ([FSC-020](../spdd/prompt/FSC-020-202611042045-[Feat]-app-reads-only-from-cdn-and-local-alerts.md)); the widgets stayed as they were. Show variants to the user before widening it.
- **[P2] Alerts by theme on votes and amendments in Money.** What was left of phase 5 and phase 6 of the roadmap.
- **[P2] Vote count Activity back.** It left in [FSC-020](../spdd/prompt/FSC-020-202611042045-[Feat]-app-reads-only-from-cdn-and-local-alerts.md) until the next election; it comes back through git, in a change of its own, when the election gets close ([ADR 0028](adr/0028-app-reads-only-from-cdn-and-local-alerts.md)).
- **[P2] `scripts/ui-test.sh`.** The default destination (`iPad Pro 13-inch (M5)`, `OS=27.0`) no longer exists on this machine; choose an available iPad as `scripts/test.sh` does with the iPhone.

## Divergences of the `[Codify]` canvases

Recorded in the migration to SPDD ([ADR 0019](adr/0019-spdd-process.md)), with no fix. Each becomes a change with a canvas or an S; the detail, with file and line, is in "Known divergences" of the canvas. Whoever changes the behavior updates the canvas first through `spdd-prompt-update`.

### User decisions

- **[P1] List of who spends the most in Money.** `placeQuota` publishes only those who were "Worse than average" on the quota, from the highest spend to the lowest, against rule 14 (no ranking of people). Decide between removing the order, showing everyone or recording the exception in an ADR ([FSC-004](../spdd/prompt/FSC-004-202610291700-[Codify]-credibility.md)).
- **[P1] Lens supported people in iCloud.** Supported people become followed people and sync through CloudKit, and enter the offline pack, while the padlock card says the choice does not go to iCloud. Decide between separating support from following or changing the text ([FSC-003](../spdd/prompt/FSC-003-202610291700-[Codify]-lens.md)).
- **[P2] Dependency on Projeto Comprova without an ADR.** Record the external source (CC BY-ND 4.0) and the requirement for authorization from the other agencies ([FSC-006](../spdd/prompt/FSC-006-202610291700-[Codify]-fact-checks.md)).
- **[P2] Outdated ADR.** ADR 0004 cites `FiscalSchemaV1` (the database uses V3).

### Live vote count ([FSC-001](../spdd/prompt/FSC-001-202610291700-[Codify]-live-results.md))

- **[P2] The "decided" filter uses only `final`**, and a race at 100% with no `tf` shows "Final result" on the card and stays under "Counting".
- **[P2] Notice with no network.** With the offline pack answering, the global bar appears, not "No connection. Showing the last numbers received.".
- **[P2] Job `apuracao`** is only a record in the cadence; whoever reads the TSE is `fiscal-api`.
- **[P2] `minimumScaleFactor` with loose numbers** in `RaceHeroCard` and `RaceCompactCard`; use tokens.
- **[P1] Tests for `Race.isDecided` and `Race.winner`.**

### Public data ([FSC-002](../spdd/prompt/FSC-002-202610291700-[Codify]-public-data-api.md))

- **[P2] `docs/validation.md` line 62** says supported people open from the offline pack; the pack does not carry them through the Lens.
- **[P2] 429 or 5xx with a cached copy** return the copy without the offline bar.
- **[P2] Offline pack goes over 12 MiB** with the last person; the cutoff does not count the base files.
- **[P2] The pack's 600 s interval is in memory only**; every new process updates on first launch.
- **[P3] Drop validation, deploy retries and `PAGES_DATA_INTERVAL`.** Strict ">20%" drop and also by people; doubled wait (30 s and 60 s); interval only for the hot releases. Record in the canvas if intentional.
- **[P2] Tests for the texts of `PublicDataError`, the offline bar, the scheduling of the `BGAppRefreshTask` and the 12 MiB cutoff.**

### Lens ([FSC-003](../spdd/prompt/FSC-003-202610291700-[Codify]-lens.md))

Superseded by [FSC-012](../spdd/prompt/FSC-012-202611012040-[Feat]-end-of-lens-my-support.md). The divergences here ceased to exist with the removal of the Lens.

### Credibility ([FSC-004](../spdd/prompt/FSC-004-202610291700-[Codify]-credibility.md))

- **[P2] Four source footer formats** (`TodayModel.sourceLine`, `MoneyText.sourceLine` with "Source: —", `MemoryText.sources`, `SourceFootnote`) and two date stamps; unify on `SourceFootnote`.
- **[P2] The p25 to p75 range only in `PeerMethodSheet`**; the profile and Compare show only the median.
- **[P3] Six unused `Explanation` types** (count, price, attendance, proposals, speeches, quota).
- **[P3] `ProfileModel.numbersExplanation` in the view file**; move to `ProfileModel+<Assunto>.swift`.
- **[P1] Tests** for `BandOf` and the minimum of 5 peers, the weight formula and `RelevanceOf`, `PeerClassification`, `WeightCoverage`, the "Estimated" rows, `Explainer` and `ExplainerGuard`, and `IndicatorFormat` with a missing value.

### Posters and collection ([FSC-005](../spdd/prompt/FSC-005-202610291700-[Codify]-share-cards-and-art.md))

- **[P2] Explanation of "Better than average" only in Stories**; the other formats carry the band without the line that explains it (rule 14).
- **[P2] VoiceOver without "Illustration of {name}"** in the preview of posters with a portrait.
- **[P2] Facts and receipt in the three formats**, not only in Stories; decide which one holds.
- **[P2] Gallery shows the `holder`**, not the collection.
- **[P2] Caucus QR with `place`** and an investigation without a single person falling on the site root.
- **[P2] Victory poster with SF heavy at a fixed size**, gallery without `.monospacedDigit()` and a loose `scaleEffect` 0.94.
- **[P2] Tests** for the highlight poster and the license gate of `art.py` and `art-photos.py`. The portraits mark is already in "App portraits".

### Fact-checks ([FSC-006](../spdd/prompt/FSC-006-202610291700-[Codify]-fact-checks.md))

- **[P1] Plural of fact-checks**: "published 1 fact-checks"; use plural variation in the catalog (rule 6).
- **[P2] Badges in conflict publish with a null `verdict`** ("No badge") instead of going only to review.
- **[P2] The question disappears when reading `checks.json` fails**, with no failure sentence.
- **[P3] `possibleHomonym` by the set of fact-checks** and discarding id ≤ 0 and an unreadable date; record or adjust.
- **[P3] `checks` count in `index/facts.json` unused in the app.**
- **[P2] Tests** for the fact-check investigation.

### Alerts ([FSC-007](../spdd/prompt/FSC-007-202610291700-[Codify]-notifications.md))

- **[P2] Highlight Activity outside Bricolage and with heavy** at a fixed size in the title, the badge and the kicker (rule 5).
- **[P3] `HighlightAlertCenter` in `AppShell`** and the switch in General › Notifications; record in the canvas if this is the right place.

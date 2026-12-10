# Lens (historical)

Frozen on 2026-10-29; the current truth is in [`spdd/prompt/FSC-003-202610291700-[Codify]-lens.md`](../../spdd/prompt/FSC-003-202610291700-[Codify]-lens.md).

The Lens is the choice of whom the person supports (up to 5 politicians, or "Prefiro não dizer") and of the topics that matter to them (3 to 5), plus the look (palette, icon and art collection). It orders what the app shows; it never filters or rewrites the facts. It appears in the setup on first open, in the "Quem você apoia" button of the Hoje toolbar and in the "Seu Fiscal" card of Ajustes. The decisions are in [ADR 0004](../adr/0004-lens-on-device-store.md); what is left to do is in [backlog.md](../backlog.md).

## Principles

- **Same fact for everyone.** The Lens changes the order, never the content, the number, the color of a party or candidate, or what exists in the list.
- **On the device only.** Whom the person supports is political opinion, sensitive data under the LGPD (art. 5, II, and art. 11): it stays in a database only on the device, outside iCloud, backup, notifications, share cards and Spotlight.
- **Choosing is optional.** "Prefiro não dizer" counts as much as supporting someone and leaves the app in neutral order.
- **The look is the person's; the data is not.** Palette and art change the structure (highlight, backgrounds, icon); charts, scoreboards and lists of politicians keep the data's color.

## Where it lives

| Target | What lives in it |
| --- | --- |
| `FiscalDomain` | `Lens` (limits, order, rules), `Theme` (17 topics), `SupportThemes` (topic suggestion from what the supported people did) |
| `FiscalData` | `LensEntity` in the `Device` configuration of `FiscalDatabase` (`cloudKitDatabase: .none`), `FiscalStore.resetLens`, backup exclusion |
| `FeatureCore` | `LensContext` (saved Lens and whether it needs setup), `LensBadge` |
| `FeatureLens` | `LensSetupModel` and the steps, `LensModel` and `LensScreen` (editing and "Outra lente"), `LensExperience` |
| `AppShell` | `Route.lens` in Hoje; `fiscal://lens` |

## Mechanics and rules

### Choice

| Rule | Value |
| --- | --- |
| Supported people | up to 5 (`supportLimit`); the sixth is ignored |
| Topics | 3 to 5 (`themeRange`); you cannot remove below 3 or add above 5 |
| "Prefiro não dizer" | empties the list of supported people; supporting someone turns the option off |
| Choice made (`hasChoice`) | "Prefiro não dizer" or at least 1 supported person |
| Complete Lens | choice made and 3 to 5 topics |
| Suggested palette and art | `graphite` and `brasil-agora` |

- There are 17 topics; the setup shows 12 (saúde, educação, segurança, economia, impostos, meio ambiente, social, direitos, política, cidade, campo e mulheres) and keeps the other 5 (transporte, cultura, consumidor, tecnologia e homenagens) under "mais". The neutral order is the 12 followed by the 5.

### Setup

- It opens by itself after the opening screen, 450 ms later, when the saved Lens has no choice: full screen on iPhone, iPad and visionOS, as a sheet on the Mac.
- Steps: welcome → whom you support → topics → look. The last three show as "Passo N de 3". Buttons: "Começar · 1 min", "Continuar", "Concluir" (and "Salvar" when editing).

| Step | Can continue when |
| --- | --- |
| Welcome | always |
| Whom you support | there is a choice |
| Topics | the Lens is complete |
| Look | there is a palette and an art collection |

- **Quem você apoia?** Search by name, party, office or state, without accents or case; up to 40 suggestions (chosen ones, then the city's representatives, then president, vice president and governors, then everyone) and up to 80 results. The "Prefiro não dizer" card says "O Fiscal fica neutro: temas na ordem em que os dados chegam." The padlock card says the choice stays only on the device and that another iPhone or a reinstall asks again.
- **Topics:** until the person touches them, the app suggests the 5 most frequent topics in the recent actions of the supported people (or in the profile's bills and speeches, if there are no actions), with the line "Estimado: o tema de cada ação vem de palavras-chave da ementa oficial e pode errar." With "Prefiro não dizer", it suggests the neutral order. You can move up, move down, drag and remove.
- **Look:** 8 palettes in 4 mirrored pairs (Mata and Urucum, Anil and Ipê, Cerrado and Mar, Grafite and Areia), never taken from a party's color; one icon per palette, besides the default; and the art collection, when there is more than one.
- Saving keeps all the supported people on the device.

### What the Lens orders

- The topics of Votações and, with no filter on, the highlights in the person's topics (the whole list remains).
- In the vote detail, the votes of the supported people first.
- Hoje and the highlight of the moment in the order of the supported people; Dinheiro sections; topic rows in the profile.
- The `LensBadge` seal says "Por quem você apoia" where the order changed.
- The app's accent color comes from the palette.

### Another lens

- On the Lens screen, the person sees the app in "Ordem neutra" or "Quem apoia <name>" for up to 4 other people taken from the highlights.
- It is a preview: nothing is saved. A strip says "Ordem neutra por um momento. Nada é salvo." with the "Voltar à minha" button.

### Privacy and storage

- `LensEntity` lives in the `Device` configuration, without CloudKit, and the database file, the `-wal` and the `-shm` are marked out of the backup. The followed people and the investigations stay in the `Fiscal` configuration, with private iCloud when sync is on.
- The Lens does not sync between devices; the only way out is the export made by the person (`DataArchive`).
- The Lens footer says it never goes in requests, records, notifications, shared cards or Spotlight.
- **Offline package:** it downloads from the CDN only the profiles of the followed people and the representatives, never those of the supported ones ([ADR 0015](../adr/0015-background-fetch-offline-pack.md)). Opening someone's profile remains a public request like any other.

### Erase

- `LensScreen` has the confirmation "Apagar sua lente?" with "Apagar minha escolha", which calls `FiscalStore.resetLens` and goes back to the setup; today no button on the screen opens this confirmation ([backlog](../backlog.md)).

## Build

1. **Domain:** `LensTests` in `FiscalDomainTests`.
2. **Data:** `LensPrivacyTests` and `DeviceStoreTests` in `FiscalDataTests` (no CloudKit, out of the backup).
3. **Feature:** `LensSetupModelTests`, `LensModelTests` and `LensContextTests`; `LensPaletteSwatchTests` for the palettes.
4. **Texts:** pt-BR in the catalog.

## What is left to you

- Nothing in the console: the Lens uses neither CloudKit nor a server.

## History

| Date | Change or ADR |
| --- | --- |
| 2026-10-29 | [`app-1.0`](../changes/archive/2026-10-29-app-1.0/proposal.md) |
| 2026-10-29 | [`setup-lens-art`](../changes/archive/2026-10-29-setup-lens-art/proposal.md) (superseded) |
| 2026-10-25 | [0004](../adr/0004-lens-on-device-store.md) |

# 0014. Settings in the Hoje toolbar, not in a tab

- **Status:** Accepted
- **Date:** 2026-10-29
- **Change:** [`align-workspace`](../changes/archive/2026-10-29-align-workspace/proposal.md)

## Context

The template puts Settings (Ajustes) in a tab. Fiscal has five content tabs (Hoje, Região, Votações, Dinheiro and Fiscalizar, the last with `Tab(role: .search)`), and a sixth tab only for configuration would take space from the bar for something the person rarely opens. The brief records the user's decision: "Ajustes leave the tab bar and become a button in the Hoje toolbar, where the person also edits the Lens". The `byescaleira-sdd` skill (`settings-structure.md`) also fixes an order of groups that Fiscal adapts, because it has no subscription, language or backup.

## Decision

- On iPhone, iPad and visionOS, Ajustes opens from the Hoje toolbar: the `gearshape` button ("Ajustes") opens `Route.settings` on the Hoje stack, next to the `heart` button ("Quem você apoia"), which opens the Lens. On Mac, the same button is a `SettingsLink` to the system's Settings window. The link `fiscal://settings` opens Ajustes on Hoje.
- The order of the groups is fixed:
  1. **Seu Fiscal:** the Lens card (who you support, themes and appearance) and Artistas.
  2. **Aparência:** theme, accent color and app icon.
  3. **Seus dados e privacidade:** offline data, no account and no ads, investigations in iCloud, the Lens stays on the device, highlights on the lock screen (iOS only) and the privacy policy.
  4. **Fontes e método:** "Como medimos" and the official sources, when the list of sources loads.
  5. **Sobre:** guides (with the `guides` flag), what's new and "Sobre o Fiscal".
  6. **Desenvolvedor:** Debug only.
- A new group enters this list through an ADR that supersedes this one, or as a row inside an existing group.

## Consequences

- The tab bar holds only content; Ajustes stays one tap from Hoje and reachable by deep link.
- Shortcuts and guides that cite Ajustes say "Hoje › Ajustes", never "Ajustes tab".
- Interface tests and the script in [validation.md](../validation.md) open Ajustes from the Hoje toolbar.

## Alternatives considered

- **Ajustes tab:** a sixth tab, spends space on something rare and pushes Fiscalizar.
- **Ajustes in the profile menu or in search:** too hidden; the person looks in Hoje, where they also edit the Lens.

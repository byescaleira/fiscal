# Credibility (historical)

Frozen on 2026-10-29; the current truth is in [`spdd/prompt/FSC-004-202610291700-[Codify]-credibility.md`](../../spdd/prompt/FSC-004-202610291700-[Codify]-credibility.md).

How Fiscal shows numbers and texts without taking sides: source and date on each block, "—" for what is missing, comparison with peers by a public yardstick, weight of actions by band, the "Estimado" line on everything that is not an official number, and plain-language explanations generated on the device. It holds on all tabs, in the profile, in widgets and on share cards. The rule is in the [constitution](../constitution.md) (rule 14, [ADR 0012](../adr/0012-constitution-version-and-facts.md)); what is left to do is in [backlog.md](../backlog.md).

## Principles

- **Fact, not opinion.** Official numbers and texts as they came; no value adjective, assigned cause, grade or ranking of people.
- **Source and date on each block.** The reader knows where it came from and when it is from.
- **Absent is not zero.** Data that does not exist shows as "—", and a signal that was missing stays out of the calculation.
- **Estimated says why.** Everything that is not an official number shows, in one line, why it is estimated and what was left unmeasured.
- **Same yardstick for everyone.** Comparisons only with peers of the same office and the same house, with the method published in "Como medimos".

## Where it lives

| Target | What lives in it |
| --- | --- |
| `FiscalDomain` | `PublicFormat` ("—"), `PeerClassification` (labels, direction and weight bands), `WeightCoverage` (measured signals and the "Estimado" line) |
| `FeatureCore` (`PublicData/`) | `SourceFootnote`, `PeerBadge` and the peers' "Como medimos", `WeightMethodSheet` and `WeightMethodCards`, `IndicatorFormat` |
| `FeatureCore` (`Explain/`) | `Explainer` (Foundation Models), `ExplainerGuard`, `ExplainerCard`, `Explanation` |
| `server/` (`internal/publicdata`) | `benchmarks.go` (quartiles and bands), weight of actions and `method/weight.json` |

## Mechanics and rules

### Source and date

- The footer joins the source names without repeating them, separated by commas: "Fonte: X, Y · atualizado DD/MM, HH:MM" with the most recent date; with no date, "Fonte: X"; with no source, no footer. Long dates come out as DD/MM/AAAA.
- Used in the profile, in Região, in the highlights of Hoje, in Memória and on indicator cards.

### Missing data

- Missing (or non-finite) money, numbers and percentages show as "—" (`PublicFormat.missing`, `IndicatorFormat`).

### Comparison with peers

| Indicator | Direction | Above p75 | Between p25 and p75 (inclusive) | Below p25 |
| --- | --- | --- | --- | --- |
| Presença | "Mais alta é melhor." | Melhor que a média | Na média | Pior que a média |
| Cota (cents per month of term) | "Mais baixa é melhor, por mês de mandato." | Pior que a média | Na média | Melhor que a média |
| Propostas | no direction ("mais propostas não quer dizer propostas melhores") | Mais ativo que a média | Na média | Menos ativo que a média |
| Discursos | no direction | Mais ativo que a média | Na média | Menos ativo que a média |

- The percentile is by linear interpolation among peers with data; with fewer than 5 peers (`BenchmarkMinPeers`), there is no classification.
- Colors: better in olive (`retroOlive`), worse in rust (`retroRust`), more and less active in denim blue (`retroDenim`), on average in secondary gray. Color is never the only signal: the label goes with it.
- The rows show the year's value and the house median (Senado, Câmara, Assembleia or Câmara Legislativa do DF) and the average band (p25 to p75) with the number of peers.
- The peers' "Como medimos" explains the yardstick and says that a missing number never counts as zero.

### Weight of actions

| Weight | Band |
| --- | --- |
| 70 or more | Alta relevância |
| 40 to 69 | Média relevância |
| below 40 | Baixa relevância |

- Weight = round(0.5 × repercussion + 0.5 × impact), or only the impact when no repercussion signal was measured.
- Repercussion signals and weights: news 0.40, news that cite the politician 0.20, the politician's Wikipedia 0.25, the topic's Wikipedia 0.15; the average uses only the measured signals.
- On screen, the weight shows as a band; the number stays in the detail ("Peso N de 100"), with the repercussion and impact chips.
- The weight orders and highlights; it never qualifies.

### The "Estimado" line

- Full coverage: no line. Partial: "Estimado: repercussão medida só com X; faltou Y nesta carga." Impact only: "Estimado: peso só pelo impacto; nenhum sinal de repercussão foi medido nesta carga (faltaram …)." Bluesky always shows as absent and does not change the confidence.
- The same rule holds outside the weight: topics suggested in the Lens, profile topics, Comparar and the Fiscalizar investigations show their own "Estimado: …" line next to them.

### Explanations generated on the device

- They use Foundation Models' `SystemLanguageModel.default`, only on the device and only when the model accepts pt-BR; greedy sampling, up to 220 tokens, cache of 200 explanations.
- Instructions: only facts, up to 3 sentences, no value adjective and no side.
- Input: the explanation topic (attendance, bills, speeches, allowance, term numbers, vote, count, price, bars and topic pace), the facts and the fixed text.
- The fixed text, written by rule, shows first and stays when the model is not available, there are no facts, generation fails or the guard refuses.
- The guard refuses a value word that is not in the facts and any number that is not in the facts.
- Only when the model's text shows, the seal says "Explicação gerada pela Apple Intelligence no seu iPhone · pode errar; vale o texto oficial" (or iPad, Mac, Apple Vision Pro).

## Build

1. **Domain:** `PublicFormatTests` and the classification and coverage tests in `FiscalDomainTests`.
2. **Feature:** `SourceFootnoteTests` in `FeatureCoreTests`; tests of the models that assemble the rows (`ProfileModelTests`, `CompareModelTests`, `LensSetupModelTests`).
3. **Server:** `internal/publicdata` (quartiles, minimum of 5 peers, weight bands), with `go test ./...`.
4. **Texts:** pt-BR in the catalog; text that qualifies a person, vote or party is a review blocker.

## What is left to you

- Neutrality review of the texts before each version.

## History

| Date | Change or ADR |
| --- | --- |
| 2026-10-29 | [0012](../adr/0012-constitution-version-and-facts.md) |
| 2026-10-29 | [`app-1.0`](../changes/archive/2026-10-29-app-1.0/proposal.md), with the [weight](../changes/archive/2026-10-29-app-1.0/weight.md) |

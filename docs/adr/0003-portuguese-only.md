# 0003. Fiscal is Brazilian Portuguese only

- **Status:** Accepted
- **Date:** 2026-10-25
- **Change:** none (removing the other languages becomes its own change)

## Context

The template's constitution sets English as the primary language and a catalog with 10 languages. Fiscal is about Brazilian politics: representatives, votes and elections in Brazil, with official sources in Portuguese, for a Brazilian audience. The user decided on 2026-10-25: "it is an exceptional case", Portuguese only.

## Decision

1. The app, the widgets, the Live Activity, the notifications and the Fiscal site ship **only in Brazilian Portuguese** (`pt-BR`).
2. **Code stays in English**, including the catalog keys. The catalog keeps only the `pt-BR` translation of each key, and the app's development region becomes `pt-BR`.
3. Settings no longer has the language choice.
4. The end-of-count push on the server stays in Portuguese.

## Consequences

- Less work per screen (one language only) and more carefully written texts for the real audience.
- Rule 6 of the constitution gets the Fiscal exception, in the same commit.
- One change is left to do: remove the other 9 languages from the catalogs and from `knownRegions`, switch the development region to `pt-BR`, remove the language section from Settings and the tests that depend on it, and adjust the site.
- The plugin audit may demand the 10 languages; the exception goes in `.byescaleira-sdd.json › allow`, citing this ADR.

## Alternatives considered

- **Keep the 10 languages:** translation cost on every screen for an audience that does not exist.
- **English and Portuguese:** it would only help the Apple jury read the app; the jury judges the app in its own market, and the captures and the video can have subtitles.

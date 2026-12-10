# 0005. Data load in its own process, with links and slugs kept on the server

- **Status:** Accepted (2026-10-29)
- **Date:** 2026-10-25
- **Change:** [`app-1.0`](../changes/archive/2026-10-29-app-1.0/proposal.md)

## Context

1.0 publishes profiles, votes, spending, the agenda and the day's summary as static files ([ADR 0002](0002-static-first-server.md), [contract](../changes/archive/2026-10-29-app-1.0/contract.md)). The data comes from six official sources with different formats, limits and schedules, and the same politician appears in several of them without a published common key. The live vote count already runs in the `fiscal-api` container and cannot stop because of the load.

## Decision

1. **A binary of its own, `fiscal-ingest`, in the same image**, in a second `compose.yaml` service (`fiscal-ingest`): no port, `read_only`, no capabilities, writing only to `/data` (volume `ingest-data`) and to `/public`. A full load daily and a live update every 10 minutes.
2. **One package per source** (`internal/sources/{camara,senado,tse,ibge,receita,assembleias}`) that only reads and converts, and an `internal/publicdata` package that links the bases and builds the contract files. The atomic write with `.gz` moved out of the vote count into `internal/publish`, used by both processes.
3. **Links:** CPF between the Chamber and the TSE; name + state + office + year between the Senate and the TSE, only with a single result. The CPF is not published: internally it becomes a hash with a fixed prefix.
4. **Who holds the office** follows the house (Chamber, Senate and, where it exists, the assembly's SAPL); what only the TSE reports (president, governors, state deputies) follows the 2022 result, with the rule of stepping down from office (art. 14, § 6): the head of the Executive who ran for another office in 2026 resigned, and the vice takes over.
5. **Stable slugs per record** (`DATA_DIR/slugs.json`): a slug given to a person does not change or pass to someone else when a namesake appears.
6. **Stable source dates** (`DATA_DIR/sources.json`): a source's `updatedAt` only changes when its data changes, so the files are not rewritten (and the `ETag` does not change) without news.
7. **Fail closed:** a required source that fails, or a list smaller than expected, stops the load without publishing; an optional source becomes `null` with `coverage` explaining.

## Consequences

- The vote count and the load come up and go down separately; restarting the vote count no longer deletes the load's files (only `races*`).
- The server keeps state that needs a backup: `slugs.json` (losing the file may swap slugs of namesakes) and the download cache (losing it only costs time and bandwidth).
- Coverage of governors and state deputies depends on the 2022 + 2026 rule: vacancies by death, removal or leave without a record in the SAPL do not show up.
- The `mem_limit` of 1536m is an estimate with slack: the limited load (AC, 2026, with the Chamber's national files) peaked at 108 MiB; the national one has not been measured yet. The disk cache is in the hundreds of MiB to 1 GiB range.

## Alternatives considered

- **An `ingest` mode inside `liveresults-server`:** a single process, but a failure or memory spike in the load would take down the vote count on election day.
- **Database (SQLite or Postgres):** would make queries easier, but the contract is ready-made files and the standard library is enough to generate them; it is left for when there is history of several legislatures.
- **Slug computed on every load:** simpler, but a new namesake would change the slug of someone already saved on devices.

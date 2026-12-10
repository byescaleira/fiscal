# 0006. The load keeps everything in a SQLite with history, and the public files come out of it

- **Status:** Accepted
- **Date:** 2026-10-25
- **Change:** [`app-1.0`](../changes/archive/2026-10-29-app-1.0/proposal.md)

## Context

`fiscal-ingest` ([ADR 0005](0005-data-ingest-process.md)) reads the sources, builds the set in memory and writes the static files; what was read is kept nowhere except the download cache. A required source being down stops the whole load, and nothing keeps what changed from one day to the next (party switch, status, vote, spending, price). The user asked, on 2026-10-25, for a backend that stores everything and syncs by itself, and decided: SQLite inside the service itself, with the pure Go dependency `modernc.org/sqlite`, and a daily backup.

## Decision

1. **A SQLite database is the source of truth and the history of the load:** `STORE_PATH` (default `DATA_DIR/fiscal.db`), WAL mode, `synchronous=NORMAL`, `temp_store=MEMORY` (the container is `read_only`), a single connection, `0600` files. The schema is versioned in `schema_migrations` and migrates at boot; a database newer than the binary brings the process down (fail closed).
2. **Exception to the "standard library only" rule:** `modernc.org/sqlite` v1.60.1 (pure Go, `CGO_ENABLED=0` still holds), only in `fiscal-ingest`, package `internal/datastore`. The vote count (`liveresults-server`) does not import the package. `go.sum` goes in the repository and in the image (`go mod verify` in the build).
3. **Nothing is deleted when the source changes.** Every data table has `source`, `key`, `hash`, `payload` (JSON), `valid_from`, `valid_to`, `first_run` and `seen_run`. Reading the same thing again only marks `seen_run`; different content closes the current version (`valid_to`) and opens another; what disappeared from a full reading of the source is closed, never deleted. The tables: `people`, `mandates`, `votes`, `ballots`, `propositions`, `expenses`, `places`, `city_officials`, `snapshots` (generic by source and key) and `series` (historical series by `series_id`, `scope` and `date`).
4. **CPF never in clear in the database:** before writing and before linking bases, the CPF becomes the internal key `cpf:<hash>` (`publicdata.CPFKey`, now idempotent). The link only compares equality, so the result is the same.
5. **Each run is recorded** in `sources_runs` (start, end, state `ok`, `failed`, `fallback` or `skipped`, counts and error), one row per run and one per source. The summary, without error or path and without secrets, goes to `PUBLIC_DIR/v1/status.json`.
6. **The server stays static** ([ADR 0002](0002-static-first-server.md) still holds for requests): no public read touches the database. The files are now generated from what is stored: with the source read, the content written is the one published; with the source down, the load uses the last stored reading of that source, keeps its `updatedAt` and marks `fallback`. With nothing stored, the earlier flow applies (a required source stops the load; an optional one becomes `null`). This replaces item 7 of ADR 0005 only when there is a stored reading.
7. **Daily backup** after the first successful full load of the day: `VACUUM INTO` to `DATA_DIR/backups/fiscal-AAAA-MM-DD.db` (a consistent copy with the database open), keeping the `BACKUP_KEEP` newest (default 14). **Restore:** with the service stopped, `fiscal-ingest -restore <arquivo>` checks `PRAGMA integrity_check`, swaps the database by atomic write and deletes `-wal` and `-shm`.

## Consequences

- A required source being down no longer takes down the day's publication, and the age of each piece of data is visible in `updatedAt` and in `status.json`.
- The history allows answering "since when" and "what changed" (party, status, mandate, spending, vote, price) without redoing the load.
- The disk grows: the national load stores roll-call votes (hundreds of thousands of rows per year) and spending; each backup is a whole copy. Watch `ingest-data/` and `ingest-backups/`.
- The full load gets slower (one transaction per source); the live update only writes the day's votes and agenda.
- New obligation: copy `ingest-backups/` off the VPS from time to time; a backup only on the same machine does not protect against losing the disk.
- `slugs.json` and `sources.json` stay as they are; they may move into the database later.

## Alternatives considered

- **Keep only JSON files in `DATA_DIR`:** no history or queries, and each new source would invent its own cache format.
- **Postgres in another container:** one more service to operate and protect on a shared VPS, for a single writer.
- **SQLite with `mattn/go-sqlite3`:** requires CGO and a C toolchain in the image; `modernc.org/sqlite` is already the workspace standard (`crunchy`).

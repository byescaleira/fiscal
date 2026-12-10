# 0002. Static-first server: everything ready, nothing computed per access

- **Status:** Accepted; items 5 (push at scale, per channel) and 6 (token registration as the only public write) were superseded by [0028](0028-app-reads-only-from-cdn-and-local-alerts.md): the app does not receive push or register a token, and the VPS has no public write
- **Date:** 2026-10-25
- **Change:** [`live-results`](../changes/archive/2026-10-29-live-results/proposal.md)

## Context

The VPS is simple (2 vCPU, ~8 GB, several services sharing the machine), and the app can have millions of simultaneous accesses on election day or on an important voting day. The user asked, on 2026-10-25: everything cached, no lookup on the server and no processing per access.

## Decision

1. **No read calls code.**
   - The load and the poller generate ready JSON files, and a `.gz` version of each, in a public folder.
   - Caddy serves those files (`file_server` with `precompressed gzip`), with `Cache-Control: public` and `ETag`.
   - Go is never on the read path.
2. **A CDN in front before launch.**
   - The public folder is published to a CDN (Vercel or Cloudflare), and the VPS becomes only the origin.
   - Until then, Caddy serves the static files directly.
3. **Search is done on the device.**
   - The app downloads a compact index (name, office, state, party, slug) and searches locally.
   - The server has no search route.
4. **Profiles, lists and votes are files by key.** Examples: `v1/politicians/{slug}.json`, `v1/votes/{id}.json`, `v1/lists/{area}-{uf}.json`. They are regenerated only when the source changes.
5. **Push at scale, per channel.**
   - The Live Activity will move to APNs broadcast channels (iOS 18+): one message per race or vote, whatever the number of people.
   - Registration by token stays only while the app is on TestFlight.
6. **The only public write** is token registration (small, with a rate limit and a cap), and it goes away with broadcast.

## Consequences

- The VPS handles the peak because it only serves small, already compressed files; with the CDN, almost nothing reaches it.
- The load gets heavier: it has to generate and delete files, and the total size of the public folder has to be watched.
- The search index ships with the app and is updated by a versioned file. Free-text search of the content (for example, the summary of the proposals) also becomes an index downloaded per topic or is left for later.
- The backend rule "`Cache-Control: no-store` on a response with data" still holds for personal data, which this service does not have. For public data, `public` with a short validity applies.

## Alternatives considered

- **Dynamic API with in-memory cache:** every access still goes through Go, and millions of connections take the VPS down before the cache helps.
- **App reading the TSE CDN directly:** works for the vote count, but ties the app to the TSE format and does not serve the other data. It stays as plan B for the vote count, if the VPS goes down.

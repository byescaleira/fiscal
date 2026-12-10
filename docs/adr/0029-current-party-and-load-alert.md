# 0029. The office in exercise uses the most recent party, and the load warns when it fails

- **Status:** Accepted
- **Date:** 2026-11-03
- **Change:** [FSC-017](../../spdd/prompt/FSC-017-202611031133-[Feat]-current-party-and-load-alert.md)

## Context

The same person appeared with two parties in 259 cases, because the office in exercise of governor, vice governor and state deputy keeps the party of the 2022 candidacy. And the load sat stopped for 6 days with nobody knowing, because the daily Docker cleanup deleted the images.

## Decision

1. When the office in exercise comes from the TSE, its party is that of the person's most recent candidacy. An office that comes from the Chamber or the Senate keeps the party from the API.
2. The candidacy history does not change: each election keeps its party.
3. The Fiscal images have the `fiscal.sha` label, and the Docker cleanup does not delete them.
4. After each run, a script counts the consecutive failures and the age of the data. With 6 failures or data older than 48 hours, it warns once through a private ntfy topic, and warns again when it recovers. A divergence in the weekly check (code 3) does not count as a failure and warns at once.

## Consequences

- Whoever switched party and ran again appears with the new party on all screens.
- Whoever switched party and did not run keeps the one from the last candidacy, until a newer source.
- A third-party service comes in, ntfy. The message carries no one's data, and the topic stays in `secrets/`.

## Alternatives considered

- **Show both parties, by term:** more exact for the past, but it is what caused confusion, and the user wants a single answer.
- **E-mail or only the dashboard:** e-mail goes unnoticed, and the dashboard would not have prevented the 6 stopped days. The user chose the notification.

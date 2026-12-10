# 0017. Store privacy label with the tokens and keys kept on the server

- **Status:** Superseded by [0028](0028-app-reads-only-from-cdn-and-local-alerts.md) (accepted on 2026-10-29)
- **Date:** 2026-10-29
- **Change:** [`align-workspace`](../changes/archive/2026-10-29-align-workspace/proposal.md)

## Context

The brief and the store page counted on the "Data Not Collected" label. The app has no account, no ads and no third-party analytics, and the Lens never leaves the device. But the server (`server/`, `fiscal-api`) stores three things that come from the device:

| What | When | For how long |
| --- | --- | --- |
| Push token of the vote-count Live Activity, with the race and the environment | The person follows a race | Until the race ends or 12 h (`registrationTTL`); 50,000 in total, 20 per origin |
| Push-to-start token of the highlight Live Activity, with the environment | On by default in Settings › Your data and privacy | 30 days without renewal; 200,000 in total, 100 per origin |
| App Attest public key and the key id | Before the first token registration | Up to 400 days without use (`appattest/service.go`) |

The IP enters only as a salted hash for the per-origin limit and is not stored. None of this is linked to a name, an account or the Lens. Apple defines "collect" as transmitting data off the device and keeping it longer than needed to serve the request; tokens and keys kept for days or months fall under that definition, even when anonymous.

## Decision

- Declare in App Store Connect, under App Privacy: **Identifiers › Device ID**, **not linked to the person**, **no tracking**, purpose **App Functionality**. No other category.
- In the privacy policy on the site, list the three outputs above with the retention period of each, and say how to turn off the highlight on the lock screen.
- Every new output of data from the device (token, key, identifier, report) changes this ADR, the policy and the label before going to the store.

## Consequences

- The "Data Not Collected" badge no longer holds; the text of the store, the site and the brief says "no account, no ads and no tracking", which is still true.
- The security reviewer checks, at every server change, that the periods in the table are still those in the code.
- If Apple accepts push tokens as data not collected, a new ADR that supersedes this one and a label change are enough; the opposite (declaring less than what is stored) risks rejection and breaks the credibility rule.

## Alternatives considered

- **"Data Not Collected":** simple and nice, but inaccurate while the server keeps tokens for up to 30 days and keys for up to 400 days.
- **Shorten the periods until they fit "not collected":** the App Attest key has to last as long as the app is installed, or each registration would ask Apple for a new attestation.
- **Turn the highlight off by default:** reduces how many people send a token, but does not change the label category; it stays as a separate product decision.

# 0020. Share to social networks without a third-party SDK

- **Status:** Accepted (2026-11-01)
- **Date:** 2026-10-31
- **Change:** [`FSC-010`](../../spdd/prompt/FSC-010-202610312345-[Feat]-share-flow-by-network.md)

## Context

The user wants sharing to take the finished poster to Instagram, TikTok, Facebook and WhatsApp, with video. What the networks offer (research [2026-10-31-social-sharing](../research/2026-10-31-social-sharing.md)):
- **Instagram and Facebook Stories:** open through the app with the pasteboard keys, but require a published Meta App ID.
- **TikTok:** asks for the Share Kit, with a registered app, `client_key` and access to Photos.
- **WhatsApp:** has no current official API for media.

Fiscal promises to collect nothing from the person (ADR 0017) and to avoid dependencies.

## Decision

- **Instagram and Facebook Stories:** open through the pasteboard keys (`instagram-stories://share`, `facebook-stories://share`), with the Meta App ID in `Info.plist` (`FiscalMetaAppID`) and the pasteboard expiring in 300 s. Never add the Meta SDK.
- **TikTok:** save to Photos, with add-only permission, and open the app. The Share Kit only comes in with a new ADR, after the app is registered on TikTok for Developers.
- **Feed, WhatsApp and the rest:** use the system sheet with the file and the caption.
- **Network identity:** identify each network by its written name and a generic SF symbol. Never use a third-party logo.
- **Format:** the animated poster is MP4 H.264. Never GIF.

## Consequences

- **Benefits:**
  - no SDK, no collection and no new privacy review;
  - the fallback path remains when the App ID or the network's app is missing.
- **Obligations:**
  - the user creates and publishes the app on Meta for direct sending to work;
  - TikTok requires one more step from the person (choosing the file in Photos);
  - Stories QA only runs on the iPhone, with the App ID.
- **Files that change together:**
  - `Info.plist` gains `FiscalMetaAppID`, `LSApplicationQueriesSchemes` and `NSPhotoLibraryAddUsageDescription`;
  - the entitlement gains `applinks:fiscal.byescaleira.com`.

## Alternatives considered

- **Meta SDK (FBSDKShareKit):** a large dependency that collects events, and the pasteboard keys are enough.
- **TikTok Share Kit now:** depends on registration and read access to Photos; it stays for when the app is registered.
- **GIF:** no official acceptance on the networks and heavier than MP4.

# 0004. The Lens lives in a device-only store; follows live in private iCloud

- **Status:** Accepted (2026-10-29)
- **Date:** 2026-10-25
- **Change:** [`app-1.0`](../changes/archive/2026-10-29-app-1.0/proposal.md)

## Context

The [brief](../brief.md) says the Lens and the political positioning "stay only on the device" and "never leave in the server backup": political opinion is sensitive data under the LGPD (art. 5, II, and art. 11). Who the person follows also stays on the device, with "optional iCloud". `FiscalDatabase` synced all of SwiftData with the private CloudKit (`iCloud.fiscal`) on signed devices.

## Decision

1. Fiscal's SwiftData opens **two configurations** in the same `ModelContainer`, with the same `FiscalSchemaV1`:
   - `Device` (`Device.store`): `LensEntity`, always with `cloudKitDatabase: .none`;
   - `Fiscal` (`Fiscal.store`): `FollowEntity`, with the private CloudKit when sync is on.
2. `FiscalSchemaV1.deviceModels` and `cloudModels` separate the two sides; `initializeCloudSchema` only sends `cloudModels` to CloudKit.
3. Nothing from the Lens goes to the Fiscal server or to telemetry. The only way out is the export the person asks for (`DataArchive`, with the Lens and the follows).

## Consequences

- The Lens does not show up on another device of the same account: each device picks its own (the setup is short).
- Follows may arrive duplicated through CloudKit; `FiscalStore` reads one per `slug` and writes without repeating.
- A test (`DeviceStoreTests`) ensures `LensEntity` never enters `cloudModels`.

## Alternatives considered

- **Everything in the private CloudKit:** simpler, but political opinion would leave the device, against the brief.
- **Lens in `UserDefaults`:** it goes into the device backup all the same and departs from the project's SwiftData pattern.

### Fixed

- Fail immediately in `nsgo publish ios|macos` when `altool` exits 0 with `BUILD-STATUS: FAILED` or `IMPORT-STATUS: FAILED`, surfacing the extracted `PROCESSING-ERRORS` instead of waiting until timeout.
- Reuse and rename an existing `PREPARE_FOR_SUBMISSION` App Store version via `PATCH /v1/appStoreVersions/{id}` when no version matches the target `versionString` (including in `-dry-run` and `publish release -plan`), avoiding HTTP 409 creation errors.
- Omit `whatsNew` (`release_notes`) on initial App Store releases that have no prior released version for the platform (with a warning and 409 fallback) while keeping `whatsNew` on update versions.
- Include deterministically sorted `meta.associatedErrors` resource paths and details when formatting App Store Connect API error responses.

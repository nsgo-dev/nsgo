### Added

- Warn on unknown static Tailwind classes in Go code during `nsgo check`. (#5433, #5434)
- Add `-format json` to `nsgo check` for structured diagnostics on stdout. (#5433, #5434)
- Log warnings when `ContextMenu` has no `Trigger` or `NavPage` renders outside a `NavStack`. (#5433, #5434)

### Fixed

- Refuse app IDs containing a colon as data directory names, falling back to `default`. (#5433, #5434)
- Validate image `@<n>x` density suffixes strictly and reject invalid declared asset sizes. (#5433, #5434)
- Sniff SVG documents whose doctype internal subset contains `]` or quotes in entities or comments. (#5433, #5434)

### Added

- Declare third-party notices for bundled non-Go assets (3D models, textures, fonts, audio) under `licenses.notices` in `nsgo.yaml`, appending deduplicated verbatim files and structured attributions into `THIRD_PARTY_NOTICES.txt` and `core.ThirdPartyNotices()` on every target (#4159).

### Fixed

- Treat an explicit `=N` plural selector as covering a language's CLDR plural category whose only integer member is `N` (such as Arabic's `zero` = 0, `one` = 1 and `two` = 2) so `nsgo i18n` no longer emits false missing-case warnings (#4171).
- Populate `build.Default.GOROOT` from `go env GOROOT` when empty in source-importer tests so `TestSkills`, `TestFuncFieldsBindTheirValue` and `TestJavaProtocolMatchesTheDriver` pass under `GOFLAGS=-trimpath` (#4143).

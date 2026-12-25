# Changelog fragments

Each pull request with a user-visible change adds a kebab-case file here (such as `keep-caret-after-paste.md`) instead of editing `CHANGELOG.md`, so concurrent branches never conflict. `CHANGELOG.md` has no `## [Unreleased]` section.

```markdown
### Fixed

- Keep the caret after a paste on Linux. (#12 by @alice)
```

## Rules

- Use only Keep a Changelog `###` headings: `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`, and `Security`. A fragment holds only those headings and single-line `- ` bullets.
- Write one short sentence per bullet (≤120 characters excluding trailing references), starting with a verb, with no semicolons, multiple sentences, or continuation lines. State only the user-visible outcome.
- End each bullet with its issue/PR numbers and contributor handles, such as `(#12 by @alice)` or `(#38, #40 by @bob, @carol)`.
- Prefix breaking changes with `Breaking:` under `### Changed` or `### Removed`, naming at most the replacement (for example, `- Breaking: Remove Chip in favor of Switch. (#34 by @alice)`). Put short migration diffs in `### Migrating from <version>` at release time rather than in fragments.
- Record a rename or move that keeps a `//go:fix inline` forwarding declaration under `### Deprecated`, not as a break (for example, `- Deprecate Bounds in favor of Frame, which go fix applies. (#35 by @alice)`), and its removal in the next minor release under `### Removed` with `Breaking:` ([renames and moves](../docs/architecture/api-stability.md#renames-and-moves)).
- Run `go run ./tools/changelog check` (also run by `go tool nsgo test ./tools/changelog`) to validate fragments.

## Releasing

Run `go run ./tools/changelog release X.Y.Z` on a `chore/release-X.Y.Z` branch from an up-to-date `main`. It rewrites `CHANGELOG.md` with `# Changelog` and a flat `## [X.Y.Z] - YYYY-MM-DD` section built from the fragments (replacing the previous release's section), deletes the fragments, checks `commandReleases`, and rebuilds the Android runtime via `android-runtime.yml` when its Java inputs changed (`-no-runtime` skips the rebuild). It then prints the release's fix metrics since the previous `vX.Y.Z` tag: fix commits, the share that mainly changed lines written since that tag (by `git blame` at each fix's parent, tests excluded), how many of those fixed an earlier fix, and the issues labeled `regression` opened since (counted through `gh`, skipped with a note without it). `go run ./tools/changelog metrics [BASE [TIP]]` reruns them for any range, such as `v0.6.0 v0.7.0`.

Before merging the release PR, edit the generated section for clarity: add a one-sentence opening summary, write 2–4 `### Highlights` bullets (without repeating them below), merge related bullets into concise user outcomes, and add `### Migrating from <previous>` for breaking changes. After merging, run `gh workflow run release.yml -f version=X.Y.Z` to test, tag `vX.Y.Z`, and publish the release. `CHANGELOG.md` keeps the latest release's notes until the next release overwrites it; older release history lives on [Releases](https://github.com/nsgo-dev/nsgo/releases).

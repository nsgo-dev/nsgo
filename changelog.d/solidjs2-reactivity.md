### Added

- Add two-phase `core.Watch` and `core.WatchFunc` effects with tracked deduplicated compute, untracked apply, and per-run cleanup scopes.
- Add `core.NewAsyncMemo`, `core.NewAsyncMemoFunc`, and `core.Resource.Await` for lazy, graph-native async propagation.
- Add `core.IsPending`, `core.Latest`, and `core.NewAsyncTransition` to inspect pending reads and keep previous UI visible during refreshes.

### Changed

- Upgrade `core`'s reactive graph with positional link reuse, O(1) deduplication, static `renderEffect` pruning, and graph-native `core.Suspense` tracking.
- Compute `core.NewMemo` and `core.NewMemoFunc` lazily on first read instead of eagerly at creation, and auto-sleep unobserved memos on upstream writes.

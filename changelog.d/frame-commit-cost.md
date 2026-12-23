### Added

- Report named per-phase commit timings and layout, text, style, and list cache-hit counts in `PerfMonitor` and traces. (#5520, #5521 by @oneo-me)

### Changed

- Measure steady frame rates over their frame span and drop only after two refreshes without a frame. (#5520, #5521 by @oneo-me)
- Cache page origins per node epoch instead of walking ancestors on repeated lookups. (#5520, #5521 by @oneo-me)
- Share prepared texts within commits, prepare CoreText batches on threads, and reuse equal text layouts across commits. (#5520, #5521 by @oneo-me)
- Reuse finished-paragraph DirectWrite typesetting across commits when long texts grow on Windows. (#5520, #5521 by @oneo-me)
- Compact parent child lists once per batch in HarmonyOS's touch tree and skip non-modal cover scans in the terminal. (#5520, #5521 by @oneo-me)

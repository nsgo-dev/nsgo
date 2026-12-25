### Fixed

- Reset active sessions, empty the sink and report derived state on programmatic `Editor` text replacements. (#5227)
- Keep late controlled `Editor` echoes from replacing text during long typing bursts. (#5227)
- Match multi-byte and empty bracket pairs in `Editor` without splitting UTF-8 characters. (#5227)

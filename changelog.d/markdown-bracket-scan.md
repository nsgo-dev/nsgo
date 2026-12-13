### Fixed

- Keep Markdown bracket parsing linear: match every `[` with its `]` in one pass instead of rescanning to end-of-text for each unmatched open (#4426 by @saieshshirodkar).

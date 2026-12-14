### Fixed

- Prevent overlapping or re-entrant `core.ManualClock.Advance` and `Jump` calls from rewinding clock time when an earlier callback resumes (#4300).

### Fixed

- Lock partial update downloads across processes with flock on Unix and LockFileEx on Windows. (#5704, #5705 by @oneo-me)
- Swap macOS app Contents in place during self-updates to keep the .app directory inode and Dock tile. (#5704, #5705 by @oneo-me)
- Resolve origin-absolute and query-bearing manifest URLs without leaking query parameters into filenames. (#5704, #5705 by @oneo-me)
- Ignore SemVer build metadata when comparing offered update versions. (#5704, #5705 by @oneo-me)
- Fall back localized release notes one BCP 47 subtag at a time before using default notes. (#5704, #5705 by @oneo-me)

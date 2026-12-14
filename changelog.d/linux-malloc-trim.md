### Fixed

- Trim retained glibc heap arenas on Linux via coalesced optional `malloc_trim(0)` calls after view-destroy batches, surface teardowns and memory-pressure trims (#4408, #4551 by @oneo-me).

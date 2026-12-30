### Changed

- Reduce diff parsing, Myers alignment, and inline word-diff latency and memory allocations.
- Speed up streaming Markdown textview updates, table layout, and AST diffing with lower memory use.
- Lower per-line syntax highlighting and rich-editor Markdown/HTML parsing allocations.
- Eliminate heap allocations on single-ref hit testing in core.

### Changed

- Optimize `base/diff` patch parsing, Myers edit-script trace allocation, inline word tokenization, and patch text assembly.
- Replace `reflect.DeepEqual` with typed AST comparisons in `base/textview`, measure table cell widths without intermediate `PlainText` allocations, and add fast paths for inline math padding, `PlainText`, and `spansText`.
- Slab-allocate per-line syntax tokens in `base/internal/syntax` and precompute static syntax theme token keys.
- Avoid intermediate slice allocations in `base/richeditor` Markdown/HTML parsing and inclusive mark filtering.
- Add a zero-allocation single-ref fast path for `core.Ref.HitTest`.

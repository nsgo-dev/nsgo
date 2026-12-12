### Fixed

- Keep deeply nested Markdown emphasis linear to parse: resolve delimiters over live tokens instead of rescanning collapsed spans, and stop opener searches at the last failed closer of their kind.

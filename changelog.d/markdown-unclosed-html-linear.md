### Fixed

- Keep Markdown text with unclosed inline HTML tags linear to parse: pair each raw HTML opener with its closer in one pass instead of rescanning the rest of the paragraph per opener, and join neighboring texts through one builder.

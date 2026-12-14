### Fixed

- Read a local image file on a network volume on Apple platforms in one pass into native memory before decoding it, so it stays in the system cache for the app's next reader of the same file instead of being read from the server again (#4533 by @jiaz).

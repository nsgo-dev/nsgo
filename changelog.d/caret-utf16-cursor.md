### Fixed

- Count caret UTF-16 offsets with a running cursor instead of rescanning the text prefix per line, so building carets for many-line text is linear instead of quadratic.

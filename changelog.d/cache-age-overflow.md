### Fixed

- Saturate overflowing `Age`/`max-age` header values in the image disk cache instead of wrapping the duration negative, which kept entries fresh for centuries.

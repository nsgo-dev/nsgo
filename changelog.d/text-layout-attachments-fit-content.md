### Changed

- Lay inline attachments out in their text's width, so their percentages resolve and wide content wraps. (#5180)
- Keep a wrapping text sized by its content no narrower than its longest word, as CSS's fit-content does. (#5180)

### Fixed

- Clear underlines below each run font's descenders on Windows and Linux, fallback fonts included. (#5180)
- Keep the underline of a clipped text's last shown line whole on Windows and Linux. (#5180)

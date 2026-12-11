### Fixed

- Size the terminal's block, hollow block and underline cursors to cover both cells of wide characters (#4174 by @houko).
- Serialize and coalesce `base/terminal` `Options.Conn` `Resize` and `ResizePixels` calls on a single goroutine so the remote end always receives the latest size in order (#4164 by @houko).

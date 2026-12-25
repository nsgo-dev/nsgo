### Changed

- Share `TextView` table columns by estimated content width and lay out streaming table rows in 32-row grid blocks. (#5230, #5231 by @oneo-me)

### Fixed

- Hold streamed Markdown heading `#` markers in `TextView` until heading text arrives. (#5230, #5231 by @oneo-me)
- Expand `TextView` code block action hit slop to reach touch and pointer accessibility targets. (#5230, #5231 by @oneo-me)
- Keep `TextView` code blocks left-to-right inside right-to-left layouts. (#5230, #5231 by @oneo-me)

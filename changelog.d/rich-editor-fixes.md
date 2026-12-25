### Fixed

- Collapse rich editor selections on PageUp/PageDown and resolve non-text selections on line-edge and vertical moves. (#5217, #5218)
- Keep rich editor line-end moves and kills on the current hard line and preserve carets after Unicode mandatory breaks. (#5217, #5218)
- End an active rich editor composition when an external document change alters the text around the caret. (#5217, #5218)
- Keep rich editor stored marks across plain-text pastes and pointer presses or taps on the caret. (#5217, #5218)
- Escape `!` before Markdown links on export and follow the schema's list item content expression on Markdown import. (#5217, #5218)

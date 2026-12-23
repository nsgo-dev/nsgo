### Fixed

- Flush pending throttled scroll offsets before subscribed drag, momentum, and scroll-end callbacks. (#5483, #5485 by @oneo-me)
- Pause list end-following while a user gesture owns the scroll and follow resize steps immediately. (#5483, #5485 by @oneo-me)
- Keep zero-height list rows in the render window and rest inverted lists above their trailing inset. (#5483, #5485 by @oneo-me)
- Mount destination edges before desktop Home/End scroll jumps so they land on the measured edge. (#5483, #5485 by @oneo-me)
- Let zoomed reveals and ScrollToEnd reach zoomed bounds and end instant ScrollTo moves with OnScrollEnd. (#5483, #5485 by @oneo-me)
- Keep buttons outside an unclipped parent clickable after scrolling and view culling. (#5483, #5485 by @oneo-me)

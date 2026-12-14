### Added

- The Windows video control bar matches the browsers': a round play button with the time at its left, volume and fullscreen buttons at the right, and a thin track across the bottom; the fullscreen button lifts the video over the whole window (#4510 by @kong6001).

### Changed

- Pressing a fullscreen video's picture toggles playback, and pressing the blank around it leaves fullscreen, as in a browser or a lightbox; blank areas of the control bar do nothing (#4510 by @kong6001).

### Fixed

- A fullscreen video's overlay drew shifted off the window — the tree draw's leftover painter transform — leaving its control bar invisible and unclickable (#4510 by @kong6001).

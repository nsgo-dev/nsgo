### Fixed

- Avoid Win32 UI-thread stalls on idle resume by caching Windows display metadata and loading frontmost hooks lazily. (#7501 by @mistotter)

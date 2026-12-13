### Fixed

- Refuse tray icon PNGs past the bitmap pixel cap from their header on Linux and Windows, instead of allocating the claimed bitmap before decoding (#4359 by @saieshshirodkar).

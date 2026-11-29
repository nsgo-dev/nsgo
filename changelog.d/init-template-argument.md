### Added

- `nsgo init` takes the template as its first of two arguments, such as `nsgo init tsx hello`, and a name that is neither built in nor a module path, such as `platformer2d`, creates the app from NSGo Game's template of that name (#2756 by @houko).

### Fixed

- A share extension whose executable has no `LC_MAIN` entry point is refused with the `_NSExtensionMain` entry App Store Connect requires, as one entering elsewhere is (#2756 by @houko).

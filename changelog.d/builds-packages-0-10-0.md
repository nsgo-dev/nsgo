### Added

- Accept SVG app icons via `icon.svg` and per-target icon fields in `nsgo.yaml`, rasterized in pure Go during packaging. (#5669, #5670 by @oneo-me)
- Add `dev.ignore` in `nsgo.yaml` and repeatable `-ignore` on `nsgo dev` to skip paths when watching for hot reload. (#5669, #5670 by @oneo-me)

### Changed

- Breaking: Leave non-store macOS packages unsigned without `-sign` or `sign.identity` (pass `-sign -` for ad hoc). (#5669, #5670 by @oneo-me)
- Decode Apple provisioning profiles in pure Go without `security cms -D`, avoiding keychain certificate imports. (#5669, #5670 by @oneo-me)
- Capitalize the first letter of `nsgo` step and completion lines and sanitize cross-platform packaged output stems. (#5669, #5670 by @oneo-me)
- Load the web WOFF/WOFF2 decoder on demand when no WOFF font ships and precompress `.br` and `.gz` sidecars in parallel. (#5669, #5670 by @oneo-me)

### Fixed

- Leave Tailwind and glass out of release builds whose code only has similar names, such as `Classify`. (#6336, #6393 by @houko)
- Keep Tailwind in release builds that use `ui.Settings`, whose last row's divider hides by a class. (#6336, #6393 by @houko)

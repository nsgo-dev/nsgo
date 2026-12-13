### Fixed

- Compare per-scale `Variants` in `ImageSource.Same` and include them in `ImageSource.Key`, so a variant-only change reaches the view instead of leaving the stale scale image mounted (#4471 by @saieshshirodkar).

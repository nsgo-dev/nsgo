### Changed

- Reduce heap allocations and mount time on large tree mounts and updates by pre-growing mount batches, reusing immutable view-style and props snapshots, trimming Tailwind/layout allocations, and packing `driver.MountItem` (#3299 by @Heyana).

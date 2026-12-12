### Fixed

- Clip multi-rect partial frames on Windows per damage rectangle with axis-aligned clips instead of a nested geometric mask `PushLayer`, and invalidate both swap-chain buffers after a failed draw, failed present, or `DXGI_STATUS_OCCLUDED` (#4382, #4383 by @oneo-me).

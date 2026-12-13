### Fixed

- Bound app disposal by the quit timeout on close: a cleanup that blocks `Dispose` no longer hangs platform termination past `QuitTimeout` plus grace.

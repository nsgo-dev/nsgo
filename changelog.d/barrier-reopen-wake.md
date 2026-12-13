### Fixed

- Return `ErrSurfaceClosed` from a barrier wait woken by a surface close-and-reopen, instead of reporting the never-applied commit as applied.

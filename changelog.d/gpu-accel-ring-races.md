### Fixed

- Make GPU `TLAS` and `BLAS` `Valid` and `Epoch` safe to call from any goroutine. (#6015 by @houko)
- Make GPU `RingBuffer` `TotalSize`, `FramesInFlight` and `SlotOffset` safe to call from any goroutine. (#6015 by @houko)

### Fixed

- Publish `audio/sequence`'s `Track.EndFrame` as soon as the final sample is rendered even when it fills the render buffer exactly, without waiting for another render callback (#4283 by @houko).

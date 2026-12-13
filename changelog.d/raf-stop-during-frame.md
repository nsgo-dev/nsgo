### Fixed

- Honor `RequestAnimationFrame`'s `stop` for callbacks already taken into the running frame, instead of running a callback cancelled by an earlier callback in the same frame (#4481 by @saieshshirodkar).

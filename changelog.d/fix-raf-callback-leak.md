### Fixed

- Unlink pending `Scope.RequestAnimationFrame` callbacks on owner disposal and clear vacated queue slots on cancellation without quadratic teardown (#4313, #4567 by @oneo-me).

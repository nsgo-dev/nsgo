### Fixed

- Retire scope cleanup handles when closing `audio.Player`, `audio.Sound`, and `audio.Output` (and when sound loads finish or `audio.OnAllowed` fires) so long-lived scopes do not retain closed audio resources, source bytes, or callbacks (#4311 by @oneo-me).

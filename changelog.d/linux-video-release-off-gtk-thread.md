### Fixed

- Changing or clearing a `Video`'s source on Linux no longer freezes the app when GStreamer before 1.24.11 (Ubuntu 24.04 ships 1.24.2) deadlocks tearing down a source it is still typefinding, nor crashes when the closed player's last reference drops on its own thread: the player is released on a goroutine of its own, after its pipeline settles (#4385).

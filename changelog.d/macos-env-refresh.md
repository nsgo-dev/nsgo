### Fixed

- Stop macOS apps re-rendering on every frame of a display brightness ramp and asking AVFoundation for the camera on every environment refresh: the camera is probed once and followed through device connect and disconnect notifications, display and backing-scale notifications arriving in one run loop turn refresh once, and a change of `HDRHeadroom` alone updates the environment at most four times a second, ending with the settled value (#2813 by @houko).

### Fixed

- Keep the running app's `.app` bundle on macOS when a full `nsgo dev` rebuild fails, by building it in a sibling directory and swapping it in only once it succeeds, as Linux does (#4049).

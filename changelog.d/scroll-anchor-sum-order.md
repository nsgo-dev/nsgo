### Fixed

- Keep an `AnchorContent` scroll view still on a 3x display, where it scrolled by one float32 ULP every layout round while nothing moved, which kept an idle chat transcript committing and, under `nsgo test`, failed the commit check (#3342).

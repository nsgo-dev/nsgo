### Fixed

- Route background download subscriptions by task ID before posting to the engine and share the initial task snapshot so registering per-task listeners no longer replays all tasks across unrelated subscribers (#4317).

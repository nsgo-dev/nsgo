### Fixed

- Refuse `nsgo.yaml` `name`, `id`, `version`, and `app_clip.name` values carrying path separators, control characters, spaces in `id` and `version`, or both quote kinds, which previously flowed unvalidated into build directories, release file names, and `-X` linker flags.

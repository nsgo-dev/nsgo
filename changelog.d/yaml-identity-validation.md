### Fixed

- Refuse `nsgo.yaml` `name`, `id`, `version`, `app_clip.name`, and `keyboard.name` values carrying path separators, control characters, spaces in `id` and `version`, or both quote kinds, which previously flowed unvalidated into build directories, release file names, and `-X` linker flags.

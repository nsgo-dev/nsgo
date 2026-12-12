### Added

- Write into a folder picked with `PickDirectoriesOptions.Write` through `Directory.Create`, `Mkdir`, `Rename` and `Remove`, on Android through the Storage Access Framework with a persisted write grant and elsewhere through its `Path`; a folder picked without `Write` refuses writes with `fs.ErrPermission` and the web with `errors.ErrUnsupported` (#4201).

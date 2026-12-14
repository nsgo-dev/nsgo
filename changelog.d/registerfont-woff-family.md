### Breaking

- Return the registered family names from `core.Scope.RegisterFont` (`([]string, error)` instead of `error`) so apps loading downloaded or opaque font bytes can pass the returned family names directly to `Style.FontFamily` (#4592, #4664 by @oneo-me): update callers from `err := cx.RegisterFont(data)` to

  ```go
  families, err := cx.RegisterFont(data)
  ```

### Added

- Decode WOFF 1.0 font files in pure Go (`compress/zlib`) in `core.Scope.RegisterFont`, `nsgo.Fonts`, and `nsgotest.RegisterFont`, and register all faces of TrueType/OpenType collections (TTC/OTC) on Apple platforms (#4592, #4664 by @oneo-me).

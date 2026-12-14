### Breaking

- Change `core.CurrentColor` from a `core.Color` sentinel (`0x00000001`) to a `core.DeferredColor` carried in `Style.DeferredColors`, `BoxShadow.DeferredColor`, `ColorStop.DeferredColor` or `core.PaintDeferred`, and have `core.ParseColor` accept only concrete CSS colors so deferred `currentColor` and `color-mix()` expressions never alias literal 32-bit RGBA colors (#4296, #4563 by @oneo-me): move deferred `Style` colors into `Style.DeferredColors`, shadow/stop colors into `DeferredColor`, and parse CSS strings that may reference `currentColor` with `core.ParseColorValue`:

  ```go
  // Before
  mix, err := core.ParseColor("color-mix(in srgb, currentColor 50%, white)")
  s := core.Style{Background: core.CurrentColor, Shadows: []core.BoxShadow{core.Ring(2, core.CurrentColor)}}

  // After
  mix, err := core.ParseColorValue("color-mix(in srgb, currentColor 50%, white)")
  s := core.Style{
      DeferredColors: &core.DeferredColors{Background: core.CurrentColor},
      Shadows:        []core.BoxShadow{{Spread: 2, DeferredColor: core.CurrentColor}},
  }
  _ = mix.Deferred
  ```

### Fixed

- Separate deferred `currentColor`, Tailwind `-current` alpha modifiers and `color-mix()` expressions from literal 32-bit RGBA `Color` values and remove the process-wide mix table so literal colors such as `#010203`, `RGBA(0, 1.0/255)` and `Color(0x7f000000)` never alias deferred markers or leak across styles and engines (#4296, #4563 by @oneo-me).

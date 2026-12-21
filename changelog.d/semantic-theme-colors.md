### Added

- Add semantic theme colors (`core.ThemeColor`, `core.Color*`, `ui.Color*`) for `core.Style` and `core.Canvas`. (#5162, #5164, #5242 by @oneo-me)
- Add `core.Scope.ResolveColor` and `core.Color` `IsDeferred`, `WithAlpha` and `Mix` methods. (#5242 by @oneo-me)
- Add `core.HStack`, `core.VStack`, `core.ZStack` (`core.DisplayOverlay`), `core.Spacer`, and reactive `core.Format`. (#5162, #5164 by @oneo-me)

### Changed

- Breaking: Widen `core.Color` to `uint64` and require `Scope.ResolveColor` before `Components` or `Dark` on tokens. (#5162, #5164, #5242 by @oneo-me)
- Breaking: Unify `core.CurrentColor` and `core.ParseColor` (`currentColor`, `color-mix()`) into `core.Color`. (#5242 by @oneo-me)
- Breaking: Drop `*core.Scope` from `ui.FocusRing` and `ui.Hovered`, and make `ui.CardStyle` a `core.Style` value. (#5242 by @oneo-me)

### Removed

- Breaking: Remove `core.DeferredColor`, `DeferredColors`, `DeferredEdgeColors`, and `Style.DeferredColors` for `Color`. (#5242 by @oneo-me)
- Breaking: Remove `core.ColorValue`, `core.ParseColorValue`, and `core.PaintDeferred` for `ParseColor` and `PaintColor`. (#5242 by @oneo-me)
- Breaking: Remove `DeferredColor` from `core.BoxShadow` and `core.ColorStop` in favor of their `Color` field. (#5242 by @oneo-me)
- Breaking: Remove `core.Style.Box`, `ui.HStack`, and `ui.Spacer` for `core.VStack`, `core.HStack`, and `core.Spacer`. (#5162, #5164, #5242 by @oneo-me)
- Breaking: Remove `ui.Text`, `ui.Textf`, `ui.TextSignal`, and `ui.Tabular` in favor of `core.Text` and `core.Format`. (#5162, #5164 by @oneo-me)
- Breaking: Remove `ui.Icon`, `ui.IconOf`, and `ui.Inherited` in favor of `core.Icon` and `core.Text`. (#5162, #5164 by @oneo-me)
- Breaking: Remove `ui.Colored`, `ui.Filled`, and `ui.Fixed` in favor of semantic colors on `core.Style`. (#5162, #5164 by @oneo-me)

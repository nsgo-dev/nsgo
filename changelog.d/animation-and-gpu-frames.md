### Added

- Add `LayoutAnimation.OnEnd` and `End()` to report layout animation completion across phase delays and durations. (#5405, #5406 by @oneo-me)
- Add `Ref.TransitionTime` counting style transitions and finite keyframe animations, also used by `OnTransitionEnd`. (#5405, #5406 by @oneo-me)
- Add `gpu.Waker`, `ViewProps.OnDemand` and `Frame.OnDone` / `FrameFence.OnDone` for demand-driven GPU frames. (#5405, #5406 by @oneo-me)

### Changed

- Suppress display frames for hidden animated consumers and endless keyframes while settling finite animations on time. (#5405, #5406 by @oneo-me)
- Share one backdrop picture among nearby non-overlapping shader backdrop readers on macOS, iOS and the web. (#5405, #5406 by @oneo-me)

### Fixed

- Clear `SnappingDiffClamp` settles on overwrite or release and bound `diffClamp` reachability in linear time. (#5405, #5406 by @oneo-me)
- Shift layout, style and value animations past a stalled first display frame instead of jumping past their start. (#5405, #5406 by @oneo-me)

### Added

- Add reactive `ReadOnlyFunc` to `base/editor.Editor` to toggle editability in place. (#5213, #5214)

### Fixed

- Close popups, cancel drags, drop focus and block edits when pickers, inputs, sliders or handles become disabled. (#5213, #5214)
- Propagate disabled state to `Select`, `Combobox` and `DatePicker` roots, affix slots and `Pagination` ellipsis items. (#5213, #5214)
- Dismiss and block `base/editor.Editor` completions, inline completions and snippet sessions while read-only. (#5213, #5214)

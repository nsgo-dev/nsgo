### Added

- Add `Toolbar` and `ToolbarButton` to the rich editor, which follow its session above it or in its bubble menu. (#5810, #5811 by @oneo-me)
- Style a rich editor's bubble menu with `Styles.BubbleMenu` and `Styles.BubbleMenuEnding`, and their classes. (#5810, #5811 by @oneo-me)
- Draw a task's check mark with `TaskCheckbox` on the rich editor's `View` and on `TextView`. (#5810, #5811 by @oneo-me)
- Add `ui.CheckboxBox`, `ui.CheckMark` and `ui.ToolbarStyle`, the looks of `ui.Checkbox` and `ui.Toolbar`. (#5810, #5811 by @oneo-me)
- Add `IconButton.Style`, which merges over the button's look. (#5810, #5811 by @oneo-me)

### Changed

- Show the rich editor's bubble menu as `ui.Popover`: on its surface, at its gap, fading in and out. (#5810, #5811 by @oneo-me)
- Draw tasks in `ui.TextView` as `ui.Checkbox` draws its box and mark. (#5810, #5811 by @oneo-me)

### Fixed

- Show a check mark in a rich editor's checked tasks, centered on the first line at any font size. (#5810, #5811 by @oneo-me)
- Keep a touch selection's handles clear of the rich editor's bubble menu. (#5810, #5811 by @oneo-me)
- Keep the caret of a focused rich or code editor that is built again, such as when a prop of it changes. (#5810, #5811 by @oneo-me)
- Show a rich editor's bubble menu above the selection by default, as documented, not below. (#5810, #5811 by @oneo-me)
- Keep a read-only rich editor's task checkboxes from answering the pointer. (#5810, #5811 by @oneo-me)
- Draw a rich editor's table borders around columns wider than the editor. (#5810, #5811 by @oneo-me)
- Tell the levels of a rich editor's selected heading apart, so H2 on a selected H1 makes it an H2. (#5811 by @oneo-me)

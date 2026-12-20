### Added

- Let VoiceOver on iOS read a rich editor's whole document and selection. (#4813)
- Let screen readers read the code editor's text and selection on macOS, iOS and Windows. (#4813)
- Show Narrator's and VoiceOver's highlight on any range of a rich or code editor, not only its selection. (#4813)

### Changed

- Breaking: Replace `AccessibilityDocument.SelectionBounds` with `Runs`, which place each part of the text on its `core.Text`. (#4813)

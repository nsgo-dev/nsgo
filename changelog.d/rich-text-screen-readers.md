### Added

- Let VoiceOver on iOS read a rich editor's whole document and selection. (#4813)
- Let screen readers read the code editor's text and selection on macOS, iOS and Windows. (#4813)
- Show Narrator's and VoiceOver's highlight on any range of a rich or code editor or a Windows input. (#4813)

### Changed

- Breaking: Replace `AccessibilityDocument.SelectionBounds` with `Runs`, placing its text on the `core.Text` showing it. (#4813)

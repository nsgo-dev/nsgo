### Fixed

- Eliminate view churn and allocation overhead in `base.EmojiPicker` and `ui.EmojiPicker` by pooling section headers and emoji rows via `List.RowType`, updating grid cells and the styled preview in place, pre-indexing categories and skin-tone variants in `base/internal/emoji`, and bypassing CJK CoreText font-cascade lookups for pure color-emoji text on Apple platforms.

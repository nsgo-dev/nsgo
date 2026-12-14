### Changed

- Lift bottom `base.Sheet`, `ui.Sheet`, compact `ui.Dialog`, and sheet popups above `Env.KeyboardHeight`, reduce their bottom safe-area inset to avoid duplicating `SafeArea.Bottom`, constrain their maximum height to the remaining visible space below `SafeArea.Top`, and call `Scope.DismissKeyboard` when closing while the keyboard is shown (by @henry-wm).

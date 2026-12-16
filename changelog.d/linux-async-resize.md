### Changed

- Report Linux window resizes asynchronously from GTK's `size_allocate` instead of blocking on the engine commit, matching NSH and doubling resize-storm frame rate (#4686 by @oneo-me).

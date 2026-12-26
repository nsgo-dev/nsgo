package ios

// resolveTouchRoot returns the active touch coordinate root, falling back to
// surfaceRoot when no sheet-specific root is active.
func resolveTouchRoot(active, surfaceRoot uintptr) uintptr {
	if active != 0 {
		return active
	}
	return surfaceRoot
}

// sheetSwipeBlock decides the UIKit isModalInPresentation transitions when a
// touch responder's enclosing sheet changes from prev to next. restorePrev is
// true when prev must be restored to its configured NoCloseOnSwipe value, and
// blockNext is true when next must be switched to modalInPresentation=true.
func sheetSwipeBlock[T comparable](prev, next T) (restorePrev, blockNext bool) {
	var zero T
	if prev == next {
		return false, false
	}
	return prev != zero, next != zero
}

// sheetModalInPresentation reports the effective UIKit isModalInPresentation
// value for a sheet whose configured flag is noCloseOnSwipe and whose swipe
// dismissal is currently inhibited by an active touch responder.
func sheetModalInPresentation(noCloseOnSwipe, blocked bool) bool {
	return noCloseOnSwipe || blocked
}

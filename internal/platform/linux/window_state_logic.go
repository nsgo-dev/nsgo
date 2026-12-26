package linux

import "os"

// maximizedMeaninglessOverride allows native tests to force or clear the
// compositor maximized-flag override without mutating process env vars.
// maximizedTestMode is set by test init() so unit/native tests running under a
// Hyprland desktop still observe GTK's maximized state directly unless testing
// the Hyprland override (without importing testing into production binaries).
var (
	maximizedMeaninglessOverride *bool
	maximizedTestMode            bool
)

// hyprlandMaximizedMeaningless reports whether the compositor sets
// XDG_TOPLEVEL_STATE_MAXIMIZED on every toplevel regardless of layout.
// Hyprland marks every window maximized on map so GTK drops client-side
// decorations and never clears the flag.
func hyprlandMaximizedMeaningless(lookupEnv func(string) (string, bool)) bool {
	if lookupEnv == nil {
		return false
	}
	v, ok := lookupEnv("HYPRLAND_INSTANCE_SIGNATURE")
	return ok && v != ""
}

// maximizedIsMeaningless reports whether GTK's maximized state should be
// ignored for reporting window mode in this session.
func maximizedIsMeaningless() bool {
	if maximizedMeaninglessOverride != nil {
		return *maximizedMeaninglessOverride
	}
	if maximizedTestMode {
		return false
	}
	return hyprlandMaximizedMeaningless(os.LookupEnv)
}

// reportedMaximized returns whether a window should be reported as maximized.
func reportedMaximized(gtkMaximized, meaningless bool) bool {
	return gtkMaximized && !meaningless
}

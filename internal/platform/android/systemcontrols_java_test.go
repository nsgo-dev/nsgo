package android

import (
	"strings"
	"testing"
)

// TestSystemControlsJava compiles and runs SystemControl.java, Switch.java,
// SystemButton.java, SegmentedButton.java, ProgressIndicator.java and
// Ripple.java on the host JVM, verifying Material 3 measurement, dynamic
// colors, light/dark mode, RTL mirroring, disabled/busy/click suppression,
// segmented selection and accessibility metadata.
func TestSystemControlsJava(t *testing.T) {
	out := strings.TrimSpace(string(runJavaAlgorithm(t, "systemcontrols", "SystemControlsCheck", nil,
		"SystemControl", "Ripple", "Switch", "SystemButton", "SegmentedButton", "ProgressIndicator")))
	if out != "ok" {
		t.Fatalf("SystemControlsCheck output = %q, want ok", out)
	}
}

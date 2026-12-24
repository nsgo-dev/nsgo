package android

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestAccessibilityRolesAndStatesOnJVM compiles and runs Protocol.java and Accessibility.java on the JVM against Go's real ItemDirection spoken words in English and Simplified Chinese, verifying all 11 NSH 0.4.0 roles and the Pressed and Busy states.
func TestAccessibilityRolesAndStatesOnJVM(t *testing.T) {
	javac, java := androidJDK(t)
	dir := t.TempDir()
	args := []string{
		"-d", dir,
		filepath.Join("java", "dev", "oneo", "nsgo", "Protocol.java"),
		filepath.Join("java", "dev", "oneo", "nsgo", "Accessibility.java"),
		filepath.Join("testdata", "AccessibilityCheck.java"),
	}
	if out, err := exec.CommandContext(t.Context(), javac, args...).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}

	var payload writer
	writeDirection(&payload, &driver.MountItem{Kind: driver.ItemDirection, Language: "en"})
	writeDirection(&payload, &driver.MountItem{Kind: driver.ItemDirection, Language: "zh-Hans"})

	cmd := exec.CommandContext(t.Context(), java, "-cp", dir, "dev.oneo.nsgo.AccessibilityCheck")
	cmd.Stdin = bytes.NewReader(payload.buf)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("AccessibilityCheck: %v\n%s", err, out)
	}
}

// TestIndeterminateRangeSendsNoRange checks that a range with no current value, such as an indeterminate progress bar, reaches the runtime as no range, as TalkBack would read it as 0 percent.
func TestIndeterminateRangeSendsNoRange(t *testing.T) {
	encode := func(v driver.AccessibilityValue) []byte {
		var w writer
		writeViewPropsFull(&w, &driver.ViewProps{Role: driver.RoleProgressBar, Value: v}, true, true, true, true)
		return w.buf
	}
	zero, none := encode(driver.AccessibilityValue{Max: 1}), encode(driver.AccessibilityValue{Max: 1, NoNow: true})
	differ := 0
	for i := range min(len(zero), len(none)) {
		if zero[i] != none[i] {
			differ++
			if zero[i]&^none[i] != 1<<3 {
				t.Errorf("byte %d is %08b at 0 and %08b with no value, want only the range flag dropped", i, zero[i], none[i])
			}
		}
	}
	if len(zero) != len(none) || differ != 1 {
		t.Errorf("a range with no value differs from one at 0 in %d bytes, want its flag alone", differ)
	}
}

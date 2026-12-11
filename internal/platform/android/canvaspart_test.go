package android

import (
	"os/exec"
	"testing"
)

// TestCanvasPartChangesJava checks on the JVM which accessibility events a CanvasNode redraw sends: a focused node's new value, state or label, a live node's new text once, and the whole canvas only when its structure changed.
func TestCanvasPartChangesJava(t *testing.T) {
	javac, java := androidJDK(t)
	dir := t.TempDir()
	if out, err := exec.CommandContext(t.Context(), javac, "-d", dir,
		"java/dev/oneo/nsgo/CanvasPart.java", "testdata/CanvasPartCheck.java").CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}
	if out, err := exec.CommandContext(t.Context(), java, "-cp", dir, "dev.oneo.nsgo.CanvasPartCheck").CombinedOutput(); err != nil {
		t.Fatalf("canvas part fixture: %v\n%s", err, out)
	}
}

package android

import (
	"strings"
	"testing"
)

// TestBoxStylesMatchOtherPlatformsJava runs Box and Look against recording stand-ins for Android's classes: borders over content, dashed sides, shadows with their offset and without elevation, and blurs by their standard deviation.
func TestBoxStylesMatchOtherPlatformsJava(t *testing.T) {
	out := runJavaAlgorithm(t, "box", "BoxStyleCheck", nil, "Protocol", "Animator", "Shape", "Look", "Box", "BackgroundClipText")
	if strings.TrimSpace(string(out)) != "ok" {
		t.Fatalf("BoxStyleCheck output = %q, want ok", out)
	}
}

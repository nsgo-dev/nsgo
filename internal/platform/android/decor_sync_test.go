package android

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestNsgoViewReadsBackgroundClipTextFromFilterFlagsBit1 verifies that
// NsgoView.readDecor unpacks BackgroundClipText from bit 1 of the existing
// filter flags byte (matching writeDecor's backward-compatible encoding) and
// does not clear clipText on non-TextNode views.
func TestNsgoViewReadsBackgroundClipTextFromFilterFlagsBit1(t *testing.T) {
	testhost.RequireSource(t)
	src, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "NsgoView.java"))
	if err != nil {
		t.Fatal(err)
	}
	java := string(src)
	for _, want := range []string{
		"int filterFlags = in.readUnsignedByte();",
		"look.clipText = Protocol.flag(filterFlags, 1);",
		"if (Protocol.flag(filterFlags, 0))",
	} {
		if !strings.Contains(java, want) {
			t.Errorf("NsgoView.java missing %q", want)
		}
	}
	if strings.Contains(java, "l.clipText = l.clipText && n.view instanceof TextNode;") {
		t.Error("NsgoView.java should not clear clipText on non-TextNode views (must match native backends and hide box fill)")
	}
}

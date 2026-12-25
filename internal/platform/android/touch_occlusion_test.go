package android

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestTouchOcclusionJava compiles and runs TouchOcclusion.java against
// Protocol.java on the host JVM, verifying foreground sibling occlusion,
// pressable-ancestor bubbling, box-none/childrenOnly pass-through, and
// zero-opacity pass-through rules.
func TestTouchOcclusionJava(t *testing.T) {
	javac, java := androidJDK(t)
	classes := t.TempDir()
	args := []string{
		"-d", classes,
		filepath.Join("java", "dev", "oneo", "nsgo", "Protocol.java"),
		filepath.Join("java", "dev", "oneo", "nsgo", "TouchOcclusion.java"),
		filepath.Join("testdata", "TouchOcclusionCheck.java"),
	}
	if out, err := exec.CommandContext(t.Context(), javac, args...).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}
	if out, err := exec.CommandContext(t.Context(), java, "-cp", classes, "dev.oneo.nsgo.TouchOcclusionCheck").CombinedOutput(); err != nil {
		t.Fatalf("java: %v\n%s", err, out)
	}
}

// TestTouchOcclusionWiredInAndroidRuntime verifies that NsgoView.java and
// ScrollEdges.java wire frontmost down-hit path gating, Group foreground
// sibling occlusion, and zero-opacity pass-through even on hosts without a JDK.
func TestTouchOcclusionWiredInAndroidRuntime(t *testing.T) {
	testhost.RequireSource(t)
	nsgoView, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "NsgoView.java"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(nsgoView)
	for _, want := range []string{
		"downHit = touchHit(this, e.getX(idx), e.getY(idx));",
		"Node hit = p == null ? null : touchHit(header, p[0], p[1]);",
		"private boolean onDownHitPath(View view)",
		"private boolean allowLeafDispatch(View view, MotionEvent e)",
		"TouchOcclusion.isOpaqueForHit(view instanceof Layer, view.getAlpha())",
		"TouchOcclusion.canDispatch(node == null ? 0 : node.pointerEvents",
		"TouchOcclusion.shouldConsumeGroupTouch(ownTouch(), handled,",
		"edges.touchAllowed = e -> allowLeafDispatch(edges, e);",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("NsgoView.java missing expected touch-occlusion wiring %q", want)
		}
	}

	scrollEdges, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "ScrollEdges.java"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(scrollEdges), "if (touchAllowed != null && !touchAllowed.test(e)) return false;") {
		t.Error("ScrollEdges.java missing touchAllowed occlusion gate")
	}
}

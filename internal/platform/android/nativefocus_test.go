package android

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestNativeFocusRouteJava runs the runtime's NativeFocusRoute, which decides
// what a focusing native component hears as the window's focus moves.
func TestNativeFocusRouteJava(t *testing.T) {
	javac, java := androidJDK(t)
	src, classes := t.TempDir(), t.TempDir()
	harness := filepath.Join(src, "dev", "oneo", "nsgo", "NativeFocusRouteCheck.java")
	if err := os.MkdirAll(filepath.Dir(harness), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(harness, []byte(`package dev.oneo.nsgo;

public final class NativeFocusRouteCheck {
    public static void main(String[] args) {
        StringBuilder log = new StringBuilder();
        NativeFocusRoute<String> r = new NativeFocusRoute<>(new NativeFocusRoute.Host<String>() {
            public void focused(String n) { log.append("focus ").append(n).append('\n'); }
            public void blurred(String n, boolean report) { log.append(report ? "blur " : "gone ").append(n).append('\n'); }
            public void hand(String n, int direction) { log.append("hand ").append(n).append(' ').append(direction).append('\n'); }
            public void beside(String n, boolean backward) { log.append(backward ? "previous " : "next ").append(n).append('\n'); }
        });
        log.append("# Tab reaches a's view, which hands the focus into a field of its own\n");
        r.moved("a", true, NativeFocusRoute.FORWARD);
        r.handedIn("a", true);
        r.moved("a", false, 0);
        log.append("# Tab comes back to a's view from its own field\n");
        r.moved("a", true, NativeFocusRoute.FORWARD);
        log.append("# Ref.Focus gives a's view the focus again\n");
        r.moved("a", true, 0);
        log.append("# a's component keeps the focus on its view\n");
        r.handedIn("a", false);
        r.moved("a", true, 0);
        log.append("# the focus leaves for an engine view\n");
        r.moved(null, false, NativeFocusRoute.FORWARD);
        log.append("# a touch lands in b's own field\n");
        r.moved("b", false, 0);
        log.append("# Shift+Tab lands in a's own field\n");
        r.moved("a", false, NativeFocusRoute.BACKWARD);
        log.append("# a goes\n");
        r.gone("b");
        r.gone("a");
        r.moved(null, false, 0);
        System.out.print(log);
    }
}
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(t.Context(), javac, "-encoding", "UTF-8", "-d", classes, harness,
		filepath.Join("java", "dev", "oneo", "nsgo", "NativeFocusRoute.java")).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}
	out, err := exec.CommandContext(t.Context(), java, "-cp", classes, "dev.oneo.nsgo.NativeFocusRouteCheck").CombinedOutput()
	if err != nil {
		t.Fatalf("java: %v\n%s", err, out)
	}
	want := `# Tab reaches a's view, which hands the focus into a field of its own
focus a
hand a 2
# Tab comes back to a's view from its own field
next a
# Ref.Focus gives a's view the focus again
hand a 0
# a's component keeps the focus on its view
# the focus leaves for an engine view
blur a
# a touch lands in b's own field
focus b
# Shift+Tab lands in a's own field
blur b
focus a
hand a 1
# a goes
gone a
`
	if got := string(out); got != want {
		t.Errorf("route:\n%s\nwant:\n%s", got, strings.TrimSpace(want))
	}
}

package android

import (
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A transition moves every property driver.MixStyles does, and a look's depth leaves the view with it.
func TestLookMovesEveryPart(t *testing.T) {
	javac, java := androidJDK(t)
	classes := t.TempDir()
	args := []string{"-d", classes, filepath.Join("testdata", "look", "LookMoveCheck.java")}
	for _, name := range []string{"Protocol", "Animator", "Shape", "Look", "Box", "BackgroundClipText"} {
		args = append(args, filepath.Join("java", "dev", "oneo", "nsgo", name+".java"))
	}
	if err := filepath.WalkDir(filepath.Join("testdata", "box"), func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.HasSuffix(path, ".java") && !strings.HasSuffix(path, "Check.java") {
			args = append(args, path)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(t.Context(), javac, args...).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}
	if out, err := exec.CommandContext(t.Context(), java, "-cp", classes, "dev.oneo.nsgo.LookMoveCheck").CombinedOutput(); err != nil {
		t.Fatalf("java: %v\n%s", err, out)
	}
}

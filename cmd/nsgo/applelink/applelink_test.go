package applelink

import (
	"os/exec"
	"strings"
	"testing"
)

// A Go that changed what the patches replace fails here, before an app's build does.
func TestPatchesApply(t *testing.T) {
	goroot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	for name := range patches {
		if _, err := patch(strings.TrimSpace(string(goroot)), name); err != nil {
			t.Error(err)
		}
	}
}

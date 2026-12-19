//go:build android || nsgoandroidhost

package android

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestRunRefusesToStartWhenStrictInstanceLockHeld(t *testing.T) {
	waitBriefly(t)
	dir := t.TempDir()
	t.Setenv("NSGO_DATA_DIR", dir)

	owner, ok := claimStrictInstance(dir)
	if !ok || owner == nil {
		t.Fatalf("claimStrictInstance(%q) = (%v, %v), want owner", dir, owner, ok)
	}
	defer owner.Close()

	ran := false
	Run(func(*core.Scope) core.Node {
		ran = true
		return core.View{}
	}, Options{StrictSingleInstance: true})
	if ran {
		t.Fatal("Run invoked app while another process held the strict single-instance lock")
	}
}

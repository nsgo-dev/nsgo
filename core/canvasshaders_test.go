//go:build !nsgo_noshader

package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestSupportsCanvasShadersResolvesOnFirstRead checks that Env.SupportsCanvasShaders probes the platform once, on its first read, follows what the platform reports after, and reads an eager value without probing.
func TestSupportsCanvasShadersResolvesOnFirstRead(t *testing.T) {
	probes := 0
	shades := false
	root := NewRoot(RootOptions{EnvProbe: funcEnvProbe(func(_ uint32, group driver.EnvLazy, env *driver.Environment) {
		if group != driver.EnvLazyCanvasShaders {
			t.Fatalf("probed group %v, want EnvLazyCanvasShaders", group)
		}
		probes++
		env.CanvasShaders = shades
	})})
	tree := NewTree(root, ApproxTextEngine{})
	tree.SetEnvironment(Environment{OS: OSWeb, Lazy: driver.EnvLazyCanvasShaders})
	env := root.Env()
	if probes != 0 {
		t.Fatalf("SetEnvironment probed %d times, want none", probes)
	}
	var seen []bool
	root.Effect(func() { seen = append(seen, env.SupportsCanvasShaders()) })
	if probes != 1 || len(seen) != 1 || seen[0] {
		t.Fatalf("after first read: probes=%d seen=%v, want one probe reporting false", probes, seen)
	}
	env.SupportsCanvasShaders()
	if probes != 1 {
		t.Fatalf("second read probed again: %d probes", probes)
	}

	// Once the platform knows, it reports the value eagerly and the Env follows.
	tree.SetEnvironment(Environment{OS: OSWeb, CanvasShaders: true})
	if probes != 1 || len(seen) != 2 || !seen[1] {
		t.Fatalf("after an eager update: probes=%d seen=%v, want [false true] with no new probe", probes, seen)
	}
}

// TestSupportsCanvasShadersFollowsAnEagerEnvironment checks a platform that reports the value up front, as mini games do.
func TestSupportsCanvasShadersFollowsAnEagerEnvironment(t *testing.T) {
	for _, shades := range []bool{false, true} {
		root := NewRoot(RootOptions{})
		tree := NewTree(root, ApproxTextEngine{})
		tree.SetEnvironment(Environment{OS: OSWeb, CanvasShaders: shades})
		if got := root.Env().SupportsCanvasShaders(); got != shades {
			t.Fatalf("SupportsCanvasShaders() = %v with Environment.CanvasShaders %v", got, shades)
		}
	}
}

package core

import (
	"slices"
	"testing"
)

// TestEnvCanvasBackend: the backend a platform reports reaches the app, and a binding that read it runs again when it changes.
func TestEnvCanvasBackend(t *testing.T) {
	var seen []CanvasBackend
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		cx.Effect(func() {
			seen = append(seen, cx.Env().CanvasBackend())
		})
		return View{}
	})
	h.commit()
	env := h.root.Env()
	if got := env.CanvasBackend(); got != "" {
		t.Fatalf("CanvasBackend() = %q before any environment, want empty", got)
	}
	for _, tc := range []struct {
		name string
		env  Environment
		want CanvasBackend
	}{
		{"web", Environment{OS: OSWeb, CanvasBackend: CanvasBackendCanvas2D}, "canvas2d"},
		{"macos", Environment{OS: OSMacOS, Idiom: IdiomDesktop, CanvasBackend: CanvasBackendCoreGraphics}, "coregraphics"},
		{"same backend", Environment{OS: OSIOS, CanvasBackend: CanvasBackendCoreGraphics}, "coregraphics"},
		{"none", Environment{OS: OSLinux, Idiom: IdiomDesktop}, ""},
	} {
		h.tree.SetEnvironment(tc.env)
		h.commit()
		if got := env.CanvasBackend(); got != tc.want {
			t.Errorf("%s: CanvasBackend() = %q, want %q", tc.name, got, tc.want)
		}
	}
	if want := []CanvasBackend{"", "canvas2d", "coregraphics", ""}; !slices.Equal(seen, want) {
		t.Errorf("Effect saw %q, want %q", seen, want)
	}
}

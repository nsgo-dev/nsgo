//go:build darwin && !ios

package macos

import (
	"slices"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// TestOrderFrontKeepsTheDockAnimation: a minimized window is only restored at first, as ordering it front cuts its animation out of the Dock short, and comes to the front of the active app once that ends, unless it was hidden meanwhile.
func TestOrderFrontKeepsTheDockAnimation(t *testing.T) {
	onMain(func() {
		loadAppKit()
		var minimized, visible bool
		var did []string
		activate := activateApp
		activateApp = func() { did = append(did, "activate") }
		defer func() { activateApp = activate }()
		record := func(name string) objc.MethodDef {
			return objc.MethodDef{Cmd: sel(name), Fn: func(objc.ID, objc.SEL, objc.ID) { did = append(did, name) }}
		}
		class := register("NsgoOrderFrontTestWindow", apple.Class("NSObject"), nil, []objc.MethodDef{
			{Cmd: sel("isMiniaturized"), Fn: func(objc.ID, objc.SEL) bool { return minimized }},
			{Cmd: sel("isVisible"), Fn: func(objc.ID, objc.SEL) bool { return visible }},
			record("deminiaturize:"),
			record("makeKeyAndOrderFront:"),
		})
		w := objc.ID(class).Send(selNew)
		defer w.Send(selRelease)
		s := &surface{window: w}
		step := func(what string, do func(), want ...string) {
			t.Helper()
			did = nil
			do()
			if !slices.Equal(did, want) {
				t.Errorf("%s: did %q, want %q", what, did, want)
			}
		}

		minimized = true
		step("ordering a minimized window front", s.orderFront, "activate", "deminiaturize:")
		minimized, visible = false, true
		step("the end of its animation", s.restored, "activate", "makeKeyAndOrderFront:")
		step("a restore by the user", s.restored)
		step("ordering a shown window front", s.orderFront, "activate", "makeKeyAndOrderFront:")

		minimized, visible = true, false
		s.orderFront()
		minimized = false
		step("the end of a hidden window's animation", s.restored)
	})
}

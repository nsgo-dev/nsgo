//go:build js && wasm

package web

import (
	"strings"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Removing a modal during its entrance cancels the animation without the browser calling a released func: the cancel event, and a finish already queued, come after the funcs are released. Run in a browser: nsgo test -target web.
func TestModalEntranceCancelCallsNoReleasedFunc(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	for _, tc := range []struct {
		name     string
		anim     driver.ModalAnimation
		finished bool // the animation finished, its event still queued
	}{
		{"slide", driver.ModalSlide, false},
		{"fade", driver.ModalFade, false},
		{"slide finished", driver.ModalSlide, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			console := js.Global().Get("console")
			var errs []string
			record := js.FuncOf(func(_ js.Value, args []js.Value) any {
				parts := make([]string, len(args))
				for i, a := range args {
					parts[i] = js.Global().Call("String", a).String()
				}
				errs = append(errs, strings.Join(parts, " "))
				return nil
			})
			original := console.Get("error")
			console.Set("error", record)
			defer func() {
				console.Set("error", original)
				record.Release()
			}()
			el := doc.Call("createElement", "div")
			doc.Get("body").Call("appendChild", el)
			defer el.Call("remove")
			s := &surface{doc: doc}
			v := &view{id: 1, el: el, modal: tc.anim}
			s.present(v)
			a := v.presentAnim
			if !a.Truthy() || v.cancelAnim == nil {
				t.Fatal("the modal did not animate in")
			}
			if tc.finished {
				a.Call("finish")
			}
			// Listeners added now run after the animation's own handlers, so once one has run they have run too.
			dispatched := make(chan struct{}, 1)
			after := js.FuncOf(func(js.Value, []js.Value) any {
				select {
				case dispatched <- struct{}{}:
				default:
				}
				return nil
			})
			defer after.Release()
			a.Call("addEventListener", "cancel", after)
			v.cancelAnim()
			select {
			case <-dispatched:
			case <-time.After(5 * time.Second):
				t.Fatal("the browser did not dispatch the cancel event")
			}
			if v.cancelAnim != nil || v.presentAnim.Truthy() {
				t.Error("cancelAnim left the animation in place")
			}
			if len(errs) > 0 {
				t.Errorf("console errors: %q", errs)
			}
		})
	}
}

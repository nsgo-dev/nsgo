//go:build android && nsgotest

package android

import (
	"math"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// openKeyboardFields shows one of two fields, or none, and waits until the first one's software keyboard is up.
func openKeyboardFields(t *testing.T) (show func(field int), height func() float32, focused *atomic.Int32) {
	t.Helper()
	var field *core.Signal[int]
	var covered atomic.Uint32
	focused = &atomic.Int32{}
	input := func(n int) func(*core.Scope) core.Node {
		return func(*core.Scope) core.Node {
			return core.Input{AutoFocus: true, OnFocus: func() { focused.Store(int32(n)) },
				Style: core.Style{Width: core.Pt(240), Height: core.Pt(48)}}
		}
	}
	s, err := testhost.Current().Open(func(cx *core.Scope) core.Node {
		field = core.NewSignal(cx, 1)
		cx.Effect(func() { covered.Store(math.Float32bits(float32(cx.Env().KeyboardHeight()))) })
		return core.View{Children: []core.Node{
			core.Show{When: func() bool { return field.Get() == 1 }, Then: input(1)},
			core.Show{When: func() bool { return field.Get() == 2 }, Then: input(2)},
		}}
	}, testhost.Options{})
	if err != nil {
		t.Fatal(err)
	}
	height = func() float32 { return math.Float32frombits(covered.Load()) }
	if !waitKeyboard(func() bool { return height() > 0 }) {
		t.Skip("the device shows no software keyboard")
	}
	return func(n int) { field.Set(n); s.(*testSurface).Sync() }, height, focused
}

func waitKeyboard(done func() bool) bool {
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if done() {
			return true
		}
	}
	return done()
}

// Android leaves the keyboard up when the view it types into goes, so a page that closes with its field focused would leave one that types into nothing.
func TestRemovingFocusedInputHidesKeyboard(t *testing.T) {
	show, height, _ := openKeyboardFields(t)
	show(0)
	if !waitKeyboard(func() bool { return height() == 0 }) {
		t.Fatalf("the keyboard still covers %v after its field was removed", height())
	}
}

func TestReplacingFocusedInputKeepsKeyboard(t *testing.T) {
	show, height, focused := openKeyboardFields(t)
	show(2)
	if !waitKeyboard(func() bool { return focused.Load() == 2 }) {
		t.Fatal("the second field did not take the focus")
	}
	for end := time.Now().Add(time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if height() == 0 {
			t.Fatal("the keyboard went although another field took the focus")
		}
	}
}

// A dialog whose field takes the focus from the page's keeps the keyboard up. Closing it while its field is being typed into hides the keyboard and gives the focus back to the field it covered, which does not open the keyboard again.
func TestIMEStaysHiddenAsAModalGivesTheFocusBack(t *testing.T) {
	var open *core.Signal[bool]
	var covered atomic.Uint32
	var page, dialog atomic.Bool
	var typed atomic.Value
	input := func(focused *atomic.Bool, onChange func(string)) core.Node {
		return core.Input{AutoFocus: true, OnChange: onChange, OnFocus: func() { focused.Store(true) }, OnBlur: func() { focused.Store(false) },
			Style: core.Style{Width: core.Pt(240), Height: core.Pt(48)}}
	}
	opened, err := testhost.Current().Open(func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, false)
		cx.Effect(func() { covered.Store(math.Float32bits(float32(cx.Env().KeyboardHeight()))) })
		return core.View{Children: []core.Node{
			input(&page, nil),
			core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
				return core.Modal{Children: []core.Node{input(&dialog, func(s string) { typed.Store(s) })}}
			}},
		}}
	}, testhost.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s := opened.(*testSurface)
	height := func() float32 { return math.Float32frombits(covered.Load()) }
	if !waitKeyboard(func() bool { return page.Load() && height() > 0 }) {
		t.Skip("the device shows no software keyboard")
	}
	open.Set(true)
	s.Sync()
	if !waitKeyboard(func() bool { return dialog.Load() && !page.Load() && height() > 0 }) {
		t.Fatalf("the dialog's field has the focus: %t, the page's: %t, the keyboard covers %v", dialog.Load(), page.Load(), height())
	}
	for end := time.Now().Add(time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if height() == 0 {
			t.Fatal("the keyboard went although the dialog's field took the focus")
		}
	}
	if err := s.Type("typed"); err != nil {
		t.Fatal(err)
	}
	if !waitKeyboard(func() bool { return typed.Load() == "typed" }) {
		t.Fatalf("the dialog's field took %v", typed.Load())
	}
	open.Set(false)
	s.Sync()
	if !waitKeyboard(func() bool { return page.Load() && height() == 0 }) {
		t.Fatalf("after the dialog the page's field has the focus: %t, and the keyboard covers %v", page.Load(), height())
	}
	for end := time.Now().Add(2 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if !page.Load() || height() != 0 {
			t.Fatalf("the page's field kept the focus: %t, and the keyboard covers %v again", page.Load(), height())
		}
	}
}

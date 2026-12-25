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

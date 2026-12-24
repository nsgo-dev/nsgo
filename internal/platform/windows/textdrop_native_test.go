//go:build windows

package windows

import (
	"fmt"
	"sync"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
)

// TestTextDropsOnAField has OLE drag the clipboard's data object, which holds text as another app's drag does, over fields and beside them: the field under it takes the text where it drops, within its own limits, and gets the focus; read-only and disabled ones refuse it, and so does everything else.
func TestTextDropsOnAField(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	var mu sync.Mutex
	values := map[string]string{}
	focused := make(chan string, 8)
	field := func(cx *core.Scope, name string, top core.Points, in core.Input) core.Node {
		value := core.NewSignal(cx, "ab")
		values[name] = "ab"
		in.Value, in.OnFocus = value.Get, func() { focused <- name }
		in.OnChange = func(s string) {
			value.Set(s)
			mu.Lock()
			values[name] = s
			mu.Unlock()
		}
		in.Style = core.Style{Position: core.Absolute, Left: core.Pt(20), Top: core.Pt(top), Width: core.Pt(260), Height: core.Pt(30)}
		return in
	}
	hwnd := startApp(t, "nsgo-text-drop", func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}, Children: []core.Node{
			field(cx, "field", 10, core.Input{}),
			field(cx, "short", 50, core.Input{MaxLength: 5}),
			field(cx, "readonly", 90, core.Input{Readonly: true}),
			field(cx, "disabled", 130, core.Input{Disabled: func() bool { return true }}),
		}}
	}, 300, 220)
	waitForDropTarget(t, hwnd)
	oleGetClipboard := ole32.NewProc("OleGetClipboard")
	// drag drops the text at a client point in points, past the end of a field's text, and returns the effects of moving there and dropping.
	drag := func(x, y float32, drop bool) (over, dropped uint32) {
		onMain(t, hwnd, func(w *window) {
			if err := w.writeClipboardText("dropped", "", false); err != nil {
				t.Error(err)
				return
			}
			var data *comObject
			if hr, _, _ := oleGetClipboard.Call(uintptr(unsafe.Pointer(&data))); failed(hr) {
				t.Errorf("OleGetClipboard: %#x", hr)
				return
			}
			defer data.release()
			at := point{int32(float64(x) * w.scale), int32(float64(y) * w.scale)}
			clientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&at)))
			const leftButton = 1 // MK_LBUTTON
			w.drop.keys = leftButton
			effect := uint32(dropEffectCopy)
			w.drop.enter(data, at, &effect)
			over = dropEffectCopy
			w.drop.over(at, &over)
			if field := w.drop.text.field; (over != dropEffectNone) != (field != nil && field.re.dropCaretShown) {
				t.Errorf("effect %d over %v,%v with no caret there, or a caret without one", over, x, y)
			}
			if !drop {
				field := w.drop.text.field
				dropLeave(w.drop)
				if field != nil && field.re.dropCaretShown {
					t.Error("the drag left its caret in the field")
				}
				return
			}
			dropped = dropEffectCopy
			w.drop.keys = 0
			w.drop.drop(data, at, &dropped)
		})
		return over, dropped
	}
	value := func(name string) string {
		mu.Lock()
		defer mu.Unlock()
		return values[name]
	}
	if over, _ := drag(200, 25, false); over != dropEffectCopy {
		t.Errorf("a drag over the field answers effect %d, want copy", over)
	}
	if got := value("field"); got != "ab" {
		t.Errorf("a drag that left the field left %q in it", got)
	}
	for _, c := range []struct {
		name string
		x, y float32
		want string
		took bool
	}{
		{"field", 200, 25, "abdropped", true},
		{"short", 200, 65, "abdro", true},
		{"readonly", 200, 105, "ab", false},
		{"disabled", 200, 145, "ab", false},
		{"field", 290, 200, "abdropped", false}, // beside the fields
	} {
		t.Run(fmt.Sprintf("%s at %v,%v", c.name, c.x, c.y), func(t *testing.T) {
			over, dropped := drag(c.x, c.y, true)
			if took := over == dropEffectCopy && dropped == dropEffectCopy; took != c.took {
				t.Errorf("effects over %d and dropped %d, want taken %v", over, dropped, c.took)
			}
			deadline := time.Now().Add(2 * time.Second)
			for value(c.name) != c.want && time.Now().Before(deadline) {
				time.Sleep(10 * time.Millisecond)
			}
			if got := value(c.name); got != c.want {
				t.Errorf("the field holds %q, want %q", got, c.want)
			}
			if !c.took {
				return
			}
			select {
			case name := <-focused:
				if name != c.name {
					t.Errorf("%s took the focus, want %s", name, c.name)
				}
			case <-time.After(2 * time.Second):
				t.Error("the field did not take the focus")
			}
		})
	}
}

// waitForDropTarget waits until the window takes drops, which it does once its first views are mounted.
func waitForDropTarget(t *testing.T, hwnd uintptr) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		registered := false
		onMain(t, hwnd, func(w *window) { registered = w.drop != nil })
		if registered {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the window is no drop target")
		}
	}
}

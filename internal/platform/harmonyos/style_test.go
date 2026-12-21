//go:build js && wasm

package harmonyos

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestStyleSendsClip checks that a view whose only style is clipping, as a plain Overflow: Hidden container is, still writes its style operation, with the clip where Index.ets reads it: o[7] hidden, o[8] clip, then the transform.
func TestStyleSendsClip(t *testing.T) {
	m := &mounter{views: map[driver.NodeID]*view{}}
	m.style(3, &driver.ViewStyle{Clip: true})
	var got [][]any
	if err := json.Unmarshal(m.o.bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("a clip-only style wrote %d operations, want 1: %v", len(got), got)
	}
	o := got[0]
	if len(o) != 16 || o[0] != "s" {
		t.Fatalf("style operation %v, want s with 14 arguments", o)
	}
	if o[7] != false || o[8] != true {
		t.Fatalf("hidden %v and clip %v, want false and true", o[7], o[8])
	}
	if o[11] != float64(1) || o[12] != float64(1) {
		t.Fatalf("scale %v, %v after the clip, want 1, 1", o[11], o[12])
	}
}

// styleOps decodes the style operations m wrote and clears them.
func styleOps(t *testing.T, m *mounter) [][]any {
	t.Helper()
	var got [][]any
	if err := json.Unmarshal(m.o.bytes(), &got); err != nil {
		t.Fatal(err)
	}
	m.o.reset()
	var out [][]any
	for _, o := range got {
		if o[0] == "s" {
			out = append(out, o)
		}
	}
	return out
}

// TestStyleSendsClipPathAndBlur checks that the style operation carries the
// widest blur filter at o[14], then the clip path's rectangle at the view's
// size and its corners, where Index.ets reads them.
func TestStyleSendsClipPathAndBlur(t *testing.T) {
	m := &mounter{views: map[driver.NodeID]*view{}}
	m.views[3] = &view{id: 3, frame: driver.Bounds{Size: driver.Size{Width: 100, Height: 40}}}
	st := driver.DefaultViewStyle
	st.Effects = &driver.Effects{
		Filters:  []driver.Filter{{Kind: driver.FilterBlur, Amount: 3}, {Kind: driver.FilterGrayscale, Amount: 1}},
		ClipPath: &driver.ClipPath{Insets: driver.Edges{Top: 4}, Fractions: driver.Edges{Left: .1}, Radii: driver.Corners{TopLeft: 6, BottomRight: 2}},
	}
	m.style(3, &st)
	ops := styleOps(t, m)
	if len(ops) != 1 {
		t.Fatalf("style operations %v, want 1", ops)
	}
	got, _ := json.Marshal(ops[0][14:])
	if want := `[3,true,10,4,90,36,6,0,2,0]`; string(got) != want {
		t.Fatalf("blur and clip path %s, want %s", got, want)
	}
}

// TestStyleTransitionMovesBlurAndClipPath checks that a style with a
// transition moves a lone blur's radius and a clip path's edges frame by
// frame, and changes another filter at once.
func TestStyleTransitionMovesBlurAndClipPath(t *testing.T) {
	var now time.Duration
	m := &mounter{views: map[driver.NodeID]*view{}, clock: func() time.Duration { return now }}
	m.views[3] = &view{id: 3, style: &driver.DefaultViewStyle, frame: driver.Bounds{Size: driver.Size{Width: 100, Height: 40}}}
	from := driver.DefaultViewStyle
	from.Effects = &driver.Effects{ClipPath: &driver.ClipPath{}}
	m.item(&driver.MountBatch{}, &driver.MountItem{Kind: driver.ItemViewStyle, ID: 3, ViewStyle: &from})
	to := driver.DefaultViewStyle
	to.Transition = driver.Transition{Duration: time.Second, Easing: driver.Linear}
	to.Effects = &driver.Effects{Filters: []driver.Filter{{Kind: driver.FilterBlur, Amount: 8}}, ClipPath: &driver.ClipPath{Insets: driver.All(10)}}
	m.item(&driver.MountBatch{}, &driver.MountItem{Kind: driver.ItemViewStyle, ID: 3, ViewStyle: &to})
	if !m.animating() {
		t.Fatal("the transition does not ask for frames")
	}
	m.o.reset()
	now = 500 * time.Millisecond
	m.anim = driver.NewAnimator(func(driver.Event) {})
	m.applyAnimated()
	ops := styleOps(t, m)
	if len(ops) != 1 {
		t.Fatalf("halfway style operations %v, want 1", ops)
	}
	got, _ := json.Marshal(ops[0][14:])
	if want := `[4,true,5,5,90,30,0,0,0,0]`; string(got) != want {
		t.Fatalf("halfway blur and clip path %s, want %s", got, want)
	}
	now = 2 * time.Second
	m.applyAnimated()
	if m.animating() {
		t.Fatal("the transition still runs after its end")
	}
	m.o.reset()

	gray := to
	gray.Effects = &driver.Effects{Filters: []driver.Filter{{Kind: driver.FilterGrayscale, Amount: 1}}, ClipPath: to.Effects.ClipPath}
	m.item(&driver.MountBatch{}, &driver.MountItem{Kind: driver.ItemViewStyle, ID: 3, ViewStyle: &gray})
	if m.animating() {
		t.Fatal("a change to another filter transitions")
	}
	if ops := styleOps(t, m); len(ops) != 1 || ops[0][14] != float64(0) {
		t.Fatalf("style operations after a change to grayscale %v, want no blur at once", ops)
	}
}

package keyboard

import (
	"math"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestSessionPostQueuesAndDrains(t *testing.T) {
	s := newSession(nil, "dev.example.ime.keyboard", "Example")
	if s.ID() != "dev.example.ime.keyboard" || s.Name() != "Example" {
		t.Fatalf("identity = (%q, %q)", s.ID(), s.Name())
	}

	var order []int
	s.Post(func() { order = append(order, 1) })
	s.Post(func() { order = append(order, 2) })
	if len(order) != 0 {
		t.Fatalf("posted callbacks ran before bind: %v", order)
	}

	s.bindPost(func(fn func()) { fn() })
	s.Post(func() { order = append(order, 3) })
	if len(order) != 3 || order[0] != 1 || order[1] != 2 || order[2] != 3 {
		t.Fatalf("order = %v, want [1 2 3]", order)
	}

	s.closePost()
	s.Post(func() { order = append(order, 4) })
	if len(order) != 3 {
		t.Fatalf("closed session should ignore Post: %v", order)
	}
}

func TestResolveOptionsDefaults(t *testing.T) {
	got := resolveOptions([]Option{
		Appearance(core.AppearanceDark),
		DefaultHeight(300),
		DefaultPanelSize(400, 56),
		Fonts("fonts/a.ttf"),
		DataDir("/tmp/kb"),
	})
	if got.Appearance != driver.AppearanceDark || got.DefaultHeight != 300 || got.DefaultPanelSize != (driver.Size{Width: 400, Height: 56}) {
		t.Fatalf("resolveOptions = %+v", got)
	}
	if len(got.Fonts) != 1 || got.Fonts[0] != "fonts/a.ttf" || got.DataDir != "/tmp/kb" {
		t.Fatalf("resolveOptions extra = %+v", got)
	}
}

type recordingKeyboardProxy struct {
	driver.KeyboardProxy
	adjustOffsets []int
}

func (p *recordingKeyboardProxy) AdjustCursor(offset int) {
	p.adjustOffsets = append(p.adjustOffsets, offset)
}

func TestSessionAdjustCursorSaturation(t *testing.T) {
	proxy := &recordingKeyboardProxy{}
	s := newSession(proxy, "dev.example.ime.keyboard", "Example")

	s.AdjustCursor(0)
	s.AdjustCursor(-2)
	s.AdjustCursor(3)
	s.AdjustCursor(math.MinInt)
	s.AdjustCursor(math.MaxInt)

	want := []int{-2, 3, -math.MaxInt32, math.MaxInt32}
	if !slices.Equal(proxy.adjustOffsets, want) {
		t.Fatalf("AdjustCursor forwarded %v, want %v", proxy.adjustOffsets, want)
	}
}

package terminal

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestUTF16Byte(t *testing.T) {
	s := "a你😀b"
	for units, want := range map[int]int{0: 0, 1: 1, 2: 4, 4: 8, 5: 9, 9: 9} {
		if got := utf16Byte(s, units); got != want {
			t.Errorf("utf16Byte(%q, %d) = %d, want %d", s, units, got, want)
		}
	}
}

func TestSinkKeepsPointWidthAndTracksCaretBox(t *testing.T) {
	var ref Ref
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return View{Ref: &ref, Label: "Terminal", Style: core.Style{Width: core.Pt(320), Height: core.Pt(160)}}
	}, nsgotest.Size(320, 160))
	app.Settle()

	sink := app.Find("label:Terminal")
	if sink == nil {
		t.Fatal("missing terminal sink input")
	}
	if sink.Frame.Size.Width != 1 {
		t.Errorf("sink width = %v, want 1 (point-wide sinks are required by other backends)", sink.Frame.Size.Width)
	}
	if !sink.Style.Clip {
		t.Errorf("sink Style.Clip = false, want true (Overflow: core.Hidden)")
	}
	want := core.Bounds{Size: core.Size{Width: 8, Height: 16}}
	if sink.Input.CompositionBox != want {
		t.Errorf("initial CompositionBox = %+v, want %+v", sink.Input.CompositionBox, want)
	}

	app.Post(func() {
		ref.v.caret.Set(core.Bounds{
			Origin: core.Point{X: 24, Y: 36},
			Size:   core.Size{Width: 11, Height: 22},
		})
	})
	app.Settle()

	sink = app.Find("label:Terminal")
	if sink.Frame.Size.Width != 1 || sink.Frame.Size.Height != 22 {
		t.Errorf("updated sink size = %+v, want 1x22", sink.Frame.Size)
	}
	want = core.Bounds{Size: core.Size{Width: 11, Height: 22}}
	if sink.Input.CompositionBox != want {
		t.Errorf("updated CompositionBox = %+v, want %+v", sink.Input.CompositionBox, want)
	}
}

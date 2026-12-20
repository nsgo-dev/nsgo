package base_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestSwitchThumbContentAndHoverProjection(t *testing.T) {
	red := core.RGB(0xff0000)
	blue := core.RGB(0x0000ff)
	green := core.RGB(0x00ff00)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		checked := core.NewSignal(cx, true)
		return base.Switch{
			TestID:     "sw",
			Label:      "Hover",
			Checked:    checked.Get,
			OnChange:   checked.Set,
			Style:      core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
			TrackClass: "w-20 h-5 bg-[#ff0000] hover:bg-[#00ff00]",
			ThumbClass: "w-3 h-3 bg-[#ff0000] hover:bg-[#0000ff]",
			Thumb:      core.Text{Content: "OK"},
			Children:   []core.Node{core.Text{Content: "Label"}},
		}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	sw := app.Find("id:sw")
	track := sw.Children[0]
	thumb := track.Children[0]
	if app.Find("text:OK").Parent.ID != thumb.ID {
		t.Fatal("Thumb content is not rendered inside the switch's thumb view")
	}
	if track.Style.Background != red || thumb.Style.Background != red {
		t.Fatalf("initial backgrounds = track %#x thumb %#x, want %#x", track.Style.Background, thumb.Style.Background, red)
	}

	// Hovering the label (outside the thumb) projects hover onto both track and thumb.
	app.Hover("text:Label")
	sw = app.Find("id:sw")
	track = sw.Children[0]
	thumb = track.Children[0]
	if track.Style.Background != green {
		t.Fatalf("hovered track background = %#x, want %#x", track.Style.Background, green)
	}
	if thumb.Style.Background != blue {
		t.Fatalf("hovered thumb background = %#x, want %#x", thumb.Style.Background, blue)
	}

	app.HoverOut()
	sw = app.Find("id:sw")
	if sw.Children[0].Style.Background != red || sw.Children[0].Children[0].Style.Background != red {
		t.Fatal("hover styles did not clear after pointer left switch")
	}
}

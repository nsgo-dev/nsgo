package nsgotest

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

func TestPlayReportsRateCapabilityToTheApp(t *testing.T) {
	var loaded core.VideoInfo
	var starts, loads int
	app := Start(t, func(cx *core.Scope) core.Node {
		canChangeRate := core.NewSignal(cx, false)
		return core.View{Children: []core.Node{
			core.Video{TestID: "video", Source: "test.mp4",
				Style:       core.Style{Width: core.Pt(160), Height: core.Pt(90)},
				OnLoadStart: func() { starts++ },
				OnLoad: func(info core.VideoInfo) {
					loaded = info
					loads++
					canChangeRate.Set(info.RateChangeable)
				}},
			core.Text{ContentFunc: func() string {
				if canChangeRate.Get() {
					return "Speed enabled"
				}
				return "Speed unavailable"
			}},
		}}
	})
	for i, changeable := range []bool{true, false, true} {
		want := core.VideoInfo{Duration: time.Duration(i+1) * time.Second,
			Size: core.Size{Width: core.Points(320 + i), Height: 180}, RateChangeable: changeable}
		app.Play("id:video", want)
		if loaded != want || starts != i+1 || loads != i+1 {
			t.Fatalf("load %d: info = %+v, want %+v; starts/loads = %d/%d", i, loaded, want, starts, loads)
		}
		text := "Speed unavailable"
		if changeable {
			text = "Speed enabled"
		}
		app.Find("text:" + text)
	}
}

func TestFirstFrameRevealsVideoAfterPlay(t *testing.T) {
	var order []string
	app := Start(t, func(cx *core.Scope) core.Node {
		revealed := core.NewSignal(cx, false)
		return core.View{Children: []core.Node{
			core.Video{
				TestID: "video",
				Source: "clip.mov",
				StyleFunc: func() core.Style {
					if revealed.Get() {
						return core.Style{Width: core.Pt(160), Height: core.Pt(90), Opacity: core.Alpha(1)}
					}
					return core.Style{Width: core.Pt(160), Height: core.Pt(90), Opacity: core.Alpha(0)}
				},
				OnLoad: func(core.VideoInfo) {
					order = append(order, "load")
				},
				OnFirstFrame: func() {
					order = append(order, "first-frame")
					revealed.Set(true)
				},
			},
			core.Text{ContentFunc: func() string {
				if revealed.Get() {
					return "Shown"
				}
				return "Hidden"
			}},
		}}
	})
	v := app.FindMounted("id:video")
	if !v.Events.Has(EventFirstFrame) {
		t.Fatal("video did not subscribe to EventFirstFrame")
	}
	app.Play("id:video", core.VideoInfo{Duration: 3 * time.Second, Size: core.Size{Width: 1920, Height: 1080}})
	app.Find("text:Hidden")
	if len(order) != 1 || order[0] != "load" {
		t.Fatalf("after Play: order = %v, want [load]", order)
	}
	app.FirstFrame("id:video")
	app.Find("text:Shown")
	if len(order) != 2 || order[1] != "first-frame" {
		t.Fatalf("after FirstFrame: order = %v, want [load first-frame]", order)
	}
}

func TestBufferedReportsKnownZeroUpdatesAndResetsOnSourceChange(t *testing.T) {
	var events []core.VideoBuffered
	var source *core.Signal[string]
	app := Start(t, func(cx *core.Scope) core.Node {
		source = core.NewSignal(cx, "https://example.invalid/a.mp4")
		label := core.NewSignal(cx, "unknown")
		return core.View{Children: []core.Node{
			core.Video{
				TestID:     "video",
				SourceFunc: source.Get,
				Paused:     true,
				Style:      core.Style{Width: core.Pt(160), Height: core.Pt(90)},
				OnBuffered: func(b core.VideoBuffered) {
					events = append(events, b)
					if !b.Known {
						label.Set("unknown")
					} else {
						label.Set(fmt.Sprintf("%d%%", int(b.Fraction*100+0.5)))
					}
				},
			},
			core.Text{ContentFunc: label.Get},
		}}
	})
	v := app.FindMounted("id:video")
	if !v.Events.Has(EventBuffered) {
		t.Fatal("video did not subscribe to EventBuffered")
	}
	app.Find("text:unknown")

	app.Buffered("id:video", core.VideoBuffered{Buffered: 0, Duration: 100 * time.Second, Known: true})
	app.Find("text:0%")

	app.Buffered("id:video", core.VideoBuffered{Buffered: 45 * time.Second, Duration: 100 * time.Second, Known: true})
	app.Find("text:45%")

	// Duplicate is deduplicated.
	app.Buffered("id:video", core.VideoBuffered{Buffered: 45 * time.Second, Duration: 100 * time.Second, Fraction: 0.45, Known: true})

	// Explicit reset to unknown.
	app.Buffered("id:video", core.VideoBuffered{})
	app.Find("text:unknown")

	// Known estimate before source change resets to unknown when Source changes.
	app.Buffered("id:video", core.VideoBuffered{Duration: 100 * time.Second, Fraction: 0.8, Known: true})
	app.Find("text:80%")
	app.Post(func() { source.Set("https://example.invalid/b.mp4") })
	app.Settle()
	app.Find("text:unknown")

	want := []core.VideoBuffered{
		{Buffered: 0, Duration: 100 * time.Second, Fraction: 0, Known: true},
		{Buffered: 45 * time.Second, Duration: 100 * time.Second, Fraction: 0.45, Known: true},
		{Known: false},
		{Buffered: 80 * time.Second, Duration: 100 * time.Second, Fraction: 0.8, Known: true},
		{Known: false},
	}
	if !slices.Equal(events, want) {
		t.Fatalf("events = %+v,\nwant     %+v", events, want)
	}
}

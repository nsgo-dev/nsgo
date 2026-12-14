package nsgotest

import (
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

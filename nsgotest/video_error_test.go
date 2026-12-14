package nsgotest

import (
	"errors"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
)

func TestVideoErrorDeliversMediaErrorReasonsAndSettles(t *testing.T) {
	if Target() != "" {
		t.Skip("headless platform reports")
	}
	var got []*core.MediaError
	app := Start(t, func(cx *core.Scope) core.Node {
		status := core.NewSignal(cx, "idle")
		return core.View{Children: []core.Node{
			core.Video{
				TestID: "video",
				Source: "clip.mp4",
				Style:  core.Style{Width: core.Pt(160), Height: core.Pt(90)},
				OnError: func(err error) {
					me, ok := errors.AsType[*core.MediaError](err)
					if !ok {
						t.Errorf("OnError got %T (%v), want *core.MediaError", err, err)
						return
					}
					got = append(got, me)
					status.Set(me.Reason.String() + ": " + me.Error())
				},
			},
			core.Text{TestID: "status", ContentFunc: status.Get},
		}}
	})

	cases := []struct {
		message string
		reason  core.MediaErrorReason
	}{
		{message: "unsupported codec", reason: core.MediaErrorOther},
		{message: "alpha channel cannot be preserved", reason: core.MediaErrorAlphaUnsupported},
		{message: "missing playbin3 element", reason: core.MediaErrorNoPlayer},
	}
	for i, tc := range cases {
		app.VideoError("id:video", tc.message, tc.reason)
		if len(got) != i+1 {
			t.Fatalf("case %d: OnError called %d times, want %d", i, len(got), i+1)
		}
		if got[i].Message != tc.message || got[i].Error() != tc.message || got[i].Reason != tc.reason {
			t.Fatalf("case %d: MediaError = %+v, want Message=%q Reason=%v", i, got[i], tc.message, tc.reason)
		}
		wantStatus := tc.reason.String() + ": " + tc.message
		if text := app.Find("id:status").Text; text != wantStatus {
			t.Fatalf("case %d: status text = %q, want %q", i, text, wantStatus)
		}
	}
}

func TestVideoErrorWithoutOnErrorHandlerSettles(t *testing.T) {
	if Target() != "" {
		t.Skip("headless platform reports")
	}
	var label *core.Signal[string]
	app := Start(t, func(cx *core.Scope) core.Node {
		label = core.NewSignal(cx, "before")
		return core.View{Children: []core.Node{
			core.Video{
				TestID: "video",
				Source: "clip.mp4",
				Style:  core.Style{Width: core.Pt(160), Height: core.Pt(90)},
			},
			core.Text{TestID: "label", ContentFunc: label.Get},
		}}
	})
	app.Post(func() { label.Set("after") })
	app.VideoError("id:video", "decode failed", core.MediaErrorOther)
	if text := app.Find("id:label").Text; text != "after" {
		t.Fatalf("label = %q, want %q", text, "after")
	}
}

func TestVideoErrorFindsHiddenAndZeroOpacityVideos(t *testing.T) {
	if Target() != "" {
		t.Skip("headless platform reports")
	}
	var hiddenStyleErr, zeroOpacityErr, zeroSizeErr, displayNoneErr *core.MediaError
	capture := func(dst **core.MediaError) func(error) {
		return func(err error) {
			if me, ok := errors.AsType[*core.MediaError](err); ok {
				*dst = me
			}
		}
	}
	app := Start(t, func(cx *core.Scope) core.Node {
		return core.View{Children: []core.Node{
			core.Video{
				TestID:  "hidden-style",
				Source:  "h.mp4",
				Style:   core.Style{Width: core.Pt(120), Height: core.Pt(80), Display: core.DisplayNone},
				OnError: capture(&hiddenStyleErr),
			},
			core.Video{
				TestID:  "zero-opacity",
				Source:  "a.mp4",
				Style:   core.Style{Width: core.Pt(120), Height: core.Pt(80), Opacity: core.Alpha(0)},
				OnError: capture(&zeroOpacityErr),
			},
			core.Video{
				TestID:  "zero-size",
				Source:  "b.mp4",
				Style:   core.Style{Width: core.Pt(0), Height: core.Pt(0)},
				OnError: capture(&zeroSizeErr),
			},
			core.View{
				Style: core.Style{Display: core.DisplayNone},
				Children: []core.Node{
					core.Video{
						TestID:  "display-none",
						Source:  "c.mp4",
						Style:   core.Style{Width: core.Pt(120), Height: core.Pt(80)},
						OnError: capture(&displayNoneErr),
					},
				},
			},
		}}
	})

	if app.Exists("id:hidden-style") || app.Exists("id:zero-size") || app.Exists("id:display-none") {
		t.Fatal("expected hidden/zero-size/display-none videos not to be visible")
	}

	app.VideoError("id:hidden-style", "hidden clip failed", core.MediaErrorOther)
	app.VideoError("id:zero-opacity", "alpha refused", core.MediaErrorAlphaUnsupported)
	app.VideoError("id:zero-size", "missing codec", core.MediaErrorOther)
	app.VideoError("id:display-none", "no player", core.MediaErrorNoPlayer)

	if hiddenStyleErr == nil || hiddenStyleErr.Message != "hidden clip failed" || hiddenStyleErr.Reason != core.MediaErrorOther {
		t.Fatalf("hidden-style error = %+v", hiddenStyleErr)
	}
	if zeroOpacityErr == nil || zeroOpacityErr.Message != "alpha refused" || zeroOpacityErr.Reason != core.MediaErrorAlphaUnsupported {
		t.Fatalf("zero-opacity error = %+v", zeroOpacityErr)
	}
	if zeroSizeErr == nil || zeroSizeErr.Message != "missing codec" || zeroSizeErr.Reason != core.MediaErrorOther {
		t.Fatalf("zero-size error = %+v", zeroSizeErr)
	}
	if displayNoneErr == nil || displayNoneErr.Message != "no player" || displayNoneErr.Reason != core.MediaErrorNoPlayer {
		t.Fatalf("display-none error = %+v", displayNoneErr)
	}
}

func TestVideoErrorRejectsInvalidMissingAmbiguousAndNonVideoSelectors(t *testing.T) {
	if Target() != "" {
		t.Skip("headless platform reports")
	}
	var imageErrs, webErrs int
	root := func(cx *core.Scope) core.Node {
		return core.View{Children: []core.Node{
			core.View{TestID: "box", Style: core.Style{Width: core.Pt(40), Height: core.Pt(40)}},
			core.Image{
				TestID:  "photo",
				Source:  core.ImageSource{URI: "photo.png"},
				Style:   core.Style{Width: core.Pt(40), Height: core.Pt(40)},
				OnError: func(error) { imageErrs++ },
			},
			core.WebView{
				TestID:  "page",
				Source:  core.WebSrc("https://example.com"),
				Style:   core.Style{Width: core.Pt(40), Height: core.Pt(40)},
				OnError: func(error) { webErrs++ },
			},
			core.Video{TestID: "dup", Source: "one.mp4", Style: core.Style{Width: core.Pt(40), Height: core.Pt(40)}},
			core.Video{TestID: "dup", Source: "two.mp4", Style: core.Style{Width: core.Pt(40), Height: core.Pt(40)}},
		}}
	}

	cases := []struct {
		name     string
		selector string
		want     string
	}{
		{name: "missing", selector: "id:missing", want: "no view matches"},
		{name: "invalid", selector: "view:notanumber", want: "is not a view id"},
		{name: "ambiguous", selector: "id:dup", want: "2 views match"},
		{name: "plain view", selector: "id:box", want: "is not a video"},
		{name: "image", selector: "id:photo", want: "is not a video"},
		{name: "webview", selector: "id:page", want: "is not a video"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := fails(t, func(tb testing.TB) {
				Start(tb, root).VideoError(tc.selector, "boom", core.MediaErrorOther)
			})
			if !strings.Contains(msg, tc.want) {
				t.Fatalf("VideoError(%q) failure = %q, want substring %q", tc.selector, msg, tc.want)
			}
		})
	}
	if imageErrs != 0 || webErrs != 0 {
		t.Fatalf("non-video OnError fired: image=%d web=%d", imageErrs, webErrs)
	}
}

func TestSurfaceVideoErrorRoutesToTargetSurface(t *testing.T) {
	if Target() != "" {
		t.Skip("headless platform reports")
	}
	var mainErr, viewerErr *core.MediaError
	player := func(dst **core.MediaError) func(*core.Scope) core.Node {
		return func(cx *core.Scope) core.Node {
			status := core.NewSignal(cx, "ready")
			return core.View{Children: []core.Node{
				core.Video{
					TestID: "video",
					Source: "clip.mp4",
					Style:  core.Style{Width: core.Pt(120), Height: core.Pt(80)},
					OnError: func(err error) {
						if me, ok := errors.AsType[*core.MediaError](err); ok {
							*dst = me
							status.Set(me.Message)
						}
					},
				},
				core.Text{TestID: "status", ContentFunc: status.Get},
			}}
		}
	}

	app := StartApp(t, func(cx *core.Scope) {
		cx.SetMainView(player(&mainErr))
		desktop.OpenWindow(cx, desktop.WindowOptions{Title: "Viewer", Width: 240, Height: 200}, player(&viewerErr))
	}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}), Size(240, 200))

	viewer := app.Surface("title:Viewer")
	viewer.VideoError("id:video", "viewer alpha unsupported", core.MediaErrorAlphaUnsupported)

	if viewerErr == nil || viewerErr.Message != "viewer alpha unsupported" || viewerErr.Reason != core.MediaErrorAlphaUnsupported {
		t.Fatalf("viewer error = %+v", viewerErr)
	}
	if mainErr != nil {
		t.Fatalf("main window video received viewer error: %+v", mainErr)
	}
	if got := viewer.Find("id:status").Text; got != "viewer alpha unsupported" {
		t.Fatalf("viewer status = %q, want %q", got, "viewer alpha unsupported")
	}
	if got := app.Find("id:status").Text; got != "ready" {
		t.Fatalf("main status = %q, want %q", got, "ready")
	}

	msg := fails(t, func(tb testing.TB) {
		a := StartApp(tb, func(cx *core.Scope) {
			cx.SetMainView(player(&mainErr))
			desktop.OpenWindow(cx, desktop.WindowOptions{Title: "Viewer", Width: 240, Height: 200}, player(&viewerErr))
		}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}), Size(240, 200))
		s := a.Surface("title:Viewer")
		s.Close()
		s.VideoError("id:video", "closed", core.MediaErrorOther)
	})
	if !strings.Contains(msg, `surface "Viewer" is closed`) {
		t.Fatalf("closed surface VideoError = %q", msg)
	}
}

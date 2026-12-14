//go:build js && wasm && nsgotest

package web

import (
	"slices"
	"sync"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	alphaclips "github.com/nsgo-dev/nsgo/internal/platform/videoalpha/clips"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func TestVideoFirstFrameReportsOncePerSource(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("needs a browser: run with nsgo test -target web")
	}
	probe := doc.Call("createElement", "video")
	if probe.Call("canPlayType", `video/webm; codecs="vp9"`).String() == "" {
		t.Skip("browser does not play VP9 WebM")
	}
	makeBlobURL := func(data []byte) string {
		raw := js.Global().Get("Uint8Array").New(len(data))
		js.CopyBytesToJS(raw, data)
		blob := js.Global().Get("Blob").New([]any{raw}, map[string]any{"type": "video/webm"})
		return js.Global().Get("URL").Call("createObjectURL", blob).String()
	}
	url1 := makeBlobURL(alphaclips.VP9Alpha)
	defer js.Global().Get("URL").Call("revokeObjectURL", url1)
	url2 := makeBlobURL(alphaclips.VP9Alpha)
	defer js.Global().Get("URL").Call("revokeObjectURL", url2)

	var mu sync.Mutex
	var events []string
	var scope *core.Scope
	var source *core.Signal[string]
	var paused *core.Signal[bool]

	native, err := testhost.Current().Open(func(cx *core.Scope) core.Node {
		scope = cx
		source = core.NewSignal(cx, url1)
		paused = core.NewSignal(cx, false)
		return core.Video{
			SourceFunc: source.Get,
			PausedFunc: paused.Get,
			Muted:      true,
			Style:      core.Style{Width: core.Pt(64), Height: core.Pt(64), Opacity: core.Alpha(0)},
			OnLoad: func(core.VideoInfo) {
				mu.Lock()
				events = append(events, "load")
				mu.Unlock()
			},
			OnFirstFrame: func() {
				mu.Lock()
				events = append(events, "first-frame")
				mu.Unlock()
			},
		}
	}, testhost.Options{})
	if err != nil {
		t.Fatal(err)
	}
	host := native.(*testSurface)
	defer host.s.engine.Close()
	host.Sync()

	waitFor := func(want []string) {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			mu.Lock()
			got := slices.Clone(events)
			mu.Unlock()
			if slices.Equal(got, want) {
				return
			}
		}
		mu.Lock()
		got := slices.Clone(events)
		mu.Unlock()
		t.Fatalf("events = %v, want %v", got, want)
	}

	waitFor([]string{"load", "first-frame"})
	scope.Post(func() {
		paused.Set(true)
		source.Set(url2)
	})
	host.Sync()
	waitFor([]string{"load", "first-frame", "load", "first-frame"})
}

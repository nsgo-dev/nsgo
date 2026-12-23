//go:build js && wasm

package web

import (
	goimage "image"
	"image/color"
	"strings"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// TestWebMediaSessionLifecycleAndCommands verifies navigator.mediaSession
// publication, blob URL creation/reuse/revocation, action handler dispatch,
// and clean clearing on ClearNowPlaying and surface teardown in Chromium.
func TestWebMediaSessionLifecycleAndCommands(t *testing.T) {
	g := js.Global()
	if !webNowPlayingAvailable(g) {
		t.Skip("browser lacks navigator.mediaSession")
	}
	ms := g.Get("navigator").Get("mediaSession")
	urlAPI := g.Get("URL")

	toAny := func(vals []js.Value) []any {
		out := make([]any, len(vals))
		for i, v := range vals {
			out[i] = v
		}
		return out
	}

	// Spy on URL.createObjectURL / URL.revokeObjectURL to prove zero blob URL leaks.
	origCreate := urlAPI.Get("createObjectURL")
	origRevoke := urlAPI.Get("revokeObjectURL")
	var createdURLs []string
	var revokedURLs []string
	createSpy := js.FuncOf(func(_ js.Value, args []js.Value) any {
		res := origCreate.Call("apply", urlAPI, toAny(args))
		if res.Type() == js.TypeString {
			createdURLs = append(createdURLs, res.String())
		}
		return res
	})
	revokeSpy := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) > 0 && args[0].Type() == js.TypeString {
			revokedURLs = append(revokedURLs, args[0].String())
		}
		return origRevoke.Call("apply", urlAPI, toAny(args))
	})
	g.Get("Object").Call("defineProperty", urlAPI, "createObjectURL", map[string]any{"value": createSpy, "configurable": true})
	g.Get("Object").Call("defineProperty", urlAPI, "revokeObjectURL", map[string]any{"value": revokeSpy, "configurable": true})
	defer func() {
		g.Get("Object").Call("defineProperty", urlAPI, "createObjectURL", map[string]any{"value": origCreate, "configurable": true, "writable": true})
		g.Get("Object").Call("defineProperty", urlAPI, "revokeObjectURL", map[string]any{"value": origRevoke, "configurable": true, "writable": true})
		createSpy.Release()
		revokeSpy.Release()
	}()

	// Spy on mediaSession.setActionHandler and setPositionState while forwarding to Chromium's real MediaSession.
	origSetHandler := ms.Get("setActionHandler")
	origSetPos := ms.Get("setPositionState")
	registered := map[string]js.Value{}
	var lastPosState js.Value
	var posStateCalls int
	setHandlerSpy := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) >= 2 {
			action := args[0].String()
			if args[1].IsNull() || args[1].IsUndefined() {
				delete(registered, action)
			} else {
				registered[action] = args[1]
			}
		}
		return origSetHandler.Call("apply", ms, toAny(args))
	})
	setPosSpy := js.FuncOf(func(_ js.Value, args []js.Value) any {
		posStateCalls++
		if len(args) > 0 {
			lastPosState = args[0]
		} else {
			lastPosState = js.Undefined()
		}
		return origSetPos.Call("apply", ms, toAny(args))
	})
	g.Get("Object").Call("defineProperty", ms, "setActionHandler", map[string]any{"value": setHandlerSpy, "configurable": true})
	g.Get("Object").Call("defineProperty", ms, "setPositionState", map[string]any{"value": setPosSpy, "configurable": true})
	defer func() {
		g.Get("Reflect").Call("deleteProperty", ms, "setActionHandler")
		g.Get("Reflect").Call("deleteProperty", ms, "setPositionState")
		setHandlerSpy.Release()
		setPosSpy.Release()
	}()

	host := g.Get("document").Call("createElement", "div")
	host.Set("id", "nsgo-nowplaying-test")
	g.Get("document").Get("body").Call("appendChild", host)
	defer host.Call("remove")

	var (
		scopeCh = make(chan *core.Scope, 1)
		cmdsCh  = make(chan core.MediaCommand, 16)
	)
	s := open(func(cx *core.Scope) core.Node {
		if !cx.Env().CanShowNowPlaying() {
			t.Error("Env.CanShowNowPlaying() = false")
		}
		cx.OnMediaCommand(func(cmd core.MediaCommand) {
			cmdsCh <- cmd
		})
		scopeCh <- cx
		return core.View{}
	}, Options{Mount: "#nsgo-nowplaying-test"}, nil)
	defer s.unmount()

	cx := <-scopeCh

	// Minimal valid 1x1 PNG header bytes for blob URL artwork test.
	artData1 := []byte{
		0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n',
		0x00, 0x00, 0x00, 0x0d, 'I', 'H', 'D', 'R',
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x08, 0x06, 0x00, 0x00, 0x00,
	}
	artData2 := append(append([]byte(nil), artData1...), 0x42)

	// 1. Publish with Data artwork (creates a blob URL) and all transport commands.
	cx.Post(func() {
		cx.SetNowPlaying(core.NowPlaying{
			Title:    "Coastal Drift",
			Artist:   "Harbor Lights",
			Album:    "Open Waters",
			Artwork:  &core.ImageSource{Data: artData1},
			Duration: 4 * time.Minute,
			Position: 20 * time.Second,
			Rate:     1,
			Commands: []core.MediaCommandKind{
				core.MediaPlay,
				core.MediaPause,
				core.MediaStop,
				core.MediaPrevious,
				core.MediaNext,
				core.MediaSkipBackward,
				core.MediaSkipForward,
				core.MediaSeek,
			},
		})
	})
	s.engine.Sync()

	meta := ms.Get("metadata")
	if !meta.Truthy() {
		t.Fatal("navigator.mediaSession.metadata is null after SetNowPlaying")
	}
	if got := meta.Get("title").String(); got != "Coastal Drift" {
		t.Errorf("metadata.title = %q, want Coastal Drift", got)
	}
	if got := meta.Get("artist").String(); got != "Harbor Lights" {
		t.Errorf("metadata.artist = %q, want Harbor Lights", got)
	}
	if got := meta.Get("album").String(); got != "Open Waters" {
		t.Errorf("metadata.album = %q, want Open Waters", got)
	}
	if got := ms.Get("playbackState").String(); got != "playing" {
		t.Errorf("playbackState = %q, want playing", got)
	}
	if len(createdURLs) != 1 || !strings.HasPrefix(createdURLs[0], "blob:") {
		t.Fatalf("createdURLs = %v, want 1 blob URL", createdURLs)
	}
	firstBlob := createdURLs[0]
	artwork := meta.Get("artwork")
	if artwork.Length() != 1 || artwork.Index(0).Get("src").String() != firstBlob || artwork.Index(0).Get("type").String() != "image/png" {
		t.Errorf("metadata.artwork = %v, want [%s image/png]", artwork, firstBlob)
	}
	if posStateCalls == 0 || !lastPosState.Truthy() || lastPosState.Get("duration").Float() != 240 {
		t.Errorf("setPositionState calls=%d state=%v, want duration=240", posStateCalls, lastPosState)
	}
	for _, action := range mediaSessionActions {
		if _, ok := registered[action]; !ok {
			t.Errorf("action handler %q was not registered", action)
		}
	}

	// 2. Invoke every registered action handler and verify engine delivery.
	invoke := func(action string, details any) core.MediaCommand {
		t.Helper()
		fn, ok := registered[action]
		if !ok {
			t.Fatalf("missing handler for %q", action)
		}
		if details == nil {
			fn.Invoke(map[string]any{"action": action})
		} else {
			fn.Invoke(details)
		}
		s.engine.Sync()
		select {
		case cmd := <-cmdsCh:
			return cmd
		default:
			t.Fatalf("action %q did not deliver MediaCommand", action)
			return core.MediaCommand{}
		}
	}

	for _, tc := range []struct {
		action string
		want   core.MediaCommandKind
	}{
		{"play", core.MediaPlay},
		{"pause", core.MediaPause},
		{"stop", core.MediaStop},
		{"previoustrack", core.MediaPrevious},
		{"nexttrack", core.MediaNext},
		{"seekbackward", core.MediaSkipBackward},
		{"seekforward", core.MediaSkipForward},
	} {
		if got := invoke(tc.action, nil); got.Kind != tc.want {
			t.Errorf("action %q delivered %v, want %v", tc.action, got.Kind, tc.want)
		}
	}
	if got := invoke("seekto", map[string]any{"action": "seekto", "seekTime": 75.0}); got.Kind != core.MediaSeek || got.Position != 75*time.Second {
		t.Errorf("seekto delivered %+v, want Seek 75s", got)
	}

	// 3. Updating state with identical artwork reuses the blob URL (no extra create/revoke).
	cx.Post(func() {
		cx.SetNowPlaying(core.NowPlaying{
			Title:    "Coastal Drift",
			Artist:   "Harbor Lights",
			Album:    "Open Waters",
			Artwork:  &core.ImageSource{Data: artData1},
			Duration: 4 * time.Minute,
			Position: 75 * time.Second,
			Rate:     0,
			Commands: []core.MediaCommandKind{core.MediaPlay},
		})
	})
	s.engine.Sync()
	if len(createdURLs) != 1 || len(revokedURLs) != 0 {
		t.Fatalf("unchanged artwork created=%v revoked=%v, want reuse", createdURLs, revokedURLs)
	}
	if got := ms.Get("playbackState").String(); got != "paused" {
		t.Errorf("paused playbackState = %q, want paused", got)
	}
	if _, ok := registered["seekto"]; ok {
		t.Error("seekto handler should be cleared when MediaSeek is removed")
	}

	// 4. Replacing artwork creates a new blob URL and revokes the previous one.
	cx.Post(func() {
		cx.SetNowPlaying(core.NowPlaying{
			Title:    "Amber Skyline",
			Artwork:  &core.ImageSource{Data: artData2},
			Duration: 0, // live stream
			Rate:     1,
			Commands: []core.MediaCommandKind{core.MediaPause},
		})
	})
	s.engine.Sync()
	if len(createdURLs) != 2 || len(revokedURLs) != 1 || revokedURLs[0] != firstBlob {
		t.Fatalf("replaced artwork created=%v revoked=%v, want %s revoked", createdURLs, revokedURLs, firstBlob)
	}
	secondBlob := createdURLs[1]
	if !lastPosState.IsUndefined() {
		t.Errorf("live stream should clear setPositionState, got %v", lastPosState)
	}

	// 5. ClearNowPlaying revokes the active blob URL and clears metadata, state, and handlers.
	cx.Post(cx.ClearNowPlaying)
	s.engine.Sync()
	if len(revokedURLs) != 2 || revokedURLs[1] != secondBlob {
		t.Fatalf("after clear revoked=%v, want %s revoked", revokedURLs, secondBlob)
	}
	if !ms.Get("metadata").IsNull() {
		t.Errorf("metadata = %v after clear, want null", ms.Get("metadata"))
	}
	if got := ms.Get("playbackState").String(); got != "none" {
		t.Errorf("playbackState = %q after clear, want none", got)
	}
	if len(registered) != 0 {
		t.Errorf("handlers remaining after clear: %v", registered)
	}

	// 6. Publish Pixels artwork and a blob artwork, then verify surface unmount cleans up.
	px := goimage.NewRGBA(goimage.Rect(0, 0, 4, 4))
	px.SetRGBA(0, 0, color.RGBA{R: 10, G: 20, B: 30, A: 255})
	cx.Post(func() {
		cx.SetNowPlaying(core.NowPlaying{
			Title:    "Pixel Track",
			Artwork:  &core.ImageSource{Pixels: px},
			Duration: time.Minute,
			Rate:     1,
			Commands: []core.MediaCommandKind{core.MediaPause},
		})
	})
	s.engine.Sync()
	if art := ms.Get("metadata").Get("artwork"); art.Length() != 1 || !strings.HasPrefix(art.Index(0).Get("src").String(), "data:image/png;") || art.Index(0).Get("sizes").String() != "4x4" {
		t.Errorf("pixel artwork = %v, want 4x4 PNG data URL", art)
	}

	cx.Post(func() {
		cx.SetNowPlaying(core.NowPlaying{
			Title:    "Teardown Blob Track",
			Artwork:  &core.ImageSource{Data: artData1},
			Duration: time.Minute,
			Rate:     1,
			Commands: []core.MediaCommandKind{core.MediaPause},
		})
	})
	s.engine.Sync()
	if len(createdURLs) != 3 {
		t.Fatalf("createdURLs = %v, want 3", createdURLs)
	}
	thirdBlob := createdURLs[2]
	s.unmount()
	if len(revokedURLs) != 3 || revokedURLs[2] != thirdBlob {
		t.Fatalf("after unmount revoked=%v, want %s revoked", revokedURLs, thirdBlob)
	}
	if len(registered) != 0 || !ms.Get("metadata").IsNull() || ms.Get("playbackState").String() != "none" {
		t.Errorf("after unmount mediaSession not cleared: handlers=%d meta=%v state=%q",
			len(registered), ms.Get("metadata"), ms.Get("playbackState").String())
	}
}

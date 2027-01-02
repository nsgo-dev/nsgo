//go:build ios && nsgotest

package ios

import (
	"bytes"
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/audio"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

var embedClasses = sync.OnceFunc(registerEmbedClasses)

// blockRefs is how many references a heap block has, from its header's flags: retainCount is always 1 for a block.
func blockRefs(block objc.Block) int {
	header := *(**struct {
		isa   uintptr
		flags uint32
	})(unsafe.Pointer(&block))
	return int(header.flags & 0xfffe >> 1)
}

// NSGoView's onStopped runs once when the app could not start, and neither for a failure the app outlives nor for a view the host stops or releases. The host may release the view in either block, which stays alive while it runs (https://github.com/nsgo-dev/nsgo/issues/6657).
func TestEmbeddedViewHearsTheAppStop(t *testing.T) {
	shown := func(cx *core.Scope) core.Node {
		cx.OnHostEvent("break", func(any) { panic("broken handler") })
		return core.Text{Content: "shown"}
	}
	breakHandler := func(view objc.ID) {
		view.Send(sel("send:data:"), apple.NSString("break"), objc.ID(0))
	}
	for _, c := range []struct {
		name string
		app  engine.App
		// releaseIn is the block the host releases the view in.
		releaseIn string
		// then is what the host does once the app has started, on the main thread.
		then func(view objc.ID)
		want []string
	}{
		{"the app cannot start", func(*core.Scope) core.Node { panic("broken start") }, "stopped", nil, []string{"error broken start", "stopped broken start"}},
		{"the app cannot start and the host releases the view in onError", func(*core.Scope) core.Node { panic("broken start") }, "error", nil, []string{"error broken start"}},
		{"a handler panics", shown, "", breakHandler, []string{"error broken handler"}},
		{"a handler panics and the host releases the view in onError", shown, "error", breakHandler, []string{"error broken handler"}},
		{"a handler panics as the host stops the view", shown, "", func(view objc.ID) {
			breakHandler(view)
			view.Send(sel("stop"))
		}, nil},
		{"the host stops the view", shown, "", func(view objc.ID) { view.Send(sel("stop")) }, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			var heard []string // the main thread's
			var view, window objc.ID
			released := false
			release := func() {
				if !released {
					released = true
					pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
					view.Send(sel("removeFromSuperview"))
					view.Send(selRelease)
					pool.Send(sel("drain"))
				}
			}
			hear := func(kind string) objc.ID {
				block := objcblock.New(func(block objc.Block, message objc.ID) {
					line, _, _ := strings.Cut(strings.TrimPrefix(apple.GoString(message), "panic: "), "\n")
					heard = append(heard, kind+" "+line)
					if kind != c.releaseIn {
						return
					}
					release()
					if embedded(view) != nil {
						t.Error("the view outlived its release")
					}
					// The test's own reference, and the call's.
					if n := blockRefs(block); n != 2 {
						t.Errorf("on%s has %d references as it runs after the view is gone, want 2", kind, n)
					}
				})
				t.Cleanup(func() { onMainSync(block.Release) })
				return objc.ID(block)
			}
			app, opts := embedApp, embedOpts
			t.Cleanup(func() {
				onMainSync(func() {
					release()
					window.Send(selRelease)
					embedApp, embedOpts = app, opts
				})
			})
			onMainSync(func() {
				if classView == 0 {
					loadUIKit()
				}
				embedClasses()
				embedApp, embedOpts = c.app, Options{ID: "dev.nsgo.embedtest"}
				window = objc.ID(apple.Class("UIWindow")).Send(selAlloc).Send(selInitWithFrame, apple.Rect(0, 0, 390, 844))
				view = objc.ID(apple.Class("NSGoView")).Send(selAlloc).Send(selInitWithFrame, apple.Rect(0, 0, 390, 844))
				view.Send(sel("setOnError:"), hear("error"))
				view.Send(sel("setOnStopped:"), hear("stopped"))
				window.Send(selAddSubview, view)
			})
			settle := func() {
				// The engine's reports reach the main thread after it.
				for range 20 {
					time.Sleep(20 * time.Millisecond)
					onMainSync(func() {})
				}
			}
			settle()
			if c.then != nil {
				onMainSync(func() { c.then(view) })
				settle()
			}
			onMainSync(release)
			settle()
			var got []string
			onMainSync(func() { got = slices.Clone(heard) })
			if !slices.Equal(got, c.want) {
				t.Errorf("the host heard %q, want %q", got, c.want)
			}
		})
	}
}

func silentEmbeddedWAV(duration time.Duration) []byte {
	const rate = 8000
	samples := int(duration * rate / time.Second)
	byteCount := uint32(samples * 2)
	data := make([]byte, 44+byteCount)
	copy(data[0:], "RIFF")
	binary.LittleEndian.PutUint32(data[4:], 36+byteCount)
	copy(data[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(data[16:], 16)
	binary.LittleEndian.PutUint16(data[20:], 1)
	binary.LittleEndian.PutUint16(data[22:], 1)
	binary.LittleEndian.PutUint32(data[24:], rate)
	binary.LittleEndian.PutUint32(data[28:], rate*2)
	binary.LittleEndian.PutUint16(data[32:], 2)
	binary.LittleEndian.PutUint16(data[34:], 16)
	copy(data[36:], "data")
	binary.LittleEndian.PutUint32(data[40:], byteCount)
	return data
}

// TestEmbeddedViewBackgroundAudioPlayback checks NSGoView's
// backgroundAudioPlaybackEnabled opt-in: default views and hosts missing
// UIBackgroundModes "audio" pause players on backgrounding, opted-in hosts with
// the mode keep playing and running OnProgress/OnEnd callbacks in the
// background (and while detached from a window), and disabling the opt-in while
// in the background pauses active players immediately.
func TestEmbeddedViewBackgroundAudioPlayback(t *testing.T) {
	if onTV() {
		t.Skip("tvOS has no audio playback")
	}

	var cx *core.Scope
	ready := make(chan struct{}, 1)
	app := func(scope *core.Scope) core.Node {
		cx = scope
		select {
		case ready <- struct{}{}:
		default:
		}
		return core.View{}
	}

	var view, window objc.ID
	var declared atomic.Bool
	declared.Store(true)

	savedApp, savedOpts := embedApp, embedOpts
	savedDeclared := backgroundAudioDeclared
	backgroundAudioDeclared = declared.Load
	t.Cleanup(func() {
		backgroundAudioDeclared = savedDeclared
		EnterForegroundForTest()
		onMainSync(func() {
			pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
			if view != 0 {
				view.Send(sel("stop"))
				view.Send(sel("removeFromSuperview"))
				view.Send(selRelease)
				view = 0
			}
			if window != 0 {
				window.Send(selRelease)
				window = 0
			}
			pool.Send(sel("drain"))
			embedApp, embedOpts = savedApp, savedOpts
		})
	})

	onMainSync(func() {
		if classView == 0 {
			loadUIKit()
		}
		embedClasses()
		embedApp, embedOpts = app, Options{ID: "dev.nsgo.embedaudio"}
		window = objc.ID(apple.Class("UIWindow")).Send(selAlloc).Send(selInitWithFrame, apple.Rect(0, 0, 390, 844))
		view = objc.ID(apple.Class("NSGoView")).Send(selAlloc).Send(selInitWithFrame, apple.Rect(0, 0, 390, 844))
		if objc.Send[bool](view, sel("backgroundAudioPlaybackEnabled")) {
			t.Error("default backgroundAudioPlaybackEnabled = true, want false")
		}
		window.Send(selAddSubview, view)
	})

	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("embedded NSGoView did not start")
	}

	var first, second *audio.Player
	var firstProgress, secondProgress atomic.Int64
	var playbackErr atomic.Pointer[string]
	reportErr := func(err error) {
		if err != nil {
			msg := err.Error()
			playbackErr.Store(&msg)
		}
	}
	start := func(progress *atomic.Int64, onEnd func()) *audio.Player {
		p := audio.NewPlayer(cx, audio.Source{Data: silentEmbeddedWAV(20 * time.Second)}, audio.PlayerOptions{
			AudioSession:     core.AudioSessionPlayback,
			ProgressInterval: 50 * time.Millisecond,
			OnProgress:       func(pos, _ time.Duration) { progress.Store(int64(pos)) },
			OnEnd:            onEnd,
			OnError:          reportErr,
		})
		p.Play(reportErr)
		return p
	}
	wait := func(reason string, done func() bool) {
		t.Helper()
		for deadline := time.Now().Add(6 * time.Second); !done(); time.Sleep(15 * time.Millisecond) {
			if msg := playbackErr.Load(); msg != nil {
				t.Fatalf("%s: playback error: %s", reason, *msg)
			}
			if time.Now().After(deadline) {
				t.Fatalf("%s: timed out (first=%s second=%s)", reason, time.Duration(firstProgress.Load()), time.Duration(secondProgress.Load()))
			}
		}
	}
	playerState := func(p **audio.Player) (audio.PlayerState, audio.PauseReason) {
		type snap struct {
			state  audio.PlayerState
			reason audio.PauseReason
		}
		ch := make(chan snap, 1)
		cx.Post(func() {
			if *p == nil {
				ch <- snap{}
				return
			}
			ch <- snap{state: (*p).State(), reason: (*p).PauseReason()}
		})
		select {
		case s := <-ch:
			return s.state, s.reason
		case <-time.After(5 * time.Second):
			t.Fatal("timed out reading player state")
			return 0, 0
		}
	}
	setBackgroundAudio := func(enabled bool) {
		onMainSync(func() {
			view.Send(sel("setBackgroundAudioPlaybackEnabled:"), enabled)
			if got := objc.Send[bool](view, sel("backgroundAudioPlaybackEnabled")); got != enabled {
				t.Errorf("backgroundAudioPlaybackEnabled = %v, want %v", got, enabled)
			}
		})
	}

	cx.Post(func() {
		first = start(&firstProgress, func() {
			first.Close()
			second = start(&secondProgress, nil)
		})
	})
	wait("first track starts", func() bool { return firstProgress.Load() > 0 })

	// Default (not opted in): entering background pauses players with PauseSystem.
	EnterBackgroundForTest()
	wait("default embedded view pauses on background", func() bool {
		st, reason := playerState(&first)
		return st == audio.PlayerPaused && reason == audio.PauseSystem
	})

	// Opted in WITHOUT UIBackgroundModes "audio": entering background still pauses.
	EnterForegroundForTest()
	declared.Store(false)
	setBackgroundAudio(true)
	cx.Post(func() { first.Play(reportErr) })
	wait("first track resumes", func() bool {
		st, _ := playerState(&first)
		return st == audio.PlayerPlaying
	})
	EnterBackgroundForTest()
	wait("missing UIBackgroundModes audio still pauses on background", func() bool {
		st, reason := playerState(&first)
		return st == audio.PlayerPaused && reason == audio.PauseSystem
	})

	// Opted in WITH UIBackgroundModes "audio": stays playing in the background
	// and runs OnProgress/OnEnd to launch the second track.
	EnterForegroundForTest()
	declared.Store(true)
	cx.Post(func() { first.Play(reportErr) })
	wait("first track plays again", func() bool {
		st, _ := playerState(&first)
		return st == audio.PlayerPlaying
	})
	EnterBackgroundForTest()
	before := firstProgress.Load()
	wait("opted-in view keeps advancing in the background", func() bool {
		return firstProgress.Load()-before >= int64(150*time.Millisecond)
	})
	onMainSync(func() { view.Send(sel("removeFromSuperview")) })
	cx.Post(func() { first.Seek(19700 * time.Millisecond) })
	wait("second track starts from background OnEnd while detached from window", func() bool {
		return secondProgress.Load() > 0
	})

	// Disabling the opt-in while already in the background pauses immediately.
	setBackgroundAudio(false)
	wait("disabling background audio while backgrounded pauses player", func() bool {
		st, reason := playerState(&second)
		return st == audio.PlayerPaused && reason == audio.PauseSystem
	})
}

// TestEmbeddedViewBackgroundDownloads verifies that embedded NSGoView hosts:
//  1. expose +[NSGoView handleEventsForBackgroundURLSession:completionHandler:],
//  2. return NO safely before NSGoStart / for foreign session identifiers (and on tvOS),
//  3. handle background URLSession events after launch even before any NSGoView mounts,
//  4. share one process-wide transfer host across multiple NSGoViews without
//     replacing active sessions, and complete real core.Scope.Download requests.
func TestEmbeddedViewBackgroundDownloads(t *testing.T) {
	selHandleBG := sel("handleEventsForBackgroundURLSession:completionHandler:")

	if onTV() {
		var responds, handled bool
		var calls atomic.Int32
		done := objcblock.New(func(_ objc.Block) { calls.Add(1) })
		defer onMainSync(done.Release)
		onMainSync(func() {
			if classView == 0 {
				loadUIKit()
			}
			embedClasses()
			cls := objc.ID(apple.Class("NSGoView"))
			responds = objc.Send[bool](cls, sel("respondsToSelector:"), selHandleBG)
			handled = objc.Send[bool](cls, selHandleBG, apple.NSString("com.example.host.nsgo.downloads.system"), objc.ID(done))
		})
		if !responds {
			t.Fatal("NSGoView does not respond to +handleEventsForBackgroundURLSession:completionHandler: on tvOS")
		}
		if handled || calls.Load() != 0 {
			t.Fatalf("tvOS handled=%v calls=%d, want false, 0", handled, calls.Load())
		}
		return
	}

	payload := []byte("embedded background download payload")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(payload)
	}))
	defer server.Close()

	savedApp, savedOpts := embedApp, embedOpts
	var restoreDownloads func()
	var view1, view2, window objc.ID
	t.Cleanup(func() {
		onMainSync(func() {
			pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
			for _, v := range []*objc.ID{&view1, &view2} {
				if *v != 0 {
					v.Send(sel("stop"))
					v.Send(sel("removeFromSuperview"))
					v.Send(selRelease)
					*v = 0
				}
			}
			if window != 0 {
				window.Send(selRelease)
				window = 0
			}
			pool.Send(sel("drain"))
			if restoreDownloads != nil {
				restoreDownloads()
			}
			embedApp, embedOpts = savedApp, savedOpts
		})
	})

	var beforeStartCalls, foreignCalls, nsgoCalls atomic.Int32
	beforeStartDone := objcblock.New(func(_ objc.Block) { beforeStartCalls.Add(1) })
	defer onMainSync(beforeStartDone.Release)
	foreignDone := objcblock.New(func(_ objc.Block) { foreignCalls.Add(1) })
	defer onMainSync(foreignDone.Release)
	nsgoDone := objcblock.New(func(_ objc.Block) { nsgoCalls.Add(1) })
	defer onMainSync(nsgoDone.Release)

	var (
		cx1Ready = make(chan *core.Scope, 1)
		cx2Ready = make(chan *core.Scope, 1)
		viewNum  atomic.Int32
	)
	app := func(scope *core.Scope) core.Node {
		if viewNum.Add(1) == 1 {
			cx1Ready <- scope
		} else {
			cx2Ready <- scope
		}
		return core.View{}
	}

	var dirBeforeViews, idBeforeViews string
	onMainSync(func() {
		if classView == 0 {
			loadUIKit()
		}
		embedClasses()
		restoreDownloads = apple.SnapshotDownloadsForTest()
		embedApp, embedOpts = nil, Options{}

		cls := objc.ID(apple.Class("NSGoView"))
		if !objc.Send[bool](cls, sel("respondsToSelector:"), selHandleBG) {
			t.Fatal("NSGoView does not respond to +handleEventsForBackgroundURLSession:completionHandler:")
		}

		// Before NSGoStart (embedApp == nil): safely returns NO without calling completion.
		if objc.Send[bool](cls, selHandleBG, apple.NSString("dev.nsgo.embeddl.nsgo.downloads.system"), objc.ID(beforeStartDone)) {
			t.Error("handled background session before NSGoStart")
		}
		if beforeStartCalls.Load() != 0 {
			t.Error("invoked completion before NSGoStart")
		}

		// Simulate NSGoStart() launch configuration BEFORE any NSGoView is created or mounted.
		embedApp, embedOpts = app, Options{ID: "dev.nsgo.embeddl"}
		configureEmbeddedDownloads(t.TempDir())
		var bg bool
		dirBeforeViews, idBeforeViews, bg = apple.DownloadConfigForTest()
		if dirBeforeViews == "" || idBeforeViews == "" || !bg {
			t.Fatalf("DownloadConfigForTest = (%q, %q, %v), want non-empty background config", dirBeforeViews, idBeforeViews, bg)
		}

		// Foreign session identifier returns NO without calling completion.
		if objc.Send[bool](cls, selHandleBG, apple.NSString("com.other.host.session"), objc.ID(foreignDone)) {
			t.Error("handled foreign background session identifier")
		}
		if foreignCalls.Load() != 0 {
			t.Error("invoked completion for foreign session identifier")
		}

		// NSGo's session identifier is handled even before any NSGoView exists or mounts.
		sessionID := idBeforeViews + ".system"
		if !objc.Send[bool](cls, selHandleBG, apple.NSString(sessionID), objc.ID(nsgoDone)) {
			t.Fatalf("did not handle NSGo session identifier %q before NSGoView mount", sessionID)
		}
		if nsgoCalls.Load() != 0 {
			t.Error("invoked completion prematurely before URLSessionDidFinishEventsForBackgroundURLSession")
		}
		apple.FinishDownloadEventsForTest("system")
		if nsgoCalls.Load() != 1 {
			t.Fatalf("nsgo completion called %d times, want 1", nsgoCalls.Load())
		}

		// Mount two NSGoViews; neither replaces the configured transfer host.
		window = objc.ID(apple.Class("UIWindow")).Send(selAlloc).Send(selInitWithFrame, apple.Rect(0, 0, 390, 844))
		view1 = objc.ID(apple.Class("NSGoView")).Send(selAlloc).Send(selInitWithFrame, apple.Rect(0, 0, 390, 422))
		view2 = objc.ID(apple.Class("NSGoView")).Send(selAlloc).Send(selInitWithFrame, apple.Rect(0, 422, 390, 422))
		window.Send(selAddSubview, view1)
		window.Send(selAddSubview, view2)
	})

	var cx1, cx2 *core.Scope
	select {
	case cx1 = <-cx1Ready:
	case <-time.After(5 * time.Second):
		t.Fatal("first embedded NSGoView did not start")
	}
	select {
	case cx2 = <-cx2Ready:
	case <-time.After(5 * time.Second):
		t.Fatal("second embedded NSGoView did not start")
	}

	onMainSync(func() {
		dirAfter, idAfter, _ := apple.DownloadConfigForTest()
		if dirAfter != dirBeforeViews || idAfter != idBeforeViews {
			t.Fatalf("mounting multiple NSGoViews changed transfer host from (%q, %q) to (%q, %q)", dirBeforeViews, idBeforeViews, dirAfter, idAfter)
		}
	})

	// Start a real download from view1 and observe completion in both view1 and view2.
	dest := filepath.Join(t.TempDir(), "downloaded.bin")
	view1Done := make(chan core.DownloadProgress, 16)
	view2Done := make(chan core.DownloadProgress, 16)
	errCh := make(chan error, 1)

	cx2.Post(func() {
		cx2.OnDownloadUpdate(func(p core.DownloadProgress) {
			if p.State == core.DownloadCompleted || p.State == core.DownloadFailed {
				view2Done <- p
			}
		})
	})
	cx1.Post(func() {
		task, err := cx1.Download(core.DownloadRequest{URL: server.URL + "/file"}, dest, core.DownloadOptions{})
		if err != nil {
			errCh <- err
			return
		}
		task.OnUpdate(cx1, func(p core.DownloadProgress) {
			if p.State == core.DownloadCompleted || p.State == core.DownloadFailed {
				view1Done <- p
			}
		})
		errCh <- nil
	})

	if err := <-errCh; err != nil {
		t.Fatalf("cx1.Download: %v", err)
	}
	select {
	case p := <-view1Done:
		if p.State != core.DownloadCompleted {
			t.Fatalf("view1 download ended in %q: %s", p.State, p.Error)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("timed out waiting for embedded download completion on view1")
	}
	select {
	case p := <-view2Done:
		if p.State != core.DownloadCompleted {
			t.Fatalf("view2 download ended in %q: %s", p.State, p.Error)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for embedded download completion on view2")
	}
	got, err := os.ReadFile(dest)
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("downloaded file = %q, %v; want %q", got, err, payload)
	}
}

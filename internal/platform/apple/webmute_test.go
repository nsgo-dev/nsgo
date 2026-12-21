//go:build darwin && !ios

package apple

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

func TestWebMuteSuspendsMedia(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a WebKit view")
	}
	const playing, suspended = 1, 3 // WKMediaPlaybackState
	const state = "requestMediaPlaybackStateWithCompletionHandler:"
	t.Cleanup(holdMainLoop())
	var web Web
	var window objc.ID
	t.Cleanup(func() {
		onMain(func() {
			// The test made the view itself, without make's handler and observers, which Close would remove.
			if web.web != 0 {
				ffi.Send(web.web, sel("stopLoading"))
				ffi.Send(web.web, sel("release"))
			}
			ffi.Send(window, sel("close"))
			ffi.Send(window, sel("release"))
		})
	})
	page := func(title string) driver.WebSource {
		tone := base64.StdEncoding.EncodeToString(wav(500 * time.Millisecond))
		return driver.WebSource{HTML: `<title>` + title + `</title><audio autoplay loop src="data:audio/wav;base64,` + tone + `"></audio>`}
	}
	var supported bool
	config := driver.WebConfig{Source: page("first")}
	onMain(func() {
		loadWebKit()
		ffi.Send(objc.ID(Class("NSApplication")), sel("sharedApplication"))
		frame := Rect(0, 0, 200, 100)
		window = ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(Class("NSWindow")), sel("alloc")), sel("initWithContentRect:styleMask:backing:defer:"), frame, uint(1), uint(2), false)
		ffi.SendBool(window, sel("setReleasedWhenClosed:"), false)
		params := ffi.GetID(objc.ID(Class("WKWebViewConfiguration")), sel("new"))
		defer ffi.Send(params, sel("release"))
		ffi.SendUint(params, sel("setMediaTypesRequiringUserActionForPlayback:"), uint(0))
		web = Web{web: ffi.GetIDOfRectID(ffi.GetID(objc.ID(Class("WKWebView")), sel("alloc")), sel("initWithFrame:configuration:"), frame, params), made: true}
		supported = responds(web.web, state)
		if supported {
			ffi.SendID(window, sel("setContentView:"), web.web)
			ffi.Send(window, sel("orderFrontRegardless"))
			web.Configure(&config)
		}
	})
	if !supported {
		t.Skip("WebKit has no media playback state API")
	}
	wantState := func(title string, want int) {
		t.Helper()
		deadline := time.After(10 * time.Second)
		type playback struct {
			title string
			state int
		}
		states := make(chan playback, 1)
		for {
			onMain(func() {
				block := objcblock.New(func(_ objc.Block, state int) {
					states <- playback{title: GoString(ffi.GetID(web.web, sel("title"))), state: state}
				})
				ffi.SendBlock(web.web, sel(state), block)
				ffi.BlockRelease(block)
			})
			select {
			case got := <-states:
				if got.title == title && got.state == want {
					return
				}
			case <-deadline:
				t.Fatalf("WebKit page %q did not reach media state %d", title, want)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	wantState("first", playing)
	config.Muted = true
	onMain(func() { web.Configure(&config) })
	wantState("first", suspended)
	config.Source = page("second")
	onMain(func() { web.Configure(&config) })
	wantState("second", suspended)
	config.Muted = false
	onMain(func() { web.Configure(&config) })
	wantState("second", playing)
}

//go:build js && wasm

package web

import (
	"cmp"
	"strings"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// TestWebPagesCaptureWhatMediaAllows has pages of web views record half a
// second from the microphone and from the camera (resources/webmedia.html):
// a page of another site in one that may capture both, one only the
// microphone and one nothing, and HTML in one that may capture both, whose
// sandbox gives it no origin, which Chrome refuses capture. The browser
// `nsgo test` starts has Chrome's fake devices and answers its prompts
// itself, so the frames alone decide what a page gets. Run in a browser:
// nsgo test -target web.
func TestWebPagesCaptureWhatMediaAllows(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	if !js.Global().Get("navigator").Get("mediaDevices").Truthy() {
		t.Skip("this browser has no navigator.mediaDevices")
	}
	// localhost is another site than the 127.0.0.1 the tests load from, and as secure a context.
	location := js.Global().Get("location")
	if location.Get("hostname").String() != "127.0.0.1" {
		t.Skipf("the tests load from %s, not 127.0.0.1", location.Get("host"))
	}
	other := "http://localhost:" + location.Get("port").String() + "/webmedia.html"
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-webview-media-test")
	setStyle(mount, map[string]string{"width": "400px", "height": "100px"})
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")
	const html = `<!doctype html><html><body><script>
		const ask = (what) => navigator.mediaDevices.getUserMedia(what).then(() => "recorded", (e) => e.name);
		(async () => parent.postMessage({ webmedia: (await ask({ audio: true })) + "," + (await ask({ video: true })) }, "*"))();
	</script></body></html>`
	views := []struct {
		name   string
		source core.WebSource
		media  core.WebMedia
		want   [2]string // what the microphone and the camera give, "" for a recording
	}{
		{"both", core.WebSrc(other), core.WebMicrophone | core.WebCamera, [2]string{"", ""}},
		{"microphone", core.WebSrc(other), core.WebMicrophone, [2]string{"", "NotAllowedError"}},
		{"none", core.WebSrc(other), 0, [2]string{"NotAllowedError", "NotAllowedError"}},
		{"html", core.WebHTML(html, ""), core.WebMicrophone | core.WebCamera, [2]string{"SecurityError", "SecurityError"}},
	}
	heard := map[string]string{}
	got := make(chan struct{}, len(views))
	onMessage := js.FuncOf(func(_ js.Value, args []js.Value) any {
		e := args[0]
		data := e.Get("data")
		if data.Type() != js.TypeObject || data.Get("webmedia").Type() != js.TypeString {
			return nil
		}
		frames := mount.Call("querySelectorAll", "iframe")
		for i := range frames.Length() {
			if i < len(views) && e.Get("source").Equal(frames.Index(i).Get("contentWindow")) {
				heard[views[i].name] = data.Get("webmedia").String()
				got <- struct{}{}
			}
		}
		return nil
	})
	defer onMessage.Release()
	js.Global().Call("addEventListener", "message", onMessage)
	defer js.Global().Call("removeEventListener", "message", onMessage)
	s := open(func(cx *core.Scope) core.Node {
		children := make([]core.Node, len(views))
		for i, v := range views {
			children[i] = core.WebView{Source: v.source, Media: v.media, Style: core.Style{Width: core.Pt(100), Height: core.Pt(100)}}
		}
		return core.View{Style: core.Style{Direction: core.Row}, Children: children}
	}, Options{Mount: "#nsgo-webview-media-test"}, nil)
	defer s.engine.Close()
	for range views {
		select {
		case <-got:
		case <-time.After(15 * time.Second):
			t.Fatalf("the pages answered %q, want all %d", heard, len(views))
		}
	}
	t.Logf("the pages answered %q", heard)
	for _, v := range views {
		answers := strings.Split(heard[v.name], ",")
		if len(answers) != 2 {
			t.Errorf("%s's page answered %q", v.name, heard[v.name])
			continue
		}
		for i, device := range []string{"microphone", "camera"} {
			recorded := answers[i] == "recorded" || (answers[i] != "0" && answers[i] != "" && strings.Trim(answers[i], "0123456789") == "")
			if want := v.want[i]; (want == "" && !recorded) || (want != "" && answers[i] != want) {
				t.Errorf("%s's page got %q from the %s, want %s", v.name, answers[i], device, cmp.Or(want, "a recording"))
			}
		}
	}
}

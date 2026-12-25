//go:build js && wasm

package web

import (
	"slices"
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// One string measured in two languages is measured in each, with the context in that language, and not served from the other's entry (#5223).
func TestTextWidthsAreKeptByLanguage(t *testing.T) {
	ctx := js.Global().Get("Function").New(`
		const log = [];
		let lang = "inherit";
		return {
			log, font: "10px sans-serif",
			get lang() { return lang },
			set lang(v) { lang = String(v) },
			measureText(text) { log.push(text + " " + lang + " " + this.font); return { width: lang === "ja" ? 30 : 31 } },
		};
	`).Invoke()
	w := &textWidths{ctx: ctx}
	font := "normal 400 40px sans-serif"
	ja := w.width(&dom{}, font, "ja", "直角骨")
	zh := w.width(&dom{}, font, "zh-Hans", "直角骨")
	again := w.width(&dom{}, font, "ja", "直角骨")
	page := w.width(&dom{}, font, "", "直角骨")
	if ja != 30 || zh != 31 || again != 30 || page != 31 {
		t.Errorf("widths ja %v, zh-Hans %v, ja again %v, page %v; want 30, 31, 30, 31", ja, zh, again, page)
	}
	log := ctx.Get("log")
	got := make([]string, log.Length())
	for i := range got {
		got[i] = log.Index(i).String()
	}
	want := []string{"直角骨 ja " + font, "直角骨 zh-Hans " + font, "直角骨 inherit " + font}
	if !slices.Equal(got, want) {
		t.Errorf("measured %q, want %q", got, want)
	}

	line, ok := canvasFont(driver.TextStyle{Font: driver.Font{Size: 16, Weight: 400, Language: "ja"}})
	if !ok || line.lang != "ja" {
		t.Errorf("canvasFont gives language %q (ok %v), want ja", line.lang, ok)
	}
}

// Text painted from the DOM into an effect's picture or a capture takes the language of the element showing it, which CSS's font shorthand does not carry (#5223).
func TestPaintedTextTakesItsElementsLanguage(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	host := doc.Call("createElement", "div")
	host.Set("innerHTML", `<span lang="ja">直角骨</span><span lang="zh-Hans">直角骨</span><input lang="ja" value="直">`)
	doc.Get("body").Call("appendChild", host)
	t.Cleanup(func() { host.Call("remove") })
	ctx := js.Global().Get("Function").New(`
		const log = [], stack = [];
		let lang = "inherit";
		const noop = () => {};
		return {
			log, font: "10px sans-serif", globalAlpha: 1,
			get lang() { return lang },
			set lang(v) { lang = String(v) },
			save() { stack.push(lang) },
			restore() { if (stack.length) lang = stack.pop() },
			fillText(text) { log.push(text + " " + lang) },
			beginPath: noop, rect: noop, roundRect: noop, fill: noop, stroke: noop, clip: noop, drawImage: noop,
		};
	`).Invoke()
	p := painter{ctx: ctx}
	p.element(host, 1)
	log := ctx.Get("log")
	got := make([]string, log.Length())
	for i := range got {
		got[i] = log.Index(i).String()
	}
	want := []string{"直角骨 ja", "直角骨 zh-Hans", "直 ja"}
	if !slices.Equal(got, want) {
		t.Errorf("painted %q, want %q", got, want)
	}
}

//go:build js && wasm

package web

import (
	_ "embed"
	"slices"
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

//go:embed testdata/a17.woff2
var signalWOFF2 []byte

//go:embed testdata/a17.ttf
var signalTTF []byte

func TestRegisterFontWOFF2Browser(t *testing.T) {
	var scope *core.Scope
	documentFixture(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.Text{Content: "\ue519\ue51a", Style: core.Style{FontFamily: "NSGo Signal"}}
	})
	documentWait(t, func() bool { return scope != nil })
	g := js.Global()
	doc := g.Get("document")
	fonts := doc.Get("fonts")
	canvas := doc.Call("createElement", "canvas")
	ctx := canvas.Call("getContext", "2d")
	draw := func(family string) string {
		ctx.Call("clearRect", 0, 0, 300, 150)
		ctx.Set("font", `48px "`+family+`"`)
		ctx.Call("fillText", "\ue519\ue51a", 4, 46)
		return canvas.Call("toDataURL").String()
	}
	// Give the browser the original TTF under a separate CSS family so it
	// cannot satisfy a lookup for the WOFF2 family by accident.
	buf := g.Get("Uint8Array").New(len(signalTTF))
	js.CopyBytesToJS(buf, signalTTF)
	ref := g.Get("FontFace").New("SignalReference", buf)
	if _, err := await(ref.Call("load")); err != nil {
		t.Fatal(err)
	}
	fonts.Call("add", ref)
	defer fonts.Call("delete", ref)
	want := draw("SignalReference")
	if draw("NSGo Signal") == want {
		t.Fatal("fixture did not distinguish fallback glyphs")
	}
	var names []string
	var err error
	done := false
	scope.Post(func() {
		names, err = scope.RegisterFont(signalWOFF2)
		done = true
	})
	documentWait(t, func() bool { return done })
	if err != nil || !slices.Equal(names, []string{"NSGo Signal"}) {
		t.Fatalf("RegisterFont = (%v, %v)", names, err)
	}
	var face js.Value
	documentWait(t, func() bool {
		all := g.Get("Array").Call("from", fonts)
		for i := range all.Length() {
			if f := all.Index(i); f.Get("family").String() == names[0] {
				face = f
				return true
			}
		}
		return false
	})
	defer fonts.Call("delete", face)
	if draw(names[0]) != want {
		t.Fatal("WOFF2 and TTF glyph pixels differ")
	}
}

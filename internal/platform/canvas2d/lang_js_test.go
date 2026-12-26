//go:build js && wasm

package canvas2d

import (
	"slices"
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// recordingContext returns a stand-in 2D context that records, at each fillText, strokeText and measureText, the language its text takes, and each language it is given. With withLang it has a lang of its own, which save and restore keep as a browser's does; without, it draws into a canvas element whose lang attribute, as a browser does, it resolves the font against only when the font is set to another than it holds, and save and restore keep that font.
func recordingContext(t *testing.T, withLang bool) js.Value {
	t.Helper()
	return js.Global().Get("Function").New(`withLang`, `
		const log = [], sets = [], fonts = [], stack = [];
		const canvas = {
			attrs: {},
			getAttribute(k) { return k in this.attrs ? this.attrs[k] : null },
			setAttribute(k, v) { sets.push("attr " + v); this.attrs[k] = String(v) },
			removeAttribute(k) { sets.push("remove"); delete this.attrs[k] },
		};
		let lang = "inherit", font = "10px sans-serif", resolved = "";
		const current = () => withLang ? (lang === "inherit" ? "" : lang) : resolved;
		const ctx = {
			canvas, log, sets, fonts, textRendering: "auto",
			get font() { return font },
			set font(v) { fonts.push(v); if (v !== font) { font = v; resolved = canvas.getAttribute("lang") ?? "" } },
			save() { stack.push([lang, font, resolved]) },
			restore() { if (stack.length) [lang, font, resolved] = stack.pop() },
			transform() {},
			fillText(text) { log.push("fill " + text + " " + current() + " " + ctx.font) },
			strokeText(text) { log.push("stroke " + text + " " + current() + " " + ctx.font) },
			measureText(text) { log.push("measure " + text + " " + current() + " " + ctx.font); return { width: 10 } },
		};
		if (withLang) {
			Object.defineProperty(ctx, "lang", { get() { return lang }, set(v) { sets.push("lang " + v); lang = String(v) } });
		}
		return ctx;
	`).Invoke(withLang)
}

func jsStrings(v js.Value) []string {
	out := make([]string, v.Length())
	for i := range out {
		out[i] = v.Index(i).String()
	}
	return out
}

func recordTextOp(d *driver.Drawing, kind driver.DrawKind, text, language string, precise bool) {
	if precise {
		d.SetTextRendering(driver.TextRenderingGeometricPrecision)
	} else {
		d.SetTextRendering(driver.TextRenderingAuto)
	}
	f := driver.Font{Size: 40, Language: language}
	if kind == driver.DrawStrokeText {
		d.StrokeText(text, 0, 0, f)
	} else {
		d.FillText(text, 0, 0, f)
	}
}

func TestTextTakesItsFontsLanguage(t *testing.T) {
	for _, tc := range []struct {
		name     string
		withLang bool
		// sets is what the context or its canvas is given: the language once per change, nothing for text in the page's language.
		sets []string
		// resets is how many times another font goes first so the browser resolves the font again against the canvas's new attribute.
		resets int
	}{
		{"context lang", true, []string{"lang ja", "lang zh-Hans", "lang inherit", "lang ja"}, 0},
		{"canvas attribute", false, []string{"attr ja", "attr zh-Hans", "remove", "attr ja"}, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := recordingContext(t, tc.withLang)
			d := driver.NewDrawing(nil)
			recordTextOp(d, driver.DrawFillText, "骨", "", false)
			recordTextOp(d, driver.DrawFillText, "直角骨", "ja", true)
			recordTextOp(d, driver.DrawStrokeText, "直角骨", "ja", false)
			recordTextOp(d, driver.DrawFillText, "直角骨", "zh-Hans", true)
			recordTextOp(d, driver.DrawFillText, "骨", "", false)
			recordTextOp(d, driver.DrawFillText, "骨", "ja", false)
			p := NewPlayer(ctx, 1, 100)
			p.Drawing = d
			p.Font = func(driver.Font) string { return "40px sans-serif" }
			ops := d.Ops
			for i := range ops {
				p.Play(&ops[i])
			}
			want := []string{
				"fill 骨  40px sans-serif",
				"measure 直角骨 ja 40px sans-serif",
				"fill 直角骨 ja 40px sans-serif",
				"stroke 直角骨 ja 40px sans-serif",
				"measure 直角骨 zh-Hans 40px sans-serif",
				"fill 直角骨 zh-Hans 40px sans-serif",
				"fill 骨  40px sans-serif",
				"fill 骨 ja 40px sans-serif",
			}
			if got := jsStrings(ctx.Get("log")); !slices.Equal(got, want) {
				t.Errorf("drawn and measured as\n%q\nwant\n%q", got, want)
			}
			if got := jsStrings(ctx.Get("sets")); !slices.Equal(got, tc.sets) {
				t.Errorf("given %q, want %q", got, tc.sets)
			}
			fonts := jsStrings(ctx.Get("fonts"))
			resets := 0
			for i, f := range fonts {
				if f != "40px sans-serif" {
					resets++
					if i+1 == len(fonts) || fonts[i+1] != "40px sans-serif" {
						t.Errorf("fonts set %q: %q is not followed by the text's font", fonts, f)
					}
				}
			}
			if resets != tc.resets || len(fonts) != len(ops)+tc.resets {
				t.Errorf("fonts set %q, want the text's font once per op and %d other fonts before it", fonts, tc.resets)
			}
		})
	}
}

// A restore brings back the context's lang, so the next text in the language it held before sets it again; a canvas's attribute outlives a restore, but the font it brings back was resolved against the attribute's earlier value, so the next text resolves its font again.
func TestTextLanguageAfterRestore(t *testing.T) {
	for _, tc := range []struct {
		name     string
		withLang bool
		sets     []string
	}{
		{"context lang", true, []string{"lang ja", "lang ja"}},
		{"canvas attribute", false, []string{"attr ja"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := recordingContext(t, tc.withLang)
			d := driver.NewDrawing(nil)
			recordTextOp(d, driver.DrawFillText, "直", "", false)
			d.Save()
			recordTextOp(d, driver.DrawFillText, "直", "ja", false)
			d.Restore()
			recordTextOp(d, driver.DrawFillText, "直", "ja", false)
			p := NewPlayer(ctx, 1, 100)
			p.Drawing = d
			p.Font = func(driver.Font) string { return "40px sans-serif" }
			ops := d.Ops
			for i := range ops {
				p.Play(&ops[i])
			}
			want := []string{"fill 直  40px sans-serif", "fill 直 ja 40px sans-serif", "fill 直 ja 40px sans-serif"}
			if got := jsStrings(ctx.Get("log")); !slices.Equal(got, want) {
				t.Errorf("drawn as %q, want %q", got, want)
			}
			if got := jsStrings(ctx.Get("sets")); !slices.Equal(got, tc.sets) {
				t.Errorf("given %q, want %q", got, tc.sets)
			}
		})
	}
}

// Done gives the canvas back the lang attribute it had before the play, so the elements it holds for assistive technology do not take the language of the text drawn last; the context's own lang is part of its state, which the play's restores already bring back (#5223).
func TestDoneGivesTheCanvasItsLanguageBack(t *testing.T) {
	for _, tc := range []struct {
		name     string
		withLang bool
		before   js.Value // the canvas's lang attribute before the play
		sets     []string
	}{
		{"context lang", true, js.Null(), []string{"lang ja"}},
		{"canvas without lang", false, js.Null(), []string{"attr ja", "remove"}},
		{"canvas with lang", false, js.ValueOf("en"), []string{"attr ja", "attr en"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := recordingContext(t, tc.withLang)
			attrs := ctx.Get("canvas").Get("attrs")
			if !tc.before.IsNull() {
				attrs.Set("lang", tc.before)
			}
			d := driver.NewDrawing(nil)
			recordTextOp(d, driver.DrawFillText, "直", "ja", false)
			p := NewPlayer(ctx, 1, 100)
			p.Drawing = d
			p.Font = func(driver.Font) string { return "40px sans-serif" }
			p.Play(&d.Ops[0])
			p.Done()
			if got := jsStrings(ctx.Get("sets")); !slices.Equal(got, tc.sets) {
				t.Errorf("given %q, want %q", got, tc.sets)
			}
			got := ctx.Get("canvas").Call("getAttribute", "lang")
			if !got.Equal(tc.before) {
				t.Errorf("canvas lang %v after the play, want %v", got, tc.before)
			}
			// The font the context holds was resolved against "ja": text in the canvas's own language after Done is drawn in that language, not in it.
			own := ""
			if !tc.before.IsNull() {
				own = tc.before.String()
			}
			recordTextOp(d, driver.DrawFillText, "直", own, false)
			p.Play(&d.Ops[len(d.Ops)-1])
			log := jsStrings(ctx.Get("log"))
			if want := "fill 直 " + own + " 40px sans-serif"; log[len(log)-1] != want {
				t.Errorf("drawn after Done as %q, want %q", log[len(log)-1], want)
			}
		})
	}
}

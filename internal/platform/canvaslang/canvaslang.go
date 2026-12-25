//go:build js && wasm

// Package canvaslang gives the text of a canvas's 2D context a language: canvas2d's player sets it for the text it draws, the web's text measurement for the text it measures, and the web's painter of effect pictures and captures for the DOM text it paints. It is a package of its own, below both, so the web links it without canvas2d, which links only for an app that draws on a canvas (docs/architecture/layers.md, What an app links).
package canvaslang

import "syscall/js"

// How a context's text takes a language.
const (
	langUndetected = iota
	langContext    // CanvasRenderingContext2D.lang
	langAttribute  // the lang attribute of the <canvas> the context draws into
	langNone       // a worker's OffscreenCanvas without lang, or a mini program's canvas
)

// Lang gives the text a 2D context draws and measures a language, the BCP 47 tag of driver.Font.Language that picks the glyph forms of characters several languages share, such as Han (#5223). It sets the context's lang where the browser has it, and otherwise the lang attribute of the <canvas> the context draws into, against which browsers resolve its font; a worker's OffscreenCanvas has no element, so there only the context's lang applies. It remembers what it last set, so text of one language touches neither the context nor the page again. The zero Lang is ready for a new context.
type Lang struct {
	way int
	// lang is the language the context or its canvas holds, "" for the page's own; known is false until it is read, and after a restore, which may bring back the context's earlier one.
	lang  string
	known bool
	// touched is whether Set changed the canvas's attribute, and refont whether a restore since may have brought back a font the browser resolved against the attribute's earlier value.
	touched, refont bool
	// first is the canvas's attribute as Set first read it, and had whether it had one, which Done puts back.
	first string
	had   bool
}

// Set gives ctx's text language, "" for the page's own, and reports whether it changed what the context or its canvas held.
func (l *Lang) Set(ctx js.Value, language string) bool {
	if l.way == langUndetected {
		l.way = langNone
		if ctx.Get("lang").Type() == js.TypeString {
			l.way = langContext
		} else if c := ctx.Get("canvas"); c.Truthy() && c.Get("setAttribute").Type() == js.TypeFunction {
			l.way = langAttribute
		}
	}
	switch l.way {
	case langContext:
		if !l.known {
			l.lang, l.known = ctx.Get("lang").String(), true
			if l.lang == "inherit" {
				l.lang = ""
			}
		}
		if l.lang == language {
			return false
		}
		if language == "" {
			ctx.Set("lang", "inherit")
		} else {
			ctx.Set("lang", language)
		}
	case langAttribute:
		c := ctx.Get("canvas")
		if !l.known {
			l.lang, l.known = "", true
			a := c.Call("getAttribute", "lang")
			l.had = a.Type() == js.TypeString
			if l.had {
				l.lang = a.String()
			}
			l.first = l.lang
		}
		if l.lang == language {
			return false
		}
		if language == "" {
			c.Call("removeAttribute", "lang")
		} else {
			c.Call("setAttribute", "lang", language)
		}
	default:
		return false
	}
	l.lang = language
	l.touched = l.way == langAttribute
	return true
}

// Font sets ctx's font after Set, given what Set reported. A browser resolves a font against its canvas's lang attribute only as the font is set, and skips setting the font it already holds, so after the attribute changed, or a restore brought back a font set before it did, another font goes first.
func (l *Lang) Font(ctx js.Value, font string, changed bool) {
	if (changed || l.refont) && l.way == langAttribute {
		l.refont = false
		other := "10px sans-serif"
		if font == other {
			other = "10px serif"
		}
		ctx.Set("font", other)
	}
	ctx.Set("font", font)
}

// Restored tells l that ctx.restore ran: the context's lang is part of the state it brings back, its canvas's attribute is not, though the font it brings back may have been resolved against another value of it.
func (l *Lang) Restored() {
	switch l.way {
	case langContext:
		l.known = false
	case langAttribute:
		l.refont = l.refont || l.touched
	}
}

// Done ends a pass of text: it gives ctx's canvas back the lang attribute Set first read, so the canvas and the elements it holds for assistive technology take the language they inherit again rather than that of the text drawn last. The fonts the browser resolved as they were set keep the attribute's value then; the next font set resolves again.
func (l *Lang) Done(ctx js.Value) {
	if l.way != langAttribute || !l.touched {
		return
	}
	c := ctx.Get("canvas")
	if l.had {
		c.Call("setAttribute", "lang", l.first)
	} else {
		c.Call("removeAttribute", "lang")
	}
	l.lang, l.known, l.touched, l.refont = l.first, true, false, true
}

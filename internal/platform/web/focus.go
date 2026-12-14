//go:build js && wasm

package web

import (
	"slices"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Keyboard focus for pressable views, as NSH's web runtime keeps it:
// they and Focusable views are Tab stops unless disabled, hidden or
// NoFocus, their focus state follows the keyboard focus, and a click never
// moves the focus; whether the focus shows is the core's, by the input
// modality the surface reports (Engine.InputModality). The views under the
// newest modal are inert, and the focus one took comes back when it
// closes.

// covered is what a modal made inert, and what had the focus before it.
type covered struct {
	modal *view
	inert []js.Value
	focus js.Value
}

func (s *surface) listenFocus(ls *listeners) {
	ls.on(s.host, "focusin", func(e js.Value) {
		s.keyMatcher.Reset()
		if v := s.viewOf(e.Get("target")); v != nil && v.kind != driver.KindInput {
			v.focused = true
			s.send(v, driver.Event{Kind: driver.EventFocus})
		}
	})
	ls.on(s.host, "focusout", func(e js.Value) {
		s.keyMatcher.Reset()
		if v := s.viewOf(e.Get("target")); v != nil && v.focused {
			v.focused = false
			s.send(v, driver.Event{Kind: driver.EventBlur})
		}
	})
	// A click presses without focusing, as in native apps.
	ls.on(s.host, "mousedown", func(e js.Value) {
		if s.documentLink(e.Get("target")) != nil && browserLinkClick(e) {
			return
		}
		if v := s.target(e.Get("target")); v != nil && v.kind != driver.KindInput && v.pressable() {
			e.Call("preventDefault")
		}
	})
	ls.on(s.host, "keydown", s.tabFocusScope)
}

// tabFocusScope confines Tab and Shift+Tab to the innermost enclosing
// FocusScope view when focus is inside one (within the topmost modal, if any),
// leaving Tab outside every FocusScope to the browser.
func (s *surface) tabFocusScope(e js.Value) {
	if e.Get("key").String() != "Tab" || e.Get("defaultPrevented").Bool() || e.Get("isComposing").Bool() ||
		e.Get("ctrlKey").Bool() || e.Get("altKey").Bool() || e.Get("metaKey").Bool() || len(s.alerts) > 0 {
		return
	}
	active := s.doc.Get("activeElement")
	if !active.Truthy() {
		return
	}
	cur := s.fieldOf(active)
	if cur == nil {
		cur = s.viewOf(active)
	}
	if cur == nil {
		return
	}
	var modal *view
	if n := len(s.covers); n > 0 {
		modal = s.covers[n-1].modal
	}
	var scope *view
	ancestorDisabled := false
	inModal := modal == nil
	for el := cur.el; el.Truthy(); el = el.Get("parentElement") {
		if el.Get("inert").Bool() {
			return
		}
		if v := s.viewOf(el); v != nil {
			if v.viewStyle().Hidden {
				return
			}
			p := v.viewProps()
			if scope != nil && p.Disabled {
				ancestorDisabled = true
			}
			if scope == nil && p.FocusScope {
				scope = v
			}
			if modal != nil && (v == modal || p.Topmost) {
				inModal = true
				break
			}
		}
		if el.Equal(s.host) {
			break
		}
	}
	if !inModal || scope == nil {
		return
	}
	var stops []js.Value
	var collect func(el js.Value, disabled bool)
	collect = func(el js.Value, disabled bool) {
		if !el.Truthy() || el.Get("inert").Bool() {
			return
		}
		dis := disabled
		if v := s.viewOf(el); v != nil && v.el.Equal(el) {
			if v.viewStyle().Hidden || (v != scope && v.kind == driver.KindModal) {
				return
			}
			p := v.viewProps()
			dis = dis || p.Disabled
			if !dis {
				if v.kind == driver.KindInput {
					if v.inner.Truthy() && (v.input == nil || v.input.config == nil || (!v.input.config.Disabled && !v.input.config.Readonly)) {
						stops = append(stops, v.inner)
					}
				} else if !p.ElementsHidden && (p.FocusStop(v.events) || (v.events.Has(driver.EventAccessibilityAction) && v.hasKeyAction())) {
					stops = append(stops, v.el)
				}
			}
		}
		for child := el.Get("firstElementChild"); child.Truthy(); child = child.Get("nextElementSibling") {
			collect(child, dis)
		}
	}
	collect(scope.el, ancestorDisabled)
	e.Call("preventDefault")
	if len(stops) == 0 {
		return
	}
	back := e.Get("shiftKey").Bool()
	next := 0
	if back {
		next = len(stops) - 1
	}
	if i := slices.IndexFunc(stops, func(el js.Value) bool { return el.Equal(active) }); i >= 0 {
		if back {
			next = (i + len(stops) - 1) % len(stops)
		} else {
			next = (i + 1) % len(stops)
		}
	}
	stops[next].Call("focus")
}

// cover makes what modal v covers inert, remembering the focus.
func (s *surface) cover(v *view) {
	c := covered{modal: v, focus: s.doc.Get("activeElement")}
	for el := v.outer(); el.Truthy() && !el.Equal(s.host); el = el.Get("parentElement") {
		for sib := el.Get("previousElementSibling"); sib.Truthy(); sib = sib.Get("previousElementSibling") {
			if !sib.Get("inert").Bool() {
				sib.Set("inert", true)
				c.inert = append(c.inert, sib)
			}
		}
	}
	s.covers = append(s.covers, c)
}

// uncover gives back what modal v covered once it is gone, and the focus
// when it fell to the page.
func (s *surface) uncover(v *view) {
	i := slices.IndexFunc(s.covers, func(c covered) bool { return c.modal == v })
	if i < 0 {
		return
	}
	c := s.covers[i]
	s.covers = slices.Delete(s.covers, i, i+1)
	for _, el := range c.inert {
		el.Set("inert", false)
	}
	active := s.doc.Get("activeElement")
	fell := !active.Truthy() || active.Equal(s.doc.Get("body")) || !active.Get("isConnected").Bool()
	if fell && c.focus.Truthy() && c.focus.Get("isConnected").Bool() {
		c.focus.Call("focus", map[string]any{"preventScroll": true})
	}
}

//go:build js && wasm

package web

import (
	"maps"
	"slices"
	"strings"
	"syscall/js"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/scrollbar"
)

// apple reports whether "mod" is Command here.
var apple = func() bool {
	nav := js.Global().Get("navigator")
	platform := nav.Get("platform")
	if d := nav.Get("userAgentData"); d.Truthy() && d.Get("platform").Truthy() {
		platform = d.Get("platform")
	}
	p := platform.String()
	return strings.Contains(p, "Mac") || strings.Contains(p, "iPhone") ||
		strings.Contains(p, "iPad") || strings.Contains(p, "macOS")
}()

// setKeymap takes the keymap's bindings, whether the app asked for every key or mouse button held and the field that takes typed text (MountItem.HeldKeys, HeldMouseButtons, Field).
func (s *surface) setKeymap(keys []driver.KeyBinding, held, heldMouse bool, typing driver.NodeID) {
	started := held && !s.heldKeys
	s.keys, s.heldKeys, s.heldMouse, s.typing = keys, held, heldMouse, typing
	s.keyMatcher.SetKeymap(keys)
	if started {
		s.readKeyboardLayout()
	}
}

func (s *surface) readKeyboardLayout() {
	if !s.heldKeys {
		return
	}
	keyboard := js.Global().Get("navigator").Get("keyboard")
	if !keyboard.Truthy() || keyboard.Get("getLayoutMap").Type() != js.TypeFunction {
		return
	}
	promise := keyboard.Call("getLayoutMap")
	go func() {
		layout, err := await(promise)
		if err != nil || !layout.Truthy() {
			return
		}
		names := map[string]string{}
		each := js.FuncOf(func(_ js.Value, args []js.Value) any {
			if len(args) >= 2 {
				name := strings.ToLower(args[0].String())
				if name == " " {
					name = "space"
				}
				names[args[1].String()] = name
			}
			return nil
		})
		layout.Call("forEach", each)
		each.Release()
		s.keyCodeNames = names
		if !s.closed && s.engine != nil {
			s.updateEnv()
		}
	}()
}

// focusKeyUse returns the keys the focused element uses itself, which the keymap's bindings that yield them leave it (driver.FindKey): a field's, a select's or an editable element's editing keys, a pressable view's Return and Space, a slider's or a tab bar's arrows.
func (s *surface) focusKeyUse() driver.KeyUse {
	el := s.doc.Get("activeElement")
	if editing(el) {
		return driver.KeyUseText
	}
	v := s.viewOf(el)
	if v == nil {
		return 0
	}
	return driver.FocusKeyUse(v.kind, v.viewProps().Role, v.pressable())
}

// keyName returns the normalized name of e's key without modifiers, or a modifier alone's, which modifier says. With Option or AltGr held the browser says what they type rather than what the layout does, so the key has its position's name.
func (s *surface) keyName(e js.Value) (name string, modifier bool) {
	key, code := e.Get("key").String(), e.Get("code").String()
	positional := apple && e.Get("altKey").Bool() || altGraph(e)
	if !positional {
		s.keyLayout.Saw(key)
	}
	return driver.DOMKeyEventName(key, code, positional)
}

// heldKey is a key down that focusKeyDown reported: the view it went down on, or 0 for none, and the name its up reports again.
type heldKey struct {
	id         driver.NodeID
	name, code string
}

// keyCode returns the physical key of e, which pairs a key's up with its down: its code, or its key where the browser gives no code.
func keyCode(e js.Value) string {
	if code := e.Get("code").String(); code != "" {
		return code
	}
	return e.Get("key").String()
}

// keyModifiers returns the modifier keys e says are held.
func keyModifiers(e js.Value) driver.Modifiers {
	return driver.Modifiers{
		Control:  e.Get("ctrlKey").Bool(),
		Alt:      e.Get("altKey").Bool(),
		Shift:    e.Get("shiftKey").Bool(),
		Platform: e.Get("metaKey").Bool(),
		AltGraph: altGraph(e),
	}
}

// altGraph reports whether e's key types from the layout's AltGr level, so
// the Control and Alt it holds type text rather than make a shortcut.
func altGraph(e js.Value) bool {
	get := e.Get("getModifierState")
	return get.Type() == js.TypeFunction && e.Call("getModifierState", "AltGraph").Bool()
}

// composingKey reports whether e's key belongs to an input method: it composes, or it took the key, which keyCode 229 says. Safari's Return that commits a composition has only the latter, as it goes down once the composition ended.
func composingKey(e js.Value) bool {
	code := e.Get("keyCode")
	return e.Get("isComposing").Truthy() || code.Type() == js.TypeNumber && code.Int() == 229
}

// focusOnTyping gives the focus to the field that takes typed text (driver.MountItem.Field) as key press e starts some while nothing has it. The browser then types the key there.
func (s *surface) focusOnTyping(e js.Value) {
	v := s.view(s.typing)
	if v == nil || v.kind != driver.KindInput || len(s.alerts) > 0 || e.Get("defaultPrevented").Bool() || e.Get("repeat").Bool() || composingKey(e) {
		return
	}
	if el := s.doc.Get("activeElement"); el.Truthy() && !el.Equal(s.doc.Get("body")) && !el.Equal(s.doc.Get("documentElement")) && !el.Equal(s.host) {
		return
	}
	if name, _ := s.keyName(e); driver.KeyTypes(name, e.Get("code").String(), keyModifiers(e), apple) {
		v.inner.Call("focus")
	}
}

// fieldOf returns the input view whose field el is, or nil.
func (s *surface) fieldOf(el js.Value) *view {
	if !el.Truthy() {
		return nil
	}
	if v := s.viewOf(el.Get("parentElement")); v != nil && v.kind == driver.KindInput && v.inner.Equal(el) {
		return v
	}
	return nil
}

// focusKeyDown offers a key going down to the focused view that hears keys (View.OnKeyDown), before the keymap and the view's own keys, and reports whether it consumed the key, which then goes no further in the page. A modifier alone is reported but never consumed, as no binding takes one. Where no such view has the focus and the app asked for every key held (MountItem.HeldKeys), it reports the down with ID 0 and consumes nothing. Either way it records the physical key with the view and the name, which focusKeyUp reports when the key comes up, also for a down the browser calls a repeat, as a key held before the page heard it. It leaves out keys typed while a text input has the focus or an input method composes.
func (s *surface) focusKeyDown(e js.Value) bool {
	el := s.doc.Get("activeElement")
	v := s.viewOf(el)
	field := s.passingField(e, el)
	if field != nil {
		v = field
	} else if composingKey(e) || editing(el) || v != nil && v.kind == driver.KindInput {
		return false
	}
	hears := v != nil && v.events.Has(driver.EventKeyDown) || field != nil
	if !hears && !s.heldKeys {
		return false
	}
	name, modifier := s.keyName(e)
	if name == "" {
		return false
	}
	var id driver.NodeID
	if hears {
		id = v.id
	}
	mods, repeat, physical := keyModifiers(e), e.Get("repeat").Bool(), e.Get("code").String()
	code := keyCode(e)
	if physical == "Unidentified" {
		physical = ""
	}
	composing := composingKey(e)
	if held, ok := s.keysHeld[code]; !ok || !repeat {
		if ok {
			// A key that goes down again without repeating lost its up, which is reported first.
			s.engine.Dispatch(driver.Event{Kind: driver.EventKeyUp, ID: held.id, Text: held.name, KeyCode: held.code, Modifiers: mods, Composing: composing})
		}
		if s.keysHeld == nil {
			s.keysHeld = map[string]heldKey{}
		}
		s.keysHeld[code] = heldKey{id: id, name: name, code: physical}
	}
	ev := driver.Event{Kind: driver.EventKeyDown, ID: id, Text: name, KeyCode: physical, Modifiers: mods, Repeat: repeat, Composing: composing}
	if !hears {
		// No view can consume it, so it goes without the engine's answer, as a binding's press does: with neither an ID nor a Count.
		s.engine.Dispatch(ev)
		return false
	}
	// The browser normally needs the handler's answer in this callback.
	// If the engine needs IndexedDB, it cannot answer until we return
	// to the event loop. In that case give the focused view the key.
	var waiting <-chan struct{}
	if s.indexedStorage != nil {
		waiting = s.indexedStorage.waiting()
	}
	// Likewise the engine may be waiting on a GPU frame's fence, which only the event loop completes.
	if gpus.Load() != nil {
		defer s.holdGPUWaits()()
	}
	select {
	case consumed := <-s.engine.DispatchKeyDownAsync(ev):
		if !consumed {
			return false
		}
	case <-waiting:
	}
	if modifier {
		return false
	}
	e.Call("preventDefault")
	e.Call("stopPropagation")
	return true
}

// passingField returns the view of text field el, the focused element, when the key going down with e passes on from it (driver.InputPassesKey) and a view around it hears keys, or nil. That view hears it before the field and the browser's Tab do.
func (s *surface) passingField(e, el js.Value) *view {
	v := s.fieldOf(el)
	if v == nil || v.input == nil || v.input.config == nil {
		return nil
	}
	name, _ := s.keyName(e)
	if !driver.InputPassesKey(name, keyModifiers(e), v.input.config.Multiline, composingKey(e)) {
		return nil
	}
	for n := v.el.Get("parentElement"); n.Truthy(); n = n.Get("parentElement") {
		if p := s.viewOf(n); p != nil && p.events.Has(driver.EventKeyDown) {
			return v
		}
	}
	return nil
}

// focusKeyUp reports a key coming up whose down focusKeyDown recorded, to the view it went down on wherever the focus has gone since, with the name its down reported. Downs and ups pair by the physical key, as Shift changes the character: "!" may go down and "1" come up. On a Mac, Meta coming up also reports every key other than a modifier still held, as the browser there sends no up for such a key that comes up while Command is held, while it still sends the up of Shift, Control, Option and the other Command.
func (s *surface) focusKeyUp(e js.Value) {
	mods, code := keyModifiers(e), keyCode(e)
	if held, ok := s.keysHeld[code]; ok {
		delete(s.keysHeld, code)
		s.engine.Dispatch(driver.Event{Kind: driver.EventKeyUp, ID: held.id, Text: held.name, KeyCode: held.code, Modifiers: mods, Composing: composingKey(e)})
	}
	switch e.Get("key").String() {
	case "Meta", "OS":
		if apple {
			s.releaseKeys(mods, false)
		}
	}
}

// releaseKeys reports the keys focusKeyDown recorded coming up, with mods held, and forgets them, as when the page loses the focus and hears no more ups. With modifiers false it leaves the modifier keys recorded, whose own ups the page still hears.
func (s *surface) releaseKeys(mods driver.Modifiers, modifiers bool) {
	if modifiers {
		s.keyMatcher.Reset()
	}
	for _, code := range slices.Sorted(maps.Keys(s.keysHeld)) {
		held := s.keysHeld[code]
		if !modifiers && modifierName(held.name) {
			continue
		}
		delete(s.keysHeld, code)
		s.engine.Dispatch(driver.Event{Kind: driver.EventKeyUp, ID: held.id, Text: held.name, KeyCode: held.code, Modifiers: mods})
	}
}

// modifierName reports whether name is the one focusKeyDown gives a modifier key.
func modifierName(name string) bool {
	switch name {
	case "shift", "ctrl", "alt", "meta":
		return true
	}
	return false
}

// shortcut consumes a key press that a binding of the keymap names,
// with "mod" or with the literal modifier, and reports it, as
// driver.FindKey decides for the focused element and a held key.
func (s *surface) shortcut(e js.Value) {
	if composingKey(e) {
		s.keyMatcher.Reset()
		return
	}
	if len(s.keys) == 0 || len(s.alerts) > 0 {
		return
	}
	name, modifier := s.keyName(e)
	if name == "" || modifier {
		return
	}
	names := s.keyLayout.ShortcutNames(name, e.Get("code").String(), keyModifiers(e), apple)
	id, consumed := s.keyMatcher.Match(names, s.focusKeyUse(), e.Get("repeat").Bool(), time.Now())
	if !consumed {
		return
	}
	e.Call("preventDefault")
	e.Call("stopPropagation")
	if id != 0 {
		s.engine.Dispatch(driver.Event{Kind: driver.EventKey, Count: id})
	}
}

// notifyKeyScroll reports a browser-handled scroll key to core after the
// browser moves, so an own List follows End while its rows measure and relative
// keys release pending edge pins.
func (s *surface) notifyKeyScroll(e js.Value) {
	if e.Get("defaultPrevented").Bool() || composingKey(e) {
		return
	}
	el := s.doc.Get("activeElement")
	if editing(el) {
		return
	}
	mods := keyModifiers(e)
	_, m, ok := scrollbar.WebKeyMove(e.Get("key").String(), mods.Shift, mods.Control, mods.Alt, mods.Platform)
	if !ok {
		return
	}
	var target *view
	for cur := el; cur.Truthy(); cur = cur.Get("parentElement") {
		if v := s.viewOf(cur); v != nil && v.kind == driver.KindScroll && v.sc != nil && !v.sc.config.Behavior.NoScroll {
			target = v
			break
		}
	}
	if target == nil {
		return
	}
	s.engine.Dispatch(driver.Event{
		Kind:     driver.EventKeyScroll,
		ID:       target.id,
		Index:    m.Kind,
		Value:    m.Delta,
		Finished: true,
	})
}

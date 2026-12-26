//go:build js && wasm

package web

import (
	"slices"
	"strings"
	"syscall/js"
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/webstyle"
)

// Text selection is the browser's own. A text with SelectableOn is user-select text and one with SelectableOff none; SelectableAuto keeps the page's default, which selects text outside pressable views, views with gestures and views that follow raw touches. A selection area is user-select text throughout, so the browser's selection, handles and long presses included, runs across its texts. Cmd or Ctrl+A selects the area or text the selection is in, Escape clears it, and ::selection takes each text's SelectionColor.

// selectionCSS styles the highlight of texts with a selection color.
const selectionCSS = `.nsgo-selection::selection, .nsgo-selection *::selection {
	background: var(--nsgo-selection);
}`

// setSelection applies a view's selection props.
func (s *surface) setSelection(v *view, p *driver.ViewProps) {
	if v.kind == driver.KindText {
		select_ := map[driver.Selectable]string{driver.SelectableOn: "text", driver.SelectableOff: "none"}[p.Selectable]
		v.textCSS.set1("user-select", select_)
		v.textCSS.set1("-webkit-user-select", select_)
		v.selectable = p.Selectable
		if p.ContinuesText {
			setAttr(v.inner, "data-continues", "true")
		} else {
			setAttr(v.inner, "data-continues", "")
		}
		if p.SelectionColor != v.selColor {
			v.selColor = p.SelectionColor
			s.selectionStyle()
			if p.SelectionColor == 0 {
				v.inner.Get("classList").Call("remove", "nsgo-selection")
			} else {
				v.inner.Get("classList").Call("add", "nsgo-selection")
				v.textCSS.set1("--nsgo-selection", webstyle.Color(p.SelectionColor.SelectionHighlight(driver.HighlightTint)))
			}
		}
	}
	if p.SelectionArea != v.area || p.TouchResponder != v.touchResponder {
		v.area, v.touchResponder = p.SelectionArea, p.TouchResponder
		s.setFeel(v)
	}
}

// touchResponderAt returns the nearest view around el that claims its
// presses as the touch responder.
func (s *surface) touchResponderAt(el js.Value) *view {
	for ; el.Truthy() && !el.Equal(s.host); el = el.Get("parentElement") {
		if v := s.viewOf(el); v != nil && v.touchResponder {
			return v
		}
	}
	return nil
}

// selectStart keeps a selection from starting in or from a view that claims
// touches as the touch responder, such as a custom scroll bar over a
// selection area.
func (s *surface) selectStart(e js.Value) {
	if s.touchResponderAt(e.Get("target")) != nil {
		e.Call("preventDefault")
	}
}

// selectionStyle adds selectionCSS to the page once.
func (s *surface) selectionStyle() {
	if s.selectionCSS {
		return
	}
	s.selectionCSS = true
	pageStyle(s.doc, "nsgo-selection", selectionCSS)
}

// clearSelection clears any active selectable-text highlight inside the surface.
func (s *surface) clearSelection() {
	if editing(s.doc.Get("activeElement")) {
		return
	}
	sel := js.Global().Call("getSelection")
	if !sel.Truthy() || sel.Get("rangeCount").Int() == 0 {
		return
	}
	node := sel.Get("anchorNode")
	if !node.Truthy() || !s.host.Call("contains", node).Bool() {
		return
	}
	sel.Call("removeAllRanges")
	s.selectionChanged()
}

// selectKey selects the whole area or text the selection is in on Cmd or
// Ctrl+A, rather than the page, and clears the selection on Escape. It
// reports whether it took the key.
func (s *surface) selectKey(e js.Value) bool {
	if composingKey(e) || editing(s.doc.Get("activeElement")) {
		return false
	}
	sel := js.Global().Call("getSelection")
	if !sel.Truthy() || sel.Get("rangeCount").Int() == 0 {
		return false
	}
	node := sel.Get("anchorNode")
	if !node.Truthy() || !s.host.Call("contains", node).Bool() {
		return false
	}
	key := e.Get("key").String()
	switch {
	case key == "Escape" && !sel.Get("isCollapsed").Bool():
		sel.Call("removeAllRanges")
	case (key == "a" || key == "A") && (e.Get("metaKey").Bool() || e.Get("ctrlKey").Bool()) && !e.Get("altKey").Bool():
		scope := s.selectionScope(node)
		if !scope.Truthy() {
			return false
		}
		sel.Call("selectAllChildren", scope)
	default:
		return false
	}
	e.Call("preventDefault")
	return true
}

// selectionChanged reports the selection's text, per-text ranges and extent to the area it is in when any changed, and to the area it left that it has none.
func (s *surface) selectionChanged() {
	var area *view
	var box driver.Bounds
	var text string
	var ranges []driver.SelectedRange
	var focus driver.SelectedCaret
	if sel := js.Global().Call("getSelection"); sel.Truthy() && sel.Get("rangeCount").Int() > 0 && !sel.Get("isCollapsed").Bool() {
		r := sel.Call("getRangeAt", 0)
		el := r.Get("commonAncestorContainer")
		if el.Get("nodeType").Int() != 1 {
			el = el.Get("parentElement")
		}
		for ; el.Truthy() && !el.Equal(s.host); el = el.Get("parentElement") {
			if v := s.viewOf(el); v != nil && v.area {
				area = v
			}
		}
		if area != nil && area.events.Has(driver.EventSelectionChange) {
			from, to := area.el.Call("getBoundingClientRect"), r.Call("getBoundingClientRect")
			box = driver.Bounds{
				Origin: driver.Point{X: driver.Points(to.Get("left").Float() - from.Get("left").Float()), Y: driver.Points(to.Get("top").Float() - from.Get("top").Float())},
				Size:   driver.Size{Width: driver.Points(to.Get("width").Float()), Height: driver.Points(to.Get("height").Float())},
			}
			text, _, _ = s.rangeText(r)
			ranges = s.selectionRanges(area, r)
			focus = s.selectionFocus(area, sel, r)
		}
	}
	if s.selectedArea != nil && s.selectedArea != area {
		if s.selectedArea.events.Has(driver.EventSelectionChange) {
			s.send(s.selectedArea, driver.Event{Kind: driver.EventSelectionChange})
		}
		s.selectedBox, s.selectedText, s.selectedRanges, s.selectedFocus = driver.Bounds{}, "", nil, driver.SelectedCaret{}
	}
	s.selectedArea = area
	if area != nil && area.events.Has(driver.EventSelectionChange) && (box != s.selectedBox || text != s.selectedText || focus != s.selectedFocus || !slices.Equal(ranges, s.selectedRanges)) {
		s.selectedBox, s.selectedText, s.selectedRanges, s.selectedFocus = box, text, ranges, focus
		s.send(area, driver.Event{Kind: driver.EventSelectionChange, Point: box.Origin, Size: box.Size, Text: text, Ranges: ranges, SelectionFocus: focus})
	}
}

func (s *surface) selectionFocus(area *view, sel, r js.Value) driver.SelectedCaret {
	node, offset := sel.Get("focusNode"), sel.Get("focusOffset")
	el := node
	if node.Get("nodeType").Int() != 1 {
		el = node.Get("parentElement")
	}
	if !el.Truthy() {
		return driver.SelectedCaret{}
	}
	el = el.Call("closest", ".nsgo-text")
	if !el.Truthy() || !area.el.Call("contains", el).Bool() {
		return driver.SelectedCaret{}
	}
	v := s.viewOf(el.Get("parentElement"))
	if v == nil || v.kind != driver.KindText {
		return driver.SelectedCaret{}
	}
	pre := s.doc.Call("createRange")
	pre.Call("setStart", el, 0)
	pre.Call("setEnd", node, offset)
	affinity := driver.Downstream
	if node.Equal(r.Get("endContainer")) && offset.Int() == r.Get("endOffset").Int() {
		affinity = driver.Upstream
	}
	return driver.SelectedCaret{ID: v.id, Caret: driver.Caret{Offset: jsRangeUTF16Len(pre.Call("cloneContents")), Affinity: affinity}}
}

// textsInRange returns the narrowest set of .nsgo-text elements under scope
// that can intersect DOM range r, using r.commonAncestorContainer so
// single-text or localized selections avoid scanning the entire area or host.
func textsInRange(scope, r js.Value) []js.Value {
	common := r.Get("commonAncestorContainer")
	if common.Truthy() && scope.Call("contains", common).Bool() {
		commonEl := common
		if common.Get("nodeType").Int() != 1 {
			commonEl = common.Get("parentElement")
		}
		if commonEl.Truthy() {
			if single := commonEl.Call("closest", ".nsgo-text"); single.Truthy() && scope.Call("contains", single).Bool() {
				return []js.Value{single}
			}
			nodes := commonEl.Call("querySelectorAll", ".nsgo-text")
			out := make([]js.Value, nodes.Length())
			for i := range out {
				out[i] = nodes.Index(i)
			}
			return out
		}
	}
	nodes := scope.Call("querySelectorAll", ".nsgo-text")
	out := make([]js.Value, nodes.Length())
	for i := range out {
		out[i] = nodes.Index(i)
	}
	return out
}

// selectionRanges returns what each text of area has selected in DOM range r, as UTF-16 offsets of its content, in document order.
func (s *surface) selectionRanges(area *view, r js.Value) []driver.SelectedRange {
	var out []driver.SelectedRange
	selectCache := map[driver.NodeID]bool{}
	for _, el := range textsInRange(area.el, r) {
		if !r.Call("intersectsNode", el).Bool() || !s.userSelectsCached(el, selectCache) || el.Call("closest", ".nsgo-attachment").Truthy() {
			continue
		}
		v := s.viewOf(el.Get("parentElement"))
		if v == nil || v.kind != driver.KindText {
			continue
		}
		part := s.doc.Call("createRange")
		part.Call("selectNodeContents", el)
		if r.Call("compareBoundaryPoints", 0, part).Int() > 0 { // START_TO_START
			part.Call("setStart", r.Get("startContainer"), r.Get("startOffset"))
		}
		if r.Call("compareBoundaryPoints", 2, part).Int() < 0 { // END_TO_END
			part.Call("setEnd", r.Get("endContainer"), r.Get("endOffset"))
		}
		pre := s.doc.Call("createRange")
		pre.Call("setStart", el, 0)
		pre.Call("setEnd", part.Get("startContainer"), part.Get("startOffset"))
		start := jsRangeUTF16Len(pre.Call("cloneContents"))
		selLen := jsRangeUTF16Len(part.Call("cloneContents"))
		if selLen > 0 {
			out = append(out, driver.SelectedRange{ID: v.id, Start: start, End: start + selLen})
		}
	}
	return out
}

// jsRangeUTF16Len counts UTF-16 code units in a cloned range fragment, including
// one unit per empty attachment placeholder to match driver.AttributedText offsets.
func jsRangeUTF16Len(frag js.Value) int {
	n := frag.Call("querySelectorAll", "[data-attachment]").Length()
	if v := frag.Get("textContent"); v.Type() == js.TypeString {
		n += len(utf16.Encode([]rune(v.String())))
	}
	return n
}

// selectionScope returns the element Select All selects for a selection
// in node: the outermost area around it, or its selectable text.
func (s *surface) selectionScope(node js.Value) js.Value {
	scope := js.Null()
	el := node
	if el.Get("nodeType").Int() != 1 {
		el = el.Get("parentElement")
	}
	for ; el.Truthy() && !el.Equal(s.host); el = el.Get("parentElement") {
		v := s.viewOf(el)
		switch {
		case v == nil:
		case v.area:
			scope = v.el
		case v.kind == driver.KindText && v.selectable == driver.SelectableOn && !scope.Truthy():
			scope = v.inner
		}
	}
	return scope
}

// copySelection writes a selection across texts as rangeText joins it, where the browser would run the absolutely placed texts together and leave attachments' copy texts out.
func (s *surface) copySelection(e js.Value) {
	sel := js.Global().Call("getSelection")
	if !sel.Truthy() || sel.Get("rangeCount").Int() == 0 || sel.Get("isCollapsed").Bool() {
		return
	}
	r := sel.Call("getRangeAt", 0)
	if !s.host.Call("contains", r.Get("commonAncestorContainer")).Bool() {
		return
	}
	text, item, plain := s.rangeText(r)
	if plain {
		return // the browser's copy is right
	}
	cd := e.Get("clipboardData")
	cd.Call("setData", "text/plain", text)
	if item != "" {
		for _, rep := range decodeWebCopyItem(item) {
			if rep.T != "" && rep.T != "text/plain" {
				cd.Call("setData", rep.T, rep.V)
			}
		}
	}
	e.Call("preventDefault")
}

// rangeText is the text of DOM range r as core.SelectionModel copies a selection: each text's selected part, hidden spans left out and an attachment as its copy text (data-copy) or else left out, texts on one row joined by a tab and the others by a line break. item is the data-copy-item of the one attachment the range holds, "" for more, and plain whether the browser's own copy gives the same.
func (s *surface) rangeText(r js.Value) (text, item string, plain bool) {
	var parts []string
	var rows []js.Value
	var conts []bool
	copied := false
	singleItem := ""
	multiItem := false
	selectCache := map[driver.NodeID]bool{}
	for _, el := range textsInRange(s.host, r) {
		if !r.Call("intersectsNode", el).Bool() || !s.userSelectsCached(el, selectCache) || el.Call("closest", ".nsgo-attachment").Truthy() {
			continue
		}
		part := s.doc.Call("createRange")
		part.Call("selectNodeContents", el)
		if r.Call("compareBoundaryPoints", 0, part).Int() > 0 { // START_TO_START
			part.Call("setStart", r.Get("startContainer"), r.Get("startOffset"))
		}
		if r.Call("compareBoundaryPoints", 2, part).Int() < 0 { // END_TO_END
			part.Call("setEnd", r.Get("endContainer"), r.Get("endOffset"))
		}
		// The selected nodes, hidden spans left out and each attachment's placeholder replaced by its copy text.
		frag := part.Call("cloneContents")
		hidden := frag.Call("querySelectorAll", "[data-hidden]")
		copied = copied || hidden.Length() > 0
		for j := range hidden.Length() {
			hidden.Index(j).Call("remove")
		}
		placeholders := frag.Call("querySelectorAll", "[data-copy]")
		itemAttr := ""
		if placeholders.Length() == 1 {
			ph := placeholders.Index(0)
			if v := ph.Call("getAttribute", "data-copy-item"); v.Type() == js.TypeString && v.String() != "" {
				// Check whether the fragment has any visible text outside this one placeholder.
				check := frag.Call("cloneNode", true)
				check.Call("querySelector", "[data-copy]").Call("remove")
				if strings.ReplaceAll(check.Get("textContent").String(), "￼", "") == "" {
					itemAttr = v.String()
				}
			}
		}
		for j := range placeholders.Length() {
			ph := placeholders.Index(j)
			ph.Call("replaceWith", ph.Call("getAttribute", "data-copy"))
			copied = true
		}
		text := strings.ReplaceAll(frag.Get("textContent").String(), "￼", "")
		if text == "" {
			continue
		}
		if itemAttr != "" && singleItem == "" && len(parts) == 0 && !multiItem {
			singleItem = itemAttr
		} else {
			singleItem, multiItem = "", true
		}
		parts = append(parts, text)
		rows = append(rows, el.Call("getBoundingClientRect"))
		conts = append(conts, el.Call("hasAttribute", "data-continues").Bool())
	}
	var out strings.Builder
	for i, p := range parts {
		if i > 0 && !conts[i] {
			a, b := rows[i-1], rows[i]
			if a.Get("top").Float() < b.Get("bottom").Float() && b.Get("top").Float() < a.Get("bottom").Float() {
				out.WriteByte('\t')
			} else {
				out.WriteByte('\n')
			}
		}
		out.WriteString(p)
	}
	return out.String(), singleItem, len(parts) < 2 && !copied && singleItem == ""
}

type webCopyRep struct {
	T string `json:"t"`
	V string `json:"v"`
}

func encodeWebCopyItem(item *driver.ClipboardItem) string {
	var reps []webCopyRep
	for _, rep := range item.Representations {
		if rep.Type == "" || rep.Type == "text/plain" {
			continue
		}
		reps = append(reps, webCopyRep{T: rep.Type, V: string(rep.Data)})
	}
	if len(reps) == 0 {
		return ""
	}
	arr := js.Global().Get("Array").New(len(reps))
	for i, r := range reps {
		obj := js.Global().Get("Object").New()
		obj.Set("t", r.T)
		obj.Set("v", r.V)
		arr.SetIndex(i, obj)
	}
	return js.Global().Get("JSON").Call("stringify", arr).String()
}

func decodeWebCopyItem(raw string) []webCopyRep {
	v, ok := jsParseJSON(raw)
	if !ok || !js.Global().Get("Array").Call("isArray", v).Bool() {
		return nil
	}
	n := v.Length()
	reps := make([]webCopyRep, 0, n)
	for i := range n {
		item := v.Index(i)
		if item.Type() != js.TypeObject || item.IsNull() {
			continue
		}
		var rep webCopyRep
		if t := item.Get("t"); t.Type() == js.TypeString {
			rep.T = t.String()
		}
		if val := item.Get("v"); val.Type() == js.TypeString {
			rep.V = val.String()
		}
		reps = append(reps, rep)
	}
	return reps
}

// userSelects reports whether the browser selects text in el: the
// nearest element setting user-select decides.
func (s *surface) userSelects(el js.Value) bool {
	return s.userSelectsCached(el, nil)
}

// userSelectsCached checks whether el is selectable using Go-side view state
// and per-pass memoization on ancestor views instead of repeatedly querying
// DOM inline styles for every text node in a selection.
func (s *surface) userSelectsCached(el js.Value, cache map[driver.NodeID]bool) bool {
	if !el.Truthy() {
		return true
	}
	// Check the .nsgo-text element itself first: its parent view stores Selectable.
	if parent := el.Get("parentElement"); parent.Truthy() {
		if v := s.viewOf(parent); v != nil && v.kind == driver.KindText && v.inner.Equal(el) {
			switch v.selectable {
			case driver.SelectableOff:
				return false
			case driver.SelectableOn:
				return true
			}
		} else {
			switch el.Get("style").Call("getPropertyValue", "user-select").String() {
			case "none":
				return false
			case "text":
				return true
			}
		}
		el = parent
	}
	var chain []driver.NodeID
	result := true
	for ; el.Truthy() && !el.Equal(s.host); el = el.Get("parentElement") {
		if v := s.viewOf(el); v != nil {
			if cache != nil {
				if cached, ok := cache[v.id]; ok {
					result = cached
					break
				}
			}
			if v.kind != driver.KindInput {
				switch {
				case v.pressable() || v.hasGestures() || !v.area && v.events.Has(driver.EventTouch):
					result = false
					if cache != nil {
						cache[v.id] = false
					}
					goto done
				case v.area:
					result = true
					if cache != nil {
						cache[v.id] = true
					}
					goto done
				}
			}
			if cache != nil {
				chain = append(chain, v.id)
			}
			continue
		}
		switch el.Get("style").Call("getPropertyValue", "user-select").String() {
		case "none":
			result = false
			goto done
		case "text":
			result = true
			goto done
		}
	}
done:
	if cache != nil {
		for _, id := range chain {
			cache[id] = result
		}
	}
	return result
}

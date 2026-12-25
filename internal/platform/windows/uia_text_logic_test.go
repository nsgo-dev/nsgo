//go:build windows

package windows

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"testing"
	"unsafe"
)

func TestUIATextDocumentAndSelection(t *testing.T) {
	v := &view{id: 1, kind: driver.KindInput}
	w := &window{views: []*view{nil, v}}
	v.field = &textInput{v: v, w: w}
	v.field.model.setText("🚲 tea")
	v.field.model.selectRange(len("🚲 "), len("🚲 tea"))
	el := w.element(v.id, 0)
	p := el.pattern(iidTextProvider)
	if p == nil {
		t.Fatal("input has no text pattern")
	}
	check := func(want string, selection driver.TextRange) {
		t.Helper()
		var r *uiaTextRange
		if hr := uiaTextDocument(p, &r); hr != sOK {
			t.Fatalf("document HRESULT %x", hr)
		}
		defer uiaTextRelease(r)
		read := func(r *uiaTextRange) string {
			var b uintptr
			if hr := uiaTextRead(r, -1, &b); hr != sOK {
				t.Fatalf("GetText HRESULT %x", hr)
			}
			defer sysFreeString.Call(b)
			return wideString(*(**uint16)(unsafe.Pointer(&b)))
		}
		if got := read(r); got != want {
			t.Fatalf("document %q, want %q", got, want)
		}
		var arr uintptr
		if hr := uiaTextSelection(p, &arr); hr != sOK {
			t.Fatalf("GetSelection HRESULT %x", hr)
		}
		defer safeArrayDestroy.Call(arr)
		var data **uiaTextRange
		if hr, _, _ := safeArrayAccessData.Call(arr, uintptr(unsafe.Pointer(&data))); hr != 0 {
			t.Fatal(hr)
		}
		selected := *data
		safeArrayUnaccessData.Call(arr)
		if selected.span != selection {
			t.Fatalf("range %+v, want %+v", selected.span, selection)
		}
		if got := read(selected); got != want[driver.UTF16Offset(want, selection.Start):driver.UTF16Offset(want, selection.End)] {
			t.Fatalf("selection %q", got)
		}
		if hr := uiaTextExpand(r, 0); hr != sOK || read(r) != "🚲" {
			t.Fatal("split a supplementary character")
		}
		var moved int32
		if hr := uiaTextMoveEndpoint(r, 1, 0, 1, &moved); hr != sOK || moved != 1 || read(r) != "🚲 " {
			t.Fatal("move endpoint")
		}
	}
	check("🚲 tea", driver.TextRange{Start: 3, End: 6})
	v.ownProps().Document = &driver.AccessibilityDocument{Text: "🚲 @Alice\ncoffee", Selection: driver.TextRange{Start: 3, End: 9}}
	check(v.viewProps().Document.Text, v.viewProps().Document.Selection)
	r := newTextRange(el, v.viewProps().Document.Selection)
	defer uiaTextRelease(r)
	v.field.config.Masked = true
	if el.pattern(iidTextProvider) != nil {
		t.Fatal("masked field exposed a text pattern")
	}
	var out uintptr
	if hr := uiaTextRead(r, -1, &out); hr != uiaElementGone {
		t.Fatal("an old range read the masked field")
	}
	v.field.config.Masked = false
	v.deleted = true
	if hr := uiaTextRead(r, -1, &out); hr != uiaElementGone {
		t.Fatal("an old range read the deleted field")
	}
}

var safeArrayGetUBound = oleaut32.NewProc("SafeArrayGetUBound")

// monoText lays a line out ten points a character, for range boxes.
type monoText struct{}

func (monoText) Release()                                                     {}
func (monoText) inkBounds(driver.Bounds) rectF                                { return rectF{} }
func (monoText) drawBackgrounds(*painter, float32, float32, *driver.Color)    {}
func (monoText) drawClippedBackground(*painter, float32, float32, *comObject) {}
func (monoText) draw(*painter, float32, float32)                              {}
func (monoText) HitTest(driver.Point) driver.Caret                            { return driver.Caret{} }
func (monoText) CaretRect(c driver.Caret) (driver.Bounds, bool) {
	return driver.Bounds{Origin: driver.Point{X: driver.Points(10 * c.Offset)}, Size: driver.Size{Height: 20}}, true
}
func (monoText) RangeRects(start, end int, out []driver.Bounds) []driver.Bounds {
	return append(out, driver.Bounds{Origin: driver.Point{X: driver.Points(10 * start)}, Size: driver.Size{Width: driver.Points(10 * (end - start)), Height: 20}})
}

// A custom editor's ranges report where their text shows, each text's lines, and the editor's box only where no text shows them.
func TestUIATextDocumentRangeBounds(t *testing.T) {
	parent := &view{id: 1, kind: driver.KindView, frame: driver.Bounds{Size: driver.Size{Width: 300, Height: 100}}}
	v := &view{id: 2, kind: driver.KindInput, parent: parent}
	text := &view{id: 3, kind: driver.KindText, parent: parent, text: monoText{}, frame: driver.Bounds{Origin: driver.Point{X: 40, Y: 50}, Size: driver.Size{Width: 200, Height: 20}}, content: driver.Bounds{Origin: driver.Point{X: 4}}}
	parent.children = []*view{v, text}
	w := &window{views: []*view{nil, parent, v, text}, scale: 2}
	v.field = &textInput{v: v, w: w}
	v.ownProps().Document = &driver.AccessibilityDocument{Text: "say: world", Runs: []driver.AccessibilityRun{{Start: 5, End: 10, View: 3, From: 6, To: 11}}}
	el := w.element(v.id, 0)
	origin := w.screenRect(driver.Bounds{})
	bounds := func(r driver.TextRange) []uiaRect {
		t.Helper()
		tr := newTextRange(el, r)
		defer uiaTextRelease(tr)
		var arr uintptr
		if hr := uiaTextBounds(tr, &arr); hr != sOK {
			t.Fatalf("bounds %#x", hr)
		}
		defer safeArrayDestroy.Call(arr)
		var data *uiaRect
		safeArrayAccessData.Call(arr, uintptr(unsafe.Pointer(&data)))
		defer safeArrayUnaccessData.Call(arr)
		var upper int32
		safeArrayGetUBound.Call(arr, 1, uintptr(unsafe.Pointer(&upper)))
		out := make([]uiaRect, (int(upper)+1)/4)
		copy(out, unsafe.Slice(data, len(out)))
		for i := range out {
			out[i].left -= origin.left
			out[i].top -= origin.top
		}
		return out
	}
	// "orl" is the text's 7..10: 44 + 70 points in, 30 wide, at 2 pixels a point.
	if got := bounds(driver.TextRange{Start: 6, End: 9}); len(got) != 1 || got[0] != (uiaRect{228, 100, 60, 40}) {
		t.Errorf("range bounds %+v", got)
	}
	if got := bounds(driver.TextRange{Start: 10, End: 10}); len(got) != 1 || got[0] != (uiaRect{2 * (44 + 110), 100, 2, 40}) {
		t.Errorf("caret bounds %+v", got)
	}
	if got := bounds(driver.TextRange{Start: 0, End: 4}); len(got) != 1 || got[0] != (uiaRect{0, 0, 600, 200}) {
		t.Errorf("a range no text shows has %+v, want the editor's box", got)
	}
	var box uiaRect
	if uiaBoundingRectangle(&el.fragment, &box); box != w.element(parent.id, 0).screenBounds() {
		t.Errorf("the field's box %+v, want the editor's", box)
	}
}

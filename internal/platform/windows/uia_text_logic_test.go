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

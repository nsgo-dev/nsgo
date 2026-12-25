//go:build windows

package windows

import (
	"reflect"
	"testing"
	"unsafe"
	"weak"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestIMMClauses(t *testing.T) {
	dotted, solid := driver.CompositionUnderlineDotted, driver.CompositionUnderlineSolid
	clause := func(start, end int, u driver.CompositionUnderline, thick bool) driver.CompositionClause {
		return driver.CompositionClause{Range: driver.TextRange{Start: start, End: end}, Underline: u, Thick: thick}
	}
	for _, c := range []struct {
		attrs []byte
		n     int
		want  []driver.CompositionClause
	}{
		{[]byte{attrInput, attrInput, attrInput}, 3, []driver.CompositionClause{clause(0, 3, dotted, false)}},
		{[]byte{attrTargetConv, attrTargetConv, 2, 2, attrInput}, 5, []driver.CompositionClause{
			clause(0, 2, solid, true), clause(2, 4, solid, false), clause(4, 5, dotted, false)}},
		{[]byte{attrTargetNotConv, attrInputError}, 2, []driver.CompositionClause{
			clause(0, 1, solid, true), clause(1, 2, dotted, false)}},
		// Attributes that do not cover the text style nothing.
		{[]byte{attrInput}, 2, nil},
		{nil, 0, nil},
	} {
		if got := immClauses(c.attrs, c.n); !reflect.DeepEqual(got, c.want) {
			t.Errorf("immClauses(%v, %d) = %+v, want %+v", c.attrs, c.n, got, c.want)
		}
	}
}

func TestTSFDisplayAttributeClause(t *testing.T) {
	// A TSF input method's attribute for what is typed: a dotted line in
	// red (a COLORREF is 0x00BBGGRR) under text in the field's color.
	got := clauseOf(tfDisplayAttribute{lineStyle: tfLSDot, line: tfDAColor{kind: tfCTColorRef, value: 0x000000ff}})
	want := driver.CompositionClause{Underline: driver.CompositionUnderlineDotted, LineColor: 0xff0000ff}
	if got != want {
		t.Errorf("dotted: %+v, want %+v", got, want)
	}
	got = clauseOf(tfDisplayAttribute{lineStyle: tfLSSolid, boldLine: 1, text: tfDAColor{kind: tfCTColorRef, value: 0x00332211},
		background: tfDAColor{kind: tfCTColorRef, value: 0x00ffeedd}})
	want = driver.CompositionClause{Thick: true, Color: 0x112233ff, Background: 0xddeeffff}
	if got != want {
		t.Errorf("converted: %+v, want %+v", got, want)
	}
	for style, want := range map[int32]driver.CompositionUnderline{tfLSNone: driver.CompositionUnderlineNone,
		tfLSDash: driver.CompositionUnderlineDashed, tfLSSquiggle: driver.CompositionUnderlineWavy} {
		if got := clauseOf(tfDisplayAttribute{lineStyle: style}).Underline; got != want {
			t.Errorf("line style %d: %d, want %d", style, got, want)
		}
	}
	if c := tfColor(tfDAColor{kind: tfCTSysColor, value: 8 /* COLOR_WINDOWTEXT */}); c&0xff != 0xff {
		t.Errorf("a system color is not opaque: %#x", c)
	}
}

func TestSameTSFComposition(t *testing.T) {
	a := &tsfComposition{text: "ni", cursor: 2, clauses: []driver.CompositionClause{{Range: driver.TextRange{End: 2}}}}
	b := &tsfComposition{text: "ni", cursor: 2, clauses: []driver.CompositionClause{{Range: driver.TextRange{End: 2}}}}
	if !sameTSFComposition(a, b) || !sameTSFComposition(nil, nil) || sameTSFComposition(a, nil) {
		t.Fatal("equal compositions differ")
	}
	b.clauses[0].Thick = true
	if sameTSFComposition(a, b) {
		t.Fatal("restyled compositions are the same")
	}
}

func TestTSFSinkPinnedUntilFinalRelease(t *testing.T) {
	var wp weak.Pointer[tsfSink]
	func() {
		s := &tsfSink{vtbl: &tsfSinkVtbl}
		s.refs.Store(1)
		s.pin.Pin(s)
		tsfSinksMu.Lock()
		tsfSinks[s] = struct{}{}
		tsfSinksMu.Unlock()
		wp = weak.Make(s)

		if hr := tsfSinkQueryInterface(s, &iidTfTextEditSink, nil); hr != ePointer {
			t.Fatalf("QueryInterface(nil out) = %#x, want E_POINTER", hr)
		}
		var out unsafe.Pointer
		if hr := tsfSinkQueryInterface(s, nil, &out); hr != eNoInterface || out != nil {
			t.Fatalf("QueryInterface(nil iid) = %#x, out=%v, want E_NOINTERFACE", hr, out)
		}
		if hr := tsfSinkQueryInterface(s, &iidTfTextEditSink, &out); hr != sOK || out != unsafe.Pointer(s) {
			t.Fatalf("QueryInterface(ITfTextEditSink) = %#x, out=%v", hr, out)
		}
		// Drop the host's ref while COM still holds one.
		if refs := tsfSinkRelease(s); refs != 1 {
			t.Fatalf("Release = %d, want 1", refs)
		}
	}()

	churnAndGC()

	s := wp.Value()
	if s == nil {
		t.Fatal("tsfSink collected while COM refcount > 0")
	}
	if refs := tsfSinkRelease(s); refs != 0 {
		t.Fatalf("final Release = %d, want 0", refs)
	}
	s = nil

	churnAndGC()
	if wp.Value() != nil {
		t.Fatal("tsfSink remained reachable after final Release")
	}
}

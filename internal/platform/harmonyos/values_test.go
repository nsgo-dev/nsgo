//go:build js && wasm

package harmonyos

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// opsNamed returns what m wrote of op name since the last call.
func opsNamed(t *testing.T, m *mounter, name string) [][]any {
	t.Helper()
	var ops, named [][]any
	if b := m.o.bytes(); len(b) > 0 {
		if err := json.Unmarshal(b, &ops); err != nil {
			t.Fatal(err)
		}
	}
	m.o.reset()
	for _, o := range ops {
		if o[0] == name {
			named = append(named, o)
		}
	}
	return named
}

func TestStyleSendsOpacityZero(t *testing.T) {
	m := &mounter{views: map[driver.NodeID]*view{3: {id: 3}}}
	m.style(3, m.views[3].viewStyle())
	if got := opsNamed(t, m, "s"); len(got) != 0 {
		t.Errorf("a view with no style wrote %v", got)
	}
	shown, gone := driver.DefaultViewStyle, driver.DefaultViewStyle
	gone.Opacity = 0
	for _, s := range []*driver.ViewStyle{&shown, &gone} {
		m.style(3, s)
		if got := opsNamed(t, m, "s"); len(got) != 1 || got[0][6] != float64(s.Opacity) {
			t.Errorf("a view of opacity %v wrote %v", s.Opacity, got)
		}
	}
}

// TestTextLosingItsSpansSendsARun keeps the host, which draws a text it was once sent runs for from them alone, from showing the old ones.
func TestTextLosingItsSpansSendsARun(t *testing.T) {
	m := &mounter{views: map[driver.NodeID]*view{3: {id: 3, kind: driver.KindText}}}
	runs := func() []string {
		var out []string
		for _, o := range opsNamed(t, m, "tr") {
			var rs []textRun
			if err := json.Unmarshal([]byte(o[2].(string)), &rs); err != nil {
				t.Fatal(err)
			}
			for _, r := range rs {
				out = append(out, r.T)
			}
		}
		return out
	}
	m.text(3, &driver.TextContent{Text: "plain"})
	if got := runs(); got != nil {
		t.Errorf("a plain text wrote runs %q", got)
	}
	m.text(3, &driver.TextContent{Text: "old", Spans: []driver.TextSpan{{Start: 0, End: 1}}})
	if got := runs(); len(got) == 0 {
		t.Error("a text with a span wrote no runs")
	}
	for _, text := range []string{"new", ""} {
		m.text(3, &driver.TextContent{Text: text})
		if got := runs(); !reflect.DeepEqual(got, []string{text}) {
			t.Errorf("a text that lost its spans wrote runs %q, want %q", got, text)
		}
	}
}

// TestScrollToRepeats scrolls twice to one offset, as a button back to the top does after the user scrolled away: the host scrolls only to an offset that changed.
func TestScrollToRepeats(t *testing.T) {
	m := &mounter{views: map[driver.NodeID]*view{3: {id: 3, kind: driver.KindScroll}}}
	last := []any(nil)
	for range 3 {
		m.scrollTo(3, driver.Point{Y: 100}, false)
		got := opsNamed(t, m, "so")
		if len(got) != 1 || reflect.DeepEqual(got[0], last) {
			t.Fatalf("scrolling to 100 wrote %v after %v", got, last)
		}
		if y := got[0][3].(float64); y < 100 || y > 100.02 {
			t.Errorf("scrolling to 100 wrote %v", y)
		}
		last = got[0]
	}
	if got := m.views[3].offset; got != (driver.Point{Y: 100}) {
		t.Errorf("the view is at %v, want 100", got)
	}
}

func TestSubmitCarriesTheFieldsText(t *testing.T) {
	var got []driver.Event
	s := &surface{dispatchFn: func(ev driver.Event) { got = append(got, ev) }}
	m := &mounter{s: s, views: map[driver.NodeID]*view{3: {id: 3, kind: driver.KindInput}}}
	m.edited(3, "hello")
	got = nil
	m.submitted(3)
	if len(got) != 1 || got[0].Kind != driver.EventSubmitEditing || got[0].Text != "hello" {
		t.Errorf("the return key sent %+v", got)
	}
}

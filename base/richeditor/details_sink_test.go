package richeditor

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// A software keyboard's Backspace at the start of a fold's content is an
// edit of the sink, which loses the break between the lines.
func TestDetailsSinkKeepsTheBreakBetweenParts(t *testing.T) {
	s := foldSession(t, fold(true, "title", "<p>‸body</p>"))
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return View{Editor: s, AutoFocus: true, Style: core.Style{Width: core.Pt(300), Height: core.Pt(200)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}))
	app.Settle()
	v, doc := s.views[0].page.(*rv), s.State().Doc
	held := v.sink.GetUntracked()
	if !strings.Contains(held, "title"+sinkBreak+"body") {
		t.Fatalf("the sink holds %q", held)
	}
	app.Post(func() { v.sinkChanged(strings.Replace(held, sinkBreak+"body", "body", 1)) })
	app.Settle()
	if got := s.State().Doc; got != doc {
		t.Fatalf("left %s", got)
	}
	if got := v.sink.GetUntracked(); got != held {
		t.Fatalf("the sink holds %q, want %q", got, held)
	}
}

// Backspace takes a code point in a fold's parts too, by the key and by the
// sink, and nothing over their edge even when the document changed since the
// sink was read.
func TestDetailsSinkBackspace(t *testing.T) {
	for _, tc := range []struct{ name, html, want string }{
		{"summary", fold(true, "xநி‸", "<p>b</p>"), "D(S(xந‸) C(p(b)))"},
		{"summary of a closed one", fold(false, "xநி‸", "<p>b</p>"), "D(S(xந‸) C(p(b)))"},
		{"body", fold(true, "a", "<p>xநி‸</p>"), "D(S(a) C(p(xந‸)))"},
		{"start of the body", fold(true, "நி", "<p>‸b</p>"), "D(S(நி) C(p(‸b)))"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := foldSession(t, tc.html)
			app := nsgotest.Start(t, func(*core.Scope) core.Node {
				return View{Editor: s, AutoFocus: true, Style: core.Style{Width: core.Pt(300), Height: core.Pt(200)}}
			}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
			app.Settle()
			v := s.views[0].page.(*rv)
			app.Post(v.backspace)
			app.Settle()
			if got := shape(t, s); got != tc.want {
				t.Fatalf("Backspace left %s, want %s", got, tc.want)
			}
		})
	}

	s := foldSession(t, fold(true, "title", "<p>‸body</p>"))
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return View{Editor: s, AutoFocus: true, Style: core.Style{Width: core.Pt(300), Height: core.Pt(200)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}))
	app.Settle()
	v := s.views[0].page.(*rv)
	held := v.sink.GetUntracked()
	app.Post(func() {
		v.sinkChanged(strings.Replace(held, "body", "ybody", 1))
		v.sinkChanged(held)
		v.sinkChanged(strings.Replace(held, sinkBreak+"body", "body", 1))
	})
	app.Settle()
	if got := shape(t, s); got != "D(S(title) C(p(‸body)))" {
		t.Fatalf("left %s", got)
	}
	if got := v.sink.GetUntracked(); got != held {
		t.Fatalf("the sink holds %q, want %q", got, held)
	}
}

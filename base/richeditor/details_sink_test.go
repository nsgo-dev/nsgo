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

package editor

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// A search stops finding at maxMatches, but replacing all still means all.
func TestReplaceAllBeyondTheMostMatchesFound(t *testing.T) {
	const n = maxMatches + 5
	for _, tc := range []struct {
		name, line, with, want string
		search                 Search
	}{
		{"plain", "a", "b", "b", Search{Query: "a"}},
		{"expression", "k=v", "$2=$1", "v=k", Search{Query: `(\w)=(\w)`, Regex: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ref Ref
			value := strings.Repeat(tc.line+"\n", n)
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				return Editor{Ref: &ref, DefaultValue: value, Search: func() Search { return tc.search }, Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)}}
			})
			app.Settle()
			if got := ref.ReplaceAll(tc.with); got != n {
				t.Errorf("replaced %d matches, want %d", got, n)
			}
			if got, want := ref.Value(), strings.Repeat(tc.want+"\n", n); got != want {
				t.Errorf("%d lines are as they should be, want %d", strings.Count(got, tc.want+"\n"), n)
			}
			ref.Run(Undo)
			app.Settle()
			if ref.Value() != value {
				t.Error("one undo does not bring everything back")
			}
		})
	}
}

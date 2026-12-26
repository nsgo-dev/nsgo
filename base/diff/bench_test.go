package diff

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/internal/syntax"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func BenchmarkPair(b *testing.B) {
	old := make([]string, 64)
	newLines := make([]string, 64)
	for i := range old {
		old[i] = fmt.Sprintf("\tif value%d == expected%d { callThing(%d, name) } // note %d", i, i, i, i)
		newLines[i] = fmt.Sprintf("\tif value%d == expected%d { callThing(%d, name2) } // note %d", i, i, i, i)
	}
	b.ReportAllocs()
	for b.Loop() {
		if got := pair(old, newLines, 0, 0); len(got) != 64 {
			b.Fatalf("pairs %d", len(got))
		}
	}
}

func BenchmarkBuildUnifiedFallback20k(b *testing.B) {
	const n = 20_000
	oldLines := make([]string, n)
	newLines := make([]string, n)
	for i := range n {
		oldLines[i] = fmt.Sprintf("old line %d\n", i)
		newLines[i] = fmt.Sprintf("new line %d\n", i)
	}
	h := hunk{
		oldStart: 0, oldEnd: n,
		newStart: 0, newEnd: n,
		pairs: pair(oldLines, newLines, 0, 0),
	}
	cx := core.NewRoot(core.RootOptions{})
	defer cx.Dispose()
	v := &dv{
		cx:        cx,
		unified:   true,
		lh:        20,
		sepH:      20,
		m:         &model{old: oldLines, new: newLines, hunks: []hunk{h}},
		segs:      []segment{{oldAt: 0, newAt: 0, oldLen: n, newLen: n, hunk0: 0, hunk1: 1}},
		expand:    map[int][2]int{},
		collapsed: map[string]bool{},
		rev:       core.NewSignal(cx, 0),
		geo:       core.NewSignal(cx, 0),
		rowSel:    core.NewSignal(cx, noRows),
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		v.build()
		if len(v.rows) != 2*n {
			b.Fatalf("rows = %d, want %d", len(v.rows), 2*n)
		}
	}
}

func BenchmarkSpans20kTokens(b *testing.B) {
	const numToks = 20_000
	var sb strings.Builder
	sb.Grow(numToks * 6)
	toks := make([]syntax.Tok, numToks)
	marks := make([][2]int, 0, numToks/4)
	for i := range numToks {
		start := sb.Len()
		sb.WriteString("tok00")
		end := sb.Len()
		sb.WriteByte(' ')
		toks[i] = syntax.Tok{Start: start, End: end, Kind: syntax.Kind(1 + i%int(syntax.Kinds-1))}
		if i%4 == 0 {
			marks = append(marks, [2]int{start + 1, end + 1})
		}
	}
	text := sb.String()
	word := core.Style{FontWeight: core.FontWeightBold}

	b.Run("Full", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			got := buildSpans(text, toks, marks, &syntax.Light, word, 0, len(text))
			if len(got) < numToks {
				b.Fatalf("spans = %d", len(got))
			}
		}
	})

	b.Run("WrappedSlice", func(b *testing.B) {
		from := len(text) / 2
		to := from + 80
		b.ReportAllocs()
		for b.Loop() {
			got := buildSpans(text, toks, marks, &syntax.Light, word, from, to)
			if len(got) == 0 {
				b.Fatal("empty wrapped spans")
			}
		}
	})
}

func makeBenchMultiFilePatch(n int) string {
	var b strings.Builder
	b.Grow(n * 1024)
	for i := range n {
		fmt.Fprintf(&b, "diff --git a/pkg/file_%03d.go b/pkg/file_%03d.go\n", i, i)
		fmt.Fprintf(&b, "--- a/pkg/file_%03d.go\n+++ b/pkg/file_%03d.go\n", i, i)
		fmt.Fprintf(&b, "@@ -1,20 +1,22 @@\n")
		fmt.Fprintf(&b, " package pkg%03d\n", i)
		fmt.Fprintf(&b, " \n")
		fmt.Fprintf(&b, " import \"fmt\"\n")
		fmt.Fprintf(&b, " \n")
		fmt.Fprintf(&b, " // Handler%03d processes requests for shard %d.\n", i, i)
		fmt.Fprintf(&b, " type Handler%03d struct {\n", i)
		fmt.Fprintf(&b, " \tName  string\n")
		fmt.Fprintf(&b, " \tLimit int\n")
		fmt.Fprintf(&b, " }\n")
		fmt.Fprintf(&b, " \n")
		fmt.Fprintf(&b, " func (h *Handler%03d) Run(input string, count int) (string, error) {\n", i)
		fmt.Fprintf(&b, " \tif count <= 0 || count > h.Limit {\n")
		fmt.Fprintf(&b, "-\t\treturn \"\", fmt.Errorf(\"invalid count: %%d\", count)\n")
		fmt.Fprintf(&b, "+\t\tif count == 0 {\n")
		fmt.Fprintf(&b, "+\t\t\treturn h.Name, nil\n")
		fmt.Fprintf(&b, "+\t\t}\n")
		fmt.Fprintf(&b, "+\t\treturn \"\", fmt.Errorf(\"count %%d exceeds %%d\", count, h.Limit)\n")
		fmt.Fprintf(&b, " \t}\n")
		fmt.Fprintf(&b, " \ttotal := 0\n")
		fmt.Fprintf(&b, " \tfor idx := range count {\n")
		fmt.Fprintf(&b, "-\t\ttotal += idx + %d\n", i)
		fmt.Fprintf(&b, "+\t\ttotal += idx*2 + %d\n", i+1)
		fmt.Fprintf(&b, " \t}\n")
		fmt.Fprintf(&b, " \treturn fmt.Sprintf(\"%%s:%%s:%%d\", h.Name, input, total), nil\n")
		fmt.Fprintf(&b, " }\n")
	}
	return b.String()
}

func BenchmarkDiffViewMount120Files(b *testing.B) {
	patchText := makeBenchMultiFilePatch(120)
	var show *core.Signal[bool]
	var ref *Ref
	app := nsgotest.Start(b, func(cx *core.Scope) core.Node {
		show = core.NewSignal(cx, false)
		return core.Show{
			When: show.Get,
			Then: func(*core.Scope) core.Node {
				ref = &Ref{}
				return DiffView{
					Ref:        ref,
					Patch:      func() string { return patchText },
					LineHeight: 20,
					Style:      core.Style{Width: core.Pt(800), Height: core.Pt(600)},
				}
			},
		}
	}, nsgotest.Size(800, 600))
	app.Settle()

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		app.Post(func() { show.Set(true) })
		app.Settle()
		app.WaitUntil(10*time.Second, func() bool {
			if ref == nil || ref.v == nil || len(ref.v.segs) == 0 || len(ref.v.hlNew) == 0 {
				return false
			}
			v := ref.v
			return !v.highlightActive() && len(v.hlNew[v.segs[0].newAt]) > 0
		})
		b.StopTimer()
		app.Post(func() { show.Set(false) })
		app.Settle()
		b.StartTimer()
	}
}

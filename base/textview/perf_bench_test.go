package textview

import (
	"fmt"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func buildRichMarkdownReply() string {
	var sb strings.Builder
	sb.Grow(24 * 1024)
	for i := range 20 {
		fmt.Fprintf(&sb, "## Section %d: Architecture & Implementation Details\n\n", i)
		fmt.Fprintf(&sb, "This paragraph explains **streaming updates**, *inline formatting*, ~~deprecated paths~~, and `code_symbol_%d` with a [reference link](https://example.com/docs/%d \"Doc %d\") plus an autolink https://nsgo.dev/guide/%d.\n\n", i, i, i, i)
		fmt.Fprintf(&sb, "- Item A for section %d with **bold** and `token_%d`\n", i, i)
		fmt.Fprintf(&sb, "- Item B with nested *emphasis* and [docs](https://example.com/b/%d)\n", i)
		fmt.Fprintf(&sb, "- [x] Completed task %d with inline math $x_%d + y_%d$\n\n", i, i, i)
		fmt.Fprintf(&sb, "> [!NOTE]\n> Callout block for section %d with **important** context.\n\n", i)
		sb.WriteString("| Metric | Baseline | Optimized | Notes |\n")
		sb.WriteString("| --- | ---: | ---: | --- |\n")
		for r := range 4 {
			fmt.Fprintf(&sb, "| `bench_%d_%d` | %d ns/op | %d ns/op | **-%d%%** faster |\n", i, r, 1200+r*100, 450+r*30, 62+r)
		}
		sb.WriteString("\n```go\n")
		fmt.Fprintf(&sb, "func processSection%d(items []string) int {\n", i)
		sb.WriteString("\ttotal := 0\n")
		sb.WriteString("\tfor _, s := range items {\n")
		sb.WriteString("\t\tif len(s) > 0 {\n")
		sb.WriteString("\t\t\ttotal += len(s)\n")
		sb.WriteString("\t\t}\n")
		sb.WriteString("\t}\n")
		sb.WriteString("\treturn total\n")
		sb.WriteString("}\n```\n\n")
	}
	return sb.String()
}

func BenchmarkParseMarkdownFull(b *testing.B) {
	md := buildRichMarkdownReply()
	b.ReportAllocs()
	b.SetBytes(int64(len(md)))
	for b.Loop() {
		doc := ParseWith(md, Options{})
		if len(doc.Blocks) == 0 {
			b.Fatal("empty doc")
		}
	}
}

func BenchmarkMarkdownStreamMixedReply(b *testing.B) {
	md := buildRichMarkdownReply()
	// Simulate realistic LLM token bursts (~32 bytes per chunk).
	var chunks []string
	for pos := 32; pos < len(md); pos += 32 {
		chunks = append(chunks, md[:pos])
	}
	chunks = append(chunks, md)

	b.ReportAllocs()
	for b.Loop() {
		s := NewMarkdownStream(Options{Streaming: true})
		var doc Document
		for _, c := range chunks {
			doc = s.Update(c)
		}
		if len(doc.Blocks) == 0 {
			b.Fatal("empty doc")
		}
	}
}

func BenchmarkMarkdownStreamTable200Rows(b *testing.B) {
	var sb strings.Builder
	var chunks []string
	sb.WriteString("| Column A | Column B | Column C | Column D |\n| --- | ---: | :---: | --- |\n")
	chunks = append(chunks, sb.String())
	for i := range 200 {
		fmt.Fprintf(&sb, "| item_%03d | %d.50 | **active** | Description for row %d with `code_%d` |\n", i, i*17, i, i)
		chunks = append(chunks, sb.String())
	}

	b.ReportAllocs()
	for b.Loop() {
		s := NewMarkdownStream(Options{Streaming: true})
		var doc Document
		for _, c := range chunks {
			doc = s.Update(c)
		}
		if len(doc.Blocks) == 0 {
			b.Fatal("empty doc")
		}
	}
}

func BenchmarkFinderSearchDocument(b *testing.B) {
	md := buildRichMarkdownReply()
	doc := ParseWith(md, Options{})
	var texts []string
	for _, blk := range doc.Blocks {
		texts = append(texts, Document{Blocks: []Block{blk}}.PlainText())
	}
	bigText := strings.Join(texts, "\n")
	bigSpans := []core.Span{{Content: bigText}}

	b.Run("CaseInsensitiveBlocks", func(b *testing.B) {
		f := newFinder("streaming", FindOptions{})
		b.ReportAllocs()
		for b.Loop() {
			total := 0
			for _, t := range texts {
				total += len(f.find(t))
			}
			if total == 0 {
				b.Fatal("expected matches")
			}
		}
	})
	b.Run("WholeWordBlocks", func(b *testing.B) {
		f := newFinder("section", FindOptions{WholeWord: true})
		b.ReportAllocs()
		for b.Loop() {
			total := 0
			for _, t := range texts {
				total += len(f.find(t))
			}
			if total == 0 {
				b.Fatal("expected matches")
			}
		}
	})
	b.Run("NoMatchBlocks", func(b *testing.B) {
		f := newFinder("zzz_nonexistent_token", FindOptions{})
		b.ReportAllocs()
		for b.Loop() {
			total := 0
			for _, t := range texts {
				total += len(f.find(t))
			}
			if total != 0 {
				b.Fatal("expected no matches")
			}
		}
	})
	b.Run("SearchSpansManyMatches", func(b *testing.B) {
		f := newFinder("section", FindOptions{})
		ranges := f.find(bigText)
		var r renderer
		b.ReportAllocs()
		for b.Loop() {
			out := r.searchSpans(bigSpans, ranges, 0)
			if len(out) == 0 {
				b.Fatal("empty spans")
			}
		}
	})
}

func BenchmarkSelectionMapping(b *testing.B) {
	md := buildRichMarkdownReply()
	doc := ParseWith(md, Options{})

	b.Run("DocumentSelectionBlocks", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			blocks := documentSelectionBlocks(doc)
			if len(blocks) == 0 {
				b.Fatal("empty selection blocks")
			}
		}
	})
	b.Run("UTF16StringLenASCII", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if utf16StringLen(md) == 0 {
				b.Fatal("zero len")
			}
		}
	})
}

func BenchmarkTableRowCacheUpdate200(b *testing.B) {
	var sb strings.Builder
	sb.WriteString("| Column A | Column B | Column C | Column D |\n| --- | ---: | :---: | --- |\n")
	for i := range 200 {
		fmt.Fprintf(&sb, "| item_%03d | %d.50 | **active** | Description for row %d with `code_%d` |\n", i, i*17, i, i)
	}
	doc := ParseWith(sb.String(), Options{})
	tbl, ok := doc.Blocks[0].(Table)
	if !ok {
		b.Fatal("expected table")
	}
	// Clone table rows with distinct backing slices for the tail row to simulate streaming updates.
	tblNext := Table{
		Align: tbl.Align,
		Head:  tbl.Head,
		Rows:  append([][]TableCell(nil), tbl.Rows...),
	}
	lastCopy := append([]TableCell(nil), tbl.Rows[len(tbl.Rows)-1]...)
	tblNext.Rows[len(tblNext.Rows)-1] = lastCopy

	b.Run("Cold200Rows", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			var cache tableRowCache
			if len(cache.update(tbl)) != 4 {
				b.Fatal("expected 4 cols")
			}
		}
	})
	b.Run("StreamingTailRow", func(b *testing.B) {
		var cache tableRowCache
		cache.update(tbl)
		b.ReportAllocs()
		for b.Loop() {
			if len(cache.update(tblNext)) != 4 {
				b.Fatal("expected 4 cols")
			}
		}
	})
}

func BenchmarkSharedBlockEqual(b *testing.B) {
	md := buildRichMarkdownReply()
	docA := ParseWith(md, Options{})
	docB := ParseWith(md, Options{})
	aBlocks := parsedFromDocument(docA).blocks
	bBlocks := parsedFromDocument(docB).blocks
	b.ReportAllocs()
	for b.Loop() {
		for i := range aBlocks {
			if !aBlocks[i].equal(bBlocks[i]) {
				b.Fatalf("block %d unequal", i)
			}
		}
	}
}

func BenchmarkInlineMathPadding(b *testing.B) {
	samples := []string{
		"$x_1 + y_2 = z_3$",
		"$\\alpha + \\beta \\cdot \\gamma$",
		"$$\\sum_{i=0}^{n} x_i^2$$",
		"$a +\nb$",
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, s := range samples {
			if _, _, ok := parseInlineMath(s, 0); !ok {
				b.Fatalf("failed %q", s)
			}
		}
	}
}

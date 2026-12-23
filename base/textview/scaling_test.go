package textview

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestEditStateNonParagraphAndOpenFenceWithLinkDefs(t *testing.T) {
	// Build a document with a leading link definition followed by alternating
	// headings and fenced code blocks (no top-level paragraphs).
	var b strings.Builder
	b.WriteString("[ref]: https://example.com\n\n")
	for i := range 30 {
		fmt.Fprintf(&b, "## Section %d\n\n```go\nfunc f%d() { _ = %d }\n```\n\n", i, i, i)
	}
	// End with an open fenced code block appended chunk by chunk.
	b.WriteString("## Tail\n\n```go\n")
	for i := range 40 {
		fmt.Fprintf(&b, "line_%d := %d\n", i, i)
	}
	b.WriteString("```\n")
	full := b.String()

	opts := Options{Streaming: true}
	var inc incrementalParser
	var prevFirstBlock *sharedBlock
	reused := 0
	steps := 0

	for n := 24; n <= len(full); n += 24 {
		chunk := full[:n]
		got := inc.parse(chunk, opts, nil)
		want := ParseWith(chunk, opts)
		if !reflect.DeepEqual(got.document(), want) {
			t.Fatalf("mismatch at byte %d", n)
		}
		if inc.edit == nil && n > 64 {
			t.Fatalf("editState dropped at byte %d (likely fell back to whole re-parse)", n)
		}
		if len(got.blocks) > 4 {
			if prevFirstBlock != nil && got.blocks[0] == prevFirstBlock {
				reused++
			}
			prevFirstBlock = got.blocks[0]
			steps++
		}
	}
	if steps == 0 || reused < steps-2 {
		t.Fatalf("settled blocks were not reused across link-def streaming chunks: reused=%d/%d", reused, steps)
	}
}

func TestTeXAndStreamingScanCachingMatchesAndScalesLinearly(t *testing.T) {
	// Correctness checks across tricky TeX/streaming inputs.
	cases := []string{
		`\(a\) and \[b\]`,
		`\[x\] and more`,
		"\\[\na + b\n\\]\n\nnext",
		"\\[\nunclosed\n\n\\[\nx\n\\]",
		`\(a $ b\) and \(c\)`,
		"\\(a\n\nb\\) and \\(c\\)",
		"plain text with no delimiters at all",
		"```go\n\\(a\n```\n\\(x",
	}
	for _, tc := range cases {
		// Verify rewriteTeXBlanks and rewriteTeX agree.
		if got, want := rewriteTeXBlanks(tc, nil), rewriteTeX(tc); got != want {
			t.Fatalf("rewriteTeX mismatch on %q: %q vs %q", tc, got, want)
		}
		_ = RepairStreaming(tc)
	}

	// Deterministic scaling check: repeated unclosed \(a and unclosed \[\n lines.
	// With monotonic searchCursor / noEnd caching, allocations and scans scale linearly,
	// and plain text without delimiters allocates zero code cursors.
	plain := strings.Repeat("hello world ", 2000)
	if a := testing.AllocsPerRun(20, func() {
		if out := RepairStreaming(plain); out != plain {
			t.Fatalf("unexpected change on plain text")
		}
	}); a != 0 {
		t.Fatalf("RepairStreaming on plain text allocated %v times, want 0", a)
	}

	// Count exact comparisons via searchCursor on growing unclosed \(a inputs.
	countUnclosedInline := func(k int) int {
		src := strings.Repeat(`\(a `, k)
		c := newTexEndCache()
		scans := 0
		for i := 0; i < len(src); {
			if src[i] == '\\' {
				prevFrom := c.paren.from
				prevFound := c.paren.found
				_, _ = c.end(src, i)
				if prevFound == -2 || c.paren.from != prevFrom {
					scans++
				}
				i += 2
				continue
			}
			i++
		}
		return scans
	}
	if s200, s2000 := countUnclosedInline(200), countUnclosedInline(2000); s200 != 1 || s2000 != 1 {
		t.Fatalf("unclosed \\( scan count = (%d, %d), want (1, 1)", s200, s2000)
	}

	// Verify displayEnd with noEnd cache visits each line at most once across K unclosed \[ lines.
	countDisplayLines := func(k int) int {
		src := strings.Repeat("\\[a\n", k)
		lines := sourceLines(src)
		noEnd := 0
		for i := range lines {
			if _, ok := displayEnd(src, lines, i, &noEnd); ok {
				t.Fatalf("unexpected displayEnd match at %d", i)
			}
		}
		return noEnd
	}
	if got := countDisplayLines(1000); got != 1000 {
		t.Fatalf("noEnd = %d, want 1000", got)
	}
}

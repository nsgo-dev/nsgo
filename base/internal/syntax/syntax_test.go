package syntax_test

import (
	"context"
	"fmt"
	"iter"
	"sync"
	"testing"
	"time"

	"github.com/alecthomas/chroma/v3"

	"github.com/nsgo-dev/nsgo/base/diff"
	"github.com/nsgo-dev/nsgo/base/editor"
	"github.com/nsgo-dev/nsgo/base/internal/syntax"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func sameSyntaxStyle(a, b core.Style) bool {
	return a.Color == b.Color && a.FontStyle == b.FontStyle && a.FontWeight == b.FontWeight
}

func TestPaletteFollowsThemeSyntaxGroup(t *testing.T) {
	th, err := core.ParseTheme([]byte(`{ "cssVars": {
		"light": { "syntax": {
			"keyword": { "color": "#d73a49" },
			"comment": { "color": "#6a737d", "font_style": "normal" },
			"title": { "font_weight": 600 }
		} },
		"dark": { "syntax": {
			"keyword": { "color": "#ff7b72" }
		} }
	} }`))
	if err != nil {
		t.Fatal(err)
	}
	var root *core.Scope
	var got *[syntax.Kinds]core.Style
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		root = cx
		cx.SetTheme(nil)
		cx.Effect(func() { got = syntax.Palette(cx) })
		return core.View{}
	})
	if got != &syntax.Light {
		t.Fatalf("without syntax group, Palette returned %p, want &syntax.Light (%p)", got, &syntax.Light)
	}

	app.Post(func() { root.SetTheme(th) })
	app.Settle()
	if !sameSyntaxStyle(got[syntax.Keyword], core.Style{Color: core.RGB(0xd73a49)}) {
		t.Errorf("light keyword = %+v", got[syntax.Keyword])
	}
	// Word operator follows keyword while operator is unset.
	if !sameSyntaxStyle(got[syntax.Operator], core.Style{Color: core.RGB(0xd73a49)}) {
		t.Errorf("light operator fallback = %+v", got[syntax.Operator])
	}
	if !sameSyntaxStyle(got[syntax.Comment], core.Style{Color: core.RGB(0x6a737d), FontStyle: core.FontStyleNormal}) {
		t.Errorf("light comment = %+v", got[syntax.Comment])
	}
	// Only weight set: color stays built-in.
	wantTitle := syntax.Light[syntax.Title]
	wantTitle.FontWeight = 600
	if !sameSyntaxStyle(got[syntax.Title], wantTitle) {
		t.Errorf("light title = %+v, want %+v", got[syntax.Title], wantTitle)
	}
	for _, k := range []syntax.Kind{syntax.String, syntax.Number, syntax.Attr, syntax.Built, syntax.Deletion} {
		if !sameSyntaxStyle(got[k], syntax.Light[k]) {
			t.Errorf("unset kind %d = %+v, want built-in %+v", k, got[k], syntax.Light[k])
		}
	}

	// Switching appearance switches color per appearance while preserving weight/italic.
	app.Post(func() { root.SetAppearance(core.AppearanceDark) })
	app.Settle()
	if !sameSyntaxStyle(got[syntax.Keyword], core.Style{Color: core.RGB(0xff7b72)}) {
		t.Errorf("dark keyword = %+v", got[syntax.Keyword])
	}
	if !sameSyntaxStyle(got[syntax.Comment], core.Style{Color: core.RGB(0x6a737d), FontStyle: core.FontStyleNormal}) {
		t.Errorf("dark comment = %+v", got[syntax.Comment])
	}
	wantDarkTitle := syntax.Dark[syntax.Title]
	wantDarkTitle.FontWeight = 600
	if !sameSyntaxStyle(got[syntax.Title], wantDarkTitle) {
		t.Errorf("dark title = %+v, want %+v", got[syntax.Title], wantDarkTitle)
	}

	// Explicit operator key wins over keyword.
	opTheme, err := core.ParseTheme([]byte(`{ "cssVars": { "theme": { "syntax": {
		"keyword": { "color": "#d73a49" },
		"operator": { "color": "#005cc5", "font_style": "italic" }
	} } } }`))
	if err != nil {
		t.Fatal(err)
	}
	app.Post(func() { root.SetTheme(opTheme) })
	app.Settle()
	if !sameSyntaxStyle(got[syntax.Operator], core.Style{Color: core.RGB(0x005cc5), FontStyle: core.FontStyleItalic}) {
		t.Errorf("explicit operator = %+v", got[syntax.Operator])
	}
	if !sameSyntaxStyle(got[syntax.Keyword], core.Style{Color: core.RGB(0xd73a49)}) {
		t.Errorf("keyword with explicit operator = %+v", got[syntax.Keyword])
	}

	// Chroma word operators map to Operator; symbol operators stay Plain.
	if syntax.KindOf(chroma.OperatorWord) != syntax.Operator {
		t.Errorf("KindOf(OperatorWord) = %d, want Operator", syntax.KindOf(chroma.OperatorWord))
	}
	if syntax.KindOf(chroma.Operator) != syntax.Plain {
		t.Errorf("KindOf(Operator) = %d, want Plain", syntax.KindOf(chroma.Operator))
	}
	if syntax.KindNamed("operator") != syntax.Operator {
		t.Errorf("KindNamed(operator) = %d, want Operator", syntax.KindNamed("operator"))
	}
}

func TestEditorAndDiffUseThemeSyntaxColors(t *testing.T) {
	th, err := core.ParseTheme([]byte(`{ "cssVars": {
		"light": { "syntax": {
			"keyword": { "color": "#aa1122", "font_weight": 700 },
			"string": { "color": "#227733" }
		} }
	} }`))
	if err != nil {
		t.Fatal(err)
	}
	hl := fixedHighlighter{}
	var root *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		root = cx
		cx.SetTheme(th)
		return core.View{Style: core.Style{Width: core.Pt(400), Height: core.Pt(400)}, Children: []core.Node{
			editor.Editor{
				Value:       func() string { return "func \"ok\"" },
				Language:    "go",
				Highlighter: func(string) editor.Highlighter { return hl },
				Style:       core.Style{Width: core.Pt(400), Height: core.Pt(120)},
			},
			diff.DiffView{
				OldValue:    func() string { return "func \"old\"\n" },
				NewValue:    func() string { return "func \"ok\"\n" },
				Language:    "go",
				Highlighter: func(string) diff.Highlighter { return hl },
				Style:       core.Style{Width: core.Pt(400), Height: core.Pt(200)},
			},
		}}
	})
	app.Settle()

	type spanLook struct {
		color  core.Color
		weight core.FontWeight
	}
	findKeywordColors := func() []spanLook {
		var out []spanLook
		for _, v := range app.QueryMounted("text:func") {
			for _, sp := range v.Spans {
				if sp.End <= len(v.Text) && v.Text[sp.Start:sp.End] == "func" && sp.Style.Color != 0 {
					out = append(out, spanLook{color: sp.Style.Color, weight: sp.Style.Font.Weight})
				}
			}
		}
		return out
	}

	// Editor and DiffView highlight on goroutines of their own, which Settle does not wait for.
	var got []spanLook
	app.WaitUntil(5*time.Second, func() bool {
		got = findKeywordColors()
		return len(got) >= 2
	})
	for i, st := range got {
		if st.color != core.RGB(0xaa1122) || st.weight != 700 {
			t.Errorf("span %d = %+v, want color #aa1122 weight 700", i, st)
		}
	}

	app.Post(func() { root.SetTheme(nil) })
	app.Settle()
	got = findKeywordColors()
	if len(got) < 2 {
		t.Fatalf("after clearing theme: expected keyword spans, got %d", len(got))
	}
	for i, st := range got {
		if st.color != syntax.Light[syntax.Keyword].Color || st.weight == 700 {
			t.Errorf("after clearing theme: span %d = %+v, want built-in color %#x without weight 700", i, st, syntax.Light[syntax.Keyword].Color)
		}
	}
}

type fixedHighlighter struct{}

func (fixedHighlighter) Highlight(lines []string, from, to int) [][]syntax.Token {
	out := make([][]syntax.Token, to-from)
	for i := range out {
		line := lines[from+i]
		if len(line) >= 4 && line[:4] == "func" {
			out[i] = append(out[i], syntax.Token{Start: 0, End: 4, Kind: "keyword"})
		}
	}
	return out
}

var benchLexerSink chroma.Lexer

func TestSyntaxLexerCache(t *testing.T) {
	if l := syntax.Lexer(""); l != nil {
		t.Fatalf("Lexer(\"\") = %v, want nil", l)
	}
	if l := syntax.Lexer("definitely-not-a-real-language-xyz"); l != nil {
		t.Fatalf("Lexer(unknown) = %v, want nil", l)
	}
	goByName := syntax.Lexer("go")
	if goByName == nil {
		t.Fatal("Lexer(\"go\") = nil")
	}
	if syntax.Lexer("go") != goByName {
		t.Fatal("Lexer(\"go\") did not return cached lexer")
	}
	goPathA := syntax.Lexer("pkg/a/main.go")
	goPathB := syntax.Lexer("pkg/b/main.go")
	if goPathA == nil || goPathA != goPathB {
		t.Fatalf("Lexer paths for same basename did not share cached lexer: %p vs %p", goPathA, goPathB)
	}
	if syntax.Lexer("Dockerfile") == nil {
		t.Fatal("Lexer(\"Dockerfile\") = nil")
	}
	// Concurrent lookups and tokenization are race-free.
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 20 {
				l := syntax.Lexer("pkg/a/main.go")
				if l == nil {
					t.Error("concurrent Lexer returned nil")
					return
				}
				toks := syntax.LexLines(l, []string{"package main", "func main() {}"})
				if len(toks) != 2 {
					t.Errorf("LexLines len = %d, want 2", len(toks))
				}
			}
		})
	}
	wg.Wait()
}

func BenchmarkSyntaxLexer(b *testing.B) {
	names := []string{"go", "pkg/app/main.go", "Dockerfile", "src/components/App.tsx", ""}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		for _, n := range names {
			benchLexerSink = syntax.Lexer(n)
		}
	}
}

func TestLexLinesJungleAndJSONataTerminate(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"a.jungle", "???"},
		{"jungle", "???"},
		{"a.jsonata", "@#$%^&"},
		{"jsonata", "@#$%^&"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := syntax.Lexer(tc.name)
			if l == nil {
				t.Fatalf("Lexer(%q) = nil", tc.name)
			}
			type result struct {
				toks [][]syntax.Tok
				ok   bool
			}
			done := make(chan result, 1)
			go func() {
				toks, ok := syntax.LexLinesContext(context.Background(), l, []string{tc.input}, 0)
				done <- result{toks: toks, ok: ok}
			}()
			select {
			case res := <-done:
				if !res.ok {
					t.Fatalf("LexLinesContext(%q) returned ok=false", tc.name)
				}
				if len(res.toks) != 1 {
					t.Fatalf("LexLinesContext(%q) len=%d, want 1", tc.name, len(res.toks))
				}
			case <-time.After(5 * time.Second):
				t.Fatalf("LexLinesContext(%q, %q) did not finish within 5s", tc.name, tc.input)
			}
		})
	}
}

type panickingLexer struct {
	panicInTokenise bool
	cancelOnPanic   context.CancelFunc
}

func (p panickingLexer) Config() *chroma.Config                         { return &chroma.Config{Name: "panic"} }
func (p panickingLexer) SetRegistry(*chroma.LexerRegistry) chroma.Lexer { return p }
func (p panickingLexer) SetAnalyser(func(string) float32) chroma.Lexer  { return p }
func (p panickingLexer) AnalyseText(string) float32                     { return 0 }
func (p panickingLexer) Tokenise(text string, options ...chroma.TokeniseOption) (iter.Seq[chroma.Token], error) {
	if p.panicInTokenise {
		panic("tokenise failed")
	}
	return func(yield func(chroma.Token) bool) {
		if !yield(chroma.Token{Type: chroma.Keyword, Value: "func"}) {
			return
		}
		if !yield(chroma.Token{Type: chroma.Text, Value: " main()\n"}) {
			return
		}
		if p.cancelOnPanic != nil {
			p.cancelOnPanic()
		}
		panic("mid-stream lexer panic")
	}, nil
}

func TestLexLinesRecoversFromLexerPanic(t *testing.T) {
	lines := []string{"func main()", "return"}

	t.Run("mid-stream", func(t *testing.T) {
		toks, ok := syntax.LexLinesContext(context.Background(), panickingLexer{}, lines, 0)
		if !ok {
			t.Fatal("LexLinesContext returned ok=false after mid-stream panic, want ok=true")
		}
		if len(toks) != len(lines) {
			t.Fatalf("len(toks) = %d, want %d", len(toks), len(lines))
		}
		for i, lineToks := range toks {
			if len(lineToks) != 0 {
				t.Errorf("line %d = %+v, want plain (no tokens) after panic", i, lineToks)
			}
		}

		// LexLines (editor path) also recovers and returns plain lines.
		edToks := syntax.LexLines(panickingLexer{}, lines)
		if len(edToks) != len(lines) || len(edToks[0]) != 0 || len(edToks[1]) != 0 {
			t.Fatalf("LexLines = %+v, want 2 plain lines", edToks)
		}
	})

	t.Run("in-tokenise", func(t *testing.T) {
		toks, ok := syntax.LexLinesContext(context.Background(), panickingLexer{panicInTokenise: true}, lines, 0)
		if !ok {
			t.Fatal("LexLinesContext returned ok=false after Tokenise panic, want ok=true")
		}
		if len(toks) != len(lines) || len(toks[0]) != 0 || len(toks[1]) != 0 {
			t.Fatalf("LexLinesContext = %+v, want 2 plain lines", toks)
		}
	})

	t.Run("cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		toks, ok := syntax.LexLinesContext(ctx, panickingLexer{cancelOnPanic: cancel}, lines, 0)
		if ok || toks != nil {
			t.Fatalf("LexLinesContext on cancelled panic = (%+v, %v), want (nil, false)", toks, ok)
		}
	})
}

func BenchmarkLexLines1000(b *testing.B) {
	lexer := syntax.Lexer("go")
	if lexer == nil {
		b.Fatal("nil go lexer")
	}
	lines := make([]string, 1000)
	lines[0] = "package bench"
	lines[1] = ""
	lines[2] = `import "fmt"`
	lines[3] = ""
	for i := 4; i < len(lines); i++ {
		switch i % 10 {
		case 0:
			lines[i] = fmt.Sprintf("func Handler%04d(input string, limit int) (string, error) {", i)
		case 9:
			lines[i] = "}"
		case 5:
			lines[i] = fmt.Sprintf("\treturn fmt.Sprintf(\"val:%%s:%%d\", input, limit+%d), nil", i)
		default:
			lines[i] = fmt.Sprintf("\tvalue%d := limit + %d // compute step %d", i, i, i)
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		toks := syntax.LexLines(lexer, lines)
		if len(toks) != len(lines) {
			b.Fatalf("len=%d", len(toks))
		}
	}
}

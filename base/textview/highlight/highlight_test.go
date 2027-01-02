package highlight

import (
	"iter"
	"testing"
	"time"

	"github.com/alecthomas/chroma/v3"

	"github.com/nsgo-dev/nsgo/base/internal/syntax"
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestTokens(t *testing.T) {
	code := "// hi\nfunc main() { x := \"s\" + 42 }"
	got := map[string]syntax.Kind{}
	for _, tk := range tokens("go", code) {
		got[code[tk.start:tk.end]] = tk.kind
	}
	for text, want := range map[string]syntax.Kind{"// hi": syntax.Comment, "func": syntax.Keyword, "main": syntax.Title, `"s"`: syntax.String, "42": syntax.Number} {
		if got[text] != want {
			t.Errorf("%q is %d, want %d (all: %v)", text, got[text], want, got)
		}
	}
	if tokens("no-such-language", code) != nil || tokens("", code) != nil {
		t.Error("an unknown language was colored")
	}
	e := tokensEntry("go", code)
	l1, l2 := e.highlights(&syntax.Light), e.highlights(&syntax.Light)
	if len(l1) == 0 || &l1[0] != &l2[0] {
		t.Error("repeated light highlight reads did not share the same backing slice")
	}
	d1, d2 := e.highlights(&syntax.Dark), e.highlights(&syntax.Dark)
	if len(d1) == 0 || &d1[0] != &d2[0] {
		t.Error("repeated dark highlight reads did not share the same backing slice")
	}
}

func TestNewLexesUnmeasuredLanguagesOffTheEngine(t *testing.T) {
	// Keep the language cold even when this test repeats in one process.
	speeds.Delete("python")
	cache.Lock()
	clear(cache.entries)
	cache.order = nil
	cache.Unlock()
	var last []textview.Highlight
	var first []textview.Highlight
	calls := 0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		h := New(cx)
		return textview.TextView{Markdown: "```python\ndef f(x):\n    return x  # done\n```",
			Highlighter: func(c textview.CodeBlock) []textview.Highlight {
				calls++
				last = h(c)
				if calls == 1 {
					first = last
				}
				return last
			}}
	})
	// Start settles the app and may already apply the background result.
	// Only the first call must leave the unmeasured block plain.
	if calls == 0 || len(first) != 0 {
		t.Fatal("a language never measured was lexed on the engine goroutine")
	}
	for i := 0; i < 200 && len(last) == 0; i++ {
		time.Sleep(5 * time.Millisecond)
		app.Settle()
	}
	if len(last) == 0 || calls < 2 {
		t.Fatalf("the block was not colored once lexed (%d calls)", calls)
	}
	if _, ok := speeds.Load("python"); !ok {
		t.Error("python's speed was not measured")
	}
}

func TestNewUsesThemeSyntaxColors(t *testing.T) {
	// Cache the exact block so the first render is independent of measured lexer speed.
	const code = "// hi\nfunc f() {}"
	tokensEntry("go", code)
	custom, err := core.ParseTheme([]byte(`{ "cssVars": {
		"light": { "syntax": {
			"keyword": { "color": "#d73a49", "font_weight": 600 },
			"comment": { "color": "#6a737d", "font_style": "normal" }
		} },
		"dark": { "syntax": {
			"keyword": { "color": "#ff7b72" }
		} }
	} }`))
	if err != nil {
		t.Fatal(err)
	}
	var rootScope *core.Scope
	var last []textview.Highlight
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		rootScope = cx
		cx.SetTheme(custom)
		h := New(cx)
		return textview.TextView{
			Markdown: "```go\n" + code + "\n```",
			Highlighter: func(c textview.CodeBlock) []textview.Highlight {
				last = h(c)
				return last
			},
		}
	})
	styleFor := func(substr string) (core.Style, bool) {
		for _, hl := range last {
			if hl.End <= len(code) && code[hl.Start:hl.End] == substr {
				return hl.Style, true
			}
		}
		return core.Style{}, false
	}
	kw, ok := styleFor("func")
	if !ok || kw.Color != core.RGB(0xd73a49) || kw.FontWeight != 600 {
		t.Fatalf("light keyword = %+v (ok=%v)", kw, ok)
	}
	cm, ok := styleFor("// hi")
	if !ok || cm.Color != core.RGB(0x6a737d) || cm.FontStyle != core.FontStyleNormal {
		t.Fatalf("light comment = %+v (ok=%v)", cm, ok)
	}
	app.Post(func() { rootScope.SetAppearance(core.AppearanceDark) })
	app.Settle()
	kw, _ = styleFor("func")
	if kw.Color != core.RGB(0xff7b72) || kw.FontWeight != 600 {
		t.Fatalf("dark keyword = %+v", kw)
	}
	app.Post(func() { rootScope.SetTheme(nil) })
	app.Settle()
	kw, _ = styleFor("func")
	wantDark := syntax.Dark[syntax.Keyword]
	if kw.Color != wantDark.Color || kw.FontStyle != wantDark.FontStyle || kw.FontWeight != wantDark.FontWeight {
		t.Fatalf("after clearing theme: keyword = %+v, want %+v", kw, wantDark)
	}
}

func TestTokensPreservesCRLFOffsets(t *testing.T) {
	code := "// hi\r\nfunc main() {}"
	got := map[string]syntax.Kind{}
	for _, tk := range tokens("go", code) {
		got[code[tk.start:tk.end]] = tk.kind
	}
	if got["func"] != syntax.Keyword {
		t.Errorf("func with CRLF = %d, want Keyword (all: %v)", got["func"], got)
	}
	if got["main"] != syntax.Title {
		t.Errorf("main with CRLF = %d, want Title (all: %v)", got["main"], got)
	}
}

func TestJungleAndJSONataTerminate(t *testing.T) {
	cases := []struct {
		lang  string
		input string
	}{
		{"jungle", "???"},
		{"jsonata", "@#$%^&"},
	}
	for _, tc := range cases {
		t.Run(tc.lang, func(t *testing.T) {
			if coalescedLexer(tc.lang) == nil {
				t.Fatalf("coalescedLexer(%q) = nil", tc.lang)
			}
			done := make(chan struct{})
			go func() {
				_ = lex(tc.lang, tc.input)
				close(done)
			}()
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				t.Fatalf("lex(%q, %q) did not finish within 5s", tc.lang, tc.input)
			}
		})
	}
}

type panickingLexer struct {
	panicInTokenise bool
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
		panic("mid-stream lexer panic")
	}, nil
}

func TestLexRecoversFromLexerPanic(t *testing.T) {
	const code = "func main() {}"
	if got := lexWith(panickingLexer{}, code); got != nil {
		t.Fatalf("lexWith(mid-stream panic) = %+v, want nil (plain text)", got)
	}
	if got := lexWith(panickingLexer{panicInTokenise: true}, code); got != nil {
		t.Fatalf("lexWith(Tokenise panic) = %+v, want nil (plain text)", got)
	}

	// End-to-end through New(cx): background lexing recovers and leaves the block plain.
	const lang = "nsgo-test-panicking-lexer"
	coalescedLexers.Store(lang, panickingLexer{})
	t.Cleanup(func() {
		coalescedLexers.Delete(lang)
		speeds.Delete(lang)
		cache.Lock()
		delete(cache.entries, [2]string{lang, code})
		cache.Unlock()
	})

	var last []textview.Highlight
	calls := 0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		h := New(cx)
		return textview.TextView{
			Markdown: "```" + lang + "\n" + code + "\n```",
			Highlighter: func(c textview.CodeBlock) []textview.Highlight {
				calls++
				last = h(c)
				return last
			},
		}
	})
	app.WaitUntil(5*time.Second, func() bool {
		_, ok := cachedEntry(lang, code)
		return ok
	})
	app.Settle()
	if calls == 0 {
		t.Fatal("highlighter was never called")
	}
	if len(last) != 0 {
		t.Fatalf("highlights after panicking lexer = %+v, want empty (plain text)", last)
	}
}

package websource_test

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// TestEvaluateOnAPageThatRefusesEval evaluates in a page whose Content Security Policy allows no eval and no inline script and which takes only Trusted Types, as strict sites do (#5694): every answer comes, once, and a script that does not parse ends with an error rather than the timeout.
func TestEvaluateOnAPageThatRefusesEval(t *testing.T) {
	app, page := startPage(t, core.WebHTML(`<!doctype html><title>Strict</title><meta http-equiv="Content-Security-Policy" content="script-src 'self'; require-trusted-types-for 'script'"><script>document.title = "inline"</script><body>strict</body>`, ""))
	page.loaded(t, app, `"strict"`, false)
	type answer struct {
		json string
		err  error
	}
	const syntax = "SyntaxError: "
	for _, c := range []struct{ script, json, err string }{
		{script: `(() => { try { return eval("1") } catch { return "refused" } })()`, json: `"refused"`},
		{script: `document.title`, json: `"Strict"`},
		{script: `1, 2`, json: `2`},
		{script: `{a: [1, "two"]}`, json: `{"a":[1,"two"]}`},
		{script: `undefined`, json: `null`},
		{script: `window.kept = 3`, json: `3`},
		{script: `this.kept`, json: `3`},
		{script: `Promise.resolve({ok: true})`, json: `{"ok":true}`},
		{script: `new Promise((done) => setTimeout(done, 20, "later"))`, json: `"later"`},
		{script: "document.title // the title", json: `"Strict"`},
		{script: " document.title;\n", json: `"Strict"`},
		{script: `"</script>é"`, json: `"</script>é"`},
		{script: "\"a\u2028b\"", json: "\"a\u2028b\""},
		{script: `missing()`, err: "missing"},
		{script: `(() => { throw new Error("thrown") })()`, err: "thrown"},
		{script: `Promise.reject(new Error("rejected"))`, err: "rejected"},
		{script: `() => 1`, err: "no JSON value"},
		{script: `(() => { const a = {}; a.a = a; return a })()`, err: "c"},
		{script: `1 +`, err: syntax},
		{script: `const a = 1; a`, err: syntax},
		{script: `1)`, err: syntax},
		{script: `"unended`, err: syntax},
		{script: `/* unended`, err: syntax},
		{script: ``, err: syntax},
		// What does not parse leaves the page as it was.
		{script: `Object.getOwnPropertyNames(window).filter((name) => name.includes("nsgo-evaluate")).length`, json: `0`},
	} {
		// WebView2 lets a script the app runs use eval whatever the page's policy says, so the page's refusal shows only elsewhere.
		if runtime.GOOS == "windows" && c.json == `"refused"` {
			continue
		}
		answers := make(chan answer, 2)
		page.scope.Post(func() {
			page.ref.Evaluate(c.script, func(json string, err error) { answers <- answer{json, err} })
		})
		app.WaitUntil(5*time.Second, func() bool { return len(answers) > 0 })
		app.Settle()
		got := <-answers
		switch {
		case c.err == "" && (got.err != nil || got.json != c.json):
			t.Errorf("%q answered %s, %v; want %s", c.script, got.json, got.err, c.json)
		case c.err != "" && (got.err == nil || !strings.Contains(got.err.Error(), c.err)):
			t.Errorf("%q answered %s, %v; want an error with %q", c.script, got.json, got.err, c.err)
		}
		if len(answers) != 0 {
			t.Errorf("%q answered again: %+v", c.script, <-answers)
		}
	}
}

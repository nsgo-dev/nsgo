package base_test

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

func hintOf(t *testing.T, href string) (head, rest string) {
	t.Helper()
	h, ok := base.LinkHintOf(href, "")
	if !ok {
		t.Fatalf("no hint for %q", href)
	}
	return h.Head, h.Rest
}

func TestLinkHintShowsAShortURLWhole(t *testing.T) {
	for _, c := range []struct{ href, head, rest string }{
		{"https://example.com/docs", "https://example.com", "/docs"},
		{"https://example.com", "https://example.com", "/"},
		{"HTTPS://Example.COM/Docs?q=1#top", "https://example.com", "/Docs?q=1#top"},
		{"mailto:ada@example.com", "mailto:", "ada@example.com"},
		{"myapp://router/stock/700.HK", "myapp://router", "/stock/700.HK"},
		{"http://[2001:db8::1]:8080/status", "http://[2001:db8::1]:8080", "/status"},
		{"//cdn.example.com:8443/a.js", "//cdn.example.com:8443", "/a.js"},
		{"docs/intro", "", "docs/intro"},
		{"#install", "", "#install"},
		{"My%20Docs/%E8%8D%89%E7%A8%BF?v=1", "", "My Docs/草稿?v=1"},
		{"file:///Users/ada/My%20Docs/a%2Fb.txt", "file://", "/Users/ada/My Docs/a%2Fb.txt"},
	} {
		if head, rest := hintOf(t, c.href); head != c.head || rest != c.rest {
			t.Errorf("%q: %q + %q, want %q + %q", c.href, head, rest, c.head, c.rest)
		}
	}
}

func TestLinkHintCutsTheMiddleOfAPathNeverTheHost(t *testing.T) {
	long := "https://docs.example.com/" + strings.Repeat("section/", 12) + "guide?utm_source=newsletter&page=2"
	head, rest := hintOf(t, long)
	if head != "https://docs.example.com" || !strings.HasPrefix(rest, "/section") || !strings.Contains(rest, "…") || !strings.HasSuffix(rest, "page=2") {
		t.Fatalf("%q + %q: the host must stay whole, the path's start and the query's end kept", head, rest)
	}
	if n := utf8.RuneCountInString(head + rest); n != 64 {
		t.Errorf("the line is %d characters, want 64", n)
	}
	host := strings.Repeat("login-secure-account-update.", 3) + "example.com"
	head, rest = hintOf(t, "https://"+host+":8443/a/very/long/path/to/somewhere/else")
	if head != "https://"+host+":8443" {
		t.Errorf("a long host is cut: %q", head)
	}
	if utf8.RuneCountInString(rest) != 13 || !strings.HasPrefix(rest, "/a/") || !strings.Contains(rest, "…") {
		t.Errorf("past a long host the rest keeps 12 characters and its ellipsis: %q", rest)
	}
}

func TestLinkHintShowsWhatAURLHides(t *testing.T) {
	for _, c := range []struct{ href, head string }{
		// A Cyrillic а passing for a Latin a, and an international host.
		{"https://аpple.com/", "https://xn--pple-43d.com"},
		{"https://münchen.de/", "https://xn--mnchen-3ya.de"},
		// A long user:password@ cannot push the real host out of sight.
		{"https://www.bank.example.com.account-verify-now@evil.example/", "https://www.bank.exampl…@evil.example"},
	} {
		if head, _ := hintOf(t, c.href); head != c.head {
			t.Errorf("%q: head %q, want %q", c.href, head, c.head)
		}
	}
	// A character that turns text around shows as its escapes.
	if _, rest := hintOf(t, "docs/‮txt.exe"); rest != "docs/%E2%80%AEtxt.exe" {
		t.Errorf("a bidi override shows as %q", rest)
	}
	if _, ok := base.LinkHintOf("  ", ""); ok {
		t.Error("a link going nowhere has a hint")
	}
	if h, ok := base.LinkHintOf("", " Read me "); !ok || h != (base.LinkHint{Title: "Read me"}) {
		t.Errorf("a titled link without a destination: %+v, %v", h, ok)
	}
}

func hintText(h base.LinkHint) core.Node {
	return core.Text{Content: h.Title + "|" + h.Head + "|" + h.Rest, TestID: "hint"}
}

func TestLinkShowsWhereItGoesWhileThePointerRests(t *testing.T) {
	var href *core.Signal[string]
	app := startDesktop(t, func(cx *core.Scope) core.Node {
		href = core.NewSignal(cx, "https://nsgo.dev/docs")
		return core.View{Style: core.Style{FlexGrow: 1, AlignItems: core.AlignStart, Padding: core.All(40)}, Children: []core.Node{
			base.Link{TestID: "link", HrefFunc: href.Get, Title: "Docs", LinkHint: hintText, OpenWith: base.LinkOpenApp,
				Style: core.Style{Height: core.Pt(20)}, Children: []core.Node{core.Text{Content: "Read"}}},
		}}
	})
	if app.Exists("id:hint") {
		t.Fatal("the hint shows before the pointer rests on the link")
	}
	app.Hover("id:link")
	app.Advance(600 * time.Millisecond)
	if got := app.Find("id:hint").Text; got != "Docs|https://nsgo.dev|/docs" {
		t.Fatalf("hint %q", got)
	}
	app.Post(func() { href.Set("https://example.com/") })
	app.Settle()
	if got := app.Find("id:hint").Text; got != "Docs|https://example.com|/" {
		t.Fatalf("the hint does not follow HrefFunc: %q", got)
	}
	app.HoverOut()
	app.Settle()
	if app.Exists("id:hint") {
		t.Fatal("the hint stays after the pointer left")
	}
}

func TestLinkReportsTheModifierKeysOfItsPress(t *testing.T) {
	var got core.Modifiers
	app := startDesktop(t, func(cx *core.Scope) core.Node {
		return base.Link{TestID: "link", Href: "https://nsgo.dev", OpenWith: base.LinkOpenApp, OnPress: func(e core.PressEvent) { got = e.Modifiers },
			Style: core.Style{Height: core.Pt(20)}, Children: []core.Node{core.Text{Content: "Read"}}}
	})
	app.PressWith("id:link", core.Modifiers{Platform: true})
	if !got.Platform {
		t.Fatalf("modifiers %+v, want Platform", got)
	}
}

package driver

import (
	"errors"
	"math"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWebOrigin(t *testing.T) {
	for raw, want := range map[string]string{
		"https://Example.COM/a?b#c":       "https://example.com",
		"https://example.com:443/":        "https://example.com",
		"http://example.com:8080/":        "http://example.com:8080",
		"http://user:pw@[::1]:80/x":       "http://[::1]",
		"app://bundle/index.html":         "app://bundle",
		"file:///Users/me/app/index.html": "file://",
		"blob:https://example.com/1234":   "https://example.com",
		"about:blank":                     "null",
		"about:srcdoc":                    "null",
		"data:text/html,<p>":              "null",
		"":                                "",
		"example.com":                     "null",
		"https://exa mple.com/":           "null",
	} {
		if got := WebOrigin(raw); got != want {
			t.Errorf("WebOrigin(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestWebUserAgent(t *testing.T) {
	if got := WebUserAgent("Mozilla/5.0", "Test/1"); got != "Mozilla/5.0 Test/1" {
		t.Fatalf("WebUserAgent = %q", got)
	}
	if got := WebUserAgent("", "Test/1"); got != "Test/1" {
		t.Fatalf("empty WebUserAgent = %q", got)
	}
}

func TestWebSourceShows(t *testing.T) {
	for _, c := range []struct {
		source WebSource
		url    string
		want   bool
	}{
		{WebSource{HTML: "<p>"}, "about:blank", true},
		{WebSource{HTML: "<p>"}, "about:blank#top", true},
		{WebSource{HTML: "<p>"}, "about:srcdoc", true},
		{WebSource{HTML: "<p>"}, "data:text/html,<p>", false},
		{WebSource{HTML: "<p>"}, "blob:null/1234", false},
		{WebSource{HTML: "<p>"}, "", false},
		{WebSource{HTML: "<p>", BaseURL: "app://bundle/"}, "app://bundle/", true},
		{WebSource{HTML: "<p>", BaseURL: "app://bundle/"}, "about:blank", false},
		{WebSource{Src: "data:text/html,<p>hi</p>"}, "data:text/html,%3Cp%3Ehi%3C/p%3E", true},
		{WebSource{Src: "data:text/html,<p>hi</p>"}, "data:text/html,<p>evil</p>", false},
		{WebSource{Src: "data:text/html,<p>hi</p>"}, "about:blank", false},
		{WebSource{}, "about:blank", true},
		{WebSource{}, "about:blank#top", true},
		{WebSource{}, "data:text/html,<p>", false},
		{WebSource{}, "about:srcdoc", false},
	} {
		if got := c.source.Shows(c.url); got != c.want {
			t.Errorf("%+v.Shows(%q) = %v, want %v", c.source, c.url, got, c.want)
		}
	}
}

func TestResolveWebSource(t *testing.T) {
	blank := WebSource{Src: "about:blank"}
	for _, c := range []struct{ source, want WebSource }{
		{WebSource{}, blank},
		{WebSource{BaseURL: "https://app.example/"}, blank},
		{WebSource{Src: "https://app.example/"}, WebSource{Src: "https://app.example/"}},
		{WebSource{HTML: "<p>", BaseURL: "app://bundle/"}, WebSource{HTML: "<p>", BaseURL: "app://bundle/"}},
	} {
		if got := ResolveWebSource(c.source); got != c.want {
			t.Errorf("ResolveWebSource(%+v) = %+v, want %+v", c.source, got, c.want)
		}
		if got := c.source.Origin(); got != c.want.Origin() {
			t.Errorf("%+v.Origin() = %q, want %q", c.source, got, c.want.Origin())
		}
	}
	if got := (WebSource{}).Origin(); got != "null" {
		t.Errorf("an empty source's origin is %q, want null", got)
	}
}

// A backend that has no page to run an Evaluate in answers it itself, from the script's marker.
func TestWebEvaluateMarker(t *testing.T) {
	for _, marker := range []string{"nsgo-evaluate:0123abcd:", `odd "quoted\" marker`} {
		scripts := WebEvaluateScripts(`"nsgo-evaluate:ffff:" + 1`, marker)
		got, ok := WebEvaluateMarker(scripts[0])
		if !ok || got != marker {
			t.Errorf("the marker of a script after %q is %q, %v", marker, got, ok)
		}
		if WebEvaluateFollows(scripts[0]) {
			t.Error("the first script follows itself")
		}
		// One answer is enough: the others are known, and have no marker to answer.
		for _, script := range scripts[1:] {
			if _, ok := WebEvaluateMarker(script); ok || !WebEvaluateFollows(script) {
				t.Errorf("%q has a marker (%v) or does not follow the first", script, ok)
			}
		}
		if _, err := WebEvaluateAnswer(WebEvaluateFailure(marker, "no page")[len(marker):]); err == nil || err.Error() != "no page" {
			t.Errorf("a failure answers %v", err)
		}
		if _, err := WebEvaluateAnswer(WebEvaluateUnsupported(marker, "no web view")[len(marker):]); !errors.Is(err, errors.ErrUnsupported) {
			t.Errorf("an unsupported failure answers %v, want errors.ErrUnsupported", err)
		}
	}
	for _, script := range []string{`window.nsgo.postMessage("nsgo-evaluate:ffff:")`, "", WebMessageScript("x")} {
		if marker, ok := WebEvaluateMarker(script); ok {
			t.Errorf("%q has a marker, %q", script, marker)
		}
	}
}

// A page's Content Security Policy may refuse eval, so the script is source in a script of its own, which a comment at its end, a semicolon or invalid UTF-8 leaves whole.
func TestWebEvaluateScriptsHoldSource(t *testing.T) {
	for script, want := range map[string]string{
		"1 // one":          "(() => (\n1 // one\n));",
		" document.title; ": "(() => (\n document.title\n));",
		"\"</script>\xff\"": "(() => (\n\"</script>\uFFFD\"\n));",
	} {
		scripts := WebEvaluateScripts(script, "m:")
		if !strings.HasSuffix(scripts[1], want) {
			t.Errorf("%q runs in %q, want its end %q", script, scripts[1], want)
		}
		for _, s := range scripts {
			if strings.Contains(s, "eval)") || strings.Contains(s, "eval(") {
				t.Errorf("%q calls eval", s)
			}
		}
	}
}

// A page picks its message's length, which must leave a dialog's buttons on the screen.
func TestWebDialogTextIsCutShort(t *testing.T) {
	for _, c := range []struct{ text, want string }{
		{"", ""},
		{"Delete the file?\nIt is gone for good.", "Delete the file?\nIt is gone for good."},
		{strings.Repeat("é", 1000), strings.Repeat("é", 1000)},
		{strings.Repeat("é", 1001), strings.Repeat("é", 1000) + "…"},
		{strings.Repeat("a\n", 30), strings.TrimSuffix(strings.Repeat("a\n", 20), "\n") + "…"},
	} {
		if got := WebDialogText(c.text); got != c.want {
			t.Errorf("WebDialogText(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}

func TestNavigableHoldsPageSchemes(t *testing.T) {
	base := WebConfig{Restricted: true, Hosts: "ok.com", SchemeHandlers: map[string]WebSchemeHandler{"app": nil}}
	for _, c := range []struct {
		schemes string
		url     string
		page    bool // Navigable: a page's own navigation
		source  bool // SourceNavigable: the app's own load
	}{
		{"about blob data", "about:blank", true, true},
		{"about blob data", "data:text/html,x", true, true},
		{"blob", "blob:https://ok.com/id", true, true},
		{"blob", "about:blank", false, true},
		{"blob", "about:srcdoc", false, true},
		{"blob", "data:text/html,x", false, true},
		{"blob", "DATA:text/html,x", false, true},
		{"", "blob:https://ok.com/id", false, true},
		{"", "https://ok.com/", true, true},
		{"", "https://evil.io/", false, false},
		{"", "file:///etc/hosts", false, false},
		{"", "javascript:alert(1)", false, false},
		{"", "app://settings/index.html", true, true},
	} {
		cfg := base
		cfg.Schemes = c.schemes
		if got := cfg.Navigable(c.url); got != c.page {
			t.Errorf("Schemes %q: Navigable(%q) = %v, want %v", c.schemes, c.url, got, c.page)
		}
		if got := cfg.SourceNavigable(c.url); got != c.source {
			t.Errorf("Schemes %q: SourceNavigable(%q) = %v, want %v", c.schemes, c.url, got, c.source)
		}
	}
	var open WebConfig
	if !open.Navigable("data:text/html,x") || !open.SourceNavigable("https://evil.io/") {
		t.Error("an unrestricted view refuses a navigation")
	}
}

// TestRefusedSource checks both what the app's own load names, its Src or its HTML's BaseURL, failing closed on what does not parse.
func TestRefusedSource(t *testing.T) {
	held := WebConfig{Restricted: true, Hosts: "ok.com *.ok.com"}
	for _, c := range []struct {
		src  WebSource
		want string
	}{
		{WebSource{}, ""},
		{WebSource{Src: "https://ok.com/"}, ""},
		{WebSource{Src: "https://a.ok.com/"}, ""},
		{WebSource{Src: "about:blank"}, ""},
		{WebSource{Src: "data:text/html,x"}, ""},
		{WebSource{HTML: "<p>x</p>"}, ""},
		{WebSource{HTML: "<p>x</p>", BaseURL: "https://ok.com/dir/"}, ""},
		{WebSource{HTML: "<p>x</p>", BaseURL: "about:blank"}, ""},
		{WebSource{Src: "https://evil.io/"}, "https://evil.io/"},
		{WebSource{Src: `https://evil.io\@ok.com/`}, `https://evil.io\@ok.com/`},
		{WebSource{Src: " https://ok.com/"}, " https://ok.com/"},
		{WebSource{Src: "//ok.com/"}, "//ok.com/"},
		{WebSource{Src: "file:///etc/hosts"}, "file:///etc/hosts"},
		{WebSource{HTML: "<p>x</p>", BaseURL: "https://evil.io/"}, "https://evil.io/"},
		{WebSource{HTML: "<p>x</p>", BaseURL: "file:///android_asset/"}, "file:///android_asset/"},
	} {
		if got := held.RefusedSource(c.src); got != c.want {
			t.Errorf("RefusedSource(%+v) = %q, want %q", c.src, got, c.want)
		}
		if got := (&WebConfig{}).RefusedSource(c.src); got != "" {
			t.Errorf("an unrestricted view refuses %+v: %q", c.src, got)
		}
	}
}

func TestWebSchemeHeader(t *testing.T) {
	resp := &WebSchemeResponse{Headers: map[string]string{"content-type": "text/html", "X-Allow": "yes"}}
	if got := resp.Header("Content-Type"); got != "text/html" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := resp.Header("x-allow"); got != "yes" {
		t.Errorf("x-allow = %q", got)
	}
	if got := resp.Header("Missing"); got != "" {
		t.Errorf("Missing = %q", got)
	}
	var nilResp *WebSchemeResponse
	if got := nilResp.Header("Any"); got != "" {
		t.Errorf("nil response's Any = %q", got)
	}
}

func TestIntersectSchemes(t *testing.T) {
	for _, c := range []struct {
		a, b []string
		want string
	}{
		{[]string{"data", "blob"}, []string{"blob", "about"}, "blob"},
		{[]string{"DATA", "Blob", "javascript"}, PageSchemes, "blob data"},
		{nil, PageSchemes, ""},
		{PageSchemes, PageSchemes, "about blob data"},
	} {
		if got := strings.Join(IntersectSchemes(c.a, c.b), " "); got != c.want {
			t.Errorf("IntersectSchemes(%q, %q) = %q, want %q", c.a, c.b, got, c.want)
		}
	}
}

// TestWebRecoveryReloadsOncePerLoadedPage loads a page again after its content process ends, but not after it ends again before that page loads.
func TestWebRecoveryReloadsOncePerLoadedPage(t *testing.T) {
	var r WebRecovery
	if !r.Gone() {
		t.Fatal("the first end did not reload")
	}
	if r.Gone() {
		t.Fatal("an end before the reload loaded reloaded again")
	}
	r.Loaded()
	if !r.Gone() {
		t.Fatal("an end after the page loaded did not reload")
	}
}

func TestWebProcessGoneEvent(t *testing.T) {
	ev := WebProcessGoneEvent("https://example.com/", "WKErrorDomain", 2, "crashed")
	f, ok := ev.Data.(*WebFailure)
	if ev.Kind != EventError || !ok || !errors.Is(f.Err, ErrWebProcessGone) || f.Domain != "WKErrorDomain" || f.Code != 2 ||
		ev.Navigation.URL != "https://example.com/" || ev.Text != ErrWebProcessGone.Error()+": crashed" {
		t.Fatalf("event %+v, failure %+v", ev, f)
	}
	if ev := WebProcessGoneEvent("", "", 0, ""); ev.Text != ErrWebProcessGone.Error() {
		t.Fatalf("text %q without a reason", ev.Text)
	}
}

func TestSanitizeWebDownloadFilename(t *testing.T) {
	for raw, want := range map[string]string{
		"":                                 "download",
		".":                                "download",
		"..":                               "download",
		"/":                                "download",
		`\`:                                "download",
		`C:\`:                              "download",
		"C:":                               "download",
		"/etc/passwd":                      "passwd",
		"../a/b.txt":                       "b.txt",
		`C:\Users\me\Downloads\report.pdf`: "report.pdf",
		`..\..\secret.txt`:                 "secret.txt",
		"my report.pdf":                    "my report.pdf",
		"bad\x00name.txt":                  "download",
	} {
		if got := SanitizeWebDownloadFilename(raw); got != want {
			t.Errorf("SanitizeWebDownloadFilename(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestWebDownloadStagePath(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "report.pdf")
	stage := WebDownloadStagePath(dest, "dl-1")
	if filepath.Dir(stage) != filepath.Dir(dest) {
		t.Fatalf("stage dir = %q, want %q", filepath.Dir(stage), filepath.Dir(dest))
	}
	if stage == dest || !strings.HasPrefix(filepath.Base(stage), ".") || !strings.HasSuffix(stage, ".part") {
		t.Fatalf("stage path = %q, want hidden sibling .part file", stage)
	}
}

func TestWebDownloadDecisions(t *testing.T) {
	var d WebDownloadDecisions
	gotPath, ok := d.Wait("dl-1", time.Second, func() {
		go func() {
			d.Answer(WebDownloadDecision{ID: "dl-1", Path: "/tmp/out.pdf"})
			// Second answer for the same ID is a safe no-op.
			d.Answer(WebDownloadDecision{ID: "dl-1", Path: "/tmp/other.pdf"})
		}()
	})
	if !ok || gotPath != "/tmp/out.pdf" {
		t.Fatalf("Wait = (%q, %v), want (/tmp/out.pdf, true)", gotPath, ok)
	}

	gotPath, ok = d.Wait("dl-timeout", 20*time.Millisecond, func() {})
	if ok || gotPath != "" {
		t.Fatalf("Wait timeout = (%q, %v), want (\"\", false)", gotPath, ok)
	}
	// Late answer after timeout must not block.
	d.Answer(WebDownloadDecision{ID: "dl-timeout", Path: "/tmp/late.pdf"})
}

func TestHostCoversRefusesEmptySubdomainLabels(t *testing.T) {
	for _, c := range []struct {
		pattern, host string
		want          bool
	}{
		{"*.shop.example", "a.shop.example", true},
		{"*.shop.example", "a.b.shop.example", true},
		{"*.shop.example", "shop.example", false},
		{"*.shop.example", "evilshop.example", false},
		{"*.shop.example", ".shop.example", false},
		{"*.shop.example", "..shop.example", false},
		{"*.shop.example", "a..shop.example", false},
		{"*.shop.example", ".a.shop.example", false},
		{"*.shop.example", "a.b..shop.example", false},
		{"*.shop.example", "*.shop.example", true},
		{"*", "anything.example", true},
		{"shop.example", "shop.example", true},
	} {
		if got := HostCovers(c.pattern, c.host); got != c.want {
			t.Errorf("HostCovers(%q, %q) = %v, want %v", c.pattern, c.host, got, c.want)
		}
	}
	for _, bad := range []string{".shop.example", "..shop.example", "a..shop.example", ".a.shop.example"} {
		if AllowsHost([]string{"*.shop.example"}, bad) {
			t.Errorf("AllowsHost([*.shop.example], %q) = true, want false", bad)
		}
	}
	if !AllowsHost([]string{"*.shop.example"}, "a.b.shop.example.") {
		t.Error("AllowsHost should accept valid trailing-dot subdomain")
	}
	rules := (&WebSubresources{Hosts: []string{"*.shop.example"}}).ContentRules()
	if !strings.Contains(rules, `([^./:@]+\\.)+shop\\.example`) {
		t.Errorf("ContentRules wildcard pattern should require non-empty labels, got %s", rules)
	}
}

func TestWebSnapshotWidthHelpers(t *testing.T) {
	nan := Points(math.NaN())
	inf := Points(math.Inf(1))
	for _, w := range []Points{0, -1, -100, nan, inf, Points(math.Inf(-1))} {
		if WebSnapshotWidthValid(w) {
			t.Errorf("WebSnapshotWidthValid(%v) = true, want false", w)
		}
		if got := WebSnapshotScale(200, w); got != 1 {
			t.Errorf("WebSnapshotScale(200, %v) = %g, want 1", w, got)
		}
		if dstW, dstH, scaled := WebSnapshotSize(400, 300, 2, w); dstW != 400 || dstH != 300 || scaled {
			t.Errorf("WebSnapshotSize(400, 300, 2, %v) = (%d, %d, %v), want (400, 300, false)", w, dstW, dstH, scaled)
		}
	}
	for _, w := range []Points{200, 250, 500} {
		if !WebSnapshotWidthValid(w) {
			t.Errorf("WebSnapshotWidthValid(%v) = false, want true", w)
		}
		if got := WebSnapshotScale(200, w); got != 1 {
			t.Errorf("WebSnapshotScale(200, %v) = %g, want 1 (never enlarge)", w, got)
		}
		if dstW, dstH, scaled := WebSnapshotSize(400, 300, 2, w); dstW != 400 || dstH != 300 || scaled {
			t.Errorf("WebSnapshotSize(400, 300, 2, %v) = (%d, %d, %v), want (400, 300, false)", w, dstW, dstH, scaled)
		}
	}
	if got := WebSnapshotScale(200, 100); got != 0.5 {
		t.Errorf("WebSnapshotScale(200, 100) = %g, want 0.5", got)
	}
	if dstW, dstH, scaled := WebSnapshotSize(2400, 1520, 2, 248); dstW != 496 || dstH != 314 || !scaled {
		t.Errorf("WebSnapshotSize(2400, 1520, 2, 248) = (%d, %d, %v), want (496, 314, true)", dstW, dstH, scaled)
	}
	if dstW, dstH, scaled := WebSnapshotSize(400, 300, 2, 0.01); dstW != 1 || dstH != 1 || !scaled {
		t.Errorf("WebSnapshotSize(400, 300, 2, 0.01) = (%d, %d, %v), want (1, 1, true)", dstW, dstH, scaled)
	}
}

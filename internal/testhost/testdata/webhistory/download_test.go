package webhistory_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestRestrictedWebViewDownloadKeepsPage(t *testing.T) {
	if !strings.HasPrefix(nsgotest.Target(), "ios") && nsgotest.Target() != "macos" {
		t.Skip("checks Apple's navigation policy")
	}
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/file" {
			requests.Add(1)
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Disposition", "attachment; filename=file.bin")
			fmt.Fprint(w, "bytes")
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, "<!doctype html><body>owned</body>")
	}))
	defer server.Close()
	app, page := startHistory(t, core.WebSrc(server.URL+"/owned"))
	page.load(t, app, 1, "owned")
	app.Drag("history")

	file := server.URL + "/file"
	link := func(download bool) string {
		attr := ""
		if download {
			attr = " a.download='x.bin';"
		}
		return fmt.Sprintf("(() => { const a=document.createElement('a'); a.href=%q;%s document.body.append(a); a.click(); return true })()", file, attr)
	}
	form := func(method string) string {
		return fmt.Sprintf(`(() => { const f=document.createElement('form'); f.method=%q; f.action=%q; document.body.append(f); f.submit(); return true })()`, method, file)
	}
	for _, c := range []struct {
		name        string
		script      string
		waitRequest bool
	}{
		{"link download", link(true), false},
		{"link", link(false), true},
		{"location", fmt.Sprintf("location.href=%q", file), true},
		{"GET form", form("GET"), true},
		{"POST form", form("POST"), true},
	} {
		before := requests.Load()
		page.scope.Post(func() { page.ref.InjectJavaScript(c.script) })
		if c.waitRequest {
			app.WaitUntil(10*time.Second, func() bool { return requests.Load() > before })
		}
		deadline := time.Now().Add(time.Second)
		app.WaitUntil(2*time.Second, func() bool { return time.Now().After(deadline) })
		if got := page.evaluate(t, app, "document.body.textContent.trim()"); got != `"owned"` {
			t.Errorf("%s: page body = %s, want %q", c.name, got, "owned")
		}
		if got := page.evaluate(t, app, "1+1"); got != "2" {
			t.Errorf("%s: script after the file navigation = %s, want 2", c.name, got)
		}
	}
}

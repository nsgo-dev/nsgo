//go:build darwin

package apple

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload/imageloadtest"
)

func TestHTTP(t *testing.T) {
	imageloadtest.CheckHTTP(t, httpGet)
	imageloadtest.CheckHTTPNoRedirect(t, httpGetNoRedirect)
}

func TestHTTPTimeouts(t *testing.T) {
	cfg := ffi.GetID(session(), sel("configuration"))
	if got := ffi.GetFloat(cfg, sel("timeoutIntervalForRequest")); got != imageload.HTTPReadTimeout.Seconds() {
		t.Fatalf("timeoutIntervalForRequest = %v, want %v", got, imageload.HTTPReadTimeout.Seconds())
	}
	if got := ffi.GetFloat(cfg, sel("timeoutIntervalForResource")); got != imageload.HTTPResourceTimeout.Seconds() {
		t.Fatalf("timeoutIntervalForResource = %v, want %v", got, imageload.HTTPResourceTimeout.Seconds())
	}
	if ffi.GetBool(cfg, sel("HTTPShouldSetCookies")) {
		t.Fatal("URLSession should not store cookies from image responses")
	}
}

func TestHTTPCookiesNotStoredOrReplayed(t *testing.T) {
	var secondCookie string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/set":
			w.Header().Set("Set-Cookie", "session=leak; Path=/")
			w.Write([]byte("ok"))
		case "/check":
			secondCookie = r.Header.Get("Cookie")
			w.Write([]byte("checked"))
		}
	}))
	defer srv.Close()

	if _, err := httpGetNoRedirect(context.Background(), srv.URL+"/set", imageload.Header{}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := httpGetNoRedirect(context.Background(), srv.URL+"/check", imageload.Header{}, nil); err != nil {
		t.Fatal(err)
	}
	if secondCookie != "" {
		t.Fatalf("URLSession replayed stored cookie %q on second request", secondCookie)
	}

	// Explicit Cookie header on a request must still be forwarded even with cookie storage disabled.
	if _, err := httpGetNoRedirect(context.Background(), srv.URL+"/check", imageload.Header{"Cookie": {"explicit=1"}}, nil); err != nil {
		t.Fatal(err)
	}
	if secondCookie != "explicit=1" {
		t.Fatalf("URLSession dropped explicit Cookie header: got %q, want %q", secondCookie, "explicit=1")
	}
}

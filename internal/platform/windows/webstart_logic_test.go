//go:build windows

package windows

import (
	"errors"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A web view WebView2 cannot make reports why, with the HRESULT, to the app's OnError, so neither the app nor a test waits for a page that never comes (nsgo-dev/nsgo#4219: 0x80070490 from controller creation in a session without explorer.exe).
func TestWebStartFailureReportsTheHRESULT(t *testing.T) {
	var events []driver.Event
	w := &window{webs: map[*webView]bool{}}
	wv := &webView{
		w:        w,
		v:        &view{id: 3, events: driver.EventMask(1 << driver.EventError)},
		config:   driver.WebConfig{Source: driver.WebSource{Src: "https://example.com/"}},
		dispatch: func(e driver.Event) { events = append(events, e) },
	}
	w.webs[wv] = true
	wv.startFailed(hresultError("WebView2 could not make the web view", 0x80070490))
	if !wv.failed || wv.composed() {
		t.Fatalf("failed = %v, composed = %v; want the placeholder", wv.failed, wv.composed())
	}
	if len(events) != 1 || events[0].Kind != driver.EventError || events[0].ID != 3 {
		t.Fatalf("events = %+v; want one EventError for the view", events)
	}
	e := events[0]
	if !strings.Contains(e.Text, "HRESULT 0x80070490") {
		t.Errorf("Text = %q; want the HRESULT", e.Text)
	}
	failure, ok := e.Data.(*driver.WebFailure)
	if !ok || errHR(failure.Err) != 0x80070490 {
		t.Errorf("Data = %#v; want a WebFailure carrying the HRESULT", e.Data)
	}
	if e.Navigation == nil || e.Navigation.URL != "https://example.com/" {
		t.Errorf("Navigation = %+v; want the source's URL", e.Navigation)
	}
}

// Without the runtime the view is NSH's placeholder, and the app hears of it once, as an error that says the user can install it, which no other failure to start does (#5701).
func TestWebWithoutRuntimeReportsTheMissingEngine(t *testing.T) {
	var events []driver.Event
	w := &window{webs: map[*webView]bool{}}
	wv := &webView{
		w:        w,
		v:        &view{id: 3, events: driver.EventMask(1 << driver.EventError)},
		config:   driver.WebConfig{Source: driver.WebSource{Src: "https://example.com/"}},
		dispatch: func(e driver.Event) { events = append(events, e) },
	}
	w.webs[wv] = true
	wv.environmentReady(nil, errNoWebView2)
	if !wv.failed || wv.composed() || len(events) != 1 {
		t.Fatalf("failed = %v, composed = %v, events = %+v; want the placeholder and one error", wv.failed, wv.composed(), events)
	}
	if f, ok := events[0].Data.(*driver.WebFailure); !ok || !errors.Is(f.Err, driver.ErrWebEngineMissing) || events[0].ID != 3 ||
		events[0].Text != "the WebView2 runtime is not installed" || events[0].Navigation == nil || events[0].Navigation.URL != "https://example.com/" {
		t.Fatalf("event = %+v, data %#v; want driver.ErrWebEngineMissing for the source", events[0], events[0].Data)
	}
	events = nil
	wv2 := &webView{
		w:        w,
		v:        &view{id: 4, events: driver.EventMask(1 << driver.EventError)},
		dispatch: func(e driver.Event) { events = append(events, e) },
	}
	wv2.environmentReady(nil, errors.New("WebView2 could not start: HRESULT 0x80004005"))
	if !wv2.failed || len(events) != 1 || events[0].ID != 4 {
		t.Fatalf("failed = %v, events = %+v; want the start failure reported", wv2.failed, events)
	}
	if f := events[0].Data.(*driver.WebFailure); errors.Is(f.Err, driver.ErrWebEngineMissing) {
		t.Fatalf("a runtime that did not start reported as missing: %v", f.Err)
	}
}

//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
)

func TestBrowserShortDatePattern(t *testing.T) {
	var s surface
	for _, locale := range []string{"en-US", "en-GB", "de-DE"} {
		got := s.localeSettings(locale).ShortDatePattern
		if got == "" || got != shortDatePattern(js.Global().Get("Intl"), locale) {
			t.Fatalf("pattern for %s = %q", locale, got)
		}
		if locale == "en-US" && got != "M/d/yy" {
			t.Errorf("short U.S. pattern = %q", got)
		}
	}
}

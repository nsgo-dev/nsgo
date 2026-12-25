//go:build js && wasm

package web

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestFontStyleIndentsEachParagraph sets CSS's text-indent with each-line,
// which starts every paragraph's first line in, and none without one.
func TestFontStyleIndentsEachParagraph(t *testing.T) {
	if got := fontStyle(driver.TextStyle{Indent: 12})["text-indent"]; got != "12px each-line" {
		t.Errorf("text-indent = %q, want 12px each-line", got)
	}
	if got := fontStyle(driver.TextStyle{})["text-indent"]; got != "0px" {
		t.Errorf("text-indent without an indent = %q, want 0px", got)
	}
}

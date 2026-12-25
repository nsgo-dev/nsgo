//go:build js && wasm

package web

import (
	"context"
	"syscall/js"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func sliceUTF16(s string, start, end int) string {
	u := utf16.Encode([]rune(s))
	return string(utf16.Decode(u[start:end]))
}

func TestWordRangeIntlSegmenter(t *testing.T) {
	if !wordSegmenter().Truthy() {
		t.Skip("Intl.Segmenter unavailable in this JS runtime")
	}

	// Chinese dictionary segmentation produces multi-character words rather than single characters.
	zh := "我们明天去北京大学吃饭"
	s, e := WordRange(zh, 0)
	firstZhEnd := e
	if s != 0 || e < 2 || e >= len([]rune(zh)) {
		t.Errorf("Chinese WordRange(%q, 0) = %q (%d..%d), want a multi-character word", zh, sliceUTF16(zh, s, e), s, e)
	}
	if end := NextWord(zh, 0, 1); end != firstZhEnd || end <= driver.NextWord(zh, 0, 1) {
		t.Errorf("Chinese NextWord(%q, 0, +1) = %d, want %d (> fallback %d)", zh, end, firstZhEnd, driver.NextWord(zh, 0, 1))
	}
	if got := NextWord(zh, firstZhEnd, -1); got != 0 || got == driver.NextWord(zh, firstZhEnd, -1) {
		t.Errorf("Chinese NextWord(%q, %d, -1) = %d, want 0 (distinct from fallback)", zh, firstZhEnd, got)
	}

	// Japanese dictionary segmentation produces multi-character words.
	ja := "東京都渋谷区"
	s, e = WordRange(ja, 0)
	firstJaEnd := e
	if s != 0 || e < 2 || e >= len([]rune(ja)) {
		t.Errorf("Japanese WordRange(%q, 0) = %q (%d..%d), want a multi-character word", ja, sliceUTF16(ja, s, e), s, e)
	}
	if end := NextWord(ja, 0, 1); end != firstJaEnd || end <= driver.NextWord(ja, 0, 1) {
		t.Errorf("Japanese NextWord(%q, 0, +1) = %d, want %d (> fallback %d)", ja, end, firstJaEnd, driver.NextWord(ja, 0, 1))
	}

	// Mixed CJK + English isolates English words without spaces.
	mixed := "调试NSGo输入框"
	s, e = WordRange(mixed, 3)
	if got := sliceUTF16(mixed, s, e); got != "NSGo" {
		t.Errorf("mixed CJK+English at 3 = %q, want NSGo", got)
	}
	if got := NextWord(mixed, 2, 1); got != 6 {
		t.Errorf("NextWord(%q, 2, +1) = %d, want 6", mixed, got)
	}
	if got := NextWord(mixed, 6, -1); got != 2 {
		t.Errorf("NextWord(%q, 6, -1) = %d, want 2", mixed, got)
	}

	// Code/URL punctuation, contractions, decimals, inline attachments and emoji follow shared rules.
	for _, tc := range []struct {
		text string
		off  int
		want string
	}{
		{"https://git.demo.io/org/sample-tool", 12, "demo"},
		{"composer_rich.go", 3, "composer_rich"},
		{"don't stop", 2, "don't"},
		{"pi=3.14", 4, "3.14"},
		{"hello \ufffc world", 6, "\ufffc"},
		{"a😀b", 1, "😀"},
	} {
		a, b := WordRange(tc.text, tc.off)
		if got := sliceUTF16(tc.text, a, b); got != tc.want {
			t.Errorf("WordRange(%q, %d) = %q, want %q", tc.text, tc.off, got, tc.want)
		}
	}

	if got := NextWord("a😀b", 1, 1); got != 3 {
		t.Errorf("NextWord(%q, 1, +1) = %d, want 3", "a😀b", got)
	}
	if got := NextWord("hello 😀🎉", 10, -1); got != 8 {
		t.Errorf("NextWord(%q, 10, -1) = %d, want 8", "hello 😀🎉", got)
	}
	if s, e := WordRange("", 0); s != 0 || e != 0 {
		t.Errorf("WordRange empty = (%d, %d), want (0, 0)", s, e)
	}
}

func TestWebScopeWordBreakerIntegration(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() || !wordSegmenter().Truthy() {
		t.Skip("no browser document or Intl.Segmenter: run with nsgo test -target web")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-wordbreak-test")
	setStyle(mount, map[string]string{"width": "320px", "height": "120px"})
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")

	var scope *core.Scope
	s := open(func(cx *core.Scope) core.Node {
		scope = cx
		return core.Text{Content: "我们明天去北京大学吃饭"}
	}, Options{Mount: "#nsgo-wordbreak-test"}, nil)
	defer s.windowCommand(&driver.WindowCommand{Action: driver.WindowDestroy})
	defer s.engine.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.surfaceEngine().WaitApplied(ctx, 0); err != nil {
		t.Fatalf("WaitApplied = %v", err)
	}

	done := make(chan struct{})
	var gotStart, gotEnd, gotNext int
	scope.Post(func() {
		defer close(done)
		gotStart, gotEnd = scope.WordRange("我们明天去北京大学吃饭", 0)
		gotNext = scope.NextWord("我们明天去北京大学吃饭", 0, 1)
	})
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("timed out waiting for scope.Post")
	}
	if gotStart != 0 || gotEnd < 2 || gotNext != gotEnd {
		t.Errorf("Scope word break = range [%d,%d) next %d, want [0, >=2) and next == end", gotStart, gotEnd, gotNext)
	}
}

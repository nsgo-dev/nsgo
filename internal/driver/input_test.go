package driver

import (
	"strings"
	"testing"
)

func TestApplyInsert(t *testing.T) {
	t.Run("replace selection", func(t *testing.T) {
		got, ok := ApplyInsert("Hello world", TextRange{Start: 6, End: 11}, "Ada", InputConfig{})
		if !ok {
			t.Fatal("expected edit to succeed")
		}
		want := InsertEdit{Start: 6, End: 11, Text: "Ada", Value: "Hello Ada", Caret: 9}
		if got != want {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})

	t.Run("collapsed caret with emoji and ZWJ", func(t *testing.T) {
		base := "Hi 👋👨‍👩‍👧‍👦!"
		// "Hi " = 3, "👋" = 2, "👨‍👩‍👧‍👦" = 11 -> after family emoji is UTF-16 offset 16.
		afterEmoji := UTF16Len("Hi 👋👨‍👩‍👧‍👦")
		got, ok := ApplyInsert(base, TextRange{Start: afterEmoji, End: afterEmoji}, "🎉", InputConfig{})
		if !ok {
			t.Fatal("expected emoji insert to succeed")
		}
		wantValue := "Hi 👋👨‍👩‍👧‍👦🎉!"
		wantCaret := afterEmoji + UTF16Len("🎉")
		if got.Value != wantValue || got.Caret != wantCaret {
			t.Fatalf("got value=%q caret=%d, want value=%q caret=%d", got.Value, got.Caret, wantValue, wantCaret)
		}
	})

	t.Run("mid-surrogate offset aligns without corrupting UTF-8", func(t *testing.T) {
		got, ok := ApplyInsert("😀b", TextRange{Start: 1, End: 1}, "x", InputConfig{})
		if !ok {
			t.Fatal("expected insert to succeed")
		}
		if got.Start != 2 || got.End != 2 || got.Value != "😀xb" || got.Caret != 3 {
			t.Fatalf("got %+v", got)
		}
	})

	t.Run("single-line normalizes line breaks and multiline keeps them", func(t *testing.T) {
		got, ok := ApplyInsert("ab", TextRange{Start: 1, End: 1}, "1\n2\r\n3\r4", InputConfig{Multiline: false})
		if !ok || got.Text != "1 2 3 4" || got.Value != "a1 2 3 4b" || got.Caret != 8 {
			t.Fatalf("single-line got %+v, ok=%v", got, ok)
		}
		got, ok = ApplyInsert("ab", TextRange{Start: 1, End: 1}, "1\n2", InputConfig{Multiline: true})
		if !ok || got.Text != "1\n2" || got.Value != "a1\n2b" || got.Caret != 4 {
			t.Fatalf("multiline got %+v, ok=%v", got, ok)
		}
	})

	t.Run("MaxLength clamps UTF-16 units and respects replaced room", func(t *testing.T) {
		cfg := InputConfig{MaxLength: 6}
		// Full field with collapsed caret is a no-op.
		if _, ok := ApplyInsert("abcdef", TextRange{Start: 6, End: 6}, "xy", cfg); ok {
			t.Fatal("expected full field insert to be rejected")
		}
		// Replacing 3 units frees 3 units.
		got, ok := ApplyInsert("abcdef", TextRange{Start: 2, End: 5}, "12345", cfg)
		if !ok || got.Text != "123" || got.Value != "ab123f" || got.Caret != 5 {
			t.Fatalf("replace with MaxLength got %+v, ok=%v", got, ok)
		}
		// Never splits a surrogate pair or wipes selection when nothing fits.
		if _, ok := ApplyInsert("a", TextRange{Start: 0, End: 1}, "😀", InputConfig{MaxLength: 1}); ok {
			t.Fatal("expected 2-unit emoji into MaxLength=1 to be rejected without deleting selection")
		}
	})

	t.Run("Readonly and Disabled are no-ops", func(t *testing.T) {
		if _, ok := ApplyInsert("Hello", TextRange{Start: 0, End: 5}, "Ada", InputConfig{Readonly: true}); ok {
			t.Fatal("Readonly input accepted insert")
		}
		if _, ok := ApplyInsert("Hello", TextRange{Start: 0, End: 5}, "Ada", InputConfig{Disabled: true}); ok {
			t.Fatal("Disabled input accepted insert")
		}
	})

	t.Run("empty insert deletes selection and is no-op at collapsed caret", func(t *testing.T) {
		if _, ok := ApplyInsert("Hello", TextRange{Start: 2, End: 2}, "", InputConfig{}); ok {
			t.Fatal("empty insert at collapsed caret should be a no-op")
		}
		got, ok := ApplyInsert("Hello world", TextRange{Start: 5, End: 11}, "", InputConfig{})
		if !ok || got.Value != "Hello" || got.Caret != 5 || got.Text != "" {
			t.Fatalf("delete selection got %+v, ok=%v", got, ok)
		}
	})
}

func TestItemInsertTextTraceLine(t *testing.T) {
	it := MountItem{Kind: ItemInsertText, ID: 7, Value: "Ada"}
	line := it.TraceLine()
	if !strings.Contains(line, "insert-text") || !strings.Contains(line, `"Ada"`) {
		t.Fatalf("TraceLine() = %q", line)
	}
}

func TestCaretAfter(t *testing.T) {
	for _, tt := range []struct {
		name, old string
		caret     int
		text      string
		want      int
	}{
		{"a rejected character", "12x34", 3, "1234", 2},
		{"a rejected repeat", "aaa", 1, "aa", 0},
		{"a separator added before the caret", "1923", 2, "1,923", 3},
		{"a separator removed before the caret", "1,234,67", 6, "123,467", 5},
		{"a rewritten character", "AxBCD", 2, "AXBCD", 2},
		{"groups redone behind the caret", "1294 5678", 3, "1294 5678 ", 3},
		{"digits pushed into the next group", "12934 5678", 3, "1293 4567 8", 3},
		{"the end stays the end", "hello", 5, "hello world", 11},
		{"text added behind the caret", "abcd", 2, "abcd!", 2},
		{"cleared", "abc", 2, "", 0},
		{"unrelated text keeps the offset", "hello", 2, "good day", 2},
		{"unrelated shorter text", "hello world", 7, "bye", 3},
		{"before an emoji", "x😀", 1, "😀", 0},
		{"behind an emoji", "😀x", 2, "😀", 2},
		{"never inside an emoji", "abc", 1, "😀😀", 2},
	} {
		if got := CaretAfter(tt.old, tt.caret, tt.text); got != tt.want {
			t.Errorf("%s: CaretAfter(%q, %d, %q) = %d, want %d", tt.name, tt.old, tt.caret, tt.text, got, tt.want)
		}
	}
}

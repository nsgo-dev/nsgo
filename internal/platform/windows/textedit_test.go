package windows

import "testing"

func TestSecureCompositionCaretCountsRunesAndAligns(t *testing.T) {
	m := &editModel{text: "a😀b", anchor: 1, caret: 1}
	m.composition = &imeText{text: "😀x", cursor: 4}
	if got := m.displayCaret(true); got != 2 {
		t.Fatalf("masked displayCaret(cursor=4) = %d, want 2", got)
	}
	if got := m.displayCaret(false); got != 3 {
		t.Fatalf("unmasked displayCaret(cursor=4) = %d, want 3", got)
	}

	// Caret after a non-BMP character in the model text and at the end of the composition.
	m.moveTo(5, false)
	m.composition = &imeText{text: "😀x", cursor: 5}
	if got := m.displayCaret(true); got != 4 {
		t.Fatalf("masked displayCaret(after emoji, end) = %d, want 4", got)
	}
	if got := m.displayCaret(false); got != 6 {
		t.Fatalf("unmasked displayCaret(after emoji, end) = %d, want 6", got)
	}

	// Cursor inside a multi-byte character floors to its start boundary without panicking.
	m.moveTo(1, false)
	m.composition = &imeText{text: "😀x", cursor: 2}
	if got := m.displayCaret(true); got != 1 {
		t.Fatalf("masked displayCaret(mid first rune) = %d, want 1", got)
	}
	if got := m.displayCaret(false); got != 1 {
		t.Fatalf("unmasked displayCaret(mid first rune) = %d, want 1", got)
	}

	// Cursor inside a trailing multi-byte character keeps the preceding prefix.
	m.composition = &imeText{text: "😀🎉", cursor: 6}
	if got := m.displayCaret(true); got != 2 {
		t.Fatalf("masked displayCaret(mid second rune) = %d, want 2", got)
	}
	if got := m.displayCaret(false); got != 3 {
		t.Fatalf("unmasked displayCaret(mid second rune) = %d, want 3", got)
	}

	// Out-of-bounds and negative cursors clamp cleanly.
	m.composition = &imeText{text: "😀x", cursor: 99}
	if got := m.displayCaret(true); got != 3 {
		t.Fatalf("masked displayCaret(clamped high) = %d, want 3", got)
	}
	if got := m.displayCaret(false); got != 4 {
		t.Fatalf("unmasked displayCaret(clamped high) = %d, want 4", got)
	}
	m.composition = &imeText{text: "😀x", cursor: -3}
	if got := m.displayCaret(true); got != 1 {
		t.Fatalf("masked displayCaret(clamped low) = %d, want 1", got)
	}
	if got := m.displayCaret(false); got != 1 {
		t.Fatalf("unmasked displayCaret(clamped low) = %d, want 1", got)
	}
}

func TestWordBoundariesStayOutsideEmojiAndSymbolClusters(t *testing.T) {
	// An emoji modifier belongs to the emoji before it: no word boundary falls inside the cluster.
	skin := "a 👍🏽"
	if got := wordLeft(skin, len(skin)); got != 2 {
		t.Fatalf("wordLeft(%q, end) = %d, want 2", skin, got)
	}
	if got := wordRight(skin, 2); got != len(skin) {
		t.Fatalf("wordRight(%q, 2) = %d, want %d", skin, got, len(skin))
	}
	if s, e := wordAt(skin, 3); s != 2 || e != len(skin) {
		t.Fatalf("wordAt(%q, 3) = (%d, %d), want (2, %d)", skin, s, e, len(skin))
	}
	if s, e := wordAt(skin, 6); s != 2 || e != len(skin) {
		t.Fatalf("wordAt(%q, 6) = (%d, %d), want (2, %d)", skin, s, e, len(skin))
	}

	// A variation selector belongs to the symbol before it.
	heart := "❤\uFE0F x"
	if got := wordRight(heart, 0); got != 7 {
		t.Fatalf("wordRight(%q, 0) = %d, want 7", heart, got)
	}
	if got := wordLeft(heart, 6); got != 0 {
		t.Fatalf("wordLeft(%q, 6) = %d, want 0", heart, got)
	}
	if s, e := wordAt(heart, 0); s != 0 || e != 6 {
		t.Fatalf("wordAt(%q, 0) = (%d, %d), want (0, 6)", heart, s, e)
	}

	// A ZWJ family emoji stays one punctuation cluster.
	family := "a 👨‍👩‍👧 b"
	familyEnd := len(family) - 2
	if got := wordRight(family, 2); got != len(family)-1 {
		t.Fatalf("wordRight(family, 2) = %d, want %d", got, len(family)-1)
	}
	if got := wordLeft(family, familyEnd); got != 2 {
		t.Fatalf("wordLeft(family, %d) = %d, want 2", familyEnd, got)
	}
	if s, e := wordAt(family, 2); s != 2 || e != familyEnd {
		t.Fatalf("wordAt(family, 2) = (%d, %d), want (2, %d)", s, e, familyEnd)
	}

	// A combining mark on a letter stays part of its word.
	accent := "cafe\u0301 au"
	if got := wordRight(accent, 0); got != 7 {
		t.Fatalf("wordRight(%q, 0) = %d, want 7", accent, got)
	}
	if s, e := wordAt(accent, 3); s != 0 || e != 6 {
		t.Fatalf("wordAt(%q, 3) = (%d, %d), want (0, 6)", accent, s, e)
	}

	// A leading orphan combining mark does not panic and stays classWord.
	orphan := "\u0301x y"
	if got := wordRight(orphan, 0); got != 4 {
		t.Fatalf("wordRight(%q, 0) = %d, want 4", orphan, got)
	}
}

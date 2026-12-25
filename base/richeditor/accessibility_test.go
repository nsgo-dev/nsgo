package richeditor

import "testing"

func TestSpokenDocument(t *testing.T) {
	v := kitSession(t, SessionConfig{JSON: `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"🚲 "},{"type":"mention","attrs":{"id":"7","label":"Alice"}},{"type":"text","text":" now"}]},{"type":"paragraph"},{"type":"paragraph","content":[{"type":"text","text":"next"},{"type":"hardBreak"},{"type":"text","text":"line"}]}]}`})
	var d spokenDocument
	d.read(v.State().Doc, nil)
	if d.text != "🚲 @Alice now\n\nnext\nline" {
		t.Fatalf("spoken text %q", d.text)
	}
	for pos, want := range map[int]int{0: 0, 1: 0, 3: 2, 4: 3, 5: 9, 9: 13, 11: 14, 13: 15, 17: 19, 18: 20, 22: 24} {
		if got := d.offset(pos); got != want {
			t.Errorf("at %d: got %d, want %d", pos, got, want)
		}
	}
	v.Dispatch(v.State().Tr().InsertText("new ", 1, 1))
	d.read(v.State().Doc, nil)
	if d.offset(9) != 13 || d.text != "new 🚲 @Alice now\n\nnext\nline" {
		t.Fatalf("after insertion %q, offset %d", d.text, d.offset(9))
	}
}

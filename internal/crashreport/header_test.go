package crashreport

import (
	"bytes"
	"encoding/json"
	"testing"
	"unicode/utf8"
)

// TestHeaderLineIsEncodersLine holds the header line apps write to what encoding/json's Encoder writes, so readers parse it as before. Invalid UTF-8 is where encoding/json's implementations differ, a release's escaping U+FFFD and Go's default writing it, so for it the line holds what both read back.
func TestHeaderLineIsEncodersLine(t *testing.T) {
	values := []string{
		"", "darwin", "1.2.3 (45)", `quo"te\back`, "tab\tline\nfeed\rbell\x07\b\f\x00\x1f\x7f",
		"<html> & co", "雪 ☃ 😀", "line para ", "bad\xffutf8\xc3", "\xed\xa0\x80",
	}
	for _, v := range values {
		h := Header{Platform: v, Version: v + "v", Build: "b" + v, Kind: v}
		var want bytes.Buffer
		if err := json.NewEncoder(&want).Encode(h); err != nil {
			t.Fatal(err)
		}
		got := h.appendLine(nil)
		if utf8.ValidString(v) && !bytes.Equal(got, want.Bytes()) {
			t.Errorf("%q: line %q, encoding/json writes %q", v, got, want.Bytes())
		}
		var back, wantBack Header
		if err := json.Unmarshal(got, &back); err != nil {
			t.Errorf("%q: %v", v, err)
		}
		if err := json.Unmarshal(want.Bytes(), &wantBack); err != nil {
			t.Fatal(err)
		}
		if back != wantBack {
			t.Errorf("%q: line reads back as %+v, encoding/json's as %+v", v, back, wantBack)
		}
	}
}

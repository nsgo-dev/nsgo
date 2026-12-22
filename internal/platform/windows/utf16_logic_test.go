package windows

import (
	"slices"
	"testing"
	"unicode/utf16"
)

func TestUTF16TerminatedTruncatesAtNUL(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "empty", in: "", want: ""},
		{name: "plain", in: "Cannot open file", want: "Cannot open file"},
		{name: "leading_nul", in: "\x00hidden", want: ""},
		{name: "middle_nul", in: "Cannot open\x00secret.bin", want: "Cannot open"},
		{name: "trailing_nul", in: "OK\x00", want: "OK"},
		{name: "multiple_nuls", in: "a\x00b\x00c", want: "a"},
		{name: "cjk_and_emoji", in: "通知🔔\x00尾巴", want: "通知🔔"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := utf16Terminated(tc.in)
			want := append(utf16.Encode([]rune(tc.want)), 0)
			if !slices.Equal(got, want) {
				t.Fatalf("utf16Terminated(%q) = %v, want %v", tc.in, got, want)
			}
			if got[len(got)-1] != 0 {
				t.Fatalf("missing NUL terminator: %v", got)
			}
			if slices.Contains(got[:len(got)-1], 0) {
				t.Fatalf("embedded NUL before terminator: %v", got)
			}
		})
	}
}

func TestCopyUTF16Terminated(t *testing.T) {
	// Empty destination must not panic.
	copyUTF16Terminated(nil, "hello\x00world")

	var dst [6]uint16
	// Fill with non-zero sentinel to verify trailing NUL is actively written.
	for i := range dst {
		dst[i] = 'X'
	}
	copyUTF16Terminated(dst[:], "hi\x00hidden")
	if got := string(utf16.Decode(dst[:2])); got != "hi" || dst[2] != 0 {
		t.Fatalf("dst = %v, want %q followed by NUL", dst, "hi")
	}

	// Source longer than dst capacity truncates and keeps final NUL.
	for i := range dst {
		dst[i] = 'X'
	}
	copyUTF16Terminated(dst[:], "abcdefgh")
	if got := string(utf16.Decode(dst[:5])); got != "abcde" || dst[5] != 0 {
		t.Fatalf("dst = %v, want %q followed by NUL", dst, "abcde")
	}

	// Leading NUL writes an empty NUL-terminated string.
	copyUTF16Terminated(dst[:], "\x00ignored")
	if dst[0] != 0 {
		t.Fatalf("dst[0] = %d, want 0", dst[0])
	}

	// A surrogate pair (emoji, 2 UTF-16 units) straddling the buffer limit must
	// not be split into a lone high surrogate (e.g. NOTIFYICONDATAW.szTip[128]).
	var tip [128]uint16
	prefix := make([]byte, 126)
	for i := range prefix {
		prefix[i] = 'a'
	}
	copyUTF16Terminated(tip[:], string(prefix)+"\U0001F600b")
	nul := slices.Index(tip[:], 0)
	if nul != 126 {
		t.Fatalf("surrogate-boundary length = %d, want 126 (must not split surrogate pair)", nul)
	}
	for i, u := range tip[:nul] {
		if utf16.IsSurrogate(rune(u)) {
			t.Fatalf("unexpected lone surrogate 0x%x at index %d", u, i)
		}
	}
	// A surrogate pair that fits completely (125 + 2 = 127 <= 127) is preserved intact.
	var tipFit [128]uint16
	copyUTF16Terminated(tipFit[:], string(prefix[:125])+"\U0001F600b")
	nulFit := slices.Index(tipFit[:], 0)
	if nulFit != 127 || string(utf16.Decode(tipFit[:nulFit])) != string(prefix[:125])+"\U0001F600" {
		t.Fatalf("surrogate fitting at limit = len %d (%q), want len 127 with intact emoji", nulFit, string(utf16.Decode(tipFit[:max(nulFit, 0)])))
	}
}

func TestOpenDialogFilterHandlesNUL(t *testing.T) {
	decodeFilter := func(buf []uint16) (label, pattern string) {
		t.Helper()
		if len(buf) < 3 || buf[len(buf)-1] != 0 || buf[len(buf)-2] != 0 {
			t.Fatalf("filter %v is not double-NUL terminated", buf)
		}
		sep := slices.Index(buf, 0)
		if sep < 0 {
			t.Fatalf("filter %v missing label terminator", buf)
		}
		label = string(utf16.Decode(buf[:sep]))
		rest := buf[sep+1 : len(buf)-2]
		if slices.Contains(rest, 0) {
			t.Fatalf("filter pattern %v contains embedded NUL", rest)
		}
		pattern = string(utf16.Decode(rest))
		return label, pattern
	}

	tests := []struct {
		name        string
		label       string
		exts        []string
		wantLabel   string
		wantPattern string
	}{
		{
			name:        "normal",
			label:       "Images",
			exts:        []string{"png", "jpg"},
			wantLabel:   "Images",
			wantPattern: "*.png;*.jpg",
		},
		{
			name:        "empty_exts",
			label:       "Images",
			exts:        nil,
			wantLabel:   "Images",
			wantPattern: "*.*",
		},
		{
			name:        "embedded_nul_in_ext_and_label",
			label:       "Images\x00Hidden",
			exts:        []string{"png\x00exe", "\x00bad", "webp\x00"},
			wantLabel:   "Images",
			wantPattern: "*.png;*.webp",
		},
		{
			name:        "all_nul_exts_fallback",
			label:       "Images",
			exts:        []string{"\x00", "\x00png"},
			wantLabel:   "Images",
			wantPattern: "*.*",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := openDialogFilter(tc.label, tc.exts)
			gotLabel, gotPattern := decodeFilter(got)
			if gotLabel != tc.wantLabel || gotPattern != tc.wantPattern {
				t.Fatalf("openDialogFilter(%q, %q) = (%q, %q), want (%q, %q)",
					tc.label, tc.exts, gotLabel, gotPattern, tc.wantLabel, tc.wantPattern)
			}
		})
	}
}

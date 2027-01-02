package harmonyos

import "testing"

func TestClampInputEdit(t *testing.T) {
	tests := []struct {
		name      string
		prev      string
		next      string
		maxLength int
		want      string
	}{
		{
			name:      "no limit",
			prev:      "abc",
			next:      "abcdefghij",
			maxLength: 0,
			want:      "abcdefghij",
		},
		{
			name:      "within limit",
			prev:      "123",
			next:      "123456",
			maxLength: 6,
			want:      "123456",
		},
		{
			name:      "paste past cap from empty",
			prev:      "",
			next:      "1234567890",
			maxLength: 6,
			want:      "123456",
		},
		{
			name:      "append at cap rejected",
			prev:      "123456",
			next:      "1234567",
			maxLength: 6,
			want:      "123456",
		},
		{
			name:      "middle insert at cap keeps original text",
			prev:      "123456",
			next:      "123X456",
			maxLength: 6,
			want:      "123456",
		},
		{
			name:      "selection replace clips replacement to freed room",
			prev:      "123456",
			next:      "12ABCD56",
			maxLength: 6,
			want:      "12AB56",
		},
		{
			name:      "surrogate pair counts as two UTF-16 units and does not fit in one",
			prev:      "12345",
			next:      "12345😀",
			maxLength: 6,
			want:      "12345",
		},
		{
			name:      "surrogate pair fits in two remaining UTF-16 units",
			prev:      "1234",
			next:      "1234😀ab",
			maxLength: 6,
			want:      "1234😀",
		},
		{
			name:      "deletion from over-cap programmatic value allowed",
			prev:      "12345678",
			next:      "1234567",
			maxLength: 6,
			want:      "1234567",
		},
		{
			name:      "insert into over-cap programmatic value rejected",
			prev:      "12345678",
			next:      "123456789",
			maxLength: 6,
			want:      "12345678",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := clampInputEdit(tc.prev, tc.next, tc.maxLength); got != tc.want {
				t.Fatalf("clampInputEdit(%q, %q, %d) = %q, want %q", tc.prev, tc.next, tc.maxLength, got, tc.want)
			}
		})
	}
}

func TestSpliceComposition(t *testing.T) {
	tests := []struct {
		name      string
		base      string
		offset    int
		composed  string
		maxLength int
		want      string
	}{
		{"append at end", "a", 1, "ni", 0, "ani"},
		{"insert in middle", "ab", 1, "ni", 0, "anib"},
		{"after surrogate pair", "a😀b", 3, "X", 0, "a😀Xb"},
		{"clamped negative offset", "a", -2, "ni", 0, "nia"},
		{"clamped past end", "a", 99, "ni", 0, "ani"},
		{"respects maxLength with surrogate pair", "1234", 4, "😀ab", 6, "1234😀"},
		{"rejects surrogate pair when only one unit remains", "12345", 5, "😀", 6, "12345"},
		{"empty composition is no-op", "abc", 1, "", 0, "abc"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := spliceComposition(tc.base, tc.offset, tc.composed, tc.maxLength); got != tc.want {
				t.Fatalf("spliceComposition(%q, %d, %q, %d) = %q, want %q", tc.base, tc.offset, tc.composed, tc.maxLength, got, tc.want)
			}
		})
	}
}

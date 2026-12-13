package driver

import "testing"

func TestIsEmojiOnly(t *testing.T) {
	for _, wantTrue := range []string{
		"😀",
		"👋🏽",
		"❤️",
		"🏳️‍🌈",
		"👨‍👩‍👧‍👦",
		"🏴󠁧󠁢󠁥󠁮󠁧󠁿",
		"1️⃣",
		"#️⃣",
		"©️",
		"🔥 🚀",
		"㊗️",
	} {
		if !IsEmojiOnly(wantTrue) {
			t.Errorf("IsEmojiOnly(%q) = false, want true", wantTrue)
		}
	}
	for _, wantFalse := range []string{
		"",
		"   ",
		"hello",
		"直",
		"😀 hi",
		"直😀",
		"123",
		"☺\uFE0E",
	} {
		if IsEmojiOnly(wantFalse) {
			t.Errorf("IsEmojiOnly(%q) = true, want false", wantFalse)
		}
	}
}

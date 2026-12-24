package updater

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestNotesInFallsBackOneSubtagAtATime(t *testing.T) {
	all := []core.UpdateNotes{
		{Language: "", Text: "default"},
		{Language: "zh-TW", Text: "notes-zh-TW"},
		{Language: "zh-Hant", Text: "notes-zh-Hant"},
		{Language: "zh", Text: "notes-zh"},
		{Language: "ja", Text: "notes-ja"},
	}

	for _, tc := range []struct {
		locale   string
		wantLang string
		wantText string
	}{
		{"zh-TW", "zh-TW", "notes-zh-TW"},
		{"zh_TW", "zh-TW", "notes-zh-TW"},
		{"zh-tw", "zh-TW", "notes-zh-TW"},
		{"zh-Hant-TW", "zh-Hant", "notes-zh-Hant"},
		{"zh_Hant_HK", "zh-Hant", "notes-zh-Hant"},
		{"ZH-HANT-MO", "zh-Hant", "notes-zh-Hant"},
		{"zh-Hans-CN", "zh", "notes-zh"},
		{"ja-JP", "ja", "notes-ja"},
		{"en-US", "", "default"},
		{"", "", "default"},
	} {
		got := notesIn(all, tc.locale)
		if got.Language != tc.wantLang || got.Markdown != tc.wantText {
			t.Errorf("notesIn(%q) = (%q, %q), want (%q, %q)", tc.locale, got.Language, got.Markdown, tc.wantLang, tc.wantText)
		}
	}

	// Step-by-step fallback: zh-Hans-CN → zh-Hans when zh-Hans is present.
	withHans := []core.UpdateNotes{
		{Language: "", Text: "default"},
		{Language: "zh-Hans", Text: "notes-zh-Hans"},
		{Language: "zh", Text: "notes-zh"},
	}
	if got := notesIn(withHans, "zh-Hans-CN"); got.Language != "zh-Hans" || got.Markdown != "notes-zh-Hans" {
		t.Errorf("notesIn(zh-Hans-CN) = (%q, %q), want (zh-Hans, notes-zh-Hans)", got.Language, got.Markdown)
	}
	if got := notesIn(withHans, "zh-Hant-TW"); got.Language != "zh" || got.Markdown != "notes-zh" {
		t.Errorf("notesIn(zh-Hant-TW) = (%q, %q), want (zh, notes-zh)", got.Language, got.Markdown)
	}

	// Never falls back sideways across regions/scripts (zh-TW does not pick zh-Hant)
	// and never falls back to "en" over the manifest's default notes.
	noSideways := []core.UpdateNotes{
		{Language: "", Text: "default"},
		{Language: "en", Text: "notes-en"},
		{Language: "zh-Hant", Text: "notes-zh-Hant"},
		{Language: "zh", Text: "notes-zh"},
	}
	if got := notesIn(noSideways, "zh-TW"); got.Language != "zh" {
		t.Errorf("notesIn(zh-TW) = %q, want zh", got.Language)
	}
	if got := notesIn(noSideways, "fr-FR"); got.Language != "" || got.Markdown != "default" {
		t.Errorf("notesIn(fr-FR) = (%q, %q), want default", got.Language, got.Markdown)
	}
	if got := notesIn(noSideways, "en-US"); got.Language != "en" {
		t.Errorf("notesIn(en-US) = %q, want en", got.Language)
	}

	// Underscore manifest keys (e.g. hand-written zh_HK) still match hyphenated locales.
	underscoreKey := []core.UpdateNotes{
		{Language: "", Text: "default"},
		{Language: "zh_HK", Text: "notes-zh_HK"},
	}
	if got := notesIn(underscoreKey, "zh-HK"); got.Language != "zh_HK" || got.Markdown != "notes-zh_HK" {
		t.Errorf("notesIn(zh-HK against zh_HK) = (%q, %q), want (zh_HK, notes-zh_HK)", got.Language, got.Markdown)
	}

	// Feed with no default falls back to the first entry.
	noDefault := []core.UpdateNotes{
		{Language: "ja", Text: "notes-ja"},
		{Language: "de", Text: "notes-de"},
	}
	if got := notesIn(noDefault, "fr-FR"); got.Language != "ja" || got.Markdown != "notes-ja" {
		t.Errorf("notesIn(noDefault, fr-FR) = (%q, %q), want (ja, notes-ja)", got.Language, got.Markdown)
	}
}

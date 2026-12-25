package emoji

import (
	"reflect"
	"slices"
	"testing"
)

func TestCatalogCompleteness(t *testing.T) {
	base := Base()
	if len(base) < 1900 {
		t.Fatalf("Base() has %d emojis, want at least 1900", len(base))
	}
	counts := map[Category]int{}
	skinCount := 0
	for _, e := range base {
		if e.Emoji == "" {
			t.Fatalf("entry %d has empty Emoji", e.Index)
		}
		if e.Category > Flags {
			t.Fatalf("entry %d (%q) has invalid category %d", e.Index, e.Emoji, e.Category)
		}
		counts[e.Category]++
		if len(e.Skins) > 0 {
			if len(e.Skins) < 5 {
				t.Errorf("entry %d (%q) has %d skin variants, want >= 5", e.Index, e.Emoji, len(e.Skins))
			}
			skinCount++
		}
	}
	for c := Smileys; c <= Flags; c++ {
		if counts[c] == 0 {
			t.Errorf("category %d has no emojis", c)
		}
	}
	if skinCount < 300 {
		t.Errorf("skin-tone emoji count = %d, want >= 300", skinCount)
	}
	locs := SupportedLocales()
	for _, want := range []string{"en", "en-gb", "zh", "zh-hant", "ja", "ko", "de", "fr", "es", "es-mx"} {
		if !slices.Contains(locs, want) {
			t.Errorf("SupportedLocales() missing %q", want)
		}
	}
}

func TestResolveLocale(t *testing.T) {
	cases := map[string]string{
		"en":        "en",
		"en-US":     "en",
		"en_GB":     "en-gb",
		"en-XA":     "en",
		"ar-XB":     "en",
		"zh":        "zh",
		"zh-Hans":   "zh",
		"zh-CN":     "zh",
		"zh-SG":     "zh",
		"zh-Hant":   "zh-hant",
		"zh-TW":     "zh-hant",
		"zh-HK":     "zh-hant",
		"ja-JP":     "ja",
		"ko-KR":     "ko",
		"de-AT":     "de",
		"fr-CA":     "fr",
		"es-MX":     "es-mx",
		"es-419":    "es",
		"pt-BR":     "pt",
		"no":        "nb",
		"nb-NO":     "nb",
		"zz-Nobody": "",
	}
	for in, want := range cases {
		if got := ResolveLocale(in); got != want {
			t.Errorf("ResolveLocale(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMultiLanguageSearch(t *testing.T) {
	has := func(items []Item, want string) bool {
		for _, it := range items {
			if it.Emoji == want {
				return true
			}
		}
		return false
	}

	// English name, multi-word, and shortcode search.
	fireEN := Search("fire", []string{"en"})
	if len(fireEN) == 0 || fireEN[0].Emoji != "🔥" {
		t.Fatalf("Search(fire, en) first = %+v, want 🔥", fireEN[:min(len(fireEN), 3)])
	}
	if !has(Search(":thumbsup:", []string{"en"}), "👍") {
		t.Error("shortcode :thumbsup: did not match 👍")
	}
	if !has(Search("red heart", []string{"en"}), "❤️") {
		t.Error("multi-word 'red heart' did not match ❤️")
	}
	if !has(Search("grinning_face", []string{"en"}), "😀") {
		t.Error("underscore 'grinning_face' did not match 😀")
	}

	// Simplified Chinese search + English fallback.
	fireZH := Search("火", []string{"zh-Hans"})
	if len(fireZH) == 0 || fireZH[0].Emoji != "🔥" {
		t.Fatalf("Search(火, zh-Hans) first = %+v, want 🔥", fireZH[:min(len(fireZH), 3)])
	}
	if fireZH[0].Name == "" || fireZH[0].Name == "fire" {
		t.Errorf("zh-Hans name for 🔥 = %q, want localized Chinese name", fireZH[0].Name)
	}
	if !has(Search("fire", []string{"zh-Hans"}), "🔥") {
		t.Error("English fallback failed under zh-Hans")
	}

	// Traditional Chinese search.
	if !has(Search("火", []string{"zh-TW"}), "🔥") {
		t.Error("zh-TW search for 火 did not match 🔥")
	}

	// Japanese, Korean, German, French, Spanish searches.
	if !has(Search("炎", []string{"ja-JP"}), "🔥") {
		t.Error("ja-JP search for 炎 did not match 🔥")
	}
	if !has(Search("불", []string{"ko-KR"}), "🔥") {
		t.Error("ko-KR search for 불 did not match 🔥")
	}
	if !has(Search("feuer", []string{"de-DE"}), "🔥") {
		t.Error("de-DE search for feuer did not match 🔥")
	}
	if !has(Search("feu", []string{"fr-FR"}), "🔥") {
		t.Error("fr-FR search for feu did not match 🔥")
	}
	if !has(Search("fuego", []string{"es-ES"}), "🔥") {
		t.Error("es-ES search for fuego did not match 🔥")
	}

	// Direct emoji character query.
	direct := Search("🔥", []string{"en"})
	if len(direct) != 1 || direct[0].Emoji != "🔥" {
		t.Fatalf("direct search for 🔥 returned %+v", direct)
	}

	// Non-matching query returns empty slice.
	if got := Search("zzzznotanemoji123", []string{"en", "zh-Hans"}); len(got) != 0 {
		t.Errorf("non-matching query returned %d items", len(got))
	}
}

func TestByStringAndChildLocales(t *testing.T) {
	item, ok := ByString("👋🏽", []string{"en"})
	if !ok || item.Emoji != "👋🏽" || item.Name != "waving hand" {
		t.Fatalf("ByString(👋🏽) = %+v, %v", item, ok)
	}
	// Heart without VS16 resolves to ❤️.
	heart, ok := ByString("❤", []string{"en"})
	if !ok || heart.Emoji != "❤️" {
		t.Fatalf("ByString(❤) = %+v, %v", heart, ok)
	}
	// Child locale diff (en-gb inherits en and overrides British spellings).
	gb := LocaleTable("en-gb")
	if len(gb) != len(Base()) {
		t.Fatalf("en-gb length = %d, want %d", len(gb), len(Base()))
	}
}

func TestCategoryIndicesAndSkinVariant(t *testing.T) {
	base := Base()
	seen := 0
	for c := Smileys; c <= Flags; c++ {
		idxs := CategoryIndices(c)
		all := AllInCategory(c, []string{"en"})
		if len(idxs) != len(all) {
			t.Fatalf("CategoryIndices(%d) len = %d, want %d", c, len(idxs), len(all))
		}
		for i, idx := range idxs {
			if base[idx].Index != all[i].Index {
				t.Fatalf("CategoryIndices(%d)[%d] = %d, want %d", c, i, base[idx].Index, all[i].Index)
			}
		}
		seen += len(idxs)
	}
	if seen != len(base) {
		t.Fatalf("CategoryIndices covered %d entries, want %d", seen, len(base))
	}

	idx, canonical, ok := Lookup("👋")
	if !ok || canonical != "👋" {
		t.Fatalf("Lookup(👋) = (%d, %q, %v)", idx, canonical, ok)
	}
	if got := base[idx].SkinVariant(3); got != "👋🏽" {
		t.Errorf("SkinVariant(3) for 👋 = %q, want 👋🏽", got)
	}
	if !HasSkinToneModifier("👋🏽") || HasSkinToneModifier("👋") {
		t.Errorf("HasSkinToneModifier mismatch")
	}
	// Multi-person pair emoji selects uniform pair variant.
	pairIdx, _, ok := Lookup("🧑‍🤝‍🧑")
	if !ok {
		t.Fatal("Lookup(🧑‍🤝‍🧑) failed")
	}
	if got := base[pairIdx].SkinVariant(3); got != "🧑🏽‍🤝‍🧑🏽" {
		t.Errorf("SkinVariant(3) for 🧑‍🤝‍🧑 = %q, want 🧑🏽‍🤝‍🧑🏽", got)
	}
	// ASCII words fast-reject, while keycap emojis still resolve.
	if _, _, ok := Lookup("rocket"); ok {
		t.Error("Lookup(rocket) unexpectedly matched")
	}
	if _, _, ok := Lookup("#️⃣"); !ok {
		t.Error("Lookup(#️⃣) failed")
	}
}

func TestShortcodeLookup(t *testing.T) {
	base := Base()
	sc := shortcodeMap()
	if len(sc) < 7000 {
		t.Fatalf("shortcodeMap() has %d entries, want >= 7000", len(sc))
	}
	for code, target := range sc {
		if code == "" {
			t.Fatal("shortcodeMap contains empty key")
		}
		if int(target.baseIdx) < 0 || int(target.baseIdx) >= len(base) {
			t.Fatalf("shortcode %q has out-of-range baseIdx %d", code, target.baseIdx)
		}
		if target.skinIdx >= 0 && int(target.skinIdx) >= len(base[target.baseIdx].Skins) {
			t.Fatalf("shortcode %q has out-of-range skinIdx %d for baseIdx %d", code, target.skinIdx, target.baseIdx)
		}
	}

	// Exact matches, colon stripping, case insensitivity, skin tones, and source precedence.
	for _, tc := range []struct {
		in   string
		want string
	}{
		{":wave:", "👋"},
		{"wave", "👋"},
		{":WAVE:", "👋"},
		{"Wave", "👋"},
		{":heart:", "❤️"},
		{"heart", "❤️"},
		{":fire:", "🔥"},
		{"fire", "🔥"},
		{":+1:", "👍"},
		{"+1", "👍"},
		{":-1:", "👎"},
		{":thumbsup:", "👍"},
		{":wave_tone3:", "👋🏽"},
		{"wave_tone3", "👋🏽"},
		{":Wave_Tone3:", "👋🏽"},
		{":woman_technologist_tone2:", "👩🏼‍💻"},
		// Precedence: github wins over emojibase.
		{":sunny:", "☀️"},
		{":cat:", "🐱"},
		// Fallbacks: iamcal and cldr shortcodes resolve when absent from earlier sources.
		{":biohazard_sign:", "☣️"},
		{":exclamation_question_mark:", "⁉️"},
	} {
		idx, got, ok := LookupShortcode(tc.in)
		if !ok || got != tc.want || idx < 0 || idx >= len(base) {
			t.Errorf("LookupShortcode(%q) = (%d, %q, %v), want %q", tc.in, idx, got, ok, tc.want)
		}
	}

	// Reject malformed colons, empty inputs, Unicode glyphs, and CLDR-only search keywords.
	for _, bad := range []string{
		"",
		" ",
		":",
		"::",
		":wave",
		"wave:",
		"::wave::",
		": wave :",
		"hello",
		":hello:",
		"greetings",
		":greetings:",
		"waving hand",
		"🔥",
		"not_a_real_shortcode",
	} {
		if idx, got, ok := LookupShortcode(bad); ok {
			t.Errorf("LookupShortcode(%q) unexpectedly matched (%d, %q)", bad, idx, got)
		}
	}

	// Verify CLDR keyword search still finds "hello" while exact shortcode lookup rejects it.
	helloResults := Search("hello", []string{"en"})
	foundWave := false
	for _, it := range helloResults {
		if it.Emoji == "👋" {
			foundWave = true
			break
		}
	}
	if !foundWave {
		t.Error("Search(hello, en) no longer matches 👋")
	}

	// Localized metadata via ByShortcode preserves skin tone.
	tonedZH, ok := ByShortcode(":wave_tone3:", []string{"zh-Hans"})
	if !ok || tonedZH.Emoji != "👋🏽" || tonedZH.Name == "" || tonedZH.Name == "waving hand" {
		t.Fatalf("ByShortcode(:wave_tone3:, zh-Hans) = %+v, %v", tonedZH, ok)
	}
}

func TestShortcodeTableSkipsOutOfRange(t *testing.T) {
	raw := "ok\t0\t-1\n" +
		"skinned\t1\t2\n" +
		"max\t2147483647\n" +
		"negbase\t-1\n" +
		"hugebase\t2147483648\n" +
		"hugeskin\t0\t2147483648\n" +
		"negskin\t0\t-2\n" +
		"badnum\tx\n" +
		"notab\n"
	got := parseShortcodeTable(raw)
	want := map[string]shortcodeTarget{
		"ok":      {baseIdx: 0, skinIdx: -1},
		"skinned": {baseIdx: 1, skinIdx: 2},
		"max":     {baseIdx: 2147483647, skinIdx: -1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseShortcodeTable() = %#v, want %#v", got, want)
	}
}

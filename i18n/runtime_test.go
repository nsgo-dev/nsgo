package i18n_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/i18n"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func newTestCatalog() *i18n.Catalog {
	return i18n.NewCatalog("en", "fr").Define(
		[]string{"title", "save", "cancel"},
		i18n.MessageSpec{Key: "greeting", Params: []i18n.Param{{Name: "name", Kind: i18n.ParamString}}},
		i18n.MessageSpec{Key: "items", Params: []i18n.Param{{Name: "count", Kind: i18n.ParamInt}}},
		i18n.MessageSpec{Key: "ratio", Params: []i18n.Param{{Name: "r", Kind: i18n.ParamFloat}}},
		i18n.MessageSpec{Key: "due", Params: []i18n.Param{{Name: "at", Kind: i18n.ParamTime}}},
		i18n.MessageSpec{Key: "place", Params: []i18n.Param{{Name: "n", Kind: i18n.ParamInt}}},
		i18n.MessageSpec{Key: "role", Params: []i18n.Param{
			{Name: "gender", Kind: i18n.ParamString},
			{Name: "count", Kind: i18n.ParamInt},
		}},
		i18n.MessageSpec{Key: "obj", Params: []i18n.Param{{Name: "v", Kind: i18n.ParamAny}}},
	)
}

func TestMergeFormattingAndFallback(t *testing.T) {
	cat := newTestCatalog()
	i18n.SetApp(cat)
	defer i18n.SetApp(nil)

	at := time.Date(2026, 1, 5, 13, 7, 0, 0, time.UTC)

	var scope *core.Scope
	nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	}, nsgotest.Environment(core.Environment{Locale: "fr-CA", LocaleSettings: core.LocaleSettings{HourCycle: "h23"}}))

	// Merge formatted French messages and a partial fr-CA regional override.
	if err := cat.Merge(scope, "fr", map[string]string{
		"save":     "Enregistrer ''maintenant'' '{ok}'",
		"greeting": "Bonjour, {name} !",
		"items":    "{count, plural, offset:1 =0 {Aucun élément} =1 {Un seul élément} one {# autre élément} other {# autres éléments}}",
		"ratio":    "Taux {r, number, percent} ({r, number, ::.00 group-off})",
		"due":      "Échéance {at, date, medium} à {at, time, short}",
		"place":    "{n, selectordinal, one {#er} other {#e}}",
		"role":     "{count, plural, other {{gender, select, female {Elle a # fichiers} other {Ils ont # fichiers}}}}",
		"obj":      "Valeur: {v}",
	}); err != nil {
		t.Fatalf("Merge(fr): %v", err)
	}
	if err := cat.Merge(scope, "fr_ca", map[string]string{
		"save": "Sauvegarder",
	}); err != nil {
		t.Fatalf("Merge(fr_ca): %v", err)
	}

	// Canonicalized tag appears once in surface languages, not in static Languages().
	if got := cat.Languages(); !slices.Equal(got, []string{"en", "fr"}) {
		t.Fatalf("static Languages() = %v, want [en fr]", got)
	}
	if got := cat.LanguagesFor(scope); !slices.Equal(got, []string{"en", "fr", "fr-CA"}) {
		t.Fatalf("LanguagesFor = %v, want [en fr fr-CA]", got)
	}
	if got := cat.MatchFor(scope, "fr-CA"); got != "fr-CA" {
		t.Fatalf("MatchFor(fr-CA) = %q, want fr-CA", got)
	}

	ov := cat.Overlay(scope)
	if ov == nil {
		t.Fatal("Overlay returned nil after Merge")
	}

	// fr-CA overrides "save", while "fr" retains its own "save".
	if got, ok := ov.Text("fr-CA", "save"); !ok || got != "Sauvegarder" {
		t.Errorf("fr-CA save = (%q, %v), want (Sauvegarder, true)", got, ok)
	}
	if got, ok := ov.Text("fr", "save"); !ok || got != "Enregistrer 'maintenant' {ok}" {
		t.Errorf("fr save = (%q, %v), want apostrophe-unescaped string", got, ok)
	}
	if _, ok := ov.Text("fr-CA", "cancel"); ok {
		t.Error("fr-CA cancel unexpectedly present in overlay")
	}

	// Check every formatted ICU feature in French.
	hc := scope.Env().LocaleSettings().HourCycle
	for _, tc := range []struct {
		key  string
		args []any
		want string
	}{
		{"greeting", []any{"Ada"}, "Bonjour, Ada !"},
		{"items", []any{0}, "Aucun élément"},
		{"items", []any{1}, "Un seul élément"},
		{"items", []any{2}, "1 autre élément"},
		{"items", []any{5}, "4 autres éléments"},
		{"ratio", []any{0.25}, "Taux " + i18n.FormatPercent("fr", 0.25) + " (" + i18n.FormatNumberSkeleton("fr", 0.25, ".00 group-off") + ")"},
		{"due", []any{at}, "Échéance " + i18n.FormatDate("fr-u-hc-h23", at, i18n.DateOptions{Date: i18n.MediumStyle}) + " à " + i18n.FormatDate("fr-u-hc-h23", at, i18n.DateOptions{Time: i18n.ShortStyle})},
		{"place", []any{1}, "1er"},
		{"place", []any{2}, "2e"},
		{"role", []any{"female", 3}, "Elle a 3 fichiers"},
		{"role", []any{"other", 3}, "Ils ont 3 fichiers"},
		{"obj", []any{42}, "Valeur: 42"},
	} {
		got, ok := ov.Format("fr", hc, tc.key, tc.args...)
		if !ok || got != tc.want {
			t.Errorf("Format(%q, %v) = (%q, %v), want (%q, true)", tc.key, tc.args, got, ok, tc.want)
		}
	}

	// Plain {at} formats as short date + time, and constant override of a parameterized key works.
	if err := cat.Merge(scope, "fr", map[string]string{
		"due":      "Quand: {at}",
		"greeting": "Salut !",
		"cancel":   "",
	}); err != nil {
		t.Fatalf("second Merge(fr): %v", err)
	}
	ov = cat.Overlay(scope)
	wantPlainDue := "Quand: " + i18n.FormatDate("fr-u-hc-h23", at, i18n.DateOptions{Date: i18n.ShortStyle, Time: i18n.ShortStyle})
	if got, ok := ov.Format("fr", hc, "due", at); !ok || got != wantPlainDue {
		t.Errorf("plain due = (%q, %v), want (%q, true)", got, ok, wantPlainDue)
	}
	if got, ok := ov.Format("fr", hc, "greeting", "Ada"); !ok || got != "Salut !" {
		t.Errorf("constant override greeting = (%q, %v), want (Salut !, true)", got, ok)
	}
	if got, ok := ov.Text("fr", "cancel"); !ok || got != "" {
		t.Errorf("empty string override cancel = (%q, %v), want (\"\", true)", got, ok)
	}
	// Earlier key not in the second merge is preserved.
	if got, ok := ov.Format("fr", hc, "items", 0); !ok || got != "Aucun élément" {
		t.Errorf("preserved items = (%q, %v), want (Aucun élément, true)", got, ok)
	}
}

func TestMergeIdempotentAndDeduplicatesLanguages(t *testing.T) {
	cat := newTestCatalog()
	i18n.SetApp(cat)
	defer i18n.SetApp(nil)

	var (
		scope     *core.Scope
		langRuns  int
		textRuns  int
		shownText string
		shownLang []string
	)
	nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		cx.Effect(func() {
			langRuns++
			shownLang = cat.LanguagesFor(cx)
		})
		cx.Effect(func() {
			textRuns++
			if ov := cat.Overlay(cx); ov != nil {
				shownText, _ = ov.Text("de", "save")
			}
		})
		return core.View{}
	}, nsgotest.Environment(core.Environment{Locale: "en"}))

	if langRuns != 1 || textRuns != 1 {
		t.Fatalf("initial runs = (%d, %d), want (1, 1)", langRuns, textRuns)
	}

	pack := map[string]string{"save": "Speichern", "greeting": "Hallo, {name}!"}
	if err := cat.Merge(scope, "de", pack); err != nil {
		t.Fatalf("first Merge(de): %v", err)
	}
	if !slices.Equal(shownLang, []string{"en", "fr", "de"}) {
		t.Fatalf("LanguagesFor after first merge = %v, want [en fr de]", shownLang)
	}
	if shownText != "Speichern" {
		t.Fatalf("shownText = %q, want Speichern", shownText)
	}
	if langRuns != 2 || textRuns != 2 {
		t.Fatalf("runs after first merge = (%d, %d), want (2, 2)", langRuns, textRuns)
	}

	// Loading the same pack again (even with different case "DE") is idempotent and does not re-trigger effects.
	if err := cat.Merge(scope, "DE", pack); err != nil {
		t.Fatalf("duplicate Merge(DE): %v", err)
	}
	if !slices.Equal(cat.LanguagesFor(scope), []string{"en", "fr", "de"}) {
		t.Fatalf("LanguagesFor after duplicate = %v, want [en fr de]", cat.LanguagesFor(scope))
	}
	if langRuns != 2 || textRuns != 2 {
		t.Fatalf("duplicate merge triggered extra runs: (%d, %d), want (2, 2)", langRuns, textRuns)
	}

	// Updating one key replaces only that key without bumping languages.
	if err := cat.Merge(scope, "de", map[string]string{"save": "Jetzt speichern"}); err != nil {
		t.Fatalf("update Merge(de): %v", err)
	}
	if shownText != "Jetzt speichern" {
		t.Fatalf("shownText after update = %q, want Jetzt speichern", shownText)
	}
	if langRuns != 2 || textRuns != 3 {
		t.Fatalf("runs after single-key update = (%d, %d), want (2, 3)", langRuns, textRuns)
	}
	if got, ok := cat.Overlay(scope).Format("de", "", "greeting", "Ada"); !ok || got != "Hallo, Ada!" {
		t.Fatalf("preserved greeting = (%q, %v), want (Hallo, Ada!, true)", got, ok)
	}
}

func TestMergeAtomicValidationRejectsInvalidPacks(t *testing.T) {
	cat := newTestCatalog()
	i18n.SetApp(cat)
	defer i18n.SetApp(nil)

	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	}, nsgotest.Environment(core.Environment{Locale: "en"}))

	// Seed one valid French override so we can prove failed merges don't corrupt existing overrides either.
	if err := cat.Merge(scope, "fr", map[string]string{"save": "Initial"}); err != nil {
		t.Fatal(err)
	}

	// Invalid receivers and scopes.
	var nilCat *i18n.Catalog
	if err := nilCat.Merge(scope, "de", map[string]string{"save": "X"}); err == nil {
		t.Error("nil catalog Merge succeeded")
	}
	if err := cat.Merge(nil, "de", map[string]string{"save": "X"}); err == nil {
		t.Error("nil scope Merge succeeded")
	}
	child := scope.Child()
	child.Dispose()
	if err := cat.Merge(child, "de", map[string]string{"save": "X"}); err == nil {
		t.Error("disposed scope Merge succeeded")
	}

	// Invalid language tags.
	for _, badLang := range []string{"", "not a tag!", "und", "en-XA", "ar-XB", "fr-u-hc-h23", "fr-x-priv", "123"} {
		if err := cat.Merge(scope, badLang, map[string]string{"save": "X"}); err == nil {
			t.Errorf("Merge(%q) succeeded, want error", badLang)
		}
	}

	// Invalid packs: each includes a valid key ("save") alongside an invalid key to verify atomicity.
	cases := []struct {
		name     string
		lang     string
		messages map[string]string
		wantErr  string
	}{
		{
			name:     "unknown message key",
			lang:     "es",
			messages: map[string]string{"save": "Guardar", "nonexistent": "Nope"},
			wantErr:  "unknown message key",
		},
		{
			name:     "unclosed brace",
			lang:     "es",
			messages: map[string]string{"save": "Guardar", "greeting": "Hola, {name"},
			wantErr:  "greeting",
		},
		{
			name:     "unexpected closing brace",
			lang:     "es",
			messages: map[string]string{"save": "Guardar", "cancel": "Cancelar }"},
			wantErr:  "unexpected }",
		},
		{
			name:     "missing other case in plural",
			lang:     "es",
			messages: map[string]string{"save": "Guardar", "items": "{count, plural, one {# elemento}}"},
			wantErr:  "no other case",
		},
		{
			name:     "unsupported number skeleton",
			lang:     "es",
			messages: map[string]string{"save": "Guardar", "ratio": "{r, number, ::currency/EUR}"},
			wantErr:  "not supported",
		},
		{
			name:     "unsupported date skeleton",
			lang:     "es",
			messages: map[string]string{"save": "Guardar", "due": "{at, date, ::yQQQ}"},
			wantErr:  "date skeleton",
		},
		{
			name:     "placeholder on zero-arg message",
			lang:     "es",
			messages: map[string]string{"save": "Guardar {who}"},
			wantErr:  "not a parameter",
		},
		{
			name:     "undeclared placeholder on formatted message",
			lang:     "es",
			messages: map[string]string{"save": "Guardar", "greeting": "Hola {name} y {extra}"},
			wantErr:  "not a parameter",
		},
		{
			name:     "string used as plural",
			lang:     "fr",
			messages: map[string]string{"save": "ShouldNotApply", "greeting": "{name, plural, one {#} other {#}}"},
			wantErr:  "cannot count",
		},
		{
			name:     "string used as date",
			lang:     "fr",
			messages: map[string]string{"save": "ShouldNotApply", "greeting": "{name, date, short}"},
			wantErr:  "date or time cannot write",
		},
		{
			name:     "int used in select",
			lang:     "fr",
			messages: map[string]string{"save": "ShouldNotApply", "items": "{count, select, one {a} other {b}}"},
			wantErr:  "select cannot choose by",
		},
		{
			name:     "int used as date",
			lang:     "fr",
			messages: map[string]string{"save": "ShouldNotApply", "items": "{count, date, medium}"},
			wantErr:  "date or time cannot write",
		},
		{
			name:     "time used as number",
			lang:     "fr",
			messages: map[string]string{"save": "ShouldNotApply", "due": "{at, number}"},
			wantErr:  "DateTime",
		},
		{
			name:     "any used as plural",
			lang:     "fr",
			messages: map[string]string{"save": "ShouldNotApply", "obj": "{v, plural, one {#} other {#}}"},
			wantErr:  "cannot count",
		},
	}

	for _, tc := range cases {
		var (
			err   error
			langs []string
			frSav string
			frOk  bool
			esOk  bool
		)
		app.Post(func() {
			err = cat.Merge(scope, tc.lang, tc.messages)
			langs = cat.LanguagesFor(scope)
			ov := cat.Overlay(scope)
			frSav, frOk = ov.Text("fr", "save")
			_, esOk = ov.Text("es", "save")
		})
		app.Settle()
		if err == nil {
			t.Fatalf("%s: Merge succeeded, want error containing %q", tc.name, tc.wantErr)
		}
		if !strings.Contains(err.Error(), tc.wantErr) {
			t.Errorf("%s: Merge error = %q, want substring %q", tc.name, err.Error(), tc.wantErr)
		}
		// Nothing was partially applied: "es" was never added and "fr" save is still "Initial".
		if !slices.Equal(langs, []string{"en", "fr"}) {
			t.Errorf("%s: LanguagesFor mutated to %v after failed merge", tc.name, langs)
		}
		if !frOk || frSav != "Initial" {
			t.Errorf("%s: fr save mutated to (%q, %v) after failed merge", tc.name, frSav, frOk)
		}
		if esOk {
			t.Errorf("%s: es save was partially applied after failed merge", tc.name)
		}
	}
}

func TestMergeTriggersRTLAndLanguageMatchPerSurface(t *testing.T) {
	cat := newTestCatalog()
	i18n.SetApp(cat)
	defer i18n.SetApp(nil)

	var (
		scope1, scope2 *core.Scope
	)
	app1 := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope1 = cx
		return core.Text{TestID: "state", ContentFunc: func() string {
			dir := "ltr"
			if cx.Env().RTL() {
				dir = "rtl"
			}
			return i18n.Language(cx) + " " + dir
		}}
	}, nsgotest.Environment(core.Environment{Locale: "ar-EG"}))

	app2 := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope2 = cx
		return core.Text{TestID: "state", ContentFunc: func() string {
			dir := "ltr"
			if cx.Env().RTL() {
				dir = "rtl"
			}
			return i18n.Language(cx) + " " + dir
		}}
	}, nsgotest.Environment(core.Environment{Locale: "ar-EG"}))

	if got := app1.Find("id:state").Text; got != "en ltr" {
		t.Fatalf("app1 initial = %q, want en ltr", got)
	}
	if got := app2.Find("id:state").Text; got != "en ltr" {
		t.Fatalf("app2 initial = %q, want en ltr", got)
	}

	// Merging Arabic into surface 1 immediately switches surface 1 to ar + RTL without affecting surface 2.
	var mergeErr error
	app1.Post(func() { mergeErr = cat.Merge(scope1, "ar", map[string]string{"save": "حفظ"}) })
	app1.Settle()
	if mergeErr != nil {
		t.Fatalf("Merge(ar): %v", mergeErr)
	}
	app2.Settle()
	if got := app1.Find("id:state").Text; got != "ar rtl" {
		t.Fatalf("app1 after Merge(ar) = %q, want ar rtl", got)
	}
	if got := app2.Find("id:state").Text; got != "en ltr" {
		t.Fatalf("app2 after app1 Merge(ar) = %q, want en ltr", got)
	}
	if got := cat.LanguagesFor(scope2); !slices.Equal(got, []string{"en", "fr"}) {
		t.Fatalf("scope2 LanguagesFor = %v, want [en fr]", got)
	}
}

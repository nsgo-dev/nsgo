package nsgotest_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	baselocales "github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/i18n"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// settingsCatalog models a generated catalog with compiled English and
// French translations (including a key missing from French so fallback is
// exercised alongside runtime merges).
type settingsCatalog struct {
	cat *i18n.Catalog
}

func newSettingsCatalog() *settingsCatalog {
	return &settingsCatalog{
		cat: i18n.NewCatalog("en", "fr").Define(
			[]string{"title", "save", "cancel", "englishOnly", "languageName"},
			i18n.MessageSpec{Key: "greeting", Params: []i18n.Param{{Name: "name", Kind: i18n.ParamString}}},
			i18n.MessageSpec{Key: "items", Params: []i18n.Param{{Name: "count", Kind: i18n.ParamInt}}},
			i18n.MessageSpec{Key: "due", Params: []i18n.Param{{Name: "at", Kind: i18n.ParamTime}}},
		),
	}
}

type settingsMessages struct {
	c       *settingsCatalog
	lang    string
	hc      string
	overlay *i18n.Overlay
}

func (c *settingsCatalog) For(cx *core.Scope) settingsMessages {
	ov := c.cat.Overlay(cx)
	return settingsMessages{
		c:       c,
		lang:    c.cat.MatchFor(cx, i18n.Language(cx)),
		hc:      cx.Env().LocaleSettings().HourCycle,
		overlay: ov,
	}
}

func (m settingsMessages) In(locale string) settingsMessages {
	m.lang = m.c.cat.MatchOverlay(m.overlay, locale)
	return m
}

func (m settingsMessages) text(key string) string {
	compiled := map[string]map[string]string{
		"en": {
			"title":        "Settings",
			"save":         "Save",
			"cancel":       "Cancel",
			"englishOnly":  "Build info",
			"languageName": "English",
		},
		"fr": {
			"title":        "Paramètres",
			"save":         "Enregistrer",
			"cancel":       "Annuler",
			"languageName": "Français",
		},
	}
	for lang := m.lang; ; lang = i18n.Parent(lang) {
		if lang != "" {
			if m.overlay != nil {
				if s, ok := m.overlay.Text(lang, key); ok {
					return s
				}
			}
			if s := compiled[lang][key]; s != "" {
				return s
			}
		} else {
			if m.overlay != nil {
				if s, ok := m.overlay.Text("en", key); ok {
					return s
				}
			}
			return compiled["en"][key]
		}
	}
}

func (m settingsMessages) Greeting(name string) string {
	for lang := m.lang; ; lang = i18n.Parent(lang) {
		if lang != "" {
			if m.overlay != nil {
				if s, ok := m.overlay.Format(lang, m.hc, "greeting", name); ok {
					return s
				}
			}
			switch lang {
			case "en":
				return "Hello, " + name + "!"
			case "fr":
				return "Bonjour, " + name + " !"
			}
		} else {
			if m.overlay != nil {
				if s, ok := m.overlay.Format("en", m.hc, "greeting", name); ok {
					return s
				}
			}
			return "Hello, " + name + "!"
		}
	}
}

func (m settingsMessages) Items(count int) string {
	for lang := m.lang; ; lang = i18n.Parent(lang) {
		if lang != "" {
			if m.overlay != nil {
				if s, ok := m.overlay.Format(lang, m.hc, "items", count); ok {
					return s
				}
			}
			switch lang {
			case "en":
				if count == 1 {
					return i18n.FormatNumber("en", float64(count)) + " item"
				}
				return i18n.FormatNumber("en", float64(count)) + " items"
			case "fr":
				if count == 0 || count == 1 {
					return i18n.FormatNumber("fr", float64(count)) + " élément"
				}
				return i18n.FormatNumber("fr", float64(count)) + " éléments"
			}
		} else {
			if m.overlay != nil {
				if s, ok := m.overlay.Format("en", m.hc, "items", count); ok {
					return s
				}
			}
			if count == 1 {
				return i18n.FormatNumber("en", float64(count)) + " item"
			}
			return i18n.FormatNumber("en", float64(count)) + " items"
		}
	}
}

func (m settingsMessages) Due(at time.Time) string {
	dated := func(lang string) string {
		if m.hc == "" {
			return lang
		}
		return lang + "-u-hc-" + m.hc
	}
	for lang := m.lang; ; lang = i18n.Parent(lang) {
		if lang != "" {
			if m.overlay != nil {
				if s, ok := m.overlay.Format(lang, m.hc, "due", at); ok {
					return s
				}
			}
			switch lang {
			case "en":
				return "Due " + i18n.FormatDate(dated("en"), at, i18n.DateOptions{Date: i18n.MediumStyle})
			case "fr":
				return "Pour le " + i18n.FormatDate(dated("fr"), at, i18n.DateOptions{Date: i18n.MediumStyle})
			}
		} else {
			if m.overlay != nil {
				if s, ok := m.overlay.Format("en", m.hc, "due", at); ok {
					return s
				}
			}
			return "Due " + i18n.FormatDate(dated("en"), at, i18n.DateOptions{Date: i18n.MediumStyle})
		}
	}
}

// TestRuntimePartialI18nMultiWindow verifies issue #4328 end to end across
// two open windows displaying the same settings screen: per-surface
// isolation, preserving view identity and form state on active-language
// updates, immediate language picker updates with CLDR fallback for new
// partial locales, duplicate-load idempotency, single-key replacement, and
// atomic rejection of invalid packs.
func TestRuntimePartialI18nMultiWindow(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("headless multi-window runtime i18n test")
	}

	sc := newSettingsCatalog()
	i18n.SetApp(sc.cat)
	defer i18n.SetApp(nil)

	dueAt := time.Date(2026, 3, 15, 14, 30, 0, 0, time.UTC)

	type winState struct {
		cx     *core.Scope
		mounts int
		note   *core.Signal[string]
		count  *core.Signal[int]
	}
	w1 := &winState{}
	w2 := &winState{}

	settingsScreen := func(st *winState) func(*core.Scope) core.Node {
		return func(cx *core.Scope) core.Node {
			st.cx = cx
			st.mounts++
			st.note = core.NewSignal(cx, "")
			st.count = core.NewSignal(cx, 3)

			return core.View{
				Style: core.Style{FlexGrow: 1, Gap: 4},
				Children: []core.Node{
					core.Text{TestID: "title", ContentFunc: func() string { return sc.For(cx).text("title") }},
					core.Text{TestID: "save", ContentFunc: func() string { return sc.For(cx).text("save") }},
					core.Text{TestID: "cancel", ContentFunc: func() string { return sc.For(cx).text("cancel") }},
					core.Text{TestID: "english-only", ContentFunc: func() string { return sc.For(cx).text("englishOnly") }},
					core.Text{TestID: "greeting", ContentFunc: func() string { return sc.For(cx).Greeting("Ada") }},
					core.Text{TestID: "items", ContentFunc: func() string { return sc.For(cx).Items(st.count.Get()) }},
					core.Text{TestID: "due", ContentFunc: func() string { return sc.For(cx).Due(dueAt) }},
					core.Input{
						TestID:   "note",
						Value:    st.note.Get,
						OnChange: st.note.Set,
						Style:    core.Style{Height: core.Pt(28)},
					},
					core.View{
						TestID: "picker",
						Children: []core.Node{
							core.Each(
								func() []string { return sc.cat.LanguagesFor(cx) },
								func(lang string) string { return lang },
								func(_ *core.Scope, item func() string, _ func() int) core.Node {
									lang := item()
									return core.View{
										TestID:  "pick-" + lang,
										Role:    core.RoleButton,
										Style:   core.Style{Height: core.Pt(24)},
										OnPress: func(core.PressEvent) { cx.SetLocale(lang) },
										Children: []core.Node{
											core.Text{
												TestID:      "pick-label-" + lang,
												ContentFunc: func() string { return sc.For(cx).In(lang).text("languageName") },
											},
										},
									}
								},
							),
						},
					},
				},
			}
		}
	}

	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		desktop.SetShutdownMode(cx, desktop.ShutdownOnExplicit)
		cx.SetLocale("fr")
		cx.SetMainView(settingsScreen(w1))
		desktop.OpenWindow(cx, desktop.WindowOptions{
			Key:    "second-settings",
			Title:  "Settings 2",
			Width:  360,
			Height: 420,
		}, settingsScreen(w2))
	}, nsgotest.Environment(core.Environment{
		OS:             core.OSMacOS,
		Idiom:          core.IdiomDesktop,
		Locale:         "en-US",
		LocaleSettings: core.LocaleSettings{HourCycle: "h23"},
	}))

	sec := app.Surface("title:Settings 2")

	// Both windows start with original French translations.
	for name, s := range map[string]*nsgotest.Surface{"window1": app.Surface("index:0"), "window2": sec} {
		if got := s.Find("id:save").Text; got != "Enregistrer" {
			t.Fatalf("%s initial save = %q, want Enregistrer", name, got)
		}
		if got := s.Find("id:cancel").Text; got != "Annuler" {
			t.Fatalf("%s initial cancel = %q, want Annuler", name, got)
		}
		if got := s.Find("id:greeting").Text; got != "Bonjour, Ada !" {
			t.Fatalf("%s initial greeting = %q, want Bonjour, Ada !", name, got)
		}
		if got := s.Find("id:items").Text; got != "3 éléments" {
			t.Fatalf("%s initial items = %q, want 3 éléments", name, got)
		}
		if got := s.Find("id:english-only").Text; got != "Build info" {
			t.Fatalf("%s initial english-only = %q, want Build info", name, got)
		}
	}

	// Enter form state in Window 1 before updating the active French pack.
	app.Type("id:note", "unsaved draft")
	if got := w1.note.Get(); got != "unsaved draft" {
		t.Fatalf("window1 note before merge = %q, want unsaved draft", got)
	}

	// 1. Update active language ("fr") on Window 1 with a partial pack.
	var mergeErr error
	app.Post(func() {
		mergeErr = sc.cat.Merge(w1.cx, "fr", map[string]string{
			"save":     "Sauvegarder",
			"greeting": "Salut, {name} !",
			"items":    "{count, plural, =0 {Aucun fichier} one {# fichier} other {# fichiers}}",
		})
	})
	app.Settle()
	if mergeErr != nil {
		t.Fatalf("Merge(w1, fr): %v", mergeErr)
	}

	// Window 1 updates only the supplied keys without remounting or losing form state.
	if w1.mounts != 1 {
		t.Fatalf("window1 remounted: mounts = %d, want 1", w1.mounts)
	}
	if got := w1.note.Get(); got != "unsaved draft" {
		t.Fatalf("window1 lost form state: note = %q, want unsaved draft", got)
	}
	if got := app.Find("id:save").Text; got != "Sauvegarder" {
		t.Errorf("window1 save = %q, want Sauvegarder", got)
	}
	if got := app.Find("id:cancel").Text; got != "Annuler" {
		t.Errorf("window1 cancel = %q, want Annuler (unaffected)", got)
	}
	if got := app.Find("id:greeting").Text; got != "Salut, Ada !" {
		t.Errorf("window1 greeting = %q, want Salut, Ada !", got)
	}
	if got := app.Find("id:items").Text; got != "3 fichiers" {
		t.Errorf("window1 items = %q, want 3 fichiers", got)
	}
	if got := app.Find("id:title").Text; got != "Paramètres" {
		t.Errorf("window1 title = %q, want Paramètres (unaffected)", got)
	}

	// Window 2 keeps its original French text completely untouched.
	if got := sec.Find("id:save").Text; got != "Enregistrer" {
		t.Errorf("window2 save = %q, want Enregistrer", got)
	}
	if got := sec.Find("id:greeting").Text; got != "Bonjour, Ada !" {
		t.Errorf("window2 greeting = %q, want Bonjour, Ada !", got)
	}
	if got := sec.Find("id:items").Text; got != "3 éléments" {
		t.Errorf("window2 items = %q, want 3 éléments", got)
	}

	// 2. Load a new partial regional locale ("fr-CA") into Window 1.
	app.Post(func() {
		mergeErr = sc.cat.Merge(w1.cx, "fr-CA", map[string]string{
			"save":         "Enregistrer (CA)",
			"languageName": "Français (Canada)",
		})
	})
	app.Settle()
	if mergeErr != nil {
		t.Fatalf("Merge(w1, fr-CA): %v", mergeErr)
	}

	// Appears immediately in Window 1's picker, not in Window 2's picker.
	if got := app.Find("id:pick-label-fr-CA").Text; got != "Français (Canada)" {
		t.Fatalf("window1 picker fr-CA label = %q, want Français (Canada)", got)
	}
	if sec.Exists("id:pick-fr-CA") {
		t.Fatal("window2 picker unexpectedly contains fr-CA")
	}

	// Selecting fr-CA uses fr-CA's keys, falls back to Window 1's fr (runtime + compiled), then en.
	app.Press("id:pick-fr-CA")
	if got := app.Find("id:save").Text; got != "Enregistrer (CA)" {
		t.Errorf("fr-CA save = %q, want Enregistrer (CA)", got)
	}
	if got := app.Find("id:greeting").Text; got != "Salut, Ada !" {
		t.Errorf("fr-CA greeting fallback to fr overlay = %q, want Salut, Ada !", got)
	}
	if got := app.Find("id:cancel").Text; got != "Annuler" {
		t.Errorf("fr-CA cancel fallback to compiled fr = %q, want Annuler", got)
	}
	if got := app.Find("id:english-only").Text; got != "Build info" {
		t.Errorf("fr-CA english-only fallback to en = %q, want Build info", got)
	}

	// 3. Load a brand-new partial base locale ("es") with formatted date and plural.
	esPack := map[string]string{
		"title":        "Configuración",
		"languageName": "Español",
		"items":        "{count, plural, one {# elemento} other {# elementos}}",
		"due":          "Vence el {at, date, medium} a las {at, time, short}",
	}
	app.Post(func() {
		mergeErr = sc.cat.Merge(w1.cx, "es", esPack)
	})
	app.Settle()
	if mergeErr != nil {
		t.Fatalf("Merge(w1, es): %v", mergeErr)
	}
	if got := app.Find("id:pick-label-es").Text; got != "Español" {
		t.Fatalf("window1 picker es label = %q, want Español", got)
	}
	if sec.Exists("id:pick-es") {
		t.Fatal("window2 picker unexpectedly contains es")
	}

	app.Press("id:pick-es")
	if got := app.Find("id:title").Text; got != "Configuración" {
		t.Errorf("es title = %q, want Configuración", got)
	}
	if got := app.Find("id:items").Text; got != "3 elementos" {
		t.Errorf("es items = %q, want 3 elementos", got)
	}
	wantEsDue := "Vence el " + i18n.FormatDate("es-u-hc-h23", dueAt, i18n.DateOptions{Date: i18n.MediumStyle}) +
		" a las " + i18n.FormatDate("es-u-hc-h23", dueAt, i18n.DateOptions{Time: i18n.ShortStyle})
	if got := app.Find("id:due").Text; got != wantEsDue {
		t.Errorf("es due = %q, want %q", got, wantEsDue)
	}
	// Missing keys in "es" fall back cleanly to source "en".
	if got := app.Find("id:cancel").Text; got != "Cancel" {
		t.Errorf("es cancel fallback = %q, want Cancel", got)
	}
	if got := app.Find("id:save").Text; got != "Save" {
		t.Errorf("es save fallback = %q, want Save", got)
	}

	// 4. Loading the exact same pack twice is idempotent with a single language entry.
	app.Post(func() {
		mergeErr = sc.cat.Merge(w1.cx, "es", esPack)
	})
	app.Settle()
	if mergeErr != nil {
		t.Fatalf("duplicate Merge(w1, es): %v", mergeErr)
	}
	var w1Langs []string
	app.Post(func() { w1Langs = sc.cat.LanguagesFor(w1.cx) })
	app.Settle()
	if !slices.Equal(w1Langs, []string{"en", "fr", "fr-CA", "es"}) {
		t.Fatalf("w1 LanguagesFor after duplicate = %v, want [en fr fr-CA es]", w1Langs)
	}
	if got := app.Find("id:title").Text; got != "Configuración" {
		t.Errorf("es title after duplicate = %q, want Configuración", got)
	}

	// 5. A later update can replace an individual key while keeping the rest.
	app.Post(func() {
		mergeErr = sc.cat.Merge(w1.cx, "es", map[string]string{"title": "Ajustes"})
	})
	app.Settle()
	if mergeErr != nil {
		t.Fatalf("single-key Merge(w1, es): %v", mergeErr)
	}
	if got := app.Find("id:title").Text; got != "Ajustes" {
		t.Errorf("es title after replacement = %q, want Ajustes", got)
	}
	if got := app.Find("id:items").Text; got != "3 elementos" {
		t.Errorf("es items after single-key replacement = %q, want 3 elementos", got)
	}

	// 6. Atomic rejection: invalid pack with a valid key + incompatible placeholder applies nothing.
	app.Post(func() {
		mergeErr = sc.cat.Merge(w1.cx, "es", map[string]string{
			"title":    "ShouldNotApply",
			"greeting": "{name, plural, one {#} other {#}}",
		})
	})
	app.Settle()
	if mergeErr == nil || !strings.Contains(mergeErr.Error(), "cannot count") {
		t.Fatalf("invalid placeholder Merge error = %v, want cannot count", mergeErr)
	}
	if got := app.Find("id:title").Text; got != "Ajustes" {
		t.Errorf("title mutated after rejected merge: %q, want Ajustes", got)
	}

	// Atomic rejection on a brand-new locale does not add the locale to the picker.
	app.Post(func() {
		mergeErr = sc.cat.Merge(w1.cx, "it", map[string]string{
			"title": "Impostazioni",
			"items": "{count, plural, one {# elemento}}", // missing other
		})
	})
	app.Settle()
	if mergeErr == nil || !strings.Contains(mergeErr.Error(), "no other case") {
		t.Fatalf("invalid syntax Merge error = %v, want no other case", mergeErr)
	}
	if app.Exists("id:pick-it") {
		t.Fatal("failed merge leaked it into language picker")
	}

	// Form state and mount count remained intact across every operation.
	if w1.mounts != 1 {
		t.Errorf("window1 mounts at end = %d, want 1", w1.mounts)
	}
	if got := w1.note.Get(); got != "unsaved draft" {
		t.Errorf("window1 note at end = %q, want unsaved draft", got)
	}
}

// TestGeneratedBaseCatalogRuntimeMerge exercises a real nsgo-generated
// catalog (base/locales) with per-surface runtime partial merges across two
// windows, including zero-arg texts, string arguments, and plural formatting.
func TestGeneratedBaseCatalogRuntimeMerge(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("headless multi-window runtime i18n test")
	}

	appCat := i18n.NewCatalog("en", "fr")
	i18n.SetApp(appCat)
	defer i18n.SetApp(nil)

	var win1Cx, win2Cx *core.Scope

	screen := func(dst **core.Scope) func(*core.Scope) core.Node {
		return func(cx *core.Scope) core.Node {
			*dst = cx
			return core.View{
				Style: core.Style{FlexGrow: 1, Gap: 4},
				Children: []core.Node{
					core.Text{TestID: "expand", ContentFunc: func() string { return baselocales.DiffExpandAll(cx) }},
					core.Text{TestID: "stage", ContentFunc: func() string { return baselocales.DiffStage(cx) }},
					core.Text{TestID: "sort", ContentFunc: func() string { return baselocales.SortBy(cx, "Date") }},
					core.Text{TestID: "unchanged", ContentFunc: func() string { return baselocales.DiffUnchangedLines(cx, 4) }},
				},
			}
		}
	}

	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		desktop.SetShutdownMode(cx, desktop.ShutdownOnExplicit)
		cx.SetLocale("fr")
		cx.SetMainView(screen(&win1Cx))
		desktop.OpenWindow(cx, desktop.WindowOptions{
			Key:    "base-locales-win2",
			Title:  "Win 2",
			Width:  320,
			Height: 240,
		}, screen(&win2Cx))
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	sec := app.Surface("title:Win 2")

	// Before merge, base/locales has no "fr", so both windows fall back to English.
	if got := app.Find("id:expand").Text; got != "Expand all" {
		t.Fatalf("win1 initial expand = %q, want Expand all", got)
	}
	if got := sec.Find("id:expand").Text; got != "Expand all" {
		t.Fatalf("win2 initial expand = %q, want Expand all", got)
	}

	// Merge partial French translations into base/locales on Window 1 only.
	var err error
	app.Post(func() {
		err = baselocales.Catalog.Merge(win1Cx, "fr", map[string]string{
			"diffExpandAll":      "Tout développer",
			"sortBy":             "Trier par {column}",
			"diffUnchangedLines": "{n, plural, one {# ligne inchangée} other {# lignes inchangées}}",
		})
	})
	app.Settle()
	if err != nil {
		t.Fatalf("baselocales.Catalog.Merge(win1, fr): %v", err)
	}

	// Window 1 uses the new French messages and falls back to English for "diffStage".
	if got := app.Find("id:expand").Text; got != "Tout développer" {
		t.Errorf("win1 expand = %q, want Tout développer", got)
	}
	if got := app.Find("id:stage").Text; got != "Stage" {
		t.Errorf("win1 stage fallback = %q, want Stage", got)
	}
	if got := app.Find("id:sort").Text; got != "Trier par Date" {
		t.Errorf("win1 sort = %q, want Trier par Date", got)
	}
	if got := app.Find("id:unchanged").Text; got != "4 lignes inchangées" {
		t.Errorf("win1 unchanged = %q, want 4 lignes inchangées", got)
	}

	// Window 2 remains completely unaffected.
	if got := sec.Find("id:expand").Text; got != "Expand all" {
		t.Errorf("win2 expand = %q, want Expand all", got)
	}
	if got := sec.Find("id:sort").Text; got != "Sort by Date" {
		t.Errorf("win2 sort = %q, want Sort by Date", got)
	}
	if got := sec.Find("id:unchanged").Text; got != "4 unchanged lines" {
		t.Errorf("win2 unchanged = %q, want 4 unchanged lines", got)
	}
}

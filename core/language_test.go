package core_test

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// languageApp shows the locale, the language and the direction, and two
// boxes in a row, which a press forces into locale.
func languageApp(locale string) func(cx *core.Scope) core.Node {
	return func(cx *core.Scope) core.Node {
		e := cx.Env()
		return core.View{Children: []core.Node{
			core.Text{TestID: "env", ContentFunc: func() string {
				dir := "ltr"
				if e.RTL() {
					dir = "rtl"
				}
				return e.Locale() + " " + e.Language() + " " + dir
			}},
			core.View{TestID: "force", OnPress: func(core.PressEvent) { cx.SetLocale(locale) }, Style: core.Style{Height: core.Pt(20)}},
			core.View{Style: core.Style{Direction: core.Row}, Children: []core.Node{
				core.View{TestID: "first", Style: core.Style{Width: core.Pt(10), Height: core.Pt(10)}},
				core.View{TestID: "second", Style: core.Style{Width: core.Pt(10), Height: core.Pt(10)}},
			}},
		}}
	}
}

func TestDirectionWithoutCatalogs(t *testing.T) {
	app := nsgotest.Start(t, languageApp("ar"), nsgotest.Environment(core.Environment{Locale: "he-IL", RTL: true}))
	if got := app.Find("id:env").Text; got != "he-IL  rtl" {
		t.Errorf("the system's: %q", got)
	}
	app.SetEnvironment(core.Environment{Locale: "en-US"})
	if got := app.Find("id:env").Text; got != "en-US  ltr" {
		t.Errorf("the system's: %q", got)
	}
	// A forced locale lays out as it is written.
	app.Press("id:force")
	if got := app.Find("id:env").Text; got != "ar  rtl" {
		t.Errorf("forced: %q", got)
	}
	if first, second := app.Find("id:first").Frame, app.Find("id:second").Frame; first.Origin.X <= second.Origin.X {
		t.Errorf("forced Arabic lays the row out left to right: %v, %v", first, second)
	}
}

func TestPlatformHearsLanguage(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Children: []core.Node{
			core.View{TestID: "force", OnPress: func(core.PressEvent) { cx.SetLocale("zh-Hans") }, Style: core.Style{Height: core.Pt(20)}},
			core.View{TestID: "reset", OnPress: func(core.PressEvent) { cx.SetLocale("") }, Style: core.Style{Height: core.Pt(20)}},
		}}
	}, nsgotest.Environment(core.Environment{Locale: "en-US"}))
	if app.Language != "en-US" {
		t.Errorf("the system's: %q", app.Language)
	}
	if app.LanguageForced {
		t.Error("the system's language is forced")
	}
	app.Press("id:force")
	if app.Language != "zh-Hans" || !app.LanguageForced {
		t.Errorf("forced: %q, forced %v", app.Language, app.LanguageForced)
	}
	app.Press("id:reset")
	if app.Language != "en-US" || app.LanguageForced {
		t.Errorf("reset: %q, forced %v", app.Language, app.LanguageForced)
	}
}

func TestDirectionFollowsLanguage(t *testing.T) {
	core.SetLanguageMatch(func(locale string) string {
		if strings.HasPrefix(locale, "ar") {
			return "ar"
		}
		return "en"
	})
	defer core.SetLanguageMatch(nil)
	// The system is Hebrew, which the app does not show: it shows English,
	// left to right.
	app := nsgotest.Start(t, languageApp("ar-EG"), nsgotest.Environment(core.Environment{Locale: "he-IL", RTL: true}))
	if got := app.Find("id:env").Text; got != "he-IL en ltr" {
		t.Errorf("Hebrew system: %q", got)
	}
	app.Press("id:force")
	if got := app.Find("id:env").Text; got != "ar-EG ar rtl" {
		t.Errorf("forced Arabic: %q", got)
	}
	if first, second := app.Find("id:first").Frame, app.Find("id:second").Frame; first.Origin.X <= second.Origin.X {
		t.Errorf("Arabic lays the row out left to right: %v, %v", first, second)
	}
}

func TestSurfaceLanguageMatchIsolatesSurfaces(t *testing.T) {
	type surfaceLang struct {
		lang *core.Signal[string]
	}
	core.SetSurfaceLanguageMatch(func(cx *core.Scope, locale string) string {
		st := cx.Env().I18nState(func(owner *core.Scope) any {
			return &surfaceLang{lang: core.NewSignal(owner, "en")}
		}).(*surfaceLang)
		if st.lang.Get() == locale {
			return locale
		}
		return "en"
	})
	defer core.SetLanguageMatch(nil)

	var scope1 *core.Scope
	textFor := func(cx *core.Scope) core.Node {
		return core.Text{TestID: "lang", ContentFunc: func() string {
			dir := "ltr"
			if cx.Env().RTL() {
				dir = "rtl"
			}
			return cx.Env().Language() + " " + dir
		}}
	}
	app1 := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope1 = cx
		return textFor(cx)
	}, nsgotest.Environment(core.Environment{Locale: "ar"}))
	app2 := nsgotest.Start(t, textFor, nsgotest.Environment(core.Environment{Locale: "ar"}))

	if app1.Find("id:lang").Text != "en ltr" || app2.Find("id:lang").Text != "en ltr" {
		t.Fatalf("initial = (%q, %q), want (en ltr, en ltr)", app1.Find("id:lang").Text, app2.Find("id:lang").Text)
	}

	app1.Post(func() {
		st := scope1.Env().I18nState(nil).(*surfaceLang)
		st.lang.Set("ar")
		scope1.Env().NotifyLanguageChanged()
	})
	app1.Settle()
	app2.Settle()

	if got := app1.Find("id:lang").Text; got != "ar rtl" {
		t.Errorf("app1 = %q, want ar rtl", got)
	}
	if app1.Language != "ar" {
		t.Errorf("app1 platform Language = %q, want ar", app1.Language)
	}
	if got := app2.Find("id:lang").Text; got != "en ltr" {
		t.Errorf("app2 = %q, want en ltr", got)
	}
	if app2.Language != "en" {
		t.Errorf("app2 platform Language = %q, want en", app2.Language)
	}
}

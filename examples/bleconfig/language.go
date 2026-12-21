package main

import (
	"slices"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/examples/bleconfig/locales"
	"github.com/nsgo-dev/nsgo/i18n"
	"github.com/nsgo-dev/nsgo/ui"
)

// languageKey keeps the language chosen in the header; without it the app
// follows the system's language.
const languageKey = "language"

// languageTags are the languages the selector offers, in their own names.
var languageTags = []string{
	"en", "zh-Hans", "zh-Hant", "ja", "ko", "es", "fr", "de", "pt", "ru", "it", "vi", "id", "tr",
}

// rememberLanguage shows the language chosen last time, or "" to follow the
// system's.
func rememberLanguage(cx *core.Scope) string {
	lang, ok := cx.Storage().GetItem(languageKey)
	if !ok || !slices.Contains(languageTags, lang) {
		return ""
	}
	cx.SetLocale(lang)
	return lang
}

// setLanguage shows lang and keeps the choice for the next launch.
func (a *app) setLanguage(lang string) {
	if !slices.Contains(languageTags, lang) {
		return
	}
	a.language.Set(lang)
	a.cx.SetLocale(lang)
	_ = a.cx.Storage().SetItem(languageKey, lang)
	// Clear transient messages so stale translated text is not left behind.
	a.powerErr.Set("")
	a.clearScanError()
	a.gatt.clearTransient()
	a.adv.clearTransient()
	a.srv.clearTransient()
}

func (a *app) languageSelect() core.Node {
	options := make([]ui.Option[string], len(languageTags))
	for i, tag := range languageTags {
		options[i] = ui.Option[string]{
			Value:  tag,
			Label:  locales.In(tag).LanguageName(),
			TestID: "language-" + testIDPart(tag),
		}
	}
	return ui.Select[string]{
		Label:   locales.Language(a.cx),
		TestID:  "language",
		Options: options,
		Value: func() string {
			if lang := a.language.Get(); lang != "" {
				return lang
			}
			return i18n.Language(a.cx)
		},
		OnChange:   a.setLanguage,
		Style:      core.Style{Width: core.Pt(170)},
		PopupStyle: core.Style{MinWidth: core.Pt(200)},
		Placement:  core.PlaceBottom,
		Align:      core.AlignStart,
	}
}

// languageField is the language selector with its caption, sized to sit
// beside the power switch in the header.
func (a *app) languageField() core.Node {
	colors := ui.ColorsOf(a.cx)
	return core.View{
		Style: core.Style{Gap: 2},
		Children: []core.Node{
			bleText(locales.Language(a.cx), 10.5, ui.Medium, colors.Muted),
			a.languageSelect(),
		},
	}
}

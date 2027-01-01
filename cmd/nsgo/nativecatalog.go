package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/cldr"
	"github.com/nsgo-dev/nsgo/internal/icumsg"
)

// nativeCatalog mirrors the messages of one of NSGo's catalogs that the tool writes into native code's resources, as the tool cannot import the catalog's package, which imports core. An app's catalogs supply them under the package's import path, as they supply any of NSGo's. A test holds each mirror to its package's YAML (testNativeCatalog).
type nativeCatalog struct {
	importPath string
	// languages are those of messages, the source first.
	languages []string
	messages  map[string]map[string]string // by language and key, with {name} for an argument
}

// nativeTexts are a nativeCatalog's messages with what an app supplies.
type nativeTexts struct {
	*nativeCatalog
	supplied map[string]map[string]*catalogMessage // by language and key
}

// with returns the catalog's messages with those app's catalogs supply; app is nil for an app without catalogs.
func (n *nativeCatalog) with(app *catalog) nativeTexts {
	t := nativeTexts{n, map[string]map[string]*catalogMessage{}}
	if app == nil {
		return t
	}
	for lang, f := range app.files {
		for _, s := range f.supplies {
			if s.importPath == n.importPath {
				t.supplied[lang] = s.msgs
			}
		}
	}
	return t
}

// text is a message in lang with args in it, looked up as the app's own code looks it up: in what the app supplies, then the catalog's own, along the language's CLDR parents, else in the source. It reports false for the source's text in another language, which has no translation.
func (t nativeTexts) text(lang, key string, args map[string]string) (string, bool, error) {
	langs := slices.Clone(t.languages)
	for l := range t.supplied {
		if !slices.Contains(langs, l) {
			langs = append(langs, l)
		}
	}
	slices.Sort(langs[len(t.languages):])
	matched := lang
	if !cldr.IsPseudo(lang) {
		matched = cldr.MatchCatalog(langs, lang)
	}
	for l := matched; l != "" && sameLanguage(l, lang); l = cldr.ParentLocale(l) {
		if m := t.supplied[l][key]; m != nil && (m.text != "" || len(m.parts) > 0) {
			text, err := t.format(m, args)
			return text, true, err
		}
		if msg := t.messages[l][key]; msg != "" {
			return replaceArgs(msg, args), true, nil
		}
	}
	// The app may supply the source's words too.
	source := t.languages[0]
	if m := t.supplied[source][key]; m != nil && (m.text != "" || len(m.parts) > 0) {
		text, err := t.format(m, args)
		return text, false, err
	}
	return replaceArgs(t.messages[source][key], args), false, nil
}

func sameLanguage(a, b string) bool {
	x, _ := cldr.ParseTag(a)
	y, _ := cldr.ParseTag(b)
	return x.Lang == y.Lang
}

// replaceArgs writes args over the {name} of a mirrored message.
func replaceArgs(msg string, args map[string]string) string {
	for name, value := range args {
		msg = strings.ReplaceAll(msg, "{"+name+"}", value)
	}
	return msg
}

// format is a message the app supplies, whose arguments are args alone; the catalogs' checks have held it to the source's.
func (t nativeTexts) format(m *catalogMessage, args map[string]string) (string, error) {
	var b strings.Builder
	for _, part := range m.parts {
		switch part := part.(type) {
		case icumsg.Text:
			b.WriteString(string(part))
		case icumsg.Arg:
			value, ok := args[part.Name]
			if !ok || part.Kind != "" {
				return "", fmt.Errorf("%s: %s takes no argument {%s}", t.importPath, m.key, part.Name)
			}
			b.WriteString(value)
		default:
			return "", fmt.Errorf("%s: %s is written without plurals or selects", t.importPath, m.key)
		}
	}
	return b.String(), nil
}

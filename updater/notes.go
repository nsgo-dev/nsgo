package updater

import (
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/i18n"
)

// Release is one release a check found: its Version as users see it and the Build compared with the running one, the release Channel it is on, "" for the default stream, when it was Published, its Page and its Notes, in the language the app shows. Feeds that say less, such as an appcast or the App Store, leave the rest zero.
type Release struct {
	Version, Build, Channel string
	Published               time.Time
	Page                    string
	Notes                   Notes
}

// Notes are a release's notes in Markdown, in the language the app shows (i18n.Language) where the release has notes in it, else in its default language. Language is the BCP 47 tag of the language they are in, "" for the release's default. Markdown is "" when the release has none, and while a long note waits in a file beside the release manifest, which the manifest pins by its Size in bytes and SHA-256: LoadNotes reads it.
type Notes struct {
	Language string
	Markdown string
	Size     int64

	file *core.UpdateNotes
}

// LoadNotes reads n's Markdown and done hears it on the app's graph goroutine: at once when n holds it, else once its file has downloaded from the app's mirrors, then its origin, as packages do, through the app's HTTP client where it set one (updatehttp), and matched the size and SHA-256 the signed release manifest pins. A file read once is not read again, and Status's releases then carry its Markdown. done hears why it failed, as when the file cannot be read within 30 seconds.
func LoadNotes(cx *core.Scope, n Notes, done func(markdown string, err error)) {
	if n.Markdown != "" || n.file == nil {
		done(n.Markdown, nil)
		return
	}
	core.LoadUpdateNotes(cx, *n.file, done)
}

// releaseOf is r with its notes in lang.
func releaseOf(r core.UpdateRelease, lang string) Release {
	return Release{Version: r.Version, Build: r.Build, Channel: r.Channel, Published: r.Published, Page: r.Page, Notes: notesIn(r.Notes, lang)}
}

// releasesOf are rs with their notes in the language the app shows under cx.
func releasesOf(cx *core.Scope, rs []core.UpdateRelease) []Release {
	if len(rs) == 0 {
		return nil
	}
	lang := i18n.Language(cx)
	out := make([]Release, len(rs))
	for i, r := range rs {
		out[i] = releaseOf(r, lang)
	}
	return out
}

// notesIn picks of a release's notes, the default first, those that suit lang best, as zh-Hant suits zh-TW, else the default ones, else the first, for a feed that has no default.
func notesIn(all []core.UpdateNotes, lang string) Notes {
	if len(all) == 0 {
		return Notes{}
	}
	tags := make([]string, 0, len(all)+1)
	tags = append(tags, "")
	for _, n := range all {
		if n.Language != "" {
			tags = append(tags, n.Language)
		}
	}
	pick := 0
	if len(tags) > 1 {
		// A catalog whose source language is "", which no locale suits, answers "" when none of the tags does.
		match := i18n.NewCatalog("", tags[1:]...).Match(lang)
		for i, n := range all {
			if n.Language == match {
				pick = i
				break
			}
		}
	}
	n := all[pick]
	notes := Notes{Language: n.Language, Markdown: n.Text, Size: n.Size}
	if n.Text == "" && n.URL != "" {
		notes.file = &n
	}
	return notes
}

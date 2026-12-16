//go:build !nsgo_steam

package updater_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/i18n"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/updater"
)

// notesFiles serves release notes files, by URL, as the platform's downloader does, and counts what it read.
type notesFiles struct {
	mu    sync.Mutex
	files map[string]string
	read  []string
}

func serveNotes(t *testing.T, files map[string]string) *notesFiles {
	t.Helper()
	s := &notesFiles{files: files}
	download := driver.UpdateDownload
	t.Cleanup(func() { driver.UpdateDownload = download })
	driver.UpdateDownload = func(_ context.Context, u driver.Update, dir string, _ func(driver.UpdateDownloadProgress)) (string, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.read = append(s.read, u.Download)
		text, ok := s.files[u.Download]
		sum := sha256.Sum256([]byte(text))
		if !ok || int64(len(text)) != u.Size || hex.EncodeToString(sum[:]) != u.SHA256 {
			return "", errors.New("404 or a digest that does not match")
		}
		path := filepath.Join(dir, "notes")
		return path, os.WriteFile(path, []byte(text), 0o600)
	}
	return s
}

// fileNotes are notes in lang kept in a file at url, as a release manifest lists them.
func fileNotes(lang, url, text string) core.UpdateNotes {
	sum := sha256.Sum256([]byte(text))
	return core.UpdateNotes{Language: lang, URL: url, Sources: []string{"https://mirror.example/" + url, url}, Size: int64(len(text)), SHA256: hex.EncodeToString(sum[:])}
}

// cumulative is 1.3 found by a user of 1.0, with the notes of 1.3, 1.2 and 1.1 a feed kept: in English, Simplified Chinese and Japanese, some in files.
func cumulative() core.UpdateCheck {
	published := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	return core.UpdateCheck{App: "Hello", Current: "1.0", Version: "1.3", URL: "https://example.com/hello/1.3", Releases: []core.UpdateRelease{
		{Version: "1.3", Build: "13", Published: published, Page: "https://example.com/hello/1.3", Notes: []core.UpdateNotes{
			{Text: "- Sync **faster**"},
			fileNotes("ja", "https://example.com/notes-1.3.ja.md", "- 同期が速く"),
			fileNotes("zh-Hans", "https://example.com/notes-1.3.zh-Hans.md", "- 同步**更快**"),
		}},
		{Version: "1.2", Build: "12", Published: published.AddDate(0, 0, -7), Page: "https://example.com/hello/1.2", Notes: []core.UpdateNotes{
			{Text: "- A dark theme"},
			{Language: "zh-Hant", Text: "- 深色主題"},
		}},
		{Version: "1.1", Build: "11", Published: published.AddDate(0, 0, -14), Notes: []core.UpdateNotes{
			fileNotes("", "https://example.com/notes-1.1.md", "Fixes a crash."),
			{Language: "zh-Hans", Text: "修复崩溃。"},
		}},
	}}
}

// An app reads the offered release's and the intervening releases' notes through updater, in its language where they have it, else in their default, reading a file of them on demand.
func TestFindReadsEachReleasesNotesInTheAppsLanguage(t *testing.T) {
	i18n.SetApp(i18n.NewCatalog("en", "zh-Hans", "ja"))
	defer i18n.SetApp(nil)
	files := serveNotes(t, map[string]string{
		"https://example.com/notes-1.3.zh-Hans.md": "- 同步**更快**",
		"https://example.com/notes-1.1.md":         "Fixes a crash.",
	})
	var loaded []string
	var errs []error
	var found updater.Update
	var status updater.State
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.Effect(func() { status = updater.Status(cx) })
		button := func(label string, press func()) core.Node {
			return base.Button{OnPress: func(core.PressEvent) { press() }, Children: []core.Node{core.Text{Content: label}}}
		}
		load := func(i int) func() {
			return func() {
				updater.LoadNotes(cx, found.Releases[i].Notes, func(markdown string, err error) {
					loaded, errs = append(loaded, markdown), append(errs, err)
				})
			}
		}
		return core.View{Children: []core.Node{
			button("find", func() { updater.Find(cx, false, func(u updater.Update) { found = u }) }),
			button("load 0", load(0)), button("load 1", load(1)), button("load 2", load(2)),
		}}
	}, nsgotest.Locale("zh-CN"), nsgotest.Environment(core.Environment{OS: core.OSLinux}))
	app.Update = func(bool) core.UpdateCheck { return cumulative() }
	app.Press("text:find")

	type want struct {
		version, lang, markdown string
		size                    int64
	}
	for i, w := range []want{
		{"1.3", "zh-Hans", "", int64(len("- 同步**更快**"))},
		// zh-Hant does not suit zh-CN: the default notes.
		{"1.2", "", "- A dark theme", 0},
		{"1.1", "zh-Hans", "修复崩溃。", 0},
	} {
		r := found.Releases[i]
		if r.Version != w.version || r.Notes.Language != w.lang || r.Notes.Markdown != w.markdown || r.Notes.Size != w.size {
			t.Errorf("release %d: %+v, want %+v", i, r, w)
		}
	}
	if found.Release != found.Releases[0] || found.Build != "13" || status.Available.Version != "1.3" || status.Available.Notes.Size != found.Notes.Size || len(status.Releases) != 3 {
		t.Fatalf("found %+v, status %+v", found, status)
	}
	// The file is read on demand, once, and Status then carries its Markdown.
	app.Press("text:load 0")
	app.WaitUntil(5*time.Second, func() bool { return len(loaded) == 1 })
	if loaded[0] != "- 同步**更快**" || errs[0] != nil || status.Available.Notes.Markdown != loaded[0] {
		t.Fatalf("loaded %q, %v; status %+v", loaded, errs, status.Available)
	}
	app.Press("text:load 0")
	app.Press("text:load 1")
	if len(loaded) != 3 || loaded[1] != loaded[0] || loaded[2] != "- A dark theme" || len(files.read) != 1 {
		t.Errorf("loaded %q, read %q", loaded, files.read)
	}

	// In English, the default notes, the one of 1.1 in a file.
	app = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return base.Button{OnPress: func(core.PressEvent) {
			updater.Find(cx, false, func(u updater.Update) {
				found = u
				updater.LoadNotes(cx, u.Releases[2].Notes, func(markdown string, err error) {
					loaded, errs = append(loaded, markdown), append(errs, err)
				})
			})
		}, Children: []core.Node{core.Text{Content: "find"}}}
	}, nsgotest.Locale("en-GB"), nsgotest.Environment(core.Environment{OS: core.OSLinux}))
	app.Update = func(bool) core.UpdateCheck { return cumulative() }
	app.Press("text:find")
	app.WaitUntil(5*time.Second, func() bool { return len(loaded) == 4 })
	if found.Releases[0].Notes.Markdown != "- Sync **faster**" || found.Releases[2].Notes.Language != "" || loaded[3] != "Fixes a crash." || errs[3] != nil {
		t.Errorf("in English found %+v, loaded %q, %v", found.Releases, loaded, errs)
	}

	// A file whose digest does not match is not read.
	files.mu.Lock()
	files.files["https://example.com/notes-1.1.md"] = "Fixes a crash!"
	files.mu.Unlock()
	app = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return base.Button{OnPress: func(core.PressEvent) {
			updater.LoadNotes(cx, found.Releases[2].Notes, func(markdown string, err error) {
				loaded, errs = append(loaded, markdown), append(errs, err)
			})
		}, Children: []core.Node{core.Text{Content: "load"}}}
	}, nsgotest.Environment(core.Environment{OS: core.OSLinux}))
	app.Press("text:load")
	app.WaitUntil(5*time.Second, func() bool { return len(loaded) == 5 })
	if loaded[4] != "" || errs[4] == nil {
		t.Errorf("a changed file loaded %q, %v", loaded[4], errs[4])
	}
}

// The default prompt says what changed in each release since the running one, newest first, under each version, in the app's language, reading notes files first and leaving out those that cannot be read.
func TestCheckShowsTheNotesOfEachReleaseSince(t *testing.T) {
	i18n.SetApp(i18n.NewCatalog("en", "zh-Hans"))
	defer i18n.SetApp(nil)
	serveNotes(t, map[string]string{"https://example.com/notes-1.1.md": "Fixes a crash."})
	app := start(t, cumulative())
	app.Press("text:Check")
	app.WaitUntil(5*time.Second, func() bool { return len(app.Alerts()) == 1 })
	want := "Hello 1.3 is available. You have 1.0.\n\n1.3\n• Sync faster\n\n1.2\n• A dark theme\n\n1.1\nFixes a crash."
	if a := app.Alerts(); a[0].Message != want {
		t.Fatalf("message %q, want %q", a[0].Message, want)
	}
	app.Answer(1)

	// In Chinese, 1.3's notes are in a file that cannot be read: the others still show.
	app = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return base.Button{OnPress: func(core.PressEvent) { updater.Check(cx) }, Children: []core.Node{core.Text{Content: "Check"}}}
	}, nsgotest.Locale("zh-Hans"))
	app.Update = func(bool) core.UpdateCheck { return cumulative() }
	app.Press("text:Check")
	app.WaitUntil(5*time.Second, func() bool { return len(app.Alerts()) == 1 })
	if m := app.Alerts()[0].Message; !strings.HasSuffix(m, "\n\n1.2\n• A dark theme\n\n1.1\n修复崩溃。") || strings.Contains(m, "1.3\n") {
		t.Errorf("message %q", m)
	}
}

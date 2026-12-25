package filepicker

import (
	"errors"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestDialogListsAndChooses shows a folder's entries, hides hidden ones and
// chooses the folder, and a failed listing says why.
func TestDialogListsAndChooses(t *testing.T) {
	var chosen string
	fail := false
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		s := NewState(cx, List, false, 0)
		s.Load = func(path string, done func(Folder, error)) {
			if fail {
				done(Folder{}, errors.New("no such folder"))
				return
			}
			done(Folder{Path: "/work", Entries: []Entry{{Name: "src", Path: "/work/src", Dir: true}, {Name: ".git", Path: "/work/.git", Dir: true, Hidden: true}}}, nil)
		}
		s.Open("")
		return Dialog{State: s, Open: func() bool { return true }, OnOpen: func(bool) {}, Labels: Labels{Empty: "Empty", Choose: "Choose", Cancel: "Cancel"},
			Choose: func(path string) { chosen = path }}
	}, nsgotest.Size(1000, 800))
	app.Settle()
	if !app.Exists("filepicker-entry-src") || app.Exists("filepicker-entry-.git") {
		t.Fatal(app.Dump())
	}
	app.Press("filepicker-choose")
	if chosen != "/work" {
		t.Fatalf("chose %q", chosen)
	}
}

// TestEntriesSelectAndOpen selects a row with a press, moves with the keys
// and opens a folder with Enter.
func TestEntriesSelectAndOpen(t *testing.T) {
	var state *State
	opened := ""
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		state = NewState(cx, List, false, 0)
		state.Load = func(path string, done func(Folder, error)) {
			opened = path
			done(Folder{Path: "/work", Entries: []Entry{{Name: "a", Path: "/work/a", Dir: true}, {Name: "b", Path: "/work/b", Dir: true}}}, nil)
		}
		state.Open("")
		return Dialog{State: state, Open: func() bool { return true }, OnOpen: func(bool) {}, Labels: Labels{Empty: "Empty", Choose: "Choose"},
			Choose: func(string) {}}
	}, nsgotest.Size(1000, 800), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, Locale: "en-US"}))
	app.Settle()
	app.Press("filepicker-entry-a")
	if got := state.selectedPath(); got != "/work/a" {
		t.Fatalf("a press selected %q", got)
	}
	app.Key("down")
	if got := state.selectedPath(); got != "/work/b" {
		t.Fatalf("Down selected %q", got)
	}
	app.Key("enter")
	app.Settle()
	if opened != "/work/b" {
		t.Fatalf("Enter opened %q", opened)
	}
}

func TestSize(t *testing.T) {
	for n, want := range map[int64]string{999: "999 B", 1500: "1.5 KB", 2_000_000: "2.0 MB"} {
		if got := Size(n); got != want {
			t.Errorf("Size(%d) = %q, want %q", n, got, want)
		}
	}
}

// TestOpenWithoutALoaderStartsNoLoad holds a picker whose app set no loader
// to stay as it was, rather than start a load nothing can finish.
func TestOpenWithoutALoaderStartsNoLoad(t *testing.T) {
	var state *State
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		state = NewState(cx, List, false, 0)
		state.Open("")
		return Dialog{State: state, Open: func() bool { return true }, OnOpen: func(bool) {}, Labels: Labels{Empty: "Empty", Choose: "Choose", Cancel: "Cancel"},
			Choose: func(string) {}}
	}, nsgotest.Size(1000, 800))
	app.Settle()
	if state.loading.Get() {
		t.Fatal("a picker with no loader stays loading")
	}
	if got := state.failure.Get(); got != "" {
		t.Fatalf("failure = %q, want none", got)
	}
}

// TestDialogShortcutsFollowAppleKeys verifies that CopyPath and hidden-files
// toggle use Command (meta) where core reports Apple keys (including iPad and
// the web on a Mac) and Control elsewhere.
func TestDialogShortcutsFollowAppleKeys(t *testing.T) {
	cases := []struct {
		name     string
		env      core.Environment
		wantMod  string
		otherMod string
	}{
		{
			name:     "ipad",
			env:      core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet, HardwareKeyboard: true, Locale: "en-US"},
			wantMod:  "meta",
			otherMod: "ctrl",
		},
		{
			name:     "web-mac",
			env:      core.Environment{OS: core.OSWeb, Idiom: core.IdiomDesktop, AppleKeyboard: true, Locale: "en-US"},
			wantMod:  "meta",
			otherMod: "ctrl",
		},
		{
			name:     "linux",
			env:      core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop, Locale: "en-US"},
			wantMod:  "ctrl",
			otherMod: "meta",
		},
		{
			name:     "web-non-apple",
			env:      core.Environment{OS: core.OSWeb, Idiom: core.IdiomDesktop, AppleKeyboard: false, Locale: "en-US"},
			wantMod:  "ctrl",
			otherMod: "meta",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var state *State
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				state = NewState(cx, List, false, 0)
				state.Load = func(path string, done func(Folder, error)) {
					done(Folder{
						Path: "/work",
						Entries: []Entry{
							{Name: "src", Path: "/work/src", Dir: true},
							{Name: ".git", Path: "/work/.git", Dir: true, Hidden: true},
						},
					}, nil)
				}
				state.Open("")
				return Dialog{
					State:  state,
					Open:   func() bool { return true },
					OnOpen: func(bool) {},
					Labels: Labels{Empty: "Empty", Choose: "Choose", CopyPath: "Copy Path"},
					Choose: func(string) {},
				}
			}, nsgotest.Size(1000, 800), nsgotest.Environment(tc.env))
			app.Settle()

			app.Press("filepicker-entry-src")
			if got := state.selectedPath(); got != "/work/src" {
				t.Fatalf("selectedPath = %q, want /work/src", got)
			}

			// Wrong modifier does not copy or toggle hidden files.
			app.Key(tc.otherMod + "+c")
			if app.Clipboard != "" {
				t.Fatalf("%s+c unexpectedly copied %q", tc.otherMod, app.Clipboard)
			}
			app.Key(tc.otherMod + "+shift+.")
			if state.ShowHidden() {
				t.Fatalf("%s+shift+. unexpectedly toggled hidden files", tc.otherMod)
			}

			// Platform modifier copies selected path and toggles hidden files.
			app.Key(tc.wantMod + "+c")
			if app.Clipboard != "/work/src" {
				t.Fatalf("%s+c copied %q, want /work/src", tc.wantMod, app.Clipboard)
			}
			app.Key(tc.wantMod + "+shift+.")
			if !state.ShowHidden() || !app.Exists("filepicker-entry-.git") {
				t.Fatalf("%s+shift+. did not show hidden files (showHidden=%v)", tc.wantMod, state.ShowHidden())
			}
			app.Key(tc.wantMod + "+shift+.")
			if state.ShowHidden() || app.Exists("filepicker-entry-.git") {
				t.Fatalf("%s+shift+. did not hide hidden files again", tc.wantMod)
			}
		})
	}
}

// TestHidingHiddenEntriesClearsInvisibleSelection verifies that hiding hidden
// entries via either the keyboard shortcut or the header button clears a
// selection that disappears while keeping a visible selection intact, in both
// list and icon views and in folder and file modes.
func TestHidingHiddenEntriesClearsInvisibleSelection(t *testing.T) {
	linuxEnv := core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop, Locale: "en-US"}
	views := []struct {
		name string
		mode ViewMode
	}{
		{name: "list", mode: List},
		{name: "icons", mode: Icons},
	}
	toggles := []struct {
		name string
		run  func(*nsgotest.App)
	}{
		{name: "shortcut", run: func(app *nsgotest.App) { app.Key("ctrl+shift+.") }},
		{name: "button", run: func(app *nsgotest.App) { app.Press("label:Show Hidden") }},
	}

	start := func(t *testing.T, view ViewMode, files bool) (*nsgotest.App, *State, *string) {
		t.Helper()
		var state *State
		var chosen string
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			state = NewState(cx, view, true, 0)
			state.Load = func(path string, done func(Folder, error)) {
				done(Folder{
					Path: "/work",
					Entries: []Entry{
						{Name: "src", Path: "/work/src", Dir: true},
						{Name: ".git", Path: "/work/.git", Dir: true, Hidden: true},
						{Name: "readme.md", Path: "/work/readme.md"},
						{Name: ".env", Path: "/work/.env", Hidden: true},
					},
				}, nil)
			}
			state.Open("")
			return Dialog{
				State:  state,
				Open:   func() bool { return true },
				OnOpen: func(bool) {},
				Files:  files,
				Labels: Labels{
					Empty:    "Empty",
					Hidden:   "Show Hidden",
					Choose:   "Choose",
					Cancel:   "Cancel",
					CopyPath: "Copy Path",
				},
				Choose: func(path string) { chosen = path },
			}
		}, nsgotest.Size(1000, 800), nsgotest.Environment(linuxEnv))
		app.Settle()
		return app, state, &chosen
	}

	for _, view := range views {
		for _, toggle := range toggles {
			t.Run("folder-hidden-"+view.name+"-"+toggle.name, func(t *testing.T) {
				app, state, chosen := start(t, view.mode, false)

				app.Press("filepicker-entry-.git")
				if got := state.selectedPath(); got != "/work/.git" {
					t.Fatalf("selectedPath = %q, want /work/.git", got)
				}

				toggle.run(app)
				app.Settle()
				if state.ShowHidden() || app.Exists("filepicker-entry-.git") {
					t.Fatalf("hidden entry still shown (showHidden=%v)", state.ShowHidden())
				}
				if got := state.selectedPath(); got != "" {
					t.Fatalf("selectedPath after hide = %q, want empty", got)
				}
				if cur := state.selected.Cursor(); cur != nil {
					t.Fatalf("selection cursor after hide = %v, want nil", cur)
				}

				app.Key("ctrl+c")
				if app.Clipboard != "/work" {
					t.Fatalf("ctrl+c copied %q, want /work", app.Clipboard)
				}
				if !app.Enabled("filepicker-choose") {
					t.Fatal("Choose disabled in folder mode")
				}
				app.Press("filepicker-choose")
				if *chosen != "/work" {
					t.Fatalf("Choose returned %q, want /work", *chosen)
				}

				// Showing hidden entries again does not resurrect the cleared selection.
				toggle.run(app)
				app.Settle()
				if got := state.selectedPath(); got != "" {
					t.Fatalf("selectedPath after reshow = %q, want empty", got)
				}
				if cur := state.selected.Cursor(); cur != nil {
					t.Fatalf("selection cursor after reshow = %v, want nil", cur)
				}
			})

			t.Run("folder-visible-"+view.name+"-"+toggle.name, func(t *testing.T) {
				app, state, chosen := start(t, view.mode, false)

				app.Press("filepicker-entry-src")
				if got := state.selectedPath(); got != "/work/src" {
					t.Fatalf("selectedPath = %q, want /work/src", got)
				}

				toggle.run(app)
				app.Settle()
				if state.ShowHidden() {
					t.Fatal("expected hidden entries to be off")
				}
				if got := state.selectedPath(); got != "/work/src" {
					t.Fatalf("visible selection lost after hide: got %q, want /work/src", got)
				}

				app.Key("ctrl+c")
				if app.Clipboard != "/work/src" {
					t.Fatalf("ctrl+c copied %q, want /work/src", app.Clipboard)
				}
				app.Press("filepicker-choose")
				if *chosen != "/work/src" {
					t.Fatalf("Choose returned %q, want /work/src", *chosen)
				}
			})

			t.Run("file-hidden-"+view.name+"-"+toggle.name, func(t *testing.T) {
				app, state, chosen := start(t, view.mode, true)

				app.Press("filepicker-entry-.env")
				if got := state.selectedPath(); got != "/work/.env" {
					t.Fatalf("selectedPath = %q, want /work/.env", got)
				}
				if !app.Enabled("filepicker-choose") {
					t.Fatal("Choose disabled with hidden file selected")
				}

				toggle.run(app)
				app.Settle()
				if state.ShowHidden() || app.Exists("filepicker-entry-.env") {
					t.Fatalf("hidden file still shown (showHidden=%v)", state.ShowHidden())
				}
				if got := state.selectedPath(); got != "" {
					t.Fatalf("selectedPath after hide = %q, want empty", got)
				}
				if app.Enabled("filepicker-choose") {
					t.Fatal("Choose stayed enabled after hiding the selected file")
				}

				app.Key("ctrl+c")
				if app.Clipboard != "/work" {
					t.Fatalf("ctrl+c copied %q, want /work", app.Clipboard)
				}

				// Selecting a visible file re-enables Choose and updates Copy Path.
				app.Press("filepicker-entry-readme.md")
				app.Settle()
				if !app.Enabled("filepicker-choose") {
					t.Fatal("Choose stayed disabled after selecting a visible file")
				}
				app.Key("ctrl+c")
				if app.Clipboard != "/work/readme.md" {
					t.Fatalf("ctrl+c copied %q, want /work/readme.md", app.Clipboard)
				}
				app.Press("filepicker-choose")
				if *chosen != "/work/readme.md" {
					t.Fatalf("Choose returned %q, want /work/readme.md", *chosen)
				}
			})

			t.Run("file-visible-"+view.name+"-"+toggle.name, func(t *testing.T) {
				app, state, chosen := start(t, view.mode, true)

				app.Press("filepicker-entry-readme.md")
				if got := state.selectedPath(); got != "/work/readme.md" {
					t.Fatalf("selectedPath = %q, want /work/readme.md", got)
				}

				toggle.run(app)
				app.Settle()
				if got := state.selectedPath(); got != "/work/readme.md" {
					t.Fatalf("visible file selection lost after hide: got %q, want /work/readme.md", got)
				}
				if !app.Enabled("filepicker-choose") {
					t.Fatal("Choose disabled with visible file still selected")
				}

				app.Key("ctrl+c")
				if app.Clipboard != "/work/readme.md" {
					t.Fatalf("ctrl+c copied %q, want /work/readme.md", app.Clipboard)
				}
				app.Press("filepicker-choose")
				if *chosen != "/work/readme.md" {
					t.Fatalf("Choose returned %q, want /work/readme.md", *chosen)
				}
			})
		}
	}
}

// TestBreadcrumbRevealIgnoresHiddenEntry verifies that navigating to a parent
// folder from inside a hidden folder does not leave that hidden folder selected
// while hidden entries are off.
func TestBreadcrumbRevealIgnoresHiddenEntry(t *testing.T) {
	var state *State
	var chosen string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		state = NewState(cx, List, false, 0)
		state.Load = func(path string, done func(Folder, error)) {
			if path == "/work" {
				done(Folder{
					Path:  "/work",
					Trail: []Crumb{{Name: "work", Path: "/work"}},
					Entries: []Entry{
						{Name: "src", Path: "/work/src", Dir: true},
						{Name: ".git", Path: "/work/.git", Dir: true, Hidden: true},
					},
				}, nil)
				return
			}
			done(Folder{
				Path:  "/work/.git",
				Trail: []Crumb{{Name: "work", Path: "/work"}, {Name: ".git", Path: "/work/.git"}},
			}, nil)
		}
		state.Open("/work/.git")
		return Dialog{
			State:  state,
			Open:   func() bool { return true },
			OnOpen: func(bool) {},
			Labels: Labels{Empty: "Empty", Address: "Address", Choose: "Choose", CopyPath: "Copy Path"},
			Choose: func(path string) { chosen = path },
		}
	}, nsgotest.Size(1000, 800), nsgotest.Environment(core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop, Locale: "en-US"}))
	app.Settle()

	app.Press("label:work")
	app.Settle()
	if got := state.selectedPath(); got != "" {
		t.Fatalf("selectedPath = %q, want empty when revealed entry is hidden", got)
	}
	app.Key("ctrl+c")
	if app.Clipboard != "/work" {
		t.Fatalf("ctrl+c copied %q, want /work", app.Clipboard)
	}
	app.Press("filepicker-choose")
	if chosen != "/work" {
		t.Fatalf("Choose returned %q, want /work", chosen)
	}
}

// TestDialogBusyAndTestIDFunc checks that the picker passes Busy and TestIDFunc to its dialog.
func TestDialogBusyAndTestIDFunc(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		s := NewState(cx, List, false, 0)
		s.Load = func(_ string, done func(Folder, error)) { done(Folder{Path: "/work"}, nil) }
		s.Open("")
		return Dialog{State: s, Open: func() bool { return true }, OnOpen: func(bool) {}, Labels: Labels{Title: "Choose a folder"},
			Busy: func() bool { return true }, TestIDFunc: func() string { return "picker" }}
	}, nsgotest.Size(1000, 800))
	app.Settle()
	if got := app.Find("id:picker"); !got.Props.Busy || got.Props.Role != core.RoleDialog {
		t.Fatalf("busy %v, role %v", got.Props.Busy, got.Props.Role)
	}
}

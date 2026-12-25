package pick_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestSaveFileAnswersTheApp exercises the same saves headless and on desktop targets (#4249).
func TestSaveFileAnswersTheApp(t *testing.T) {
	skipOtherTargets(t)
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	})
	path := filepath.Join(t.TempDir(), "report.txt")
	refusal := errors.New("already open")
	type result struct {
		saved bool
		path  string
		err   error
	}
	for i, test := range []struct {
		name        string
		destination string
		noHook      bool
		writeFails  bool
		preflight   bool
		wantChecks  int
		want        result
		wantBytes   string
	}{
		{name: "save", destination: path, want: result{true, path, nil}, wantBytes: "new"},
		{name: "approve", destination: path, preflight: true, wantChecks: 1, want: result{true, path, nil}, wantBytes: "new"},
		{name: "refuse", destination: path, preflight: true, wantChecks: 1, want: result{false, path, refusal}, wantBytes: "old"},
		{name: "cancel", preflight: true, wantBytes: "old"},
		{name: "no hook", noHook: true, wantBytes: "old"},
		{name: "write failure", destination: filepath.Join(t.TempDir(), "missing", "report.txt"), writeFails: true, wantBytes: "old"},
	} {
		if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
			t.Fatal(err)
		}
		calls := 0
		app.SaveFile = nil
		if !test.noHook {
			app.SaveFile = func(r nsgotest.FileSave) string {
				calls++
				if r.Name != "report.txt" || string(r.Data) != "new" || r.Preflight != test.preflight {
					t.Errorf("%s: unexpected request %+v", test.name, r)
				}
				return test.destination
			}
		}
		var answers []result
		app.Post(func() {
			opts := core.SaveOptions{Name: "report.txt", Data: []byte("new")}
			checks := 0
			if test.preflight {
				opts.Accept = func(chosen string) error {
					checks++
					if chosen != path {
						t.Errorf("%s: checking %q, want %q", test.name, chosen, path)
					}
					return test.want.err
				}
			}
			scope.SaveFile(opts, func(saved bool, chosen string, err error) {
				if checks != test.wantChecks {
					t.Errorf("%s: ran %d checks, want %d", test.name, checks, test.wantChecks)
				}
				app.PostTest(func() { answers = append(answers, result{saved, chosen, err}) })
			})
		})
		app.WaitUntil(5*time.Second, func() bool { return len(answers) > 0 })
		if len(answers) != 1 {
			t.Fatalf("%s: got %d answers, want one", test.name, len(answers))
		}
		if test.writeFails {
			if got := answers[0]; got.saved || got.path != "" || got.err == nil {
				t.Errorf("write failure: got %+v", got)
			}
		} else if answers[0] != test.want {
			t.Errorf("%s: got %+v, want one answer %+v", test.name, answers, test.want)
		}
		if (app.SaveFile != nil && calls != 1) || len(app.Saves) != i+1 {
			t.Errorf("%s: %d calls, %d requests after %d saves", test.name, calls, len(app.Saves), i+1)
		}
		if b, err := os.ReadFile(path); err != nil || string(b) != test.wantBytes {
			t.Errorf("%s: file holds %q, %v, want %q", test.name, b, err, test.wantBytes)
		}
	}
}

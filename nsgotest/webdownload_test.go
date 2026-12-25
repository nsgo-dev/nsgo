package nsgotest_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestHeadlessWebDownloadStart(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("headless web download simulation")
	}

	t.Run("choose save destination asynchronously and overwrite safely", func(t *testing.T) {
		dest := filepath.Join(t.TempDir(), "chosen.pdf")
		if err := os.WriteFile(dest, []byte("previous"), 0o600); err != nil {
			t.Fatal(err)
		}
		var events []core.WebDownload
		var gotReq core.WebDownloadRequest
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return core.WebView{
				TestID: "web",
				Source: core.WebSrc("https://example.com/"),
				Style:  core.Style{FlexGrow: 1},
				OnDownloadStart: func(req core.WebDownloadRequest, decide func(path string)) {
					gotReq = req
					cx.ChooseSaveDestination(core.SaveOptions{Name: req.SuggestedFilename}, func(path string, err error) {
						if err != nil {
							decide("")
							return
						}
						decide(path)
						decide(filepath.Join(filepath.Dir(path), "ignored.pdf")) // duplicate no-op
					})
				},
				OnDownload: func(dl core.WebDownload) {
					events = append(events, dl)
				},
			}
		}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, HasWebView: true}))

		app.SaveFile = func(r nsgotest.FileSave) string {
			if !r.ChooseOnly || r.Name != "report.pdf" {
				t.Errorf("SaveFile = %+v, want ChooseOnly with report.pdf", r)
			}
			return dest
		}

		if cfg := app.Find("id:web").Web; !cfg.DownloadStart || cfg.DownloadDir != "" {
			t.Fatalf("WebConfig = %+v, want DownloadStart=true and empty DownloadDir", cfg)
		}

		id := app.StartWebDownload("id:web", core.WebDownloadRequest{
			URL:               "https://example.com/report.pdf",
			SuggestedFilename: "../../report.pdf",
			MIMEType:          "application/pdf",
		}, []byte("pdf-bytes"))

		if gotReq.ID != id || gotReq.SuggestedFilename != "report.pdf" || gotReq.MIMEType != "application/pdf" || gotReq.TotalBytes != 9 {
			t.Fatalf("gotReq = %+v", gotReq)
		}
		if len(events) != 2 ||
			events[0].State != core.WebDownloadStarted || events[0].Path != dest || events[0].ID != id ||
			events[1].State != core.WebDownloadFinished || events[1].Path != dest || events[1].Bytes != 9 {
			t.Fatalf("events = %+v", events)
		}
		data, err := os.ReadFile(dest)
		if err != nil || string(data) != "pdf-bytes" {
			t.Fatalf("dest content = %q, err=%v", data, err)
		}
	})

	t.Run("cancel before body is written", func(t *testing.T) {
		dest := filepath.Join(t.TempDir(), "never.bin")
		var events []core.WebDownload
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return core.WebView{
				TestID: "web",
				Source: core.WebSrc("https://example.com/"),
				OnDownloadStart: func(_ core.WebDownloadRequest, decide func(path string)) {
					decide("")
					decide(dest) // ignored after cancel
				},
				OnDownload: func(dl core.WebDownload) {
					events = append(events, dl)
				},
			}
		}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, HasWebView: true}))

		app.StartWebDownload("id:web", core.WebDownloadRequest{
			URL:               "https://example.com/file.bin",
			SuggestedFilename: "file.bin",
		}, []byte("secret"))

		if len(events) != 0 {
			t.Fatalf("cancelled download emitted events: %+v", events)
		}
		if _, err := os.Stat(dest); !os.IsNotExist(err) {
			t.Fatalf("cancelled download wrote %q: %v", dest, err)
		}
	})

	t.Run("deferred decision without OnDownload writes destination", func(t *testing.T) {
		dest := filepath.Join(t.TempDir(), "deferred.txt")
		var pending func(string)
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return core.WebView{
				TestID: "web",
				Source: core.WebSrc("https://example.com/"),
				OnDownloadStart: func(_ core.WebDownloadRequest, decide func(path string)) {
					pending = decide
				},
			}
		}, nsgotest.Environment(core.Environment{OS: core.OSWindows, HasWebView: true}))

		app.StartWebDownload("id:web", core.WebDownloadRequest{
			URL:               "https://example.com/note.txt",
			SuggestedFilename: "note.txt",
		}, []byte("later"))

		if _, err := os.Stat(dest); !os.IsNotExist(err) {
			t.Fatalf("body written before decision: %v", err)
		}
		app.Post(func() { pending(dest) })
		app.Settle()

		data, err := os.ReadFile(dest)
		if err != nil || string(data) != "later" {
			t.Fatalf("dest content = %q, err=%v", data, err)
		}
	})

	t.Run("OnDownload alone keeps DownloadDir behavior", func(t *testing.T) {
		var events []core.WebDownload
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return core.WebView{
				TestID: "web",
				Source: core.WebSrc("https://example.com/"),
				OnDownload: func(dl core.WebDownload) {
					events = append(events, dl)
				},
			}
		}, nsgotest.Environment(core.Environment{OS: core.OSLinux, HasWebView: true}))

		id := app.StartWebDownload("id:web", core.WebDownloadRequest{
			URL:               "https://example.com/data.csv",
			SuggestedFilename: "data.csv",
		}, []byte("a,b\n"))

		if len(events) != 2 || events[0].State != core.WebDownloadStarted || events[1].State != core.WebDownloadFinished || events[1].ID != id || events[1].Bytes != 4 {
			t.Fatalf("events = %+v", events)
		}
		data, err := os.ReadFile(events[1].Path)
		if err != nil || string(data) != "a,b\n" {
			t.Fatalf("saved file %q = %q, err=%v", events[1].Path, data, err)
		}
	})
}

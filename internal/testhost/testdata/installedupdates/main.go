// Command installedupdates exercises the public updater from an installed app.
// Its loopback-only witness records progress, preferences, what a check found and the version/PID after restart.
package main

import (
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/nsgo/updater"
	"github.com/nsgo-dev/nsgo/updater/updatehttp"
)

//go:embed version.txt
var version string

// client.txt, empty unless a run fills it, or the file NSGO_UPDATE_FIXTURE_CLIENT names, has the updater use an HTTP client of the app's own (updatehttp.Use): PEM roots it trusts and a "proxy: URL" line.
//
//go:embed client.txt
var client string

func main() {
	if path := os.Getenv("NSGO_UPDATE_FIXTURE_CLIENT"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			panic(err)
		}
		client = string(data)
	}
	if strings.TrimSpace(client) != "" {
		useClient(client)
	}
	nsgo.Run(Root, nsgo.WindowSize(480, 320))
}

// useClient hands the updater a client trusting the PEM roots in config, beside the system's, through its proxy line.
func useClient(config string) {
	roots, err := x509.SystemCertPool()
	if err != nil {
		roots = x509.NewCertPool()
	}
	roots.AppendCertsFromPEM([]byte(config))
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}
	for line := range strings.Lines(config) {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), "proxy:"); ok {
			proxy, err := url.Parse(strings.TrimSpace(value))
			if err != nil {
				panic(err)
			}
			transport.Proxy = http.ProxyURL(proxy)
		}
	}
	updatehttp.Use(&http.Client{Transport: transport})
}

type record struct {
	Version    string
	PID        int
	At         time.Time
	Event      string `json:",omitempty"`
	Err        string `json:",omitempty"`
	Found      string `json:",omitempty"`
	Mirrors    []string
	State      updater.State
	StageBytes int64
}

func Root(cx *core.Scope) core.Node {
	version = strings.TrimSpace(version)
	dir := filepath.Join(cx.CacheDir(), "installed-update-witness")
	if err := os.MkdirAll(dir, 0700); err != nil {
		panic(err)
	}
	logFile := filepath.Join(dir, "events.jsonl")
	var latest atomic.Value
	// note records the updater's state, with event and err when an action answered.
	note := func(event string, err error, found string) {
		s := updater.Status(cx)
		var staged int64
		entries, _ := os.ReadDir(filepath.Join(cx.CacheDir(), "nsgo.updater"))
		for _, entry := range entries {
			if info, err := entry.Info(); err == nil && !info.IsDir() {
				staged += info.Size()
			}
		}
		r := record{Version: version, PID: os.Getpid(), At: time.Now().UTC(), Event: event, Found: found, Mirrors: updater.Mirrors(cx), State: s, StageBytes: staged}
		if err != nil {
			r.Err = err.Error()
		}
		latest.Store(r)
		file, err := os.OpenFile(logFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			panic(err)
		}
		err = json.NewEncoder(file).Encode(r)
		file.Close()
		if err != nil {
			panic(err)
		}
	}
	cx.Effect(func() { note("", nil, "") })
	mux := http.NewServeMux()
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(latest.Load())
	})
	mux.HandleFunc("GET /events", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, logFile) })
	// POST /check invokes the same public action as the button and leaves confirmation to the native UI.
	mux.HandleFunc("POST /check", func(w http.ResponseWriter, r *http.Request) {
		cx.Post(func() { updater.Check(cx) })
		w.WriteHeader(http.StatusAccepted)
	})
	// POST /find and POST /update run the headless API: Find, and Find, Download and Install as the prompt's Update does.
	mux.HandleFunc("POST /find", func(w http.ResponseWriter, r *http.Request) {
		cx.Post(func() {
			updater.Find(cx, false, func(u updater.Update) { note("find", u.Err, u.Version) })
		})
		w.WriteHeader(http.StatusAccepted)
	})
	mux.HandleFunc("POST /update", func(w http.ResponseWriter, r *http.Request) {
		cx.Post(func() {
			updater.Find(cx, false, func(u updater.Update) {
				note("find", u.Err, u.Version)
				if !u.Found() {
					return
				}
				updater.Download(cx, u, func(err error) {
					note("download", err, u.Version)
					if err == nil {
						updater.Install(cx, func(err error) { note("install", err, u.Version) })
					}
				})
			})
		})
		w.WriteHeader(http.StatusAccepted)
	})
	// POST /mirrors takes a JSON list for updater.SetMirrors.
	mux.HandleFunc("POST /mirrors", func(w http.ResponseWriter, r *http.Request) {
		var mirrors []string
		if err := json.NewDecoder(r.Body).Decode(&mirrors); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		cx.Post(func() { note("mirrors", updater.SetMirrors(cx, mirrors), "") })
		w.WriteHeader(http.StatusAccepted)
	})
	// POST /prefs?auto=1&downloads=0&channel=beta sets the updater's preferences.
	mux.HandleFunc("POST /prefs", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		cx.Post(func() {
			if v := q.Get("auto"); v != "" {
				updater.SetAutomaticChecks(cx, v == "1")
			}
			if v := q.Get("downloads"); v != "" {
				updater.SetAutomaticDownloads(cx, v == "1")
			}
			if q.Has("channel") {
				updater.SetChannel(cx, q.Get("channel"))
			}
		})
		w.WriteHeader(http.StatusAccepted)
	})
	mux.HandleFunc("POST /quit", func(w http.ResponseWriter, r *http.Request) {
		cx.Post(func() { cx.RequestQuit() })
		w.WriteHeader(http.StatusAccepted)
	})
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	cx.Cleanup(func() { server.Close() })
	go func() {
		// A restarted process may begin just before its predecessor releases the port.
		var listener net.Listener
		var err error
		for range 50 {
			listener, err = net.Listen("tcp", "127.0.0.1:47820")
			if err == nil {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		if err = server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintln(os.Stderr, err)
		}
	}()
	return core.View{Style: core.Style{Width: core.Pct(100), Height: core.Pct(100), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 16, Padding: core.All(24)}, Children: []core.Node{
		core.Text{Content: "Installed update fixture " + version, TestID: "version"},
		ui.Button{Text: "Check for updates", OnPress: func() { updater.Check(cx) }, TestID: "check"},
		core.Text{ContentFunc: func() string {
			s := updater.Status(cx)
			return fmt.Sprintf("Phase %d: %d / %d bytes", s.Phase, s.Loaded, s.Total)
		}, TestID: "progress"},
		ui.Progress{Style: core.Style{Width: core.Pt(300)}, Label: "Update download", Value: func() float32 { return float32(updater.Status(cx).Fraction() * 100) }},
	}}
}

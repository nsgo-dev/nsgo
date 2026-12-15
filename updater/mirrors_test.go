//go:build !nsgo_steam

package updater_test

import (
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/updater"
)

var errOffline = errors.New("offline")

func mirrorsApp(t *testing.T, state core.UpdaterState, opts ...nsgotest.Option) (*nsgotest.App, func() []string, *error) {
	var cx *core.Scope
	var err error
	app := nsgotest.Start(t, func(s *core.Scope) core.Node {
		cx = s
		return core.View{Children: []core.Node{
			base.Button{OnPress: func(core.PressEvent) { err = updater.SetMirrors(cx, []string{"https://mine.example/"}) }, Children: []core.Node{core.Text{Content: "mine"}}},
			base.Button{OnPress: func(core.PressEvent) { err = updater.SetMirrors(cx, []string{}) }, Children: []core.Node{core.Text{Content: "none"}}},
			base.Button{OnPress: func(core.PressEvent) { err = updater.SetMirrors(cx, nil) }, Children: []core.Node{core.Text{Content: "build"}}},
			base.Button{OnPress: func(core.PressEvent) {
				err = updater.SetMirrors(cx, []string{"https://ok.example/", "http://plain.example/"})
			}, Children: []core.Node{core.Text{Content: "plain"}}},
			base.Button{OnPress: func(core.PressEvent) { updater.Check(cx) }, Children: []core.Node{core.Text{Content: "check"}}},
		}}
	}, append([]nsgotest.Option{nsgotest.UpdaterState(state)}, opts...)...)
	app.Update = func(bool) core.UpdateCheck { return core.UpdateCheck{App: "Hello", Current: "1.0"} }
	return app, func() []string { return updater.Mirrors(cx) }, &err
}

func TestMirrorsReplaceTheBuildsAndReachChecks(t *testing.T) {
	app, mirrors, err := mirrorsApp(t, core.UpdaterState{Managed: core.UpdaterSelf}, nsgotest.UpdaterMirrors("https://m1.example/", "https://m2.example/"))
	if got := mirrors(); !slices.Equal(got, []string{"https://m1.example/", "https://m2.example/"}) {
		t.Fatalf("Mirrors = %q, want nsgo.yaml's", got)
	}
	// The build's own reach the backend as nil, which reads them itself.
	app.Press("text:check")
	if r := app.UpdateRequests[0]; r.Mirrors != nil {
		t.Errorf("request mirrors %q, want nil", r.Mirrors)
	}
	app.Press("text:mine")
	if *err != nil || !slices.Equal(mirrors(), []string{"https://mine.example/"}) {
		t.Fatalf("SetMirrors: %v, Mirrors = %q", *err, mirrors())
	}
	app.Press("text:check")
	if r := app.UpdateRequests[1]; !slices.Equal(r.Mirrors, []string{"https://mine.example/"}) {
		t.Errorf("request mirrors %q", r.Mirrors)
	}
	// An empty list reads the origin alone, which the request says with an empty, not nil, list.
	app.Press("text:none")
	app.Press("text:check")
	if r := app.UpdateRequests[2]; r.Mirrors == nil || len(r.Mirrors) != 0 || len(mirrors()) != 0 {
		t.Errorf("request mirrors %#v, Mirrors %q", r.Mirrors, mirrors())
	}
	// One that is not https changes nothing.
	app.Press("text:plain")
	if *err == nil || len(mirrors()) != 0 {
		t.Errorf("an http mirror: %v, Mirrors = %q", *err, mirrors())
	}
	// nil restores nsgo.yaml's.
	app.Press("text:build")
	if *err != nil || len(mirrors()) != 2 {
		t.Errorf("restored: %v, Mirrors = %q", *err, mirrors())
	}
}

func TestMirrorsSurviveRestart(t *testing.T) {
	_, mirrors, _ := mirrorsApp(t, core.UpdaterState{Managed: core.UpdaterSelf}, nsgotest.UpdaterMirrors("https://m1.example/"),
		nsgotest.Storage(map[string]string{"\x00nsgo.updater\x00mirrors": "https://a.example/\nhttps://b.example/"}))
	if got := mirrors(); !slices.Equal(got, []string{"https://a.example/", "https://b.example/"}) {
		t.Errorf("Mirrors = %q", got)
	}
}

// What a check says served it and was accepted reaches the next check, across restarts.
func TestChecksKeepTheirSourceAndAcceptedManifests(t *testing.T) {
	const manifest = "https://example.com/nsgo-update.yaml"
	app, _, _ := mirrorsApp(t, core.UpdaterState{Managed: core.UpdaterSelf},
		nsgotest.Storage(map[string]string{"\x00nsgo.updater\x00source": "https://m.example/", "\x00nsgo.updater\x00accepted": manifest + "\t11"}))
	app.Update = func(bool) core.UpdateCheck {
		return core.UpdateCheck{App: "Hello", Current: "1.0", Source: "origin", Accepted: map[string]string{manifest: "12", "https://example.com/beta.yaml": "13"}}
	}
	app.Press("text:check")
	app.Answer(-1)
	if r := app.UpdateRequests[0]; r.Source != "https://m.example/" || !maps.Equal(r.Accepted, map[string]string{manifest: "11"}) {
		t.Errorf("first request %+v", r)
	}
	// A failed check that says nothing of its sources keeps what the last one kept.
	app.Update = func(bool) core.UpdateCheck { return core.UpdateCheck{App: "Hello", Current: "1.0", Err: errOffline} }
	app.Press("text:check")
	app.Answer(-1)
	app.Press("text:check")
	app.Answer(-1)
	want := map[string]string{manifest: "12", "https://example.com/beta.yaml": "13"}
	for _, r := range app.UpdateRequests[1:] {
		if r.Source != "origin" || !maps.Equal(r.Accepted, want) {
			t.Errorf("later request %+v", r)
		}
	}
}

// Sparkle's and WinSparkle's checks read their appcasts, which have neither mirrors nor manifests.
func TestNativeUpdatersTakeNoSources(t *testing.T) {
	app, _, _ := mirrorsApp(t, core.UpdaterState{Managed: core.UpdaterSelf, NativePreferences: true}, nsgotest.UpdaterMirrors("https://m1.example/"),
		nsgotest.Storage(map[string]string{"\x00nsgo.updater\x00source": "origin", "\x00nsgo.updater\x00mirrors": "https://a.example/"}))
	app.Press("text:check")
	if r := app.UpdateRequests[0]; r.Mirrors != nil || r.Source != "" || r.Accepted != nil {
		t.Errorf("native request %+v", r)
	}
}

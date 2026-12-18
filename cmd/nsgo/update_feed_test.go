package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/updatemanifest"
	"github.com/nsgo-dev/nsgo/updater/updatekey"
)

// feedReleasesOf lists a feed's releases as channel:build and its packages' URLs.
func feedReleasesOf(t *testing.T, path string) (builds, urls []string) {
	t.Helper()
	f, err := readManifest(path)
	if err != nil || f == nil {
		t.Fatalf("feed: %v", err)
	}
	for _, r := range f.Releases {
		builds = append(builds, r.Channel+":"+r.Build)
		for _, pkg := range r.Targets["linux_x64"] {
			urls = append(urls, pkg.URL)
		}
	}
	return builds, urls
}

// The GitHub example: the feed is uploaded beside the latest stable release, and prereleases' packages are referenced by absolute URL.
func TestSignFeed(t *testing.T) {
	dir := t.TempDir()
	key, _ := updatekey.Generate(updatekey.MLDSA65Ed25519)
	t.Setenv("NSGO_UPDATES_KEY", key.String())
	signRelease := func(sub, version, build, channel string) string {
		t.Helper()
		name := "app-" + version + ".deb"
		writeFiles(t, filepath.Join(dir, sub), map[string]string{name: "deb " + version})
		out := filepath.Join(dir, sub, updatemanifest.FileName)
		args := []string{"-o", out, "-version", version, "-build-number", build, "-published", "2026-12-15T10:00:00Z", "-release-channel", channel, "linux_x64=" + filepath.Join(dir, sub, name)}
		if err := signUpdates(args, new(bytes.Buffer)); err != nil {
			t.Fatal(err)
		}
		return out
	}
	run := func(want string, args ...string) string {
		t.Helper()
		var stdout bytes.Buffer
		err := signFeed(args, &stdout)
		if (want == "" && err != nil) || (want != "" && (err == nil || !strings.Contains(err.Error(), want))) {
			t.Fatalf("%v: got %v, want %q", args, err, want)
		}
		return stdout.String()
	}
	download := "https://github.com/example/hello/releases/download/"

	stable := signRelease("v1.2.0", "1.2.0", "12", "")
	beta := signRelease("v1.3.0-beta.1", "1.3.0-beta.1", "13", "beta")
	// A beta joins the feed beside the stable release, its packages by absolute URL.
	if out := run("", "-o", stable, beta+"="+download+"v1.3.0-beta.1/"+updatemanifest.FileName); !strings.Contains(out, "default stream 1.2.0 (build 12), beta 1.3.0-beta.1 (build 13)") {
		t.Errorf("printed %q", out)
	}
	builds, urls := feedReleasesOf(t, stable)
	if !slices.Equal(builds, []string{":12", "beta:13"}) || !slices.Equal(urls, []string{"app-1.2.0.deb", download + "v1.3.0-beta.1/app-1.3.0-beta.1.deb"}) {
		t.Errorf("feed %q, %q", builds, urls)
	}
	f, _ := readManifest(stable)
	if f.Verify(key.Public()) != nil || f.Name != "" {
		t.Errorf("feed signatures %+v", f.Signatures)
	}
	// The next beta supersedes the first.
	beta2 := signRelease("v1.3.0-beta.2", "1.3.0-beta.2", "14", "beta")
	run("", "-o", stable, beta2+"="+download+"v1.3.0-beta.2/")
	if builds, urls := feedReleasesOf(t, stable); !slices.Equal(builds, []string{":12", "beta:14"}) || urls[1] != download+"v1.3.0-beta.2/app-1.3.0-beta.2.deb" {
		t.Errorf("after beta.2: %q, %q", builds, urls)
	}
	// The next stable release takes the feed from the last one's directory, whose packages then download from it.
	next := signRelease("v1.3.0", "1.3.0", "15", "")
	run("", "-keep", "2", "-o", next, stable+"="+download+"v1.2.0/"+updatemanifest.FileName)
	builds, urls = feedReleasesOf(t, next)
	if !slices.Equal(builds, []string{":15", ":12", "beta:14"}) || !slices.Equal(urls, []string{"app-1.3.0.deb", download + "v1.2.0/app-1.2.0.deb", download + "v1.3.0-beta.2/app-1.3.0-beta.2.deb"}) {
		t.Errorf("after 1.3.0: %q, %q", builds, urls)
	}
	run("", "-o", next, stable+"="+download+"v1.2.0/"+updatemanifest.FileName)
	if builds, _ := feedReleasesOf(t, next); !slices.Equal(builds, []string{":15", "beta:14"}) {
		t.Errorf("keeping one: %q", builds)
	}
	// A manifest in a directory of its own joins with paths relative to the feed when the feed's directory holds its packages.
	nested := signRelease("v1.3.0/nightly", "1.4.0-nightly", "16", "nightly")
	run("", "-o", next, nested)
	if builds, urls := feedReleasesOf(t, next); !slices.Equal(builds, []string{":15", "beta:14", "nightly:16"}) || urls[2] != "nightly/app-1.4.0-nightly.deb" {
		t.Errorf("nested: %q, %q", builds, urls)
	}

	// A checksum beside the feed follows it.
	sidecar := next + ".sha256"
	writeFiles(t, filepath.Dir(next), map[string]string{filepath.Base(sidecar): "stale"})
	run("", "-o", next, beta2+"="+download+"v1.3.0-beta.2/")
	data, _ := os.ReadFile(next)
	if sum, _ := os.ReadFile(sidecar); !strings.HasPrefix(string(sum), fmt.Sprintf("%x  %s\n", sha256.Sum256(data), updatemanifest.FileName)) {
		t.Errorf("checksum %q", sum)
	}

	// What is refused.
	run("not in", "-o", filepath.Join(dir, "v1.3.0", "nightly", "feed.yaml"), next)
	run("give the https URL", "-o", next, beta+"=http://example.com/"+updatemanifest.FileName)
	run("manifest path before =URL", "-o", next, "=https://example.com/"+updatemanifest.FileName)
	run("-keep 0", "-keep", "0", "-o", next, beta)
	run("name the manifests", "-o", next)
	run("no such manifest", "-o", next, filepath.Join(dir, "none.yaml"))
	writeFiles(t, filepath.Join(dir, "v1.3.0-beta.1"), map[string]string{"app-1.3.0-beta.1.deb": "changed"})
	run("size or SHA-256", "-o", next, beta+"="+download+"v1.3.0-beta.1/")
	other, _ := updatekey.Generate(updatekey.Ed25519)
	t.Setenv("NSGO_UPDATES_KEY", other.String())
	run("no signature by a trusted key", "-o", filepath.Join(dir, "other.yaml"), next)
	t.Setenv("NSGO_UPDATES_KEY", "")
	run("NSGO_UPDATES_KEY", "-o", next, beta)

	// Passing -o itself with =URL rewrites its relative package URLs in place, and URLs containing '=' parse cleanly.
	t.Setenv("NSGO_UPDATES_KEY", key.String())
	inPlace := signRelease("inplace", "1.5.0", "20", "")
	run("", "-o", inPlace, inPlace+"="+download+"tag=v1.5.0/"+updatemanifest.FileName)
	if _, urls := feedReleasesOf(t, inPlace); !slices.Equal(urls, []string{download + "tag=v1.5.0/app-1.5.0.deb"}) {
		t.Errorf("in-place =URL: %q", urls)
	}

	// Merging an older feed into a newer release keeps the newer release's app name.
	oldNamed := filepath.Join(dir, "old-named", updatemanifest.FileName)
	writeFiles(t, filepath.Dir(oldNamed), map[string]string{"app-1.0.deb": "old"})
	if err := signUpdates([]string{"-o", oldNamed, "-name", "Old Name", "-version", "1.0.0", "-build-number", "10", "-published", "2026-12-15T10:00:00Z", "linux_x64=" + filepath.Join(filepath.Dir(oldNamed), "app-1.0.deb")}, new(bytes.Buffer)); err != nil {
		t.Fatal(err)
	}
	newNamed := filepath.Join(dir, "new-named", updatemanifest.FileName)
	writeFiles(t, filepath.Dir(newNamed), map[string]string{"app-2.0.deb": "new"})
	if err := signUpdates([]string{"-o", newNamed, "-name", "New Name", "-version", "2.0.0", "-build-number", "20", "-published", "2026-12-15T10:00:00Z", "linux_x64=" + filepath.Join(filepath.Dir(newNamed), "app-2.0.deb")}, new(bytes.Buffer)); err != nil {
		t.Fatal(err)
	}
	run("", "-o", newNamed, oldNamed+"="+download+"v1.0.0/"+updatemanifest.FileName)
	if f, err := readManifest(newNamed); err != nil || f.Name != "New Name" {
		t.Errorf("name after merging older feed = %q, %v", f.Name, err)
	}

	// The feed names the app its manifests name, and refuses one of another app.
	appRelease := func(sub, app string) string {
		t.Helper()
		out := filepath.Join(dir, sub, updatemanifest.FileName)
		writeFiles(t, filepath.Dir(out), map[string]string{"app.deb": sub})
		if err := signUpdates([]string{"-o", out, "-app", app, "-version", "3.0.0", "-build-number", "30", "-published", "2026-12-15T10:00:00Z", "linux_x64=" + filepath.Join(filepath.Dir(out), "app.deb")}, new(bytes.Buffer)); err != nil {
			t.Fatal(err)
		}
		return out
	}
	hello, otherApp := appRelease("hello-app", "dev.example.hello"), appRelease("other-app", "dev.example.other")
	appFeed := filepath.Join(dir, "app-feed.yaml")
	run("", "-o", appFeed, hello+"="+download+"v3.0.0/"+updatemanifest.FileName, inPlace+"="+download+"v1.5.0/"+updatemanifest.FileName)
	if f, err := readManifest(appFeed); err != nil || f.App != "dev.example.hello" {
		t.Errorf("the feed's app: %+v, %v", f, err)
	}
	run("dev.example.other", "-o", appFeed, otherApp+"="+download+"other/"+updatemanifest.FileName)

	// nsgo sign updates leaves a feed to nsgo sign feed.
	if err := signUpdates([]string{"-o", next, "-version", "1.3.0"}, new(bytes.Buffer)); err == nil || !strings.Contains(err.Error(), "nsgo sign feed") {
		t.Errorf("sign updates of a feed: %v", err)
	}
}

func TestPackageFileName(t *testing.T) {
	for _, bad := range []string{"https://example.com/", "https://example.com/v1.2.0/", "https://example.com/a/..", "https://example.com/a/..\\evil.deb"} {
		if got, err := packageFileName(bad); err == nil {
			t.Errorf("packageFileName(%q) = %q, want error", bad, got)
		}
	}
	if got, err := packageFileName("https://example.com/v1.2.0/App%20Portable.exe"); err != nil || got != "App Portable.exe" {
		t.Errorf("packageFileName = %q, %v", got, err)
	}
}

// Preflight checks the release in a feed nsgo sign feed merged it into, wherever its packages download from.
func TestUpdatePreflightChecksFeed(t *testing.T) {
	p, key := updatingProject(t, ", feed: https://example.com/downloads/")
	p.releaseChannel = "beta"
	t.Setenv("NSGO_UPDATES_KEY", key.String())
	staged := stagePackages(t, map[string]string{"hello-1.2.0-linux-x64.deb": "deb", "hello-1.2.0-linux-x64.pkg.tar.gz": "pacman", "hello-1.2.0-linux-x64.AppImage": "appimage"})
	releaseUpdate(t, p, "linux_x64", staged...)
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"old.deb": "old"})
	feed := filepath.Join(dir, updatemanifest.FileName)
	if err := signUpdates([]string{"-o", feed, "-version", "1.1.0", "-build-number", "11", "linux_x64=" + filepath.Join(dir, "old.deb")}, new(bytes.Buffer)); err != nil {
		t.Fatal(err)
	}
	check := func(want string) {
		t.Helper()
		err := p.verifyUpdateManifest(feed, []string{"linux_x64"}, false)
		if (want == "" && err != nil) || (want != "" && (err == nil || !strings.Contains(err.Error(), want))) {
			t.Errorf("got %v, want %q", err, want)
		}
	}
	check("expected 1.2.0 (build 12)")
	if err := signFeed([]string{"-o", feed, p.updateManifestPath() + "=https://github.com/example/hello/releases/download/v1.2.0/"}, new(bytes.Buffer)); err != nil {
		t.Fatal(err)
	}
	check("")
	// The release's packages must be the releases directory's.
	if err := os.WriteFile(filepath.Join(p.releaseDir(), "hello-1.2.0-linux-x64.deb"), []byte("other"), 0o644); err != nil {
		t.Fatal(err)
	}
	check("size or SHA-256")
	// A feed that lists another beta lacks this release.
	p.releaseChannel = "nightly"
	check("lists no release 1.2.0 (build 12) on release channel \"nightly\"")
}

// A feed that keeps earlier releases keeps their notes, each language's file by a URL that still reaches it, so a client several releases behind shows the notes of each.
func TestSignFeedKeepsNotes(t *testing.T) {
	dir := t.TempDir()
	key, _ := updatekey.Generate(updatekey.Ed25519)
	t.Setenv("NSGO_UPDATES_KEY", key.String())
	long := strings.Repeat("- 更快\n", inlineNotes/8)
	signRelease := func(version, build string) string {
		t.Helper()
		sub := filepath.Join(dir, "v"+version)
		writeFiles(t, sub, map[string]string{"app.deb": "deb " + version, "notes.md": "- Fixes in " + version, "notes.zh-Hans.md": long + version})
		out := filepath.Join(sub, updatemanifest.FileName)
		args := []string{"-o", out, "-version", version, "-build-number", build, "-published", "2026-12-15T10:00:00Z",
			"-release-notes", filepath.Join(sub, "notes.md"), "-release-notes", "zh-Hans=" + filepath.Join(sub, "notes.zh-Hans.md"), "linux_x64=" + filepath.Join(sub, "app.deb")}
		if err := signUpdates(args, new(bytes.Buffer)); err != nil {
			t.Fatal(err)
		}
		return out
	}
	download := "https://github.com/example/hello/releases/download/"
	v1, v2, v3 := signRelease("1.0.0", "10"), signRelease("1.1.0", "11"), signRelease("1.2.0", "12")
	if err := signFeed([]string{"-keep", "3", "-o", v3, v1 + "=" + download + "v1.0.0/" + updatemanifest.FileName, v2 + "=" + download + "v1.1.0/" + updatemanifest.FileName}, new(bytes.Buffer)); err != nil {
		t.Fatal(err)
	}
	f, err := readManifest(v3)
	if err != nil || f.Verify(key.Public()) != nil || len(f.Releases) != 3 {
		t.Fatalf("feed %+v, %v", f, err)
	}
	for i, want := range []struct{ version, file string }{
		{"1.2.0", "nsgo-update-notes-1.2.0.zh-Hans.md"},
		{"1.1.0", download + "v1.1.0/nsgo-update-notes-1.1.0.zh-Hans.md"},
		{"1.0.0", download + "v1.0.0/nsgo-update-notes-1.0.0.zh-Hans.md"},
	} {
		r := f.Releases[i]
		if r.Version != want.version || r.Notes[""].Text != "- Fixes in "+want.version || r.Notes["zh-Hans"].File.URL != want.file || r.Notes["zh-Hans"].File.Size != int64(len(long+want.version)+1) {
			t.Errorf("release %d: %s, notes %+v", i, r.Version, r.Notes)
		}
	}
	// A notes file that changed since its manifest pinned it is refused.
	writeFiles(t, filepath.Join(dir, "v1.0.0"), map[string]string{"nsgo-update-notes-1.0.0.zh-Hans.md": "changed"})
	if err := signFeed([]string{"-keep", "3", "-o", v3, v1 + "=" + download + "v1.0.0/" + updatemanifest.FileName}, new(bytes.Buffer)); err == nil || !strings.Contains(err.Error(), "size or SHA-256") {
		t.Errorf("a changed notes file merged: %v", err)
	}
	// So is one that sign updates finds changed, and a language without the default notes.
	if err := signUpdates([]string{"-o", v1}, new(bytes.Buffer)); err == nil || !strings.Contains(err.Error(), "notes") {
		t.Errorf("sign updates kept a changed notes file: %v", err)
	}
	if err := signUpdates([]string{"-o", v2, "-release-notes", "ja=" + filepath.Join(dir, "v1.1.0", "notes.md")}, new(bytes.Buffer)); err == nil || !strings.Contains(err.Error(), "default notes") {
		t.Errorf("notes in Japanese alone: %v", err)
	}
	if err := signUpdates([]string{"-o", v2, "-release-notes", filepath.Join(dir, "v1.1.0", "notes.md"), "-release-notes", filepath.Join(dir, "v1.1.0", "notes.md")}, new(bytes.Buffer)); err == nil || !strings.Contains(err.Error(), "twice") {
		t.Errorf("default notes twice: %v", err)
	}
	writeFiles(t, dir, map[string]string{"huge.md": strings.Repeat("a", updatemanifest.MaxNotes+1)})
	if err := signUpdates([]string{"-o", v2, "-release-notes", filepath.Join(dir, "huge.md")}, new(bytes.Buffer)); err == nil || !strings.Contains(err.Error(), "more than") {
		t.Errorf("notes over MaxNotes: %v", err)
	}
}

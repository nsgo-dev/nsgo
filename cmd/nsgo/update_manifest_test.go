package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"io"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/updatemanifest"
	"github.com/nsgo-dev/nsgo/internal/updatepatch"
	"github.com/nsgo-dev/nsgo/updater/updatekey"
)

// stagePackages writes the named packages into a directory of their own and returns their paths.
func stagePackages(t *testing.T, files map[string]string) []string {
	t.Helper()
	dir := t.TempDir()
	writeFiles(t, dir, files)
	var paths []string
	for _, name := range slices.Sorted(maps.Keys(files)) {
		paths = append(paths, filepath.Join(dir, name))
	}
	return paths
}

// releaseFile is a manifest of one release, with its release's fields.
type releaseFile struct {
	*updatemanifest.File
	*updatemanifest.Release
}

// readRelease reads the manifest of one release at path.
func readRelease(t *testing.T, path string) releaseFile {
	t.Helper()
	f, err := readManifest(path)
	if err != nil || f == nil || len(f.Releases) != 1 {
		t.Fatalf("manifest: %+v, %v", f, err)
	}
	return releaseFile{f, &f.Releases[0]}
}

func readReleaseManifest(t *testing.T, p *project) releaseFile {
	t.Helper()
	return readRelease(t, p.updateManifestPath())
}

func urls(pkgs []updatemanifest.Package) []string {
	var out []string
	for _, pkg := range pkgs {
		out = append(out, pkg.URL+" "+string(pkg.Kind))
	}
	return out
}

// Build writes one manifest for all its targets, beside the appcasts it still writes, and machines building other targets into the same releases directory join it.
func TestWriteUpdateManifest(t *testing.T) {
	p, key := updatingProject(t, "")
	t.Setenv("NSGO_UPDATES_KEY", key.String())
	if err := p.cleanReleaseDir(); err != nil {
		t.Fatal(err)
	}
	notes := filepath.Join(t.TempDir(), "notes.md")
	long := "- " + strings.Repeat("更快", inlineNotes/6+1)
	writeFiles(t, filepath.Dir(notes), map[string]string{"notes.md": "Faster `sync`:\r\n\r\n- A dark theme\r\n\r\n", "notes.zh-Hans.md": long + "\n", "notes.ja.md": "- 速い"})
	p.updatesNotes = []string{notes, "zh-Hans=" + filepath.Join(filepath.Dir(notes), "notes.zh-Hans.md"), "ja=" + filepath.Join(filepath.Dir(notes), "notes.ja.md")}
	if err := p.readReleaseNotes(); err != nil {
		t.Fatal(err)
	}
	mac := stagePackages(t, map[string]string{"hello-1.2.0-macos-universal.dmg": "dmg"})
	linux := stagePackages(t, map[string]string{"hello-1.2.0-linux-x64.deb": "deb", "hello-1.2.0-linux-x64.AppImage": "appimage", "hello-1.2.0-linux-x64.AppImage.zsync": "zsync"})
	built := []string{"macos_universal", "linux_x64", "web"}
	if err := p.pruneUpdateManifest(built); err != nil {
		t.Fatal(err)
	}
	if err := p.releaseInstaller("macos_universal", mac...); err != nil {
		t.Fatal(err)
	}
	if err := p.releaseInstaller("linux_x64", linux...); err != nil {
		t.Fatal(err)
	}
	if err := p.writeUpdateManifest(built); err != nil {
		t.Fatal(err)
	}
	f := readReleaseManifest(t, p)
	if err := f.Verify(p.updatesKey); err != nil {
		t.Fatal(err)
	}
	if f.Name != "Hello" || f.App != "dev.example.hello" || f.Version != "1.2.0" || f.Build != "12" || f.Page != "https://github.com/example/hello/releases/tag/v1.2.0" || f.Notes[""].Text != "Faster `sync`:\n\n- A dark theme" || time.Since(f.Published) > time.Minute {
		t.Errorf("manifest %+v", *f.Release)
	}
	// Short notes stay in the manifest; long ones go into a file beside it, a release asset the manifest pins.
	zh := f.Notes["zh-Hans"].File
	if f.Notes["ja"].Text != "- 速い" || zh.URL != "nsgo-update-notes-1.2.0.zh-Hans.md" || zh.Size != int64(len(long)+1) || len(f.Notes) != 3 {
		t.Errorf("notes %+v", f.Notes)
	}
	if data, err := os.ReadFile(filepath.Join(p.releaseDir(), zh.URL)); err != nil || string(data) != long+"\n" || !slices.Contains(p.released, filepath.Join(p.releaseDir(), zh.URL)) {
		t.Errorf("notes file %q, %v, released %v", data, err, p.released)
	}
	if _, err := os.Stat(filepath.Join(p.releaseDir(), zh.URL+".sha256")); err != nil {
		t.Error(err)
	}
	if got := urls(f.Targets["linux_x64"]); !slices.Equal(got, []string{"hello-1.2.0-linux-x64.deb deb", "hello-1.2.0-linux-x64.AppImage appimage"}) {
		t.Errorf("linux_x64 lists %v", got)
	}
	if got := urls(f.Targets["macos_universal"]); !slices.Equal(got, []string{"hello-1.2.0-macos-universal.dmg dmg"}) || len(f.Targets) != 2 {
		t.Errorf("targets %v", f.Targets)
	}
	if err := checkPackages(p.releaseDir(), f.Release); err != nil {
		t.Error(err)
	}
	// The legacy appcasts are written as before.
	for _, name := range []string{"appcast-macos_universal.xml", "appcast-linux_x64.xml", updatemanifest.FileName + ".sha256"} {
		if _, err := os.Stat(filepath.Join(p.releaseDir(), name)); err != nil {
			t.Error(err)
		}
	}

	// Another machine builds Windows into the same releases directory.
	win := stagePackages(t, map[string]string{"hello-1.2.0-windows-x64-setup.exe": "setup"})
	if err := p.pruneUpdateManifest([]string{"windows_x64"}); err != nil {
		t.Fatal(err)
	}
	if err := p.releaseInstaller("windows_x64", win...); err != nil {
		t.Fatal(err)
	}
	if err := p.writeUpdateManifest([]string{"windows_x64"}); err != nil {
		t.Fatal(err)
	}
	f = readReleaseManifest(t, p)
	if len(f.Targets) != 3 || !slices.Equal(urls(f.Targets["windows_x64"]), []string{"hello-1.2.0-windows-x64-setup.exe setup"}) || f.Verify(p.updatesKey) != nil {
		t.Errorf("merged targets %v", f.Targets)
	}

	// Rebuilding Linux drops it until its packages are there again, unsigned.
	if err := p.pruneUpdateManifest([]string{"linux_x64"}); err != nil {
		t.Fatal(err)
	}
	f = readReleaseManifest(t, p)
	if _, ok := f.Targets["linux_x64"]; ok || len(f.Signatures) != 0 {
		t.Errorf("pruned manifest %v, %d signatures", f.Targets, len(f.Signatures))
	}
	linux = stagePackages(t, map[string]string{"hello-1.2.0-linux-x64.deb": "new deb"})
	if err := os.Remove(filepath.Join(p.releaseDir(), "hello-1.2.0-linux-x64.AppImage")); err != nil {
		t.Fatal(err)
	}
	if err := p.releaseInstaller("linux_x64", linux...); err != nil {
		t.Fatal(err)
	}
	// A package another build listed that is gone, or changed, is left out.
	writeFiles(t, p.releaseDir(), map[string]string{"hello-1.2.0-macos-universal.dmg": "changed"})
	if err := p.writeUpdateManifest([]string{"linux_x64"}); err != nil {
		t.Fatal(err)
	}
	f = readReleaseManifest(t, p)
	if got := urls(f.Targets["linux_x64"]); !slices.Equal(got, []string{"hello-1.2.0-linux-x64.deb deb"}) || len(f.Targets) != 2 || f.Targets["linux_x64"][0].Size != int64(len("new deb")) {
		t.Errorf("rebuilt targets %v", f.Targets)
	}

	// Another release's manifest is replaced, not joined.
	p.BuildNumber = 13
	if err := p.pruneUpdateManifest([]string{"linux_x64"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p.updateManifestPath()); !os.IsNotExist(err) {
		t.Errorf("kept another release's manifest: %v", err)
	}
}

// A hybrid updates.key signs the manifest with ML-DSA-65 and Ed25519, and the legacy appcasts' installers with its Ed25519 half, which v0.6 builds verify; NSGO_UPDATES_KEY's other keys sign the manifest too.
func TestHybridUpdatesKey(t *testing.T) {
	hybrid, err := updatekey.Generate(updatekey.MLDSA65Ed25519)
	if err != nil {
		t.Fatal(err)
	}
	old, _ := updatekey.Generate(updatekey.Ed25519)
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"nsgo.yaml": "name: Hello\nid: dev.example.hello\nversion: 1.2.0\nbuild_number: 12\nrelease: {github: example/hello}\nupdates: {key: '" + hybrid.Public().String() + "'}\n",
	})
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if flags := strings.Join(p.updateLdflags([]string{"GOOS=linux", "GOARCH=amd64"}), " "); !strings.Contains(flags, "updateManifestKey="+hybrid.Public().String()+"'") {
		t.Errorf("the manifest reader does not get the hybrid key: %s", flags)
	}
	if err := p.cleanReleaseDir(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NSGO_UPDATES_KEY", old.String()+"\n"+hybrid.String())
	setup := stagePackages(t, map[string]string{"hello-1.2.0-windows-x64-setup.exe": "setup"})
	releaseUpdate(t, p, "windows_x64", setup...)
	items, err := os.ReadFile(filepath.Join(p.releaseDir(), "appcast-windows_x64.xml"))
	if err != nil {
		t.Fatal(err)
	}
	sig := between(string(items), `sparkle:edSignature="`, `"`)
	raw, _ := base64.StdEncoding.DecodeString(sig)
	if !ed25519.Verify(hybrid.Public().Ed25519(), []byte("setup"), raw) {
		t.Error("the appcast's signature is not the Ed25519 half's")
	}
	f := readReleaseManifest(t, p)
	if len(f.Signatures) != 2 || f.Verify(hybrid.Public()) != nil || f.Verify(old.Public()) != nil {
		t.Errorf("signatures %+v", f.Signatures)
	}
	if err := p.verifyUpdateManifest("", []string{"windows_x64"}, false); err != nil {
		t.Error(err)
	}
	// Without updates.key's secret key among them, nothing is signed.
	t.Setenv("NSGO_UPDATES_KEY", old.String())
	if err := p.writeUpdateManifest([]string{"windows_x64"}); err == nil || !strings.Contains(err.Error(), "updates.key") {
		t.Errorf("signed without updates.key's secret key: %v", err)
	}
	// With none, the manifest is written unsigned, for nsgo sign updates to sign.
	t.Setenv("NSGO_UPDATES_KEY", "")
	if err := p.writeUpdateManifest([]string{"windows_x64"}); err != nil {
		t.Fatal(err)
	}
	if f := readReleaseManifest(t, p); len(f.Signatures) != 0 {
		t.Errorf("signatures %+v", f.Signatures)
	}
	if err := p.verifyUpdateManifest("", []string{"windows_x64"}, false); err == nil || !strings.Contains(err.Error(), "unsigned") {
		t.Errorf("preflight of an unsigned manifest: %v", err)
	}
}

func between(s, start, end string) string {
	_, rest, _ := strings.Cut(s, start)
	value, _, _ := strings.Cut(rest, end)
	return value
}

func TestUpdatePreflightChecksManifest(t *testing.T) {
	p := stagedUpdate(t, "linux_x64", "", "hello-1.2.0-linux-x64.deb", "hello-1.2.0-linux-x64.pkg.tar.gz", "hello-1.2.0-linux-x64.AppImage")
	check := func(want string) {
		t.Helper()
		err := p.verifyUpdateManifest("", []string{"linux_x64"}, false)
		if (want == "" && err != nil) || (want != "" && (err == nil || !strings.Contains(err.Error(), want))) {
			t.Errorf("got %v, want %q", err, want)
		}
	}
	check("")
	path := p.updateManifestPath()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	write := func(data []byte) {
		t.Helper()
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(bytes.Replace(data, []byte("hello-1.2.0-linux-x64.AppImage"), []byte("hello-1.2.0-linux-x64.AppImagf"), 1))
	check("does not verify")
	f, err := updatemanifest.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	other, _ := updatekey.Generate(updatekey.Ed25519)
	signed, err := updatemanifest.Sign(f.Signed, nil, other)
	if err != nil {
		t.Fatal(err)
	}
	write(signed)
	check("no signature by a trusted key")
	write(data)
	check("")
	p.releaseChannel = "beta"
	check("release channel")
	p.releaseChannel = ""
	if err := os.Remove(filepath.Join(p.releaseDir(), "hello-1.2.0-linux-x64.AppImage")); err != nil {
		t.Fatal(err)
	}
	check("no such file")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	check("missing")
}

func TestSignUpdates(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"app.deb": "deb", "App Portable.exe": "exe", "sub/app.dmg": "dmg", "notes.md": "Notes\n", "notes.de.md": strings.Repeat("Schneller. ", inlineNotes/10)})
	ed, _ := updatekey.Generate(updatekey.Ed25519)
	hybrid, _ := updatekey.Generate(updatekey.MLDSA65Ed25519)
	out := filepath.Join(dir, updatemanifest.FileName)
	run := func(want string, args ...string) {
		t.Helper()
		var stdout bytes.Buffer
		err := signUpdates(args, &stdout)
		if (want == "" && err != nil) || (want != "" && (err == nil || !strings.Contains(err.Error(), want))) {
			t.Fatalf("%v: got %v, want %q", args, err, want)
		}
	}
	t.Setenv("NSGO_UPDATES_KEY", "")
	run("NSGO_UPDATES_KEY", "-o", out, "-version", "1.0.0", "linux_x64="+filepath.Join(dir, "app.deb"))
	t.Setenv("NSGO_UPDATES_KEY", ed.String())
	commands := filepath.Join(dir, "commands.yaml")
	run("requires a desktop target", "-o", commands, "-version", "1.0.0", "android_arm64:binary="+filepath.Join(dir, "app.deb"))
	run("", "-o", commands, "-version", "1.0.0", "-app", "dev.example.helper", "linux_x64:binary="+filepath.Join(dir, "app.deb"), "windows_x64:binary="+filepath.Join(dir, "App Portable.exe"), "macos_arm64:binary="+filepath.Join(dir, "sub", "app.dmg"))
	signed := readRelease(t, commands)
	if err := signed.Verify(ed.Public()); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"linux_x64", "windows_x64", "macos_arm64"} {
		if pkgs := signed.Targets[target]; len(pkgs) != 1 || pkgs[0].Kind != updatemanifest.Binary {
			t.Fatalf("%s: %v", target, pkgs)
		}
	}
	run("-version", "-o", out, "linux_x64="+filepath.Join(dir, "app.deb"))
	run("give the package's kind", "-o", out, "-version", "1.0.0", "linux_x64="+filepath.Join(dir, "notes.md"))
	run("does not install on linux", "-o", out, "-version", "1.0.0", "linux_x64:dmg="+filepath.Join(dir, "app.deb"))
	run("macos, windows, linux and android", "-o", out, "-version", "1.0.0", "ios_arm64="+filepath.Join(dir, "app.deb"))
	run("not in", "-o", filepath.Join(dir, "sub", updatemanifest.FileName), "-version", "1.0.0", "linux_x64="+filepath.Join(dir, "app.deb"))
	run("", "-o", out, "-version", "1.0.0", "-build-number", "100", "-release-channel", "beta", "-phased-rollout", "6h", "-release-notes", filepath.Join(dir, "notes.md"), "-release-notes", "de="+filepath.Join(dir, "notes.de.md"),
		"-published", "2026-12-15T10:00:00Z", "linux_x64="+filepath.Join(dir, "app.deb"), "windows_x64:exe="+filepath.Join(dir, "App Portable.exe"), "macos_arm64="+filepath.Join(dir, "sub", "app.dmg"))
	read := func() releaseFile {
		t.Helper()
		return readRelease(t, out)
	}
	f := read()
	if f.Version != "1.0.0" || f.Build != "100" || f.Channel != "beta" || f.PhasedRollout != 6*time.Hour || f.Notes[""].Text != "Notes" || f.Notes["de"].File.URL != "nsgo-update-notes-1.0.0.de.md" || !f.Published.Equal(time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)) {
		t.Errorf("manifest %+v", *f.Release)
	}
	if !slices.Equal(urls(f.Targets["windows_x64"]), []string{"App%20Portable.exe exe"}) || !slices.Equal(urls(f.Targets["macos_arm64"]), []string{"sub/app.dmg dmg"}) || f.Verify(ed.Public()) != nil {
		t.Errorf("targets %v", f.Targets)
	}

	// Signing it again with another key keeps the first key's signature, for key rotation and hybrid migration.
	t.Setenv("NSGO_UPDATES_KEY", hybrid.String())
	run("", "-o", out)
	f = read()
	if len(f.Signatures) != 2 || f.Verify(ed.Public()) != nil || f.Verify(hybrid.Public()) != nil {
		t.Errorf("re-signed: %+v", f.Signatures)
	}
	// A change drops the signatures of the old bytes.
	run("", "-o", out, "linux_x64:appimage="+filepath.Join(dir, "app.deb"))
	f = read()
	if len(f.Signatures) != 1 || f.Verify(hybrid.Public()) != nil || !slices.Equal(urls(f.Targets["linux_x64"]), []string{"app.deb appimage"}) || len(f.Targets) != 3 {
		t.Errorf("changed: %v, %+v", f.Targets, f.Signatures)
	}
	// A package that changed since it was listed is refused.
	writeFiles(t, dir, map[string]string{"app.deb": "other deb"})
	run("size or SHA-256", "-o", out)

	// Manifests of machines that built other targets merge into one.
	writeFiles(t, dir, map[string]string{"app.deb": "deb"})
	run("", "-o", filepath.Join(dir, "linux.yaml"), "-version", "2.0.0", "linux_x64="+filepath.Join(dir, "app.deb"))
	run("", "-o", filepath.Join(dir, "windows.yaml"), "-version", "2.0.0", "-published", "2026-12-16T00:00:00Z", "windows_arm64="+filepath.Join(dir, "App Portable.exe"))
	merged := filepath.Join(dir, "merged.yaml")
	run("", "-o", merged, filepath.Join(dir, "linux.yaml"), filepath.Join(dir, "windows.yaml"))
	f = readRelease(t, merged)
	if len(f.Targets) != 2 || f.Version != "2.0.0" || !slices.Equal(urls(f.Targets["windows_arm64"]), []string{"App%20Portable.exe setup"}) {
		t.Fatalf("merged %+v", f.Manifest)
	}
	run("not 2.0.0", "-o", merged, out)

	// The app's ID, once given, stays, and manifests of another app do not merge.
	run("", "-o", filepath.Join(dir, "linux.yaml"), "-app", "dev.example.hello")
	if f := readRelease(t, filepath.Join(dir, "linux.yaml")); f.App != "dev.example.hello" {
		t.Errorf("app %q", f.App)
	}
	run("", "-o", filepath.Join(dir, "linux.yaml"), "-version", "2.0.0")
	if f := readRelease(t, filepath.Join(dir, "linux.yaml")); f.App != "dev.example.hello" {
		t.Errorf("app %q after a change", f.App)
	}
	run("", "-o", filepath.Join(dir, "windows.yaml"), "-app", "dev.example.other")
	run("dev.example.other", "-o", filepath.Join(dir, "both.yaml"), filepath.Join(dir, "linux.yaml"), filepath.Join(dir, "windows.yaml"))
	// -app names the app the merged manifests must be of, and does not relabel a base of another app.
	run("dev.example.other, not dev.example.hello", "-o", filepath.Join(dir, "hello.yaml"), "-app", "dev.example.hello", filepath.Join(dir, "windows.yaml"))
	run("dev.example.other, not dev.example.hello", "-o", filepath.Join(dir, "windows.yaml"), "-app", "dev.example.hello")
	if f := readRelease(t, filepath.Join(dir, "windows.yaml")); f.App != "dev.example.other" {
		t.Errorf("app %q after a refused -app", f.App)
	}
}

// windows.portable releases the app's executable alone beside the setup: the manifest lists it as a portable executable after the setup, while the legacy appcast, which WinSparkle reads, lists the setup alone, and preflight checks both.
func TestWindowsPortableRelease(t *testing.T) {
	p, key := updatingProject(t, "")
	t.Setenv("NSGO_UPDATES_KEY", key.String())
	p.Windows.Portable = true
	if err := p.cleanReleaseDir(); err != nil {
		t.Fatal(err)
	}
	pkg := t.TempDir()
	writeFiles(t, pkg, map[string]string{p.Name + ".exe": "app", noticesName: "notices"})
	win := stagePackages(t, map[string]string{"hello-1.2.0-windows-x64-setup.exe": "setup"})
	if err := p.releaseInstaller("windows_x64", win...); err != nil {
		t.Fatal(err)
	}
	portable, err := releaseWindowsPortable(p, pkg, "x64")
	if err != nil || filepath.Base(portable) != "hello-1.2.0-windows-x64.exe" {
		t.Fatalf("portable %q: %v", portable, err)
	}
	if got, _ := os.ReadFile(portable); string(got) != "app" {
		t.Fatalf("portable holds %q", got)
	}
	if _, err := os.Stat(portable + ".sha256"); err != nil {
		t.Error(err)
	}
	if err := p.writeUpdateManifest([]string{"windows_x64"}); err != nil {
		t.Fatal(err)
	}
	f := readReleaseManifest(t, p)
	if got := urls(f.Targets["windows_x64"]); !slices.Equal(got, []string{"hello-1.2.0-windows-x64-setup.exe setup", "hello-1.2.0-windows-x64.exe exe"}) {
		t.Errorf("windows_x64 lists %v", got)
	}
	if got := p.appcastInstallers("windows_x64"); !slices.Equal(got, []string{"hello-1.2.0-windows-x64-setup.exe"}) {
		t.Errorf("the appcast lists %v", got)
	}
	if err := p.verifyUpdateManifest("", []string{"windows_x64"}, false); err != nil {
		t.Errorf("preflight: %v", err)
	}

	// A package with anything else beside the executable has no portable form.
	writeFiles(t, pkg, map[string]string{"assets/logo.png": "png", p.Name + ".com": "console"})
	if _, err := releaseWindowsPortable(p, pkg, "x64"); err == nil || !strings.Contains(err.Error(), "assets") || !strings.Contains(err.Error(), p.Name+".com") {
		t.Errorf("a package with resources: %v", err)
	}
}

// -patch-from lists, beside each AppImage, portable executable and APK, a patch from an earlier release's package of the same target and kind, which makes the package from it, and a feed keeps it.
func TestSignUpdatesPatchesFromAnEarlierRelease(t *testing.T) {
	old := t.TempDir()
	dir := t.TempDir()
	r := rand.New(rand.NewPCG(1, 1))
	oldImage := make([]byte, 64<<10)
	for i := range oldImage {
		oldImage[i] = byte(r.Uint32())
	}
	newImage := append(slices.Clone(oldImage), "and what 2.0 adds"...)
	writeFiles(t, old, map[string]string{"hello.AppImage": string(oldImage), "hello.deb": "deb 1", "hello.apk": "apk 1"})
	writeFiles(t, dir, map[string]string{"hello.AppImage": string(newImage), "hello.deb": "deb 2", "hello.apk": "apk 2"})
	key, _ := updatekey.Generate(updatekey.Ed25519)
	t.Setenv("NSGO_UPDATES_KEY", key.String())
	run := func(want string, args ...string) {
		t.Helper()
		err := signUpdates(args, io.Discard)
		if (want == "" && err != nil) || (want != "" && (err == nil || !strings.Contains(err.Error(), want))) {
			t.Fatalf("%v: got %v, want %q", args, err, want)
		}
	}
	oldManifest := filepath.Join(old, updatemanifest.FileName)
	run("", "-o", oldManifest, "-app", "dev.example.hello", "-version", "1.0", "linux_x64="+filepath.Join(old, "hello.deb"), "linux_x64="+filepath.Join(old, "hello.AppImage"), "android_arm64="+filepath.Join(old, "hello.apk"))
	out := filepath.Join(dir, updatemanifest.FileName)
	run("", "-o", out, "-app", "dev.example.hello", "-version", "2.0", "linux_x64="+filepath.Join(dir, "hello.deb"), "linux_x64="+filepath.Join(dir, "hello.AppImage"), "android_arm64="+filepath.Join(dir, "hello.apk"))
	// The packages are listed already, so -patch-from alone adds the patches; given again, it replaces them.
	run("", "-o", out, "-patch-from", oldManifest)
	run("", "-o", out, "-patch-from", oldManifest)
	f := readRelease(t, out)
	if err := f.Verify(key.Public()); err != nil {
		t.Fatal(err)
	}
	linux := f.Targets["linux_x64"]
	if len(linux) != 2 || len(linux[0].Patches) != 0 || len(linux[1].Patches) != 1 || len(f.Targets["android_arm64"][0].Patches) != 1 {
		t.Fatalf("targets %+v", f.Targets)
	}
	p := linux[1].Patches[0]
	if p.URL != "hello.AppImage.from-1.0.patch" || p.BaseSize != int64(len(oldImage)) {
		t.Errorf("patch %+v", p)
	}
	patch, err := os.ReadFile(filepath.Join(dir, p.URL))
	if err != nil || int64(len(patch)) != p.Size || len(patch) > len(newImage)/4 {
		t.Fatalf("patch of %d bytes: %v", len(patch), err)
	}
	var made bytes.Buffer
	if _, err := updatepatch.Apply(bytes.NewReader(oldImage), int64(len(oldImage)), bytes.NewReader(patch), &made); err != nil || !bytes.Equal(made.Bytes(), newImage) {
		t.Fatalf("the patch made %d bytes: %v", made.Len(), err)
	}

	// A feed of the release keeps its patches, at the URL the release is served from.
	feed := filepath.Join(t.TempDir(), "feed.yaml")
	if err := signFeed([]string{"-o", feed, out + "=https://example.com/v2.0/" + updatemanifest.FileName}, io.Discard); err != nil {
		t.Fatal(err)
	}
	ff, err := readManifest(feed)
	if err != nil || ff == nil {
		t.Fatalf("feed: %v", err)
	}
	if got := ff.Releases[0].Targets["linux_x64"][1].Patches; len(got) != 1 || got[0].URL != "https://example.com/v2.0/hello.AppImage.from-1.0.patch" {
		t.Errorf("feed patches %+v", got)
	}

	// A patch that changed since it was listed is refused, as a package is.
	writeFiles(t, dir, map[string]string{p.URL: "other"})
	run("size or SHA-256", "-o", out)
	// So is an earlier package that is not what its manifest lists, and the manifest of another app.
	writeFiles(t, old, map[string]string{"hello.apk": "apk 3"})
	run("differs from its manifest's", "-o", out, "-patch-from", oldManifest)
	other := filepath.Join(old, "other.yaml")
	run("", "-o", other, "-app", "dev.example.other", "-version", "1.0", "linux_x64="+filepath.Join(old, "hello.deb"))
	run("not dev.example.hello", "-o", out, "-patch-from", other)
}

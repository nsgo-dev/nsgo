package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Use the real writer with inert packages. Preflight runs with only the
// public key and reads the project again, as it would on the upload host.
func stagedUpdate(t *testing.T, target, channel string, names ...string) *project {
	t.Helper()
	p, key := updatingProject(t, ", feed: https://example.com/downloads/")
	p.releaseChannel = channel
	t.Setenv("NSGO_UPDATES_KEY", key.String())
	dir := t.TempDir()
	var files []string
	for _, name := range names {
		writeFiles(t, dir, map[string]string{name: "installer " + name})
		files = append(files, filepath.Join(dir, name))
	}
	releaseUpdate(t, p, target, files...)
	t.Setenv("NSGO_UPDATES_KEY", "")
	return p
}

// releaseUpdate releases target's installers and writes the release's
// update manifest, as nsgo build does.
func releaseUpdate(t *testing.T, p *project, target string, paths ...string) {
	t.Helper()
	if err := p.releaseInstaller(target, paths...); err != nil {
		t.Fatal(err)
	}
	if err := p.writeUpdateManifest([]string{target}); err != nil {
		t.Fatal(err)
	}
}

func TestUpdatePreflightCLI(t *testing.T) {
	p := stagedUpdate(t, "macos_universal", "", "hello-1.2.0-macos-universal.dmg")
	appendToFile(t, filepath.Join(p.Dir, "nsgo.yaml"), "build: {targets: [macos_universal, web, windows_x64]}\n")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args    []string
		failure string
	}{
		{nil, "appcast-windows_x64.xml"},
		{[]string{"-target", "macos_universal", "-previous-build", "9"}, ""},
		{[]string{"-channel", "direct", "-target", "macos_universal,windows_x64", "-installers", "-skip-installers=windows", "-version", "1.2.0", "-build-number", "12"}, ""},
		{[]string{"-target", "macos_universal", "-previous-build", "12"}, "not newer"},
		{[]string{"-target", "web"}, "no direct update installer"},
	} {
		cmd := exec.CommandContext(t.Context(), exe, append([]string{"-test.run=^TestCLIProcess$", "--", "publish", "preflight", "updates", "-json"}, tc.args...)...)
		cmd.Dir = p.Dir
		cmd.Env = append(os.Environ(), "NSGO_CLI_PROCESS=1", "NSGO_NO_DELEGATE=1")
		out, err := cmd.Output()
		var report struct {
			Passed          bool
			Targets, Errors []string
		}
		if e := json.Unmarshal(out, &report); e != nil {
			t.Fatalf("%v: %q, %v: %v", tc.args, out, err, e)
		}
		if report.Passed != (tc.failure == "") || (err == nil) != report.Passed || !strings.Contains(strings.Join(report.Errors, " "), tc.failure) {
			t.Errorf("%v: output %s and exit %v, want failure %q", tc.args, out, err, tc.failure)
		}
		if tc.args == nil && strings.Join(report.Targets, ",") != "macos_universal,windows_x64" {
			t.Errorf("targets %v", report.Targets)
		}
	}
}

func TestUpdatePreflightJSONErrors(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"nsgo.yaml": "name: Local\nversion: 1.2.0\nupdates: {channel: none}\n",
	})
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"-json", "missing"}, "missing"},
		{[]string{"-json", "-channel=direct", "-version", "1 2"}, "version"},
		{[]string{"-json"}, "direct release"},
		{[]string{"-channel=direct", "-target=unknown", "-json"}, "unknown target"},
		{[]string{"-skip-installers=windos", "-json"}, "unknown desktop system"},
		{[]string{"-json", "-unknown"}, "flag provided but not defined"},
		{[]string{"-json", "-name", "-json=false", "-unknown"}, "flag provided but not defined"},
	} {
		cmd := exec.CommandContext(t.Context(), exe, append([]string{"-test.run=^TestCLIProcess$", "--", "publish", "preflight", "updates"}, tc.args...)...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "NSGO_CLI_PROCESS=1", "NSGO_NO_DELEGATE=1")
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		var report struct {
			Passed bool
			Errors []string
		}
		if err == nil || json.Unmarshal(out, &report) != nil || report.Passed || len(report.Errors) != 1 ||
			!strings.Contains(report.Errors[0], tc.want) || !strings.Contains(stderr.String(), tc.want) {
			t.Errorf("%v: exit %v, stdout %q, stderr %q, want %q", tc.args, err, out, stderr.String(), tc.want)
		}
	}
	for _, args := range [][]string{
		{"-channel=store", dir},
		{"-json", "-json=false", dir},
		{"-bad", "--", "-json"},
		{"-name", "-json", "-unknown"},
		{"-unknown", "-name", "-json"},
		{"-json", "-h"},
	} {
		var out bytes.Buffer
		if err := preflightUpdates(args, &out); err == nil || out.Len() != 0 {
			t.Errorf("%v: got %q, %v, want no JSON", args, &out, err)
		}
	}
}

func TestUpdatePreflightChecksRelease(t *testing.T) {
	for _, tc := range []struct {
		target, channel string
		names           []string
	}{
		{"android_arm64", "", []string{"hello-1.2.0-android-arm64.apk"}},
		{"windows_arm64", "beta", []string{"hello-1.2.0-windows-arm64-setup.exe"}},
		{"linux_x64", "", []string{"hello-1.2.0-linux-x64.deb", "hello-1.2.0-linux-x64.pkg.tar.gz", "hello-1.2.0-linux-x64.AppImage", "hello-1.2.0-linux-x64.AppImage.zsync"}},
	} {
		t.Run(tc.target, func(t *testing.T) {
			p := stagedUpdate(t, tc.target, tc.channel, tc.names...)
			check := func(want string) {
				t.Helper()
				var out bytes.Buffer
				err := runPublishPreflightCommand(t.Context(), []string{"updates", "-target", tc.target, "-release-channel", tc.channel, p.Dir}, &out, nil)
				if want == "" {
					if err != nil || !strings.Contains(out.String(), tc.target) {
						t.Fatalf("output %q, %v", out.String(), err)
					}
				} else if err == nil || !strings.Contains(err.Error(), want) {
					t.Fatalf("got %v, want %q", err, want)
				}
			}
			check("")
			first := filepath.Join(p.releaseDir(), tc.names[0])
			if err := os.WriteFile(first, []byte("new bytes"), 0o644); err != nil {
				t.Fatal(err)
			}
			check(".sha256 does not match")
			if err := p.releaseAssets(first); err != nil {
				t.Fatal(err)
			}
			check("size or SHA-256")
			if err := os.Remove(first); err != nil {
				t.Fatal(err)
			}
			check(tc.names[0])
		})
	}
}

func TestUpdatePreflightChecksEachItem(t *testing.T) {
	p := stagedUpdate(t, "windows_x64", "beta", "hello-1.2.0-windows-x64-setup.exe")
	path := filepath.Join(p.releaseDir(), "appcast-windows_x64-beta.xml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+".sha256", []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := p.verifyUpdateFeed("windows_x64", false); err == nil || !strings.Contains(err.Error(), ".xml.sha256 does not match") {
		t.Errorf("stale feed checksum: %v", err)
	}
	for _, tc := range []struct{ from, to, want string }{
		{`sparkle:os="windows"`, `sparkle:os="macos"`, "expected windows installer"},
		{"<enclosure ", `<enclosure url="https://elsewhere.example/"/><enclosure `, "got 2 enclosures"},
		{"<sparkle:channel>beta</sparkle:channel>", "", "release channel"},
		{"sparkle:version=\"12\"", "sparkle:version=\"11\"", "expected version"},
		{"<sparkle:shortVersionString>1.2.0", "<sparkle:shortVersionString>1.2.1", "expected version"},
		{"https://example.com/", "https://elsewhere.example/", "expected windows installer"},
		{"sparkle:edSignature=", "ignored=", "Ed25519"},
		{"sparkle:edSignature=\"", "sparkle:edSignature=\"AAAA", "Ed25519"},
		{"</item>", "</item><item/>", "got 2 items"},
		{"</rss>", "<channel/></rss>", "got 2 RSS channels"},
		{"</rss>", "</rss><rss/>", "after </rss>"},
		{"</rss>", "", "XML"},
	} {
		changed := strings.Replace(string(data), tc.from, tc.to, 1)
		if changed == string(data) {
			t.Fatal("no change for " + tc.from)
		}
		if err := os.WriteFile(path, []byte(changed), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := p.releaseAssets(path); err != nil {
			t.Fatal(err)
		}
		if err := p.verifyUpdateFeed("windows_x64", false); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want %q", tc.from, err, tc.want)
		}
	}
}

func TestUpdatePreflightRollout(t *testing.T) {
	p := stagedUpdate(t, "linux_x64", "", "hello-1.2.0-linux-x64.deb", "hello-1.2.0-linux-x64.pkg.tar.gz", "hello-1.2.0-linux-x64.AppImage")
	path := filepath.Join(p.releaseDir(), "appcast-linux_x64.xml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	const interval = "<sparkle:phasedRolloutInterval>86400</sparkle:phasedRolloutInterval>"
	phased := strings.ReplaceAll(string(data), "<pubDate>", interval+"<pubDate>")
	check := func(feed, want string, flags ...string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(feed), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := p.releaseAssets(path); err != nil {
			t.Fatal(err)
		}
		args := append([]string{"-target", "linux_x64"}, flags...)
		err := preflightUpdates(append(args, p.Dir), new(bytes.Buffer))
		if (want == "" && err != nil) || (want != "" && (err == nil || !strings.Contains(err.Error(), want))) {
			t.Errorf("%v: got %v, want %q", flags, err, want)
		}
	}
	check(string(data), "", "-phased-rollout=0")
	check(string(data), "phased-rollout", "-phased-rollout=24h")
	check(phased, "")
	// The manifest, written without a rollout, disagrees with the edited appcast.
	check(phased, "nsgo-update.yaml: got rollout interval 0s", "-phased-rollout=24h")
	check(phased, "phased-rollout", "-phased-rollout=0")
	check(phased, "phased-rollout", "-phased-rollout=1h")
	check(phased, "at least a second", "-phased-rollout=500ms")
	for _, seconds := range []string{"", "0", "-1", "invalid", "1.5"} {
		check(strings.ReplaceAll(phased, interval, strings.Replace(interval, "86400", seconds, 1)), "phasedRolloutInterval")
	}
	check(strings.Replace(phased, interval, interval+interval, 1), "phasedRolloutInterval")
	check(strings.ReplaceAll(phased, "pubDate", "ignored"), "pubDate")
	check(strings.Replace(phased, "<pubDate>", "<pubDate>bad", 1), "pubDate")
	check(strings.Replace(phased, "<pubDate>", "<pubDate>bad</pubDate><pubDate>", 1), "pubDate")
	// Change only the last package, leaving the first two valid.
	i := strings.LastIndex(phased, interval)
	if i < 0 {
		t.Fatal("no phased item")
	}
	check(phased[:i]+strings.Replace(phased[i:], "86400", "1", 1), "rollout")
	check(phased[:i]+phased[i+len(interval):], "rollout")
	check(phased[:i]+interval+"<pubDate>Thu, 01 Jan 1970 00:00:00 +0000"+phased[strings.LastIndex(phased, "</pubDate>"):], "rollout")
}

func TestUpdatePreflightIncompleteLinuxFeed(t *testing.T) {
	p := stagedUpdate(t, "linux_x64", "", "hello-1.2.0-linux-x64.deb", "hello-1.2.0-linux-x64.AppImage")
	if err := p.verifyUpdateFeed("linux_x64", false); err == nil || !strings.Contains(err.Error(), "hello-1.2.0-linux-x64.pkg.tar.gz") {
		t.Errorf("missing Arch package: %v", err)
	}
}

func TestUpdatePreflightProjectSettings(t *testing.T) {
	p, key := updatingProject(t, "")
	dir := p.Dir
	target := "linux_arm64"
	const installer = "hello-1.2.0-linux-arm64.AppImage"
	config := func(pub, channel string) {
		t.Helper()
		writeFiles(t, dir, map[string]string{"nsgo.yaml": `name: Hello
id: dev.example.hello
version: 1.2.0
release: {github: example/hello}
build: {targets: [linux_arm64]}
linux: {packages: [appimage]}
updates: {key: '` + pub + `', channel: ` + channel + `}
`})
	}
	config(p.Updates.Key, channelDirect)
	project, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	project.Build.Output = project.resolve("staged")
	writeFiles(t, dir, map[string]string{installer: "appimage"})
	t.Setenv("NSGO_UPDATES_KEY", key.String())
	releaseUpdate(t, project, target, filepath.Join(dir, installer))
	t.Setenv("NSGO_UPDATES_KEY", "")
	check := func(previous, want string) {
		t.Helper()
		err := preflightUpdates([]string{"-output", "staged", "-previous-build", previous, dir}, new(bytes.Buffer))
		if (want == "" && err != nil) || (want != "" && (err == nil || !strings.Contains(err.Error(), want))) {
			t.Errorf("got %v, want %q", err, want)
		}
	}
	check("1.1.9", "")
	check("1.10.0", "not newer")
	other, _ := updatingProject(t, "")
	config(other.Updates.Key, channelDirect)
	check("1.1.9", "Ed25519")
	config(p.Updates.Key, channelStore)
	check("1.1.9", "direct release")
}

// Build from a development checkout, then check from a fresh load of the
// same YAML with just the public key and the same release arguments.
func TestUpdatePreflightBuildFlags(t *testing.T) {
	base, key := updatingProject(t, "")
	const config = `name: Local
version: 0.1.0
build_number: 12
build:
  targets: [windows_x64, linux_x64]
  installers: false
  skip_installers: [linux]
linux: {packages: [appimage]}
updates:
  channel: none
  feed: https://example.com/releases/
  key: `
	writeFiles(t, base.Dir, map[string]string{"nsgo.yaml": config + base.Updates.Key + "\n"})
	args := []string{"-name", "Git Desk", "-version", "0.1.1", "-build-number", "2", "-channel=direct",
		"-installers=true", "-skip-installers=windows", "-output", "staged", "-release-channel", "beta", "-phased-rollout", "1500ms"}
	p, err := load(base.Dir)
	if err != nil {
		t.Fatal(err)
	}
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	build := bindBuildFlags(fs)
	if err := fs.Parse(args); err != nil {
		t.Fatal(err)
	}
	if err := build.apply(p); err != nil {
		t.Fatal(err)
	}
	if p.installers("windows_x64") || !p.installers("linux_x64") || p.BundleVersion() != "2" || p.channel() != channelDirect {
		t.Fatal("build did not apply release overrides")
	}
	const file = "git-desk-0.1.1-linux-x64.AppImage"
	if got := p.releaseName("linux_x64", ".AppImage"); got != file {
		t.Fatalf("build named the installer %q, want %q", got, file)
	}
	writeFiles(t, p.Dir, map[string]string{file: "installer"})
	t.Setenv("NSGO_UPDATES_KEY", key.String())
	releaseUpdate(t, p, "linux_x64", filepath.Join(p.Dir, file))
	t.Setenv("NSGO_UPDATES_KEY", "")
	for _, tc := range []struct {
		extra []string
		fail  string
	}{
		{[]string{"-previous-build", "1"}, ""},
		{[]string{"-target", "windows_x64,linux_x64"}, ""},
		{[]string{"-previous-build", "2"}, "build 2 is not newer"},
		{[]string{"-skip-installers="}, "appcast-windows_x64-beta.xml"},
		{[]string{"-target", "windows_x64"}, "no direct update targets"},
		{[]string{"-release-channel="}, "release channel"},
		{[]string{"-phased-rollout=1s"}, ""},
		{[]string{"-phased-rollout=2s"}, "phased-rollout"},
	} {
		var out bytes.Buffer
		cmd := append([]string{"updates", "-json"}, args...)
		cmd = append(cmd, tc.extra...)
		err := runPublishPreflightCommand(t.Context(), append(cmd, p.Dir), &out, nil)
		var report struct {
			Passed                   bool
			Build                    string
			Targets, Skipped, Errors []string
		}
		if e := json.Unmarshal(out.Bytes(), &report); e != nil {
			t.Fatalf("%v: %v, output %q: %v", tc.extra, err, out.String(), e)
		}
		if (err == nil) != report.Passed || report.Passed != (tc.fail == "") || !strings.Contains(strings.Join(report.Errors, " "), tc.fail) {
			t.Errorf("%v: %v, report %s, want failure %q", tc.extra, err, &out, tc.fail)
		}
		if report.Passed && (report.Build != "2" || strings.Join(report.Targets, ",") != "linux_x64" || strings.Join(report.Skipped, ",") != "windows_x64") {
			t.Errorf("%v: wrong release plan %s", tc.extra, &out)
		}
	}
	var out bytes.Buffer
	if err := preflightUpdates(append(args, p.Dir), &out); err != nil || !strings.Contains(out.String(), "Skipped: windows_x64") {
		t.Fatalf("missing skipped target in text report %q: %v", out.String(), err)
	}
}

func TestUpdatePreflightExplicitTargets(t *testing.T) {
	p := stagedUpdate(t, "android_arm64", "", "hello-1.2.0-android-arm64.apk")
	check := func(want string, args ...string) {
		t.Helper()
		err := preflightUpdates(append(args, p.Dir), new(bytes.Buffer))
		if (want == "" && err != nil) || (want != "" && (err == nil || !strings.Contains(err.Error(), want))) {
			t.Errorf("%v: got %v, want %q", args, err, want)
		}
	}
	check("", "-target", "android", "-installers=false")
	check("windows_x64: no direct update installer", "-target", "android,windows_x64", "-installers=false")
	check("appcast-windows_x64.xml", "-target", "android,windows_x64", "-skip-installers=linux")
	check("direct release", "-channel=store", "-target", "android")
	check("unknown desktop system", "-skip-installers=windos")
	check("name is required", "-target", "android", "-name=")
	check("nsgo.yaml: id ", "-target", "android", "-id", "bad id")
	check("nsgo.yaml: version ", "-target", "android", "-version", "1 2")
	check("flag provided but not defined", "-run")
	check("flag provided but not defined", "-plugin=other")
	check("flag provided but not defined", "-installer=test")
	// Only -skip-installers explicitly on the command line can waive
	// an explicit target. A missing build override must not silently pass.
	appendToFile(t, filepath.Join(p.Dir, "nsgo.yaml"), "build: {skip_installers: [windows]}\n")
	check("windows_x64: no direct update installer", "-target", "android,windows_x64")
	check("appcast-windows_x64.xml", "-target", "android,windows_x64", "-skip-installers=")
	check("", "-target", "android,windows_x64", "-skip-installers=windows")
}

func TestUpdatePreflightVersionFallback(t *testing.T) {
	p, key := updatingProject(t, "")
	// With no ASCII letters in the name, build uses the ID's last part.
	p.Name, p.ID = "用例", "dev.example.studio"
	p.Version, p.BuildNumber = "1.10.0", 0
	p.Build.Output = p.Dir
	const file = "studio-1.10.0-macos-arm64.dmg"
	writeFiles(t, p.Dir, map[string]string{file: "installer"})
	t.Setenv("NSGO_UPDATES_KEY", key.String())
	releaseUpdate(t, p, "macos_arm64", filepath.Join(p.Dir, file))
	t.Setenv("NSGO_UPDATES_KEY", "")
	check := func(previous string) error {
		return preflightUpdates([]string{"-name", p.Name, "-id", p.ID, "-target", "macos_arm64", "-output=",
			"-version", "1.10.0", "-build-number=0", "-previous-build", previous, p.Dir}, new(bytes.Buffer))
	}
	if err := check("1.9.9"); err != nil {
		t.Fatal(err)
	}
	if err := check("1.10.0"); err == nil || !strings.Contains(err.Error(), "build 1.10.0 is not newer") {
		t.Errorf("same unnumbered release: %v", err)
	}
}

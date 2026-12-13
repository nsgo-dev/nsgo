package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/updater/updatekey"
)

// Use the real writer with inert packages. Preflight runs with only the
// public key and reads the project again, as it would on the upload host.
func stagedUpdate(t *testing.T, target, channel string, names ...string) *project {
	t.Helper()
	p, key := updatingProject(t, ", feed: https://example.com/downloads/")
	p.releaseChannel = channel
	t.Setenv("NSGO_UPDATES_KEY", updatekey.EncodeSecret(key))
	dir := t.TempDir()
	var files []string
	for _, name := range names {
		writeFiles(t, dir, map[string]string{name: "installer " + name})
		files = append(files, filepath.Join(dir, name))
	}
	if err := p.releaseInstaller(target, files...); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NSGO_UPDATES_KEY", "")
	return p
}

func TestUpdatePreflightCLI(t *testing.T) {
	p := stagedUpdate(t, "macos_universal", "", "hello-1.2.0-macos-universal.dmg")
	f, err := os.OpenFile(filepath.Join(p.Dir, "nsgo.yaml"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("build: {targets: [macos_universal, web, windows_x64]}\n"); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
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
	if err := p.verifyUpdateFeed("windows_x64"); err == nil || !strings.Contains(err.Error(), ".xml.sha256 does not match") {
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
		if err := p.verifyUpdateFeed("windows_x64"); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want %q", tc.from, err, tc.want)
		}
	}
}

func TestUpdatePreflightIncompleteLinuxFeed(t *testing.T) {
	p := stagedUpdate(t, "linux_x64", "", "hello-1.2.0-linux-x64.deb", "hello-1.2.0-linux-x64.AppImage")
	if err := p.verifyUpdateFeed("linux_x64"); err == nil || !strings.Contains(err.Error(), "hello-1.2.0-linux-x64.pkg.tar.gz") {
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
	t.Setenv("NSGO_UPDATES_KEY", updatekey.EncodeSecret(key))
	if err := project.releaseInstaller(target, filepath.Join(dir, installer)); err != nil {
		t.Fatal(err)
	}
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

//go:build darwin && !ios && !nsgo_noupdates

package updates

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

// fixtureApp makes dir/Hello.app, an ad hoc signed app whose bundle ID is id and build is build, and returns it.
func fixtureApp(t *testing.T, dir, id, build string) string {
	t.Helper()
	bundle := filepath.Join(dir, "Hello.app")
	exe := filepath.Join(bundle, "Contents", "MacOS", "Hello")
	if err := os.MkdirAll(filepath.Dir(exe), 0o755); err != nil {
		t.Fatal(err)
	}
	program, err := os.ReadFile("/usr/bin/true")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, program, 0o755); err != nil {
		t.Fatal(err)
	}
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleExecutable</key><string>Hello</string>
	<key>CFBundleIdentifier</key><string>%s</string>
	<key>CFBundlePackageType</key><string>APPL</string>
	<key>CFBundleShortVersionString</key><string>1.%s</string>
	<key>CFBundleVersion</key><string>%s</string>
</dict>
</plist>
`, id, build, build)
	if err := os.WriteFile(filepath.Join(bundle, "Contents", "Info.plist"), []byte(plist), 0o644); err != nil {
		t.Fatal(err)
	}
	run(t, "codesign", "--force", "--sign", "-", bundle)
	return bundle
}

func run(t *testing.T, name string, args ...string) {
	t.Helper()
	if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
		t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
	}
}

// diskImage makes a disk image as nsgo build lays one out, holding the apps in src beside a link to /Applications.
func diskImage(t *testing.T, src string) string {
	t.Helper()
	if err := os.Symlink("/Applications", filepath.Join(src, "Applications")); err != nil {
		t.Fatal(err)
	}
	dmg := filepath.Join(t.TempDir(), "Hello-1.2-macos-universal.dmg")
	run(t, "hdiutil", "create", "-quiet", "-fs", "HFS+", "-volname", "Hello", "-srcfolder", src, "-format", "UDZO", dmg)
	return dmg
}

// installed makes the running app, build 1, in a folder of its own, and returns it and its identity.
func installed(t *testing.T) (string, MacIdentity) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bundle := fixtureApp(t, dir, "dev.nsgo.test.updater", "1")
	id, err := MacIdentityOf(context.Background(), bundle)
	if err != nil {
		t.Fatal(err)
	}
	if id != (MacIdentity{BundleID: "dev.nsgo.test.updater", Build: "1"}) {
		t.Fatalf("an ad hoc app's identity: %+v", id)
	}
	return bundle, id
}

// staging lists what StageMacUpdate left beside bundle.
func staging(t *testing.T, bundle string) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(filepath.Dir(bundle), stagingPrefix(bundle)+"*"))
	if err != nil {
		t.Fatal(err)
	}
	return matches
}

func attached(t *testing.T, image string) bool {
	t.Helper()
	out, err := exec.Command("hdiutil", "info").Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.Contains(string(out), image)
}

func TestStageMacUpdateCopiesTheAppFromTheDiskImage(t *testing.T) {
	bundle, running := installed(t)
	stale := filepath.Join(filepath.Dir(bundle), stagingPrefix(bundle)+"old")
	if err := os.MkdirAll(stale, 0o700); err != nil {
		t.Fatal(err)
	}
	src := t.TempDir()
	fixtureApp(t, src, "dev.nsgo.test.updater", "2")
	dmg := diskImage(t, src)
	// A package the app downloaded may be quarantined, as an app setting LSFileQuarantineEnabled has it; the staged app must not be, or Gatekeeper would translocate it.
	run(t, "xattr", "-w", quarantine, "0081;00000000;Hello;", dmg)

	staged, err := StageMacUpdate(context.Background(), dmg, bundle, running, "1")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(staged) != "Hello.app" || filepath.Dir(filepath.Dir(staged)) != filepath.Dir(bundle) {
		t.Fatalf("staged at %s, want beside %s", staged, bundle)
	}
	if got := staging(t, bundle); len(got) != 1 || got[0] != filepath.Dir(staged) {
		t.Fatalf("staging %v: the stale stage stayed", got)
	}
	next, err := MacIdentityOf(context.Background(), staged)
	if err != nil || next.Build != "2" {
		t.Fatalf("staged %+v, %v", next, err)
	}
	run(t, "codesign", "--verify", "--deep", "--strict", staged)
	if _, err := unix.Lgetxattr(staged, quarantine, nil); !errors.Is(err, unix.ENOATTR) {
		t.Errorf("the staged app is quarantined: %v", err)
	}
	if attached(t, dmg) {
		t.Error("the disk image stayed attached")
	}
}

func TestStageMacUpdateExtractsAZippedApp(t *testing.T) {
	bundle, running := installed(t)
	src := t.TempDir()
	app := fixtureApp(t, src, "dev.nsgo.test.updater", "2")
	zip := filepath.Join(t.TempDir(), "Hello-1.2-macos-universal.zip")
	run(t, "ditto", "-c", "-k", "--keepParent", app, zip)
	staged, err := StageMacUpdate(context.Background(), zip, bundle, running, "1")
	if err != nil {
		t.Fatal(err)
	}
	if next, err := MacIdentityOf(context.Background(), staged); err != nil || next.Build != "2" {
		t.Fatalf("staged %+v, %v", next, err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(staged), "x")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the extracted zip stayed: %v", err)
	}
}

func TestStageMacUpdateRefusesAnotherApp(t *testing.T) {
	bundle, running := installed(t)
	image := func(t *testing.T, id, build string, change func(app string)) string {
		src := t.TempDir()
		app := fixtureApp(t, src, id, build)
		if change != nil {
			change(app)
		}
		return diskImage(t, src)
	}
	for _, tc := range []struct {
		name    string
		pkg     func(t *testing.T) string
		running MacIdentity
		want    string
	}{
		{"another bundle ID", func(t *testing.T) string { return image(t, "dev.nsgo.test.other", "2", nil) }, running, "bundle ID"},
		{"an ad hoc update of a team's app", func(t *testing.T) string { return image(t, "dev.nsgo.test.updater", "2", nil) },
			MacIdentity{TeamID: "ABCDE12345", BundleID: running.BundleID, Build: "1"}, "signed by team"},
		{"an older build", func(t *testing.T) string { return image(t, "dev.nsgo.test.updater", "1", nil) }, running, "not newer"},
		{"a broken signature", func(t *testing.T) string {
			return image(t, "dev.nsgo.test.updater", "2", func(app string) {
				// A file added after signing breaks the sealed resources.
				if err := os.WriteFile(filepath.Join(app, "Contents", "MacOS", "extra"), []byte("x"), 0o755); err != nil {
					t.Fatal(err)
				}
			})
		}, running, "code signature"},
		{"no app", func(t *testing.T) string { return diskImage(t, t.TempDir()) }, running, "holds no app"},
		{"two apps", func(t *testing.T) string {
			src := t.TempDir()
			fixtureApp(t, src, "dev.nsgo.test.updater", "2")
			if err := os.Rename(filepath.Join(src, "Hello.app"), filepath.Join(src, "Hello Copy.app")); err != nil {
				t.Fatal(err)
			}
			fixtureApp(t, src, "dev.nsgo.test.updater", "2")
			return diskImage(t, src)
		}, running, "more than one app"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pkg := tc.pkg(t)
			staged, err := StageMacUpdate(context.Background(), pkg, bundle, tc.running, "1")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("staged %q, %v; want an error naming %q", staged, err, tc.want)
			}
			if got := staging(t, bundle); len(got) != 0 {
				t.Errorf("a refused update left %v", got)
			}
			if attached(t, pkg) {
				t.Error("the disk image stayed attached")
			}
		})
	}
}

// The update of an app with a Team ID must be signed with that team's certificate: the requirement names the team, and anything but a Team ID is refused rather than written into it.
func TestTeamRequirement(t *testing.T) {
	req, err := teamRequirement("ABCDE12345")
	if err != nil || req != `=anchor apple generic and certificate leaf[subject.OU] = "ABCDE12345"` {
		t.Fatalf("teamRequirement = %q, %v", req, err)
	}
	for _, team := range []string{"", "abcde12345", "ABCDE1234", "ABCDE123456", `ABCD"12345`, "ABCDE 1234"} {
		if _, err := teamRequirement(team); err == nil {
			t.Errorf("teamRequirement(%q) succeeded", team)
		}
	}
}

func TestMacUpdatesMatchesTheTeamOrForAdHocAppsTheBundleID(t *testing.T) {
	team := MacIdentity{TeamID: "ABCDE12345", BundleID: "dev.example.hello", Build: "10"}
	adHoc := MacIdentity{BundleID: "dev.example.hello", Build: "10"}
	for _, tc := range []struct {
		running, next MacIdentity
		ok            bool
	}{
		{team, MacIdentity{TeamID: "ABCDE12345", BundleID: "dev.example.hello", Build: "11"}, true},
		{team, MacIdentity{TeamID: "ZZZZZ99999", BundleID: "dev.example.hello", Build: "11"}, false},
		{team, MacIdentity{BundleID: "dev.example.hello", Build: "11"}, false},
		{team, MacIdentity{TeamID: "ABCDE12345", BundleID: "dev.example.other", Build: "11"}, false},
		{adHoc, MacIdentity{BundleID: "dev.example.hello", Build: "11"}, true},
		{adHoc, MacIdentity{TeamID: "ABCDE12345", BundleID: "dev.example.hello", Build: "11"}, true},
		{adHoc, MacIdentity{BundleID: "dev.example.other", Build: "11"}, false},
		{adHoc, MacIdentity{BundleID: "dev.example.hello", Build: "10"}, false},
		{MacIdentity{}, MacIdentity{Build: "11"}, false},
	} {
		if err := MacUpdates(tc.running, tc.next, tc.running.Build); (err == nil) != tc.ok {
			t.Errorf("%+v over %+v: %v, want ok %v", tc.next, tc.running, err, tc.ok)
		}
	}
}

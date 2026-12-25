//go:build (linux || darwin) && !nsgo_noupdates

package updates

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// fakeManagers puts a shell script for each of scripts, by command name, into a directory of its own and makes that the whole PATH.
func fakeManagers(t *testing.T, scripts map[string]string) string {
	t.Helper()
	bin := t.TempDir()
	for name, script := range scripts {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
	return bin
}

const (
	dpkgOwnsScript    = `if [ "$1" = --search ]; then printf 'hello:amd64: %s\n' "$2"; exit 0; fi`
	dpkgMarkedScript  = dpkgOwnsScript + "\n" + `[ "$1" = --show ] && [ "$2" = '--showformat=${NSGo-Channel}\n' ] && [ "$3" = hello ] && printf 'direct\n'`
	dpkgPlainScript   = dpkgOwnsScript + "\n" + `[ "$1" = --show ] && printf '\n'`
	dpkgUnownedScript = `echo "dpkg-query: no path found matching pattern $2" >&2; exit 1`
	pacmanOwnsScript  = `if [ "$1" = --query ] && [ "$2" = --owns ]; then printf '%s is owned by hello 1.2.0-1\n' "$3"; exit 0; fi`
	pacmanInfoScript  = `[ "$1" = --query ] && [ "$2" = --info ] && [ "$3" = --info ] && [ "$4" = hello ] && printf '%s\n' 'Name            : hello' 'Description     : Hello: an app'`
	pacmanNoneScript  = `echo "error: No package owns $3" >&2; exit 1`
	rpmUnownedScript  = `echo "file $5 is not owned by any package"; exit 1`
)

func TestProbeLinuxOriginAsksThePackageManagers(t *testing.T) {
	const exe = "/opt/hello/hello"
	archMarked := pacmanOwnsScript + "\n" + pacmanInfoScript + ` 'Validated By    : None' 'Extended Data   : pkgtype=pkg' '                  nsgo-channel=direct' ''`
	archRebuilt := pacmanOwnsScript + "\n" + pacmanInfoScript + ` 'Extended Data   : pkgtype=pkg' ''`
	archOld := pacmanOwnsScript + "\n" + pacmanInfoScript + ` 'Validated By    : None' ''`
	for _, tc := range []struct {
		name    string
		scripts map[string]string
		want    driver.UpdateOrigin
	}{
		{"marked deb", map[string]string{"dpkg-query": dpkgMarkedScript, "pacman": pacmanNoneScript},
			driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: "dpkg", Package: "hello", Direct: true, Path: exe}},
		{"repackaged deb", map[string]string{"dpkg-query": dpkgPlainScript},
			driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: "dpkg", Package: "hello", Path: exe}},
		{"deb marked for one architecture of two", map[string]string{"dpkg-query": dpkgOwnsScript + "\n" + `printf 'direct\n\n'`},
			driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: "dpkg", Package: "hello", Path: exe}},
		{"marked Arch package", map[string]string{"dpkg-query": dpkgUnownedScript, "pacman": archMarked},
			driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: "pacman", Package: "hello", Direct: true, Path: exe}},
		{"AUR -bin rebuild", map[string]string{"pacman": archRebuilt},
			driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: "pacman", Package: "hello", Path: exe}},
		{"pacman before 6.1", map[string]string{"pacman": archOld},
			driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: "pacman", Package: "hello", Path: exe}},
		{"rpm", map[string]string{"dpkg-query": dpkgUnownedScript, "rpm": `[ "$1" = --query ] && [ "$2" = --file ] && [ "$5" = /opt/hello/hello ] && echo hello`},
			driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: "rpm", Package: "hello", Path: exe}},
		{"unowned", map[string]string{"dpkg-query": dpkgUnownedScript, "pacman": pacmanNoneScript, "rpm": rpmUnownedScript},
			driver.UpdateOrigin{Kind: driver.UpdateOriginBinary, Path: exe}},
		{"no package manager", nil, driver.UpdateOrigin{Kind: driver.UpdateOriginBinary, Path: exe}},
		{"dpkg fails", map[string]string{"dpkg-query": "exit 2", "pacman": pacmanNoneScript},
			driver.UpdateOrigin{Path: exe}},
		{"dpkg fails with exit 1", map[string]string{"dpkg-query": `echo "dpkg-query: error: broken" >&2; exit 1`, "pacman": pacmanNoneScript},
			driver.UpdateOrigin{Path: exe}},
		{"pacman fails another way", map[string]string{"pacman": `echo "error: could not open database" >&2; exit 1`},
			driver.UpdateOrigin{Path: exe}},
		{"marker unreadable", map[string]string{"dpkg-query": dpkgOwnsScript + "\nexit 2"},
			driver.UpdateOrigin{Manager: "dpkg", Package: "hello", Path: exe}},
		{"a failed manager beside the owner", map[string]string{"dpkg-query": "exit 2", "pacman": archMarked},
			driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: "pacman", Package: "hello", Direct: true, Path: exe}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fakeManagers(t, tc.scripts)
			if got := ProbeLinuxOrigin(context.Background(), exe); got != tc.want {
				t.Fatalf("ProbeLinuxOrigin = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestProbeLinuxOriginRunsOutOfTime(t *testing.T) {
	const exe = "/opt/hello/hello"
	for _, tc := range []struct {
		name, script string
		want         driver.UpdateOrigin
	}{
		{"ownership", "exec sleep 60", driver.UpdateOrigin{Path: exe}},
		// A child that outlives the killed query, as a hung helper would, keeps its output open.
		{"ownership with a child", "sleep 60; :", driver.UpdateOrigin{Path: exe}},
		{"marker", dpkgOwnsScript + "\nexec sleep 60", driver.UpdateOrigin{Manager: "dpkg", Package: "hello", Path: exe}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fakeManagers(t, map[string]string{"dpkg-query": tc.script})
			// Long enough for the ownership query to answer on a loaded machine before the hung one runs out.
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			start := time.Now()
			got := ProbeLinuxOrigin(ctx, exe)
			if got != tc.want {
				t.Fatalf("ProbeLinuxOrigin = %+v, want %+v", got, tc.want)
			}
			if took := time.Since(start); took > 20*time.Second {
				t.Fatalf("a hung query held the probe for %v", took)
			}
		})
	}
}

func TestLinuxOriginOfThePath(t *testing.T) {
	writable := t.TempDir()
	readOnly := filepath.Join(t.TempDir(), "ro")
	if err := os.Mkdir(readOnly, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FLATPAK_ID", "com.example.Hello")
	t.Setenv("SNAP_NAME", "hello")
	for _, tc := range []struct {
		name, exe, appImage, sandbox string
		want                         driver.UpdateOrigin
		known                        bool
	}{
		{"Flatpak", "/app/bin/hello", "", "Flatpak", driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: "Flatpak", Package: "com.example.Hello", Path: "/app/bin/hello"}, true},
		{"Snap", "/snap/hello/12/bin/hello", "", "Snap", driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: "Snap", Package: "hello", Path: "/snap/hello/12/bin/hello"}, true},
		{"writable AppImage", "/tmp/.mount_x/usr/bin/hello", filepath.Join(writable, "Hello.AppImage"), "",
			driver.UpdateOrigin{Kind: driver.UpdateOriginAppImage, Writable: true, Path: filepath.Join(writable, "Hello.AppImage")}, true},
		{"Nix", "/nix/store/0c8x1m-hello-1.0/bin/hello", "", "", driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: "Nix", Package: "hello-1.0", Path: "/nix/store/0c8x1m-hello-1.0/bin/hello"}, true},
		{"Guix", "/gnu/store/4f9x-hello-1.0/bin/hello", "", "", driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: "Guix", Package: "hello-1.0", Path: "/gnu/store/4f9x-hello-1.0/bin/hello"}, true},
		{"Homebrew", "/home/linuxbrew/.linuxbrew/Cellar/hello/1.0/bin/hello", "", "", driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: "Homebrew", Package: "hello", Path: "/home/linuxbrew/.linuxbrew/Cellar/hello/1.0/bin/hello"}, true},
		{"elsewhere", "/usr/bin/hello", "", "", driver.UpdateOrigin{Path: "/usr/bin/hello"}, false},
		{"a Nix profile", "/nix/var/nix/profiles/default/bin/hello", "", "", driver.UpdateOrigin{Path: "/nix/var/nix/profiles/default/bin/hello"}, false},
		{"a Cellar of the user's", "/home/u/Cellar/hello", "", "", driver.UpdateOrigin{Path: "/home/u/Cellar/hello"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, known := linuxOriginOf(tc.exe, tc.appImage, tc.sandbox)
			if got != tc.want || known != tc.known {
				t.Fatalf("linuxOriginOf = %+v, %v; want %+v, %v", got, known, tc.want, tc.known)
			}
		})
	}
	if os.Geteuid() != 0 {
		got, _ := linuxOriginOf("/tmp/.mount_x/usr/bin/hello", filepath.Join(readOnly, "Hello.AppImage"), "")
		if got.Writable {
			t.Error("an AppImage in a read-only directory is writable")
		}
		// Symlinked AppImages check writability on the target's directory, matching ReplaceAppImage.
		roTargetDir := filepath.Join(t.TempDir(), "ro-target")
		if err := os.Mkdir(roTargetDir, 0o755); err != nil {
			t.Fatal(err)
		}
		roTarget := filepath.Join(roTargetDir, "Hello.AppImage")
		if err := os.WriteFile(roTarget, []byte("img"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(roTargetDir, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(roTargetDir, 0o755) })
		linkInWritable := filepath.Join(writable, "link-to-ro.AppImage")
		if err := os.Symlink(roTarget, linkInWritable); err != nil {
			t.Fatal(err)
		}
		if got, _ := linuxOriginOf("/tmp/.mount_x/usr/bin/hello", linkInWritable, ""); got.Writable {
			t.Error("a symlink in a writable directory targeting a read-only AppImage reported writable")
		}

		rwTarget := filepath.Join(writable, "real.AppImage")
		if err := os.WriteFile(rwTarget, []byte("img"), 0o755); err != nil {
			t.Fatal(err)
		}
		roLinkDir := filepath.Join(t.TempDir(), "ro-link")
		if err := os.Mkdir(roLinkDir, 0o755); err != nil {
			t.Fatal(err)
		}
		linkInReadOnly := filepath.Join(roLinkDir, "link-to-rw.AppImage")
		if err := os.Symlink(rwTarget, linkInReadOnly); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(roLinkDir, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(roLinkDir, 0o755) })
		if got, _ := linuxOriginOf("/tmp/.mount_x/usr/bin/hello", linkInReadOnly, ""); !got.Writable {
			t.Error("a symlink in a read-only directory targeting a writable AppImage reported read-only")
		}

		writeOnly := filepath.Join(t.TempDir(), "wo")
		if err := os.Mkdir(writeOnly, 0o200); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(writeOnly, 0o755) })
		if got, _ := linuxOriginOf("/tmp/.mount_x/usr/bin/hello", filepath.Join(writeOnly, "Hello.AppImage"), ""); got.Writable {
			t.Error("a write-only directory without search permission reported writable")
		}
	}
}

func TestResolveLinuxAsksThePolicy(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "hello")
	direct := Config{Channel: "direct", Manifest: "https://example.invalid/nsgo-update.yaml", ManifestKey: "key", Automatic: true}
	choose := func(a driver.UpdateAction) func(driver.UpdateOrigin) driver.UpdateAction {
		return func(driver.UpdateOrigin) driver.UpdateAction { return a }
	}
	for _, tc := range []struct {
		name    string
		scripts map[string]string
		decide  func(driver.UpdateOrigin) driver.UpdateAction
		action  driver.UpdateAction
		managed driver.UpdateManaged
		store   string
		offers  string
	}{
		{"marked deb, default", map[string]string{"dpkg-query": dpkgMarkedScript, "pkexec": ""}, defaultPolicy, driver.UpdateActionPackage, driver.UpdateManagedSelf, "", ".deb"},
		{"repackaged deb, default", map[string]string{"dpkg-query": dpkgPlainScript}, defaultPolicy, driver.UpdateActionNone, driver.UpdateManagedStore, "dpkg", ""},
		{"rpm, default", map[string]string{"rpm": "echo hello"}, defaultPolicy, driver.UpdateActionNone, driver.UpdateManagedStore, "rpm", ""},
		{"unowned, default", nil, defaultPolicy, driver.UpdateActionPage, driver.UpdateManagedPage, "", ""},
		{"unknown, default", map[string]string{"dpkg-query": "exit 2"}, defaultPolicy, driver.UpdateActionNone, driver.UpdateManagedChannel, "", ""},
		{"marked deb without pkexec", map[string]string{"dpkg-query": dpkgMarkedScript}, defaultPolicy, driver.UpdateActionPage, driver.UpdateManagedPage, "", ""},
		{"repackaged deb, the app installs packages", map[string]string{"dpkg-query": dpkgPlainScript, "pkexec": ""}, choose(driver.UpdateActionPackage), driver.UpdateActionPackage, driver.UpdateManagedSelf, "", ".deb"},
		{"AUR rebuild, the app installs packages", map[string]string{"pacman": pacmanOwnsScript + "\n" + pacmanInfoScript, "pkexec": ""}, choose(driver.UpdateActionPackage), driver.UpdateActionPackage, driver.UpdateManagedSelf, "", ".pkg.tar.zst"},
		{"marked deb, the app offers its page", map[string]string{"dpkg-query": dpkgMarkedScript}, choose(driver.UpdateActionPage), driver.UpdateActionPage, driver.UpdateManagedPage, "", ""},
		{"marked deb, the app leaves it to dpkg", map[string]string{"dpkg-query": dpkgMarkedScript}, choose(driver.UpdateActionNone), driver.UpdateActionNone, driver.UpdateManagedStore, "dpkg", ""},
		{"rpm cannot take a package", map[string]string{"rpm": "echo hello", "pkexec": ""}, choose(driver.UpdateActionPackage), driver.UpdateActionPage, driver.UpdateManagedPage, "", ""},
		{"a binary cannot be replaced", nil, choose(driver.UpdateActionReplace), driver.UpdateActionPage, driver.UpdateManagedPage, "", ""},
		{"unowned, the app declines", nil, choose(driver.UpdateActionNone), driver.UpdateActionNone, driver.UpdateManagedChannel, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fakeManagers(t, tc.scripts)
			c := ResolveLinux(direct, exe, "", "", tc.decide)
			state := c.State(false)
			if c.Action != tc.action || state.Managed != tc.managed || state.Store != tc.store {
				t.Fatalf("action %v, state %+v; want %v, %v %q", c.Action, state, tc.action, tc.managed, tc.store)
			}
			if state.Origin != c.Origin || state.Origin.Path != exe {
				t.Fatalf("state reports origin %+v, resolved %+v", state.Origin, c.Origin)
			}
			if want := tc.managed == driver.UpdateManagedSelf || tc.managed == driver.UpdateManagedPage; state.AutomaticChecks != want {
				t.Fatalf("automatic checks %v for %v", state.AutomaticChecks, tc.managed)
			}
			for _, ext := range []string{".deb", ".pkg.tar.zst", ".AppImage"} {
				if got := LinuxOffers(c, "https://example.com/hello-1.2"+ext); got != (ext == tc.offers) {
					t.Errorf("LinuxOffers(%s) = %v", ext, got)
				}
			}
		})
	}
}

// defaultPolicy is core.DefaultUpdaterPolicy, which this package cannot import.
func defaultPolicy(o driver.UpdateOrigin) driver.UpdateAction {
	switch {
	case o.Kind == driver.UpdateOriginAppImage && o.Writable:
		return driver.UpdateActionReplace
	case o.Kind == driver.UpdateOriginAppImage, o.Kind == driver.UpdateOriginBinary:
		return driver.UpdateActionPage
	case o.Kind == driver.UpdateOriginPackage && o.Direct && o.Can(driver.UpdateActionPackage):
		return driver.UpdateActionPackage
	default:
		return driver.UpdateActionNone
	}
}

func TestResolveLinuxProbesOnlyWhatChecks(t *testing.T) {
	probed := filepath.Join(t.TempDir(), "probed")
	fakeManagers(t, map[string]string{"dpkg-query": "touch '" + probed + "'\n" + dpkgMarkedScript})
	asked := false
	decide := func(o driver.UpdateOrigin) driver.UpdateAction { asked = true; return defaultPolicy(o) }
	direct := Config{Channel: "direct", Manifest: "https://example.invalid/nsgo-update.yaml", ManifestKey: "key"}
	for _, tc := range []struct {
		name       string
		c          Config
		exe, store string
		asked      bool
	}{
		{"none channel", Config{Channel: "none"}, "/usr/bin/hello", "", false},
		{"development", Config{Development: true, Manifest: direct.Manifest}, "/usr/bin/hello", "", false},
		{"none channel under Nix", Config{Channel: "none"}, "/nix/store/0c8x1m-hello-1.0/bin/hello", "Nix", false},
		{"Nix", direct, "/nix/store/0c8x1m-hello-1.0/bin/hello", "Nix", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := ResolveLinux(tc.c, tc.exe, "", "", decide)
			if _, err := os.Stat(probed); err == nil {
				t.Fatal("asked dpkg")
			}
			if c.Store != tc.store || c.Checks(false) {
				t.Fatalf("store %q, checks %v", c.Store, c.Checks(false))
			}
			if asked != tc.asked {
				t.Fatalf("asked the policy: %v", asked)
			}
			asked = false
		})
	}
}

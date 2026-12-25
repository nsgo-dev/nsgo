//go:build (linux || darwin) && !nsgo_noupdates

package updates

import (
	"path/filepath"
	"strings"
	"syscall"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// MacBundle is the .app bundle whose executable exe is, with symbolic links resolved, or "" when exe lies in none.
func MacBundle(exe string) string {
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	macos := filepath.Dir(exe)
	contents := filepath.Dir(macos)
	bundle := filepath.Dir(contents)
	if filepath.Base(macos) != "MacOS" || filepath.Base(contents) != "Contents" || filepath.Ext(bundle) != ".app" {
		return ""
	}
	return bundle
}

// nixAppFolders are where nix-darwin, in /Applications, and Home Manager, in the user's, copy a configuration's apps out of the store. Each activation makes the folder match the configuration again, so it undoes an update the app installs there.
var nixAppFolders = []string{"/Applications/Nix Apps/", "/Applications/Home Manager Apps/"}

// MacOrigin is what the path tells about a macOS copy whose executable is exe: that Nix owns it, in its store or a folder its configurations copy apps to, else the app bundle it lies in, and whether the app may replace that bundle, or an executable in no bundle, as a plain Go build runs. The path of a copy outside the store does not tell its Package.
func MacOrigin(exe string) driver.UpdateOrigin {
	bundle := MacBundle(exe)
	if bundle == "" {
		real, err := filepath.EvalSymlinks(exe)
		if err != nil {
			real = exe
		}
		if in, ok := storeOriginOf(real); ok {
			return in
		}
		return driver.UpdateOrigin{Kind: driver.UpdateOriginBinary, Path: exe, Writable: dirWritable(exe)}
	}
	if in, ok := storeOriginOf(bundle); ok {
		return in
	}
	in := driver.UpdateOrigin{Kind: driver.UpdateOriginBundle, Path: bundle, Writable: bundleWritable(bundle)}
	for _, folder := range nixAppFolders {
		if strings.Contains(bundle, folder) {
			in.Kind, in.Manager = driver.UpdateOriginPackage, "Nix"
		}
	}
	return in
}

// bundleWritable reports whether this process may swap bundle for another in its folder and remove it afterwards: the folder and the bundle are writable, which a read-only volume, such as the disk image the app came on, and Gatekeeper's App Translocation, which runs a quarantined app from a read-only mount, are not.
func bundleWritable(bundle string) bool {
	if strings.Contains(bundle, "/AppTranslocation/") {
		return false
	}
	const wxOK = 3 // W_OK | X_OK
	return syscall.Access(filepath.Dir(bundle), wxOK) == nil && syscall.Access(bundle, wxOK) == nil
}

// ResolveMac finds out, once as the app starts, where the running macOS copy whose executable is exe came from (MacOrigin), and for a build that reads the release manifest and checks for updates asks decide, the app's update policy, how it updates, as ResolveLinux does: replacing the bundle in place, which the copy can only where it may (driver.UpdateOrigin.Can), offering the release's page, or nothing. Any other build reports the origin alone, and names Nix as Store.
func ResolveMac(c Config, exe string, decide func(driver.UpdateOrigin) driver.UpdateAction) Config {
	in := MacOrigin(exe)
	if !c.ReadsManifest() || !c.Checks(false) {
		c.Origin = in
		if in.Kind == driver.UpdateOriginPackage {
			c.Store = in.Manager
		}
		return c
	}
	return c.Decide(in, decide)
}

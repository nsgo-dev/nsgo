//go:build darwin && !ios && !nsgo_noupdates

package updates

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// MacIdentity is who signed a macOS app bundle and what it is: its Team ID, "" for an ad hoc signature, its bundle ID and its build, CFBundleVersion.
type MacIdentity struct {
	TeamID, BundleID, Build string
}

// MacIdentityOf reads bundle's Team ID from its code signature, without verifying it, and its bundle ID and build from its Info.plist. The running app's is read so, as a bundle a user changed since still names who signed it.
func MacIdentityOf(ctx context.Context, bundle string) (MacIdentity, error) {
	var id MacIdentity
	out, err := exec.CommandContext(ctx, "/usr/bin/codesign", "--display", "--verbose=2", bundle).CombinedOutput()
	if err != nil {
		return id, fmt.Errorf("updates: reading %s's signature: %w: %s", filepath.Base(bundle), err, strings.TrimSpace(string(out)))
	}
	for line := range strings.SplitSeq(string(out), "\n") {
		if team, ok := strings.CutPrefix(strings.TrimSpace(line), "TeamIdentifier="); ok && team != "not set" {
			id.TeamID = team
		}
	}
	plist := filepath.Join(bundle, "Contents", "Info.plist")
	if id.BundleID, err = plistString(ctx, plist, "CFBundleIdentifier"); err != nil {
		return id, err
	}
	if id.Build, err = plistString(ctx, plist, "CFBundleVersion"); err != nil {
		return id, err
	}
	return id, nil
}

// plistString is key's string in the property list at path, which plutil reads in any of its formats.
func plistString(ctx context.Context, path, key string) (string, error) {
	out, err := exec.CommandContext(ctx, "/usr/bin/plutil", "-extract", key, "raw", "-o", "-", path).Output()
	if err != nil {
		return "", fmt.Errorf("updates: %s has no %s", path, key)
	}
	return strings.TrimSpace(string(out)), nil
}

// MacUpdates reports whether next, the identity of a bundle that verified, may replace the running app's: the same bundle ID, and the same Team ID unless the running app is signed ad hoc, which has none and so is matched by its bundle ID alone, and a build newer than current.
func MacUpdates(running, next MacIdentity, current string) error {
	switch {
	case running.BundleID == "" || next.BundleID != running.BundleID:
		return fmt.Errorf("updates: the update's bundle ID %q is not the app's %q", next.BundleID, running.BundleID)
	case running.TeamID != "" && next.TeamID != running.TeamID:
		return fmt.Errorf("updates: the update is signed by team %q, not the app's %q", next.TeamID, running.TeamID)
	case !Newer(next.Build, current):
		return fmt.Errorf("updates: the update's build %q is not newer than %q", next.Build, current)
	}
	return nil
}

// teamRequirement is the code requirement that an update signed by team, the running app's Team ID, must meet: a certificate Apple issued to that team. The Team ID codesign --display shows is a field of the code directory that nothing checks against a certificate, which an ad hoc signature can name freely, so the update's signature is verified against the team's certificate instead, as Sparkle verifies it against the old app's designated requirement.
func teamRequirement(team string) (string, error) {
	if len(team) != 10 || strings.ContainsFunc(team, func(r rune) bool { return (r < 'A' || r > 'Z') && (r < '0' || r > '9') }) {
		return "", fmt.Errorf("updates: %q is not a Team ID", team)
	}
	return `=anchor apple generic and certificate leaf[subject.OU] = "` + team + `"`, nil
}

// stagingPrefix begins the hidden folder beside a bundle that StageMacUpdate stages its replacement in: .<bundle>.nsgo-update-.
func stagingPrefix(bundle string) string { return "." + filepath.Base(bundle) + ".nsgo-update-" }

// StageMacUpdate makes the app in pkg, a disk image (.dmg) or a zip of the app (.zip) whose SHA-256 the release manifest pinned, ready to replace bundle, the running app's: it attaches the image read-only, out of Finder's sight, at a mount point of its own, or extracts the zip, copies the app with ditto into a hidden folder beside bundle, on its volume, so that the bundles can later be swapped atomically (SwapMacBundles), detaches the image, and removes the quarantine attribute from the copy, as Sparkle does, so Gatekeeper's App Translocation does not run it from a read-only mount. The copy's code signature must verify, deeply and strictly, and it must be the running app's newer build from the same team (MacUpdates). It returns the staged bundle; anything it staged before an error is removed, as are copies an earlier update staged and never applied.
func StageMacUpdate(ctx context.Context, pkg, bundle string, running MacIdentity, current string) (staged string, err error) {
	dir := filepath.Dir(bundle)
	removeStaleStaging(dir, bundle)
	stage, err := os.MkdirTemp(dir, stagingPrefix(bundle))
	if err != nil {
		return "", fmt.Errorf("updates: staging beside %s: %w", bundle, err)
	}
	defer func() {
		if err != nil {
			os.RemoveAll(stage)
		}
	}()
	staged = filepath.Join(stage, filepath.Base(bundle))
	removeQuarantine(pkg)
	switch strings.ToLower(filepath.Ext(pkg)) {
	case ".dmg":
		err = copyFromImage(ctx, pkg, staged)
	case ".zip":
		err = copyFromZip(ctx, pkg, stage, staged)
	default:
		err = fmt.Errorf("updates: %s is neither a disk image nor a zip", filepath.Base(pkg))
	}
	if err != nil {
		return "", err
	}
	if err := removeQuarantineAll(staged); err != nil {
		return "", err
	}
	args := []string{"--verify", "--deep", "--strict"}
	if running.TeamID != "" {
		req, err := teamRequirement(running.TeamID)
		if err != nil {
			return "", err
		}
		args = append(args, "--test-requirement", req)
	}
	if out, err := exec.CommandContext(ctx, "/usr/bin/codesign", append(args, staged)...).CombinedOutput(); err != nil {
		// codesign exits with 3 when the code is valid but does not meet the requirement.
		if exit := (*exec.ExitError)(nil); running.TeamID != "" && errors.As(err, &exit) && exit.ExitCode() == 3 {
			return "", fmt.Errorf("updates: the update is not signed by team %q: %s", running.TeamID, strings.TrimSpace(string(out)))
		}
		return "", fmt.Errorf("updates: the update's code signature: %w: %s", err, strings.TrimSpace(string(out)))
	}
	next, err := MacIdentityOf(ctx, staged)
	if err != nil {
		return "", err
	}
	if err := MacUpdates(running, next, current); err != nil {
		return "", err
	}
	return staged, nil
}

// copyFromImage attaches the disk image at pkg read-only at a private mount point, without showing it in Finder or opening it, copies the one app at its top to dst and detaches it.
func copyFromImage(ctx context.Context, pkg, dst string) (err error) {
	mnt, err := os.MkdirTemp("", "nsgo-update-mount-")
	if err != nil {
		return err
	}
	defer os.Remove(mnt)
	// The manifest's SHA-256 verified the image, so hdiutil's own checksum pass is skipped.
	out, err := exec.CommandContext(ctx, "/usr/bin/hdiutil", "attach", "-nobrowse", "-readonly", "-noautoopen", "-noverify", "-mountpoint", mnt, pkg).CombinedOutput()
	if err != nil {
		return fmt.Errorf("updates: attaching the disk image: %w: %s", err, strings.TrimSpace(string(out)))
	}
	device := ""
	for line := range strings.SplitSeq(string(out), "\n") {
		if f := strings.Fields(line); len(f) > 0 && strings.HasPrefix(f[0], "/dev/disk") {
			device = f[0]
			break
		}
	}
	defer func() {
		target := device
		if target == "" {
			target = mnt
		}
		// A detach runs on its own context, so a cancelled update still leaves no image attached.
		if exec.Command("/usr/bin/hdiutil", "detach", "-quiet", target).Run() != nil {
			if derr := exec.Command("/usr/bin/hdiutil", "detach", "-quiet", "-force", target).Run(); derr != nil && err == nil {
				err = fmt.Errorf("updates: detaching the disk image: %w", derr)
			}
		}
	}()
	app, err := theApp(mnt)
	if err != nil {
		return err
	}
	return ditto(ctx, app, dst)
}

// copyFromZip extracts the zip at pkg, made with ditto -c -k --keepParent, into stage and moves the one app at its top to dst.
func copyFromZip(ctx context.Context, pkg, stage, dst string) error {
	x := filepath.Join(stage, "x")
	if out, err := exec.CommandContext(ctx, "/usr/bin/ditto", "-x", "-k", "--noqtn", pkg, x).CombinedOutput(); err != nil {
		return fmt.Errorf("updates: extracting the zip: %w: %s", err, strings.TrimSpace(string(out)))
	}
	defer os.RemoveAll(x)
	app, err := theApp(x)
	if err != nil {
		return err
	}
	return os.Rename(app, dst)
}

// ditto copies the bundle src to dst as ditto does, keeping its signature, symbolic links and attributes but not quarantine.
func ditto(ctx context.Context, src, dst string) error {
	if out, err := exec.CommandContext(ctx, "/usr/bin/ditto", "--noqtn", src, dst).CombinedOutput(); err != nil {
		return fmt.Errorf("updates: copying the update: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// theApp is the one .app folder at dir's top, which a release's disk image or zip holds beside, at most, a link to /Applications and its background.
func theApp(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	app := ""
	for _, e := range entries {
		if !e.IsDir() || filepath.Ext(e.Name()) != ".app" {
			continue
		}
		if app != "" {
			return "", errors.New("updates: the update holds more than one app")
		}
		app = filepath.Join(dir, e.Name())
	}
	if app == "" {
		return "", errors.New("updates: the update holds no app")
	}
	return app, nil
}

// quarantine is the extended attribute macOS marks downloaded files with, which Gatekeeper reads as the app opens.
const quarantine = "com.apple.quarantine"

func removeQuarantine(path string) error {
	if err := unix.Lremovexattr(path, quarantine); err != nil && !errors.Is(err, unix.ENOATTR) {
		return fmt.Errorf("updates: removing quarantine from %s: %w", path, err)
	}
	return nil
}

// removeQuarantineAll removes the quarantine attribute from root and everything in it.
func removeQuarantineAll(root string) error {
	return filepath.WalkDir(root, func(path string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		return removeQuarantine(path)
	})
}

// removeStaleStaging removes what an update staged beside bundle and never applied, as when the app was killed before quitting.
func removeStaleStaging(dir, bundle string) {
	matches, _ := filepath.Glob(filepath.Join(dir, globEscape(stagingPrefix(bundle))+"*"))
	for _, m := range matches {
		os.RemoveAll(m)
	}
}

// globEscape escapes what filepath.Match reads as a pattern in name.
func globEscape(name string) string {
	return strings.NewReplacer(`\`, `\\`, `*`, `\*`, `?`, `\?`, `[`, `\[`).Replace(name)
}

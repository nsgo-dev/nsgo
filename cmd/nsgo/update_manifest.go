package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/internal/updatemanifest"
)

// On the direct channel, nsgo build also writes nsgo-update.yaml into the
// releases directory: one manifest of the release listing every target's
// update packages by a path relative to it, with their sizes and SHA-256,
// signed as a whole with NSGO_UPDATES_KEY's keys. NSGo's own updater is to
// read it in place of the appcasts, which the build writes beside it
// unchanged for the apps already released. nsgo sign updates writes and
// signs one for packages nsgo build did not make.

// updateManifestPath is the release's update manifest.
func (p *project) updateManifestPath() string {
	return filepath.Join(p.releaseDir(), updatemanifest.FileName)
}

// releaseNotesText is -release-notes' Markdown as the manifest carries it:
// with line feeds, and no blank lines or spaces at its end.
func releaseNotesText(data []byte) string {
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	return strings.TrimRight(text, " \t\r\n")
}

// manifestSystems are the systems whose targets a manifest lists.
var manifestSystems = []string{"macos", "windows", "linux", "android"}

// packageKind is how a package of system installs, by its file's name: a
// Windows .exe is a setup, as nsgo build's installers are, unless the
// command line says it is a portable executable.
func packageKind(system, name string) (updatemanifest.Kind, bool) {
	name = strings.ToLower(name)
	for _, k := range []struct {
		suffix string
		kind   updatemanifest.Kind
	}{
		{".dmg", updatemanifest.DMG}, {".zip", updatemanifest.Zip}, {".exe", updatemanifest.Setup},
		{".deb", updatemanifest.Deb}, {".pkg.tar.gz", updatemanifest.Pacman}, {".pkg.tar.zst", updatemanifest.Pacman}, {".pkg.tar.xz", updatemanifest.Pacman},
		{".appimage", updatemanifest.AppImage}, {".apk", updatemanifest.APK},
	} {
		if strings.HasSuffix(name, k.suffix) && k.kind.System() == system {
			return k.kind, true
		}
	}
	return "", false
}

// manifestPackage describes the package at path, which the manifest names by ref.
func manifestPackage(path, ref string, kind updatemanifest.Kind) (updatemanifest.Package, error) {
	f, err := os.Open(path)
	if err != nil {
		return updatemanifest.Package{}, err
	}
	defer f.Close()
	sum := sha256.New()
	n, err := io.Copy(sum, f)
	if err != nil {
		return updatemanifest.Package{}, err
	}
	if n == 0 {
		return updatemanifest.Package{}, fmt.Errorf("%s is empty", path)
	}
	return updatemanifest.Package{URL: ref, Size: n, SHA256: hex.EncodeToString(sum.Sum(nil)), Kind: kind}, nil
}

// relativeRef is the manifest's reference to the file at path, a path
// relative to dir, the manifest's directory, which must hold it.
func relativeRef(dir, path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(dir, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("%s is not in %s, the manifest's directory: move the packages beside it", path, dir)
	}
	segments := strings.Split(filepath.ToSlash(rel), "/")
	for i, s := range segments {
		segments[i] = url.PathEscape(s)
	}
	return strings.Join(segments, "/"), nil
}

// localPackage is the file a manifest in dir names by ref, "" for an https URL.
func localPackage(dir, ref string) (string, error) {
	if strings.HasPrefix(ref, "https:") {
		return "", nil
	}
	u, err := url.Parse(ref)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, filepath.FromSlash(u.Path)), nil
}

// checkPackages checks that each package a manifest in dir lists by a
// relative path is there, with the size and SHA-256 it lists.
func checkPackages(dir string, m *updatemanifest.Manifest) error {
	for _, target := range slices.Sorted(maps.Keys(m.Targets)) {
		for _, pkg := range m.Targets[target] {
			path, err := localPackage(dir, pkg.URL)
			if err != nil || path == "" {
				continue
			}
			got, err := manifestPackage(path, pkg.URL, pkg.Kind)
			if err != nil {
				return fmt.Errorf("%s: %w", target, err)
			}
			if got.Size != pkg.Size || got.SHA256 != pkg.SHA256 {
				return fmt.Errorf("%s: %s: size or SHA-256 differs from %s", target, pkg.URL, updatemanifest.FileName)
			}
		}
	}
	return nil
}

// readManifest reads the manifest at path; nil if there is none.
func readManifest(path string) (*updatemanifest.File, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	f, err := updatemanifest.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return f, nil
}

// releasePackages lists the update packages of target in the releases
// directory, in the appcasts' order.
func (p *project) releasePackages(target string) ([]updatemanifest.Package, error) {
	system, _, _ := strings.Cut(target, "_")
	var pkgs []updatemanifest.Package
	for _, name := range p.updateInstallers(target) {
		kind, ok := packageKind(system, name)
		if !ok {
			continue
		}
		pkg, err := manifestPackage(filepath.Join(p.releaseDir(), name), url.PathEscape(name), kind)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		pkgs = append(pkgs, pkg)
	}
	return pkgs, nil
}

// releaseManifest is the manifest of this release with no targets yet.
func (p *project) releaseManifest() (updatemanifest.Manifest, error) {
	name, err := p.displayName()
	if err != nil {
		return updatemanifest.Manifest{}, err
	}
	return updatemanifest.Manifest{
		Name: name, Version: p.Version, Build: p.BundleVersion(), Published: time.Now().UTC().Truncate(time.Second),
		Page: p.releasePage(), Channel: p.releaseChannel, PhasedRollout: p.phasedRollout.Truncate(time.Second), Notes: p.updatesNotesText,
		Targets: map[string][]updatemanifest.Package{},
	}, nil
}

// sameRelease reports whether f lists this release's packages, so that
// targets other machines built into it stay.
func (p *project) sameRelease(f *updatemanifest.File) bool {
	return f != nil && f.Version == p.Version && f.Build == p.BundleVersion() && f.Channel == p.releaseChannel
}

// pruneUpdateManifest drops the targets about to be built from the release's
// manifest, before their packages are replaced, so that a build that fails
// leaves none listed with another package's digest. What is left is
// unsigned until writeUpdateManifest signs it again.
func (p *project) pruneUpdateManifest(built []string) error {
	if p.buildEmbed || !p.updates() {
		return nil
	}
	path := p.updateManifestPath()
	f, err := readManifest(path)
	if f == nil && err == nil {
		return nil
	}
	if err == nil && p.sameRelease(f) {
		for _, target := range built {
			delete(f.Targets, target)
		}
		if len(f.Targets) > 0 {
			body, err := f.Marshal()
			if err != nil {
				return err
			}
			return writeFile(path, body)
		}
	}
	for _, name := range []string{path, path + ".sha256"} {
		if err := os.Remove(name); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

// writeUpdateManifest writes the release's manifest: the built targets'
// packages, and those of the targets other builds of this release left in
// the releases directory, signed with NSGO_UPDATES_KEY's keys.
func (p *project) writeUpdateManifest(built []string) error {
	if p.buildEmbed || !p.updates() {
		return nil
	}
	m, err := p.releaseManifest()
	if err != nil {
		return err
	}
	for _, target := range built {
		system, _, _ := strings.Cut(target, "_")
		if !slices.Contains(manifestSystems, system) || !feedTarget(target) {
			continue
		}
		pkgs, err := p.releasePackages(target)
		if err != nil {
			return err
		}
		if len(pkgs) > 0 {
			m.Targets[target] = pkgs
		}
	}
	path := p.updateManifestPath()
	old, err := readManifest(path)
	if err != nil {
		warn("%v: writing a new one", err)
	}
	if p.sameRelease(old) {
		for target, pkgs := range old.Targets {
			if _, ok := m.Targets[target]; ok || slices.Contains(built, target) {
				continue
			}
			kept := &updatemanifest.Manifest{Targets: map[string][]updatemanifest.Package{target: pkgs}}
			if err := checkPackages(p.releaseDir(), kept); err != nil {
				warn("%s leaves out %v", updatemanifest.FileName, err)
				continue
			}
			m.Targets[target] = pkgs
		}
	}
	if len(m.Targets) == 0 {
		return nil
	}
	body, err := m.Marshal()
	if err != nil {
		return err
	}
	keys, _, err := p.updatesSecretKeys()
	if err != nil {
		return err
	}
	data, err := updatemanifest.Sign(body, nil, keys...)
	if err != nil {
		return err
	}
	if len(keys) == 0 {
		warn("%s is unsigned: sign it with nsgo sign updates -o %s and updates.key's secret key in NSGO_UPDATES_KEY", updatemanifest.FileName, rel(path))
	}
	if err := writeFile(path, data); err != nil {
		return err
	}
	if err := p.releaseAssets(path); err != nil {
		return err
	}
	detail("→ %s (%s)", rel(path), strings.Join(slices.Sorted(maps.Keys(m.Targets)), ", "))
	return nil
}

// packageArg is a TARGET[:KIND]=PACKAGE argument of nsgo sign updates.
var packageArg = regexp.MustCompile(`^([a-z0-9]+)_([a-z0-9]+)(?::([a-z0-9]+))?=(.+)$`)

// signUpdates is nsgo sign updates: it writes and signs the update manifest
// of packages built anywhere, merging other manifests into it.
func signUpdates(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("sign updates", flag.ContinueOnError)
	out := fs.String("o", updatemanifest.FileName, "the manifest `file` to write, beside the packages it lists; one already there is the base the arguments change")
	name := fs.String("name", "", "the app's `name` as users see it")
	version := fs.String("version", "", "the release's `version`, as users see it")
	build := fs.String("build-number", "", "the release's build `number`, which orders releases (default: the version)")
	page := fs.String("page", "", "the release's page, an https `URL`")
	channel := fs.String("release-channel", "", "the release `channel`, such as beta, the release is offered on (default: the default stream)")
	rollout := fs.Duration("phased-rollout", 0, "roll out in seven groups one `interval` apart, such as 24h, for automatic checks (0 for everyone at once)")
	notes := fs.String("release-notes", "", "a Markdown `file` of the release's notes")
	published := fs.String("published", "", "when the release was made, an RFC 3339 `time` (default: the base manifest's, else now)")
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "usage: nsgo sign updates [flags] [TARGET[:KIND]=PACKAGE | MANIFEST ...]\n\nWrites and signs the update manifest of a release with NSGO_UPDATES_KEY's secret keys, separated by spaces.\nTARGET=PACKAGE lists a package of the target, such as linux_x64=app.deb; KIND is one of dmg, zip, setup, exe, deb, pacman, appimage or apk (default: by the file's name, a .exe being a setup).\nMANIFEST merges the targets of another manifest.\n\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })

	keys, err := envUpdatesKeys()
	if err != nil {
		return err
	}
	if len(keys) == 0 {
		return errors.New("sign updates: set NSGO_UPDATES_KEY to the secret keys that sign the manifest, separated by spaces")
	}
	path, err := filepath.Abs(*out)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	base, err := readManifest(path)
	if err != nil {
		return err
	}
	var m updatemanifest.Manifest
	if base != nil {
		m = base.Manifest
		m.Targets = maps.Clone(m.Targets)
	}
	if m.Targets == nil {
		m.Targets = map[string][]updatemanifest.Package{}
	}
	listed := map[string]bool{}
	for _, arg := range fs.Args() {
		match := packageArg.FindStringSubmatch(arg)
		if match == nil {
			if err := mergeManifest(&m, dir, arg, base == nil); err != nil {
				return err
			}
			continue
		}
		system, target, kind, file := match[1], match[1]+"_"+match[2], updatemanifest.Kind(match[3]), match[4]
		if !slices.Contains(manifestSystems, system) {
			return fmt.Errorf("%s: a manifest lists macos, windows, linux and android targets", arg)
		}
		if kind == "" {
			var ok bool
			if kind, ok = packageKind(system, file); !ok {
				return fmt.Errorf("%s: give the package's kind, as %s:KIND=%s", arg, target, file)
			}
		} else if kind.System() != system {
			return fmt.Errorf("%s: a %s package does not install on %s", arg, kind, system)
		}
		ref, err := relativeRef(dir, file)
		if err != nil {
			return err
		}
		pkg, err := manifestPackage(file, ref, kind)
		if err != nil {
			return err
		}
		if !listed[target] {
			listed[target] = true
			m.Targets[target] = nil
		}
		m.Targets[target] = append(m.Targets[target], pkg)
	}

	if set["name"] {
		m.Name = *name
	}
	if set["version"] {
		m.Version = *version
	}
	if set["build-number"] {
		m.Build = *build
	} else if m.Build == "" {
		m.Build = m.Version
	}
	if set["page"] {
		m.Page = *page
	}
	if set["release-channel"] {
		m.Channel = *channel
	}
	if set["phased-rollout"] {
		if *rollout < 0 || (*rollout > 0 && *rollout < time.Second) {
			return fmt.Errorf("-phased-rollout %v: give an interval of at least a second, such as 24h", *rollout)
		}
		m.PhasedRollout = rollout.Truncate(time.Second)
	}
	if set["release-notes"] {
		data, err := os.ReadFile(*notes)
		if err != nil {
			return fmt.Errorf("-release-notes: %w", err)
		}
		m.Notes = releaseNotesText(data)
	}
	if set["published"] {
		if m.Published, err = time.Parse(time.RFC3339, *published); err != nil {
			return fmt.Errorf("-published %q: give an RFC 3339 time, such as 2026-12-15T10:00:00Z", *published)
		}
	} else if m.Published.IsZero() {
		m.Published = time.Now().UTC().Truncate(time.Second)
	}
	if m.Version == "" {
		return errors.New("sign updates: give the release's -version")
	}
	if len(m.Targets) == 0 {
		return errors.New("sign updates: list the release's packages as TARGET=PACKAGE, such as linux_x64=app.deb")
	}
	if err := checkPackages(dir, &m); err != nil {
		return err
	}
	body, err := m.Marshal()
	if err != nil {
		return err
	}
	// Signatures of the same bytes by keys this does not hold stay.
	var have []updatemanifest.Signature
	if base != nil && string(base.Signed) == string(body) {
		have = base.Signatures
	}
	data, err := updatemanifest.Sign(body, have, keys...)
	if err != nil {
		return err
	}
	if err := writeFile(path, data); err != nil {
		return err
	}
	var by []string
	for _, key := range keys {
		by = append(by, fmt.Sprintf("%s (%s)", key.Public().ID(), key.Public().Algorithm()))
	}
	_, err = fmt.Fprintf(stdout, "Signed %s %s (build %s) for %s with %s\n", *out, m.Version, m.Build, strings.Join(slices.Sorted(maps.Keys(m.Targets)), ", "), strings.Join(by, ", "))
	return err
}

// mergeManifest merges the targets of the manifest at path into m, whose
// release it must be; first, it gives m its release.
func mergeManifest(m *updatemanifest.Manifest, dir, path string, first bool) error {
	f, err := readManifest(path)
	if err != nil {
		return err
	}
	if f == nil {
		return fmt.Errorf("%s: no such manifest; list a package as TARGET=PACKAGE", path)
	}
	if first && m.Version == "" {
		targets := m.Targets
		*m = f.Manifest
		m.Targets = targets
	} else if f.Version != m.Version || f.Build != m.Build || f.Channel != m.Channel {
		return fmt.Errorf("%s is the manifest of %s (build %s), not %s (build %s)", path, f.Version, f.Build, m.Version, m.Build)
	}
	from, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return err
	}
	for target, pkgs := range f.Targets {
		var moved []updatemanifest.Package
		for _, pkg := range pkgs {
			file, err := localPackage(from, pkg.URL)
			if err != nil {
				return err
			}
			if file != "" {
				if pkg.URL, err = relativeRef(dir, file); err != nil {
					return err
				}
			}
			moved = append(moved, pkg)
		}
		m.Targets[target] = moved
	}
	return nil
}

package main

import (
	"bytes"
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
	"github.com/nsgo-dev/nsgo/internal/updatepatch"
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

// inlineNotes is the longest notes, in bytes, a manifest carries itself;
// longer ones go into a file beside it, which it pins by size and SHA-256,
// so a feed keeping many releases' notes in many languages stays small and
// apps read only the language they show.
const inlineNotes = 4 << 10

// readReleaseNotes reads -release-notes' arguments, each a Markdown FILE of
// the release's default notes or LANG=FILE of its notes in LANG, a BCP 47
// tag, into the notes by language, "" the default.
func readReleaseNotes(args []string) (map[string]string, error) {
	if len(args) == 0 {
		return nil, nil
	}
	notes := map[string]string{}
	for _, arg := range args {
		lang, path := splitNotesArg(arg)
		if _, ok := notes[lang]; ok {
			if lang == "" {
				return nil, fmt.Errorf("-release-notes %s: the default notes are given twice; give other languages as LANG=FILE, such as zh-Hans=notes.zh-Hans.md", arg)
			}
			return nil, fmt.Errorf("-release-notes %s: the notes in %s are given twice", arg, lang)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("-release-notes: %w", err)
		}
		text := releaseNotesText(data)
		if len(text) > updatemanifest.MaxNotes {
			return nil, fmt.Errorf("-release-notes %s: %d bytes, more than the %d an update prompt reads; link the rest from the release's page", arg, len(text), updatemanifest.MaxNotes)
		}
		if text != "" {
			notes[lang] = text
		}
	}
	if _, ok := notes[""]; !ok && len(notes) > 0 {
		return nil, errors.New("-release-notes: give the default notes as -release-notes FILE, which languages without their own show")
	}
	return notes, nil
}

// splitNotesArg splits a -release-notes argument into its language, "" for
// the default notes, and its file.
func splitNotesArg(arg string) (lang, path string) {
	if lang, path, ok := strings.Cut(arg, "="); ok && updatemanifest.ValidLanguage(lang) {
		return lang, path
	}
	return "", arg
}

// manifestNotes are notes, by language, as a manifest in dir lists them for
// release version: each up to inlineNotes in the manifest itself, a longer
// one in nsgo-update-notes-VERSION[.LANG].md beside it, which it writes and
// returns among files.
func manifestNotes(dir, version string, texts map[string]string) (notes map[string]updatemanifest.Notes, files []string, err error) {
	if len(texts) == 0 {
		return nil, nil, nil
	}
	notes = map[string]updatemanifest.Notes{}
	for _, lang := range slices.Sorted(maps.Keys(texts)) {
		text := texts[lang]
		if len(text) <= inlineNotes {
			notes[lang] = updatemanifest.Notes{Text: text}
			continue
		}
		name := "nsgo-update-notes-" + fileSafe(version)
		if lang != "" {
			name += "." + lang
		}
		name += ".md"
		path := filepath.Join(dir, name)
		if err := writeFile(path, []byte(text+"\n")); err != nil {
			return nil, nil, err
		}
		file, err := notesFile(path, url.PathEscape(name))
		if err != nil {
			return nil, nil, err
		}
		notes[lang] = updatemanifest.Notes{File: file}
		files = append(files, path)
	}
	return notes, files, nil
}

// fileSafe is s with each character a file's name may not hold, or that a
// release's assets rename, made a hyphen.
func fileSafe(s string) string {
	return strings.Map(func(r rune) rune {
		if 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9' || r == '.' || r == '_' || r == '-' || r == '+' {
			return r
		}
		return '-'
	}, s)
}

// notesFile describes the notes file at path, which the manifest names by ref.
func notesFile(path, ref string) (updatemanifest.NotesFile, error) {
	pkg, err := manifestPackage(path, ref, "")
	if err != nil {
		return updatemanifest.NotesFile{}, err
	}
	return updatemanifest.NotesFile{URL: pkg.URL, Size: pkg.Size, SHA256: pkg.SHA256}, nil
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

// localPackage is the file a manifest in dir names by ref, "" for an https URL or an origin-absolute path.
func localPackage(dir, ref string) (string, error) {
	if strings.HasPrefix(ref, "https:") || strings.HasPrefix(ref, "/") {
		return "", nil
	}
	u, err := url.Parse(ref)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, filepath.FromSlash(u.Path)), nil
}

// checkPackages checks that each package of r a manifest in dir lists by
// a relative path is there, with the size and SHA-256 it lists.
func checkPackages(dir string, r *updatemanifest.Release) error {
	for _, target := range slices.Sorted(maps.Keys(r.Targets)) {
		for _, pkg := range r.Targets[target] {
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
		for _, pkg := range r.Targets[target] {
			for _, p := range pkg.Patches {
				path, err := localPackage(dir, p.URL)
				if err != nil || path == "" {
					continue
				}
				got, err := manifestPackage(path, p.URL, "")
				if err != nil {
					return fmt.Errorf("%s: %w", target, err)
				}
				if got.Size != p.Size || got.SHA256 != p.SHA256 {
					return fmt.Errorf("%s: %s: size or SHA-256 differs from %s", target, p.URL, updatemanifest.FileName)
				}
			}
		}
	}
	for _, lang := range slices.Sorted(maps.Keys(r.Notes)) {
		f := r.Notes[lang].File
		if f.URL == "" {
			continue
		}
		path, err := localPackage(dir, f.URL)
		if err != nil || path == "" {
			continue
		}
		got, err := notesFile(path, f.URL)
		if err != nil {
			return fmt.Errorf("notes: %w", err)
		}
		if got != f {
			return fmt.Errorf("notes: %s: size or SHA-256 differs from %s", f.URL, updatemanifest.FileName)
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
// directory, in the appcasts' order, then a Windows target's portable executable.
func (p *project) releasePackages(target string) ([]updatemanifest.Package, error) {
	system, arch, _ := strings.Cut(target, "_")
	var pkgs []updatemanifest.Package
	for _, name := range p.updateInstallers(target) {
		kind, ok := packageKind(system, name)
		if !ok {
			continue
		}
		if system == "windows" && name == windowsPortableName(p, arch) {
			kind = updatemanifest.Exe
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
	return updatemanifest.Manifest{Name: name, App: p.ID, Releases: []updatemanifest.Release{{
		Version: p.Version, Build: p.BundleVersion(), Published: time.Now().UTC().Truncate(time.Second),
		Page: p.releasePage(), Channel: p.releaseChannel, PhasedRollout: p.phasedRollout.Truncate(time.Second),
		Targets: map[string][]updatemanifest.Package{},
	}}}, nil
}

// isRelease reports whether r is this release.
func (p *project) isRelease(r *updatemanifest.Release) bool {
	return r.Version == p.Version && r.Build == p.BundleVersion() && r.Channel == p.releaseChannel
}

// sameRelease is the release f lists when it is this release alone, so
// that targets other machines built into it stay; nil for another release,
// or a feed of several.
func (p *project) sameRelease(f *updatemanifest.File) *updatemanifest.Release {
	if f == nil || len(f.Releases) != 1 || !p.isRelease(&f.Releases[0]) {
		return nil
	}
	return &f.Releases[0]
}

// onlyRelease is the release of a manifest of one release, which nsgo sign
// updates writes; a feed of several is nsgo sign feed's.
func onlyRelease(path string, f *updatemanifest.File) (*updatemanifest.Release, error) {
	if len(f.Releases) != 1 {
		return nil, fmt.Errorf("%s lists %d releases: merge it into a feed with nsgo sign feed", path, len(f.Releases))
	}
	return &f.Releases[0], nil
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
	if r := p.sameRelease(f); err == nil && r != nil {
		for _, target := range built {
			delete(r.Targets, target)
		}
		if len(r.Targets) > 0 {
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
	r := &m.Releases[0]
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
			r.Targets[target] = pkgs
		}
	}
	path := p.updateManifestPath()
	old, err := readManifest(path)
	if err != nil {
		warn("%v: writing a new one", err)
	}
	if same := p.sameRelease(old); same != nil {
		for target, pkgs := range same.Targets {
			if _, ok := r.Targets[target]; ok || slices.Contains(built, target) {
				continue
			}
			kept := &updatemanifest.Release{Targets: map[string][]updatemanifest.Package{target: pkgs}}
			if err := checkPackages(p.releaseDir(), kept); err != nil {
				warn("%s leaves out %v", updatemanifest.FileName, err)
				continue
			}
			r.Targets[target] = pkgs
		}
	}
	if len(r.Targets) == 0 {
		return nil
	}
	var notesFiles []string
	if r.Notes, notesFiles, err = manifestNotes(p.releaseDir(), p.Version, p.updatesNotesText); err != nil {
		return err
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
	if err := p.releaseAssets(append([]string{path}, notesFiles...)...); err != nil {
		return err
	}
	detail("→ %s (%s)", rel(path), strings.Join(slices.Sorted(maps.Keys(r.Targets)), ", "))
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
	app := fs.String("app", "", "the app's `ID`, nsgo.yaml's id, which the app checks the manifest names (default: the base manifest's)")
	version := fs.String("version", "", "the release's `version`, as users see it")
	build := fs.String("build-number", "", "the release's build `number`, which orders releases (default: the version)")
	page := fs.String("page", "", "the release's page, an https `URL`")
	channel := fs.String("release-channel", "", "the release `channel`, such as beta, the release is offered on (default: the default stream)")
	rollout := fs.Duration("phased-rollout", 0, "roll out in seven groups one `interval` apart, such as 24h, for automatic checks (0 for everyone at once)")
	notes := stringListFlag(fs, "release-notes", "a Markdown `file` of the release's notes, or LANG=FILE of its notes in LANG, a BCP 47 tag such as zh-Hans; repeat for more languages, and give the default notes, which other languages show, as FILE")
	published := fs.String("published", "", "when the release was made, an RFC 3339 `time` (default: the base manifest's, else now)")
	patchFrom := stringListFlag(fs, "patch-from", "an earlier release's `manifest`, beside its packages: list a patch from each of its AppImages, portable executables and APKs to this release's package of the same target and kind, written beside that package; repeatable")
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "usage: nsgo sign updates [flags] [TARGET[:KIND]=PACKAGE | MANIFEST ...]\n\nWrites and signs the update manifest of a release with NSGO_UPDATES_KEY's secret keys, separated by spaces.\nTARGET=PACKAGE lists a package of the target, such as linux_x64=app.deb; KIND is one of dmg, zip, setup, exe, deb, pacman, appimage or apk (default: by the file's name, a .exe being a setup).\nUse TARGET:binary=FILE for a standalone desktop executable managed by the app.\nMANIFEST merges the targets of another manifest.\n\n")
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
	var m updatemanifest.Release
	if base != nil {
		r, err := onlyRelease(*out, base)
		if err != nil {
			return err
		}
		m = *r
		m.Targets = maps.Clone(m.Targets)
	}
	if m.Targets == nil {
		m.Targets = map[string][]updatemanifest.Package{}
	}
	appName, appID := "", ""
	if base != nil {
		appName, appID = base.Name, base.App
	}
	// The app's ID is resolved before merging, so a merged manifest of another app is refused against it, as is a base that names another.
	if set["app"] {
		if appID != "" && appID != *app {
			return fmt.Errorf("%s is the manifest of %s, not %s", *out, appID, *app)
		}
		appID = *app
	}
	listed := map[string]bool{}
	for _, arg := range fs.Args() {
		match := packageArg.FindStringSubmatch(arg)
		if match == nil {
			if err := mergeManifest(&m, &appName, &appID, dir, arg, base == nil); err != nil {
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
		} else if kind == updatemanifest.Binary {
			if system != "macos" && system != "windows" && system != "linux" {
				return fmt.Errorf("%s: a standalone binary requires a desktop target", arg)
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
		appName = *name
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
	var notesText map[string]string
	if set["release-notes"] {
		if notesText, err = readReleaseNotes(*notes); err != nil {
			return err
		}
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
	if set["release-notes"] {
		if m.Notes, _, err = manifestNotes(dir, m.Version, notesText); err != nil {
			return err
		}
	}
	for _, from := range *patchFrom {
		if err := addPatches(&m, dir, from, appID); err != nil {
			return err
		}
	}
	if err := checkPackages(dir, &m); err != nil {
		return err
	}
	manifest := updatemanifest.Manifest{Name: appName, App: appID, Releases: []updatemanifest.Release{m}}
	body, err := manifest.Marshal()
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
	if err := writeManifestFile(path, data); err != nil {
		return err
	}
	var by []string
	for _, key := range keys {
		by = append(by, fmt.Sprintf("%s (%s)", key.Public().ID(), key.Public().Algorithm()))
	}
	_, err = fmt.Fprintf(stdout, "Signed %s %s (build %s) for %s with %s\n", *out, m.Version, m.Build, strings.Join(slices.Sorted(maps.Keys(m.Targets)), ", "), strings.Join(by, ", "))
	return err
}

// addPatches lists in m, the release whose manifest is in dir, a patch from each package of the release the manifest at from lists, beside its packages, to m's package of the same target and kind, for the kinds whose installed copy is the package (updatemanifest.Kind.Patchable). It writes each patch beside m's package as PACKAGE.from-VERSION.patch, replacing one from the same package.
func addPatches(m *updatemanifest.Release, dir, from, app string) error {
	f, err := readManifest(from)
	if err != nil {
		return err
	}
	if f == nil {
		return fmt.Errorf("-patch-from %s: no such manifest", from)
	}
	prev, err := onlyRelease(from, f)
	if err != nil {
		return err
	}
	if f.App != "" && app != "" && f.App != app {
		return fmt.Errorf("-patch-from %s is the manifest of %s, not %s", from, f.App, app)
	}
	if prev.Version == m.Version && prev.Build == m.Build {
		return fmt.Errorf("-patch-from %s is the manifest of this release", from)
	}
	fromDir, err := filepath.Abs(filepath.Dir(from))
	if err != nil {
		return err
	}
	for _, target := range slices.Sorted(maps.Keys(m.Targets)) {
		pkgs := slices.Clone(m.Targets[target])
		for i := range pkgs {
			pkg := &pkgs[i]
			if !pkg.Kind.Patchable() {
				continue
			}
			j := slices.IndexFunc(prev.Targets[target], func(p updatemanifest.Package) bool { return p.Kind == pkg.Kind })
			if j < 0 {
				continue
			}
			old := prev.Targets[target][j]
			if old.SHA256 == pkg.SHA256 {
				continue
			}
			oldPath, err := localPackage(fromDir, old.URL)
			if err != nil {
				return err
			}
			if oldPath == "" {
				return fmt.Errorf("-patch-from %s: %s: %s is not beside the manifest; download it there", from, target, old.URL)
			}
			newPath, err := localPackage(dir, pkg.URL)
			if err != nil {
				return err
			}
			if newPath == "" {
				return fmt.Errorf("%s: %s is not beside the manifest, so a patch to it cannot be made", target, pkg.URL)
			}
			patch, err := writePatch(oldPath, newPath, old, *pkg, prev.Version)
			if err != nil {
				return fmt.Errorf("%s: %w", target, err)
			}
			if patch.URL, err = relativeRef(dir, patch.URL); err != nil {
				return err
			}
			pkg.Patches = slices.DeleteFunc(slices.Clone(pkg.Patches), func(p updatemanifest.Patch) bool { return p.BaseSHA256 == patch.BaseSHA256 })
			pkg.Patches = append(pkg.Patches, patch)
		}
		m.Targets[target] = pkgs
	}
	return nil
}

// writePatch writes the patch from the package at oldPath, as old lists it, to the one at newPath, as pkg lists it, beside newPath, and describes it by its path.
func writePatch(oldPath, newPath string, old, pkg updatemanifest.Package, oldVersion string) (updatemanifest.Patch, error) {
	base, err := os.ReadFile(oldPath)
	if err != nil {
		return updatemanifest.Patch{}, err
	}
	if sum := sha256.Sum256(base); int64(len(base)) != old.Size || hex.EncodeToString(sum[:]) != old.SHA256 {
		return updatemanifest.Patch{}, fmt.Errorf("%s: size or SHA-256 differs from its manifest's", oldPath)
	}
	result, err := os.ReadFile(newPath)
	if err != nil {
		return updatemanifest.Patch{}, err
	}
	if sum := sha256.Sum256(result); int64(len(result)) != pkg.Size || hex.EncodeToString(sum[:]) != pkg.SHA256 {
		return updatemanifest.Patch{}, fmt.Errorf("%s: size or SHA-256 differs from the manifest's", newPath)
	}
	var b bytes.Buffer
	if err := updatepatch.Make(base, result, &b); err != nil {
		return updatemanifest.Patch{}, err
	}
	path := newPath + ".from-" + fileSafe(oldVersion) + ".patch"
	if err := writeFile(path, b.Bytes()); err != nil {
		return updatemanifest.Patch{}, err
	}
	sum := sha256.Sum256(b.Bytes())
	return updatemanifest.Patch{URL: path, Size: int64(b.Len()), SHA256: hex.EncodeToString(sum[:]), BaseSize: old.Size, BaseSHA256: old.SHA256}, nil
}

// moveNotes is notes, which a manifest in from lists, as one in dir lists
// them: a file beside the manifest in from by a path relative to dir, which
// must hold it.
func moveNotes(notes map[string]updatemanifest.Notes, from, dir string) (map[string]updatemanifest.Notes, error) {
	if notes == nil || from == dir {
		return notes, nil
	}
	moved := maps.Clone(notes)
	for lang, n := range notes {
		if n.File.URL == "" {
			continue
		}
		file, err := localPackage(from, n.File.URL)
		if err != nil {
			return nil, err
		}
		if file == "" {
			continue
		}
		if n.File.URL, err = relativeRef(dir, file); err != nil {
			return nil, err
		}
		moved[lang] = n
	}
	return moved, nil
}

// writeManifestFile writes a manifest the command signed, and the SHA-256
// checksum beside it when a release directory has one.
func writeManifestFile(path string, data []byte) error {
	if err := writeFile(path, data); err != nil {
		return err
	}
	sidecar := path + ".sha256"
	if _, err := os.Stat(sidecar); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	return os.WriteFile(sidecar, []byte(hex.EncodeToString(sum[:])+"  "+filepath.Base(path)+"\n"), 0o644)
}

// mergeManifest merges the targets of the manifest at path into m, whose release it must be, of the same app as app names; first, it gives m its release, name the app's name if it has none and app its ID if it has none.
func mergeManifest(m *updatemanifest.Release, name, app *string, dir, path string, first bool) error {
	f, err := readManifest(path)
	if err != nil {
		return err
	}
	if f == nil {
		return fmt.Errorf("%s: no such manifest; list a package as TARGET=PACKAGE", path)
	}
	r, err := onlyRelease(path, f)
	if err != nil {
		return err
	}
	if *name == "" {
		*name = f.Name
	}
	if f.App != "" && *app != "" && f.App != *app {
		return fmt.Errorf("%s is the manifest of %s, not %s", path, f.App, *app)
	}
	if *app == "" {
		*app = f.App
	}
	if first && m.Version == "" {
		targets := m.Targets
		*m = *r
		m.Targets = targets
		from, err := filepath.Abs(filepath.Dir(path))
		if err != nil {
			return err
		}
		if m.Notes, err = moveNotes(r.Notes, from, dir); err != nil {
			return err
		}
	} else if r.Version != m.Version || r.Build != m.Build || r.Channel != m.Channel {
		return fmt.Errorf("%s is the manifest of %s (build %s), not %s (build %s)", path, r.Version, r.Build, m.Version, m.Build)
	}
	from, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return err
	}
	for target, pkgs := range r.Targets {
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
			pkg.Patches = slices.Clone(pkg.Patches)
			for i, p := range pkg.Patches {
				file, err := localPackage(from, p.URL)
				if err != nil {
					return err
				}
				if file != "" {
					if pkg.Patches[i].URL, err = relativeRef(dir, file); err != nil {
						return err
					}
				}
			}
			moved = append(moved, pkg)
		}
		m.Targets[target] = moved
	}
	return nil
}

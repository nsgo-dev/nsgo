package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/internal/appcast"
	"github.com/nsgo-dev/nsgo/internal/updatemanifest"
)

type updatePreflightResult struct {
	Passed  bool     `json:"passed"`
	Build   string   `json:"build"`
	Targets []string `json:"targets"`
	Skipped []string `json:"skipped,omitempty"`
	Errors  []string `json:"errors,omitempty"`
}

func preflightUpdates(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("publish preflight updates", flag.ContinueOnError)
	app := bindAppFlags(fs)
	release := bindReleaseFlags(fs)
	previous := fs.String("previous-build", "", "require an increase over this prior build number or version")
	manifest := fs.String("manifest", "", "the update manifest `file` to check, the release's own or a feed nsgo sign feed merged it into (default: the releases directory's "+updatemanifest.FileName+")")
	asJSON := fs.Bool("json", false, "write results as JSON")
	var result updatePreflightResult
	err := parseCommand(fs, args, 1)
	if errors.Is(err, flag.ErrHelp) {
		return err
	}
	if err == nil {
		err = result.check(fs.Arg(0), app, release, *previous, *manifest)
	} else {
		// Parsing can stop before -json, including on an invalid override.
		*asJSON = hasJSONFlag(fs, args)
	}
	if err != nil {
		if !*asJSON {
			return err
		}
		result.Errors = []string{redactPublishText(err.Error())}
	}
	result.Passed = len(result.Errors) == 0
	if *asJSON {
		if err := writePreflightJSON(stdout, result); err != nil {
			return err
		}
	} else {
		if len(result.Skipped) != 0 {
			if _, err := fmt.Fprintf(stdout, "Skipped: %s\n", strings.Join(result.Skipped, ", ")); err != nil {
				return err
			}
		}
		if result.Passed {
			_, err = fmt.Fprintf(stdout, "Verified signed updates for build %s: %s\n", result.Build, strings.Join(result.Targets, ", "))
			return err
		}
	}
	if !result.Passed {
		return errors.New(strings.Join(result.Errors, "\n"))
	}
	return nil
}

// Check the files to upload, before merging streams or publishing. The
// expected targets come from the build plan, never a listing of the files
// that happened to make it to this machine.
func (result *updatePreflightResult) check(dir string, app *appFlags, release *releaseFlags, previous, manifest string) error {
	p, err := load(dir)
	if err != nil {
		return err
	}
	if err := app.apply(p); err != nil {
		return err
	}
	release.apply(p)
	if p.channel() != channelDirect {
		return fmt.Errorf("updates preflight requires a direct release, got %s", p.channel())
	}
	requested, err := expandTargets(p.Build.Targets)
	if err != nil {
		return err
	}

	result.Build = p.BundleVersion()
	if previous != "" && appcast.Compare(result.Build, previous) <= 0 {
		result.Errors = append(result.Errors, fmt.Sprintf("build %s is not newer than %s", result.Build, previous))
	}
	for _, target := range requested {
		system, _, _ := strings.Cut(target, "_")
		if !feedTarget(target) || (system != "android" && !p.installers(target)) {
			// An explicit target is required unless the same command
			// explicitly skips installers for its system.
			if release.targets.set && !slices.Contains(release.skip.value, system) {
				result.Errors = append(result.Errors, target+": no direct update installer configured")
			} else {
				result.Skipped = append(result.Skipped, target)
			}
			continue
		}
		result.Targets = append(result.Targets, target)
		err := p.checkUpdateFeed(target)
		if err == nil && p.legacyAppcasts() {
			// While updates.legacy_appcasts is on, the release carries the appcast earlier versions read.
			err = p.verifyUpdateFeed(target, release.rollout.set)
		}
		if err != nil {
			result.Errors = append(result.Errors, target+": "+err.Error())
		}
	}
	if len(result.Targets) == 0 && len(result.Errors) == 0 {
		result.Errors = append(result.Errors, "no direct update targets selected")
	}
	if len(result.Targets) != 0 {
		if err := p.verifyUpdateManifest(manifest, result.Targets, release.rollout.set); err != nil {
			result.Errors = append(result.Errors, updatemanifest.FileName+": "+err.Error())
		}
	}
	return nil
}

// verifyUpdateManifest checks offline the manifest file, the releases
// directory's when "", which is the release's own or a feed of several
// (nsgo sign feed): its signature by updates.key, that it lists this
// release on its channel, with its rollout, the packages each of targets
// lists, which are those its legacy appcast lists, and the size and SHA-256 of
// each of the release's packages in the releases directory.
func (p *project) verifyUpdateManifest(file string, targets []string, checkInterval bool) error {
	if file == "" {
		file = p.updateManifestPath()
	}
	f, err := readManifest(file)
	if err != nil {
		return err
	}
	if f == nil {
		return errors.New("missing: build the release with nsgo build, or write it with nsgo sign updates")
	}
	if err := f.Verify(p.updatesKey); err != nil {
		return fmt.Errorf("%w for updates.key %s", err, p.updatesKey.ID())
	}
	for _, r := range f.Releases {
		for target, pkgs := range r.Targets {
			system, _, _ := strings.Cut(target, "_")
			for _, pkg := range pkgs {
				if pkg.Kind.System() != system {
					return fmt.Errorf("%s (build %s): %s: %s is a %s package, which does not install on %s", r.Version, r.Build, target, pkg.URL, pkg.Kind, system)
				}
			}
		}
	}
	i := slices.IndexFunc(f.Releases, func(r updatemanifest.Release) bool { return p.isRelease(&r) })
	if i < 0 {
		if len(f.Releases) == 1 {
			r := f.Releases[0]
			if r.Version != p.Version || r.Build != p.BundleVersion() {
				return fmt.Errorf("lists %s (build %s), expected %s (build %s)", r.Version, r.Build, p.Version, p.BundleVersion())
			}
			return fmt.Errorf("release channel %q, expected %q", r.Channel, p.releaseChannel)
		}
		return fmt.Errorf("lists no release %s (build %s) on release channel %q", p.Version, p.BundleVersion(), p.releaseChannel)
	}
	r := &f.Releases[i]
	if checkInterval && r.PhasedRollout != p.phasedRollout.Truncate(time.Second) {
		return fmt.Errorf("got rollout interval %v, expected -phased-rollout %s", r.PhasedRollout, p.phasedRollout)
	}
	for _, target := range targets {
		want := p.updateInstallers(target)
		var got []string
		for _, pkg := range r.Targets[target] {
			name, err := packageFileName(pkg.URL)
			if err != nil {
				return fmt.Errorf("%s: %w", target, err)
			}
			got = append(got, name)
		}
		if !slices.Equal(got, want) {
			return fmt.Errorf("%s lists %v, expected %v", target, got, want)
		}
	}
	for _, target := range slices.Sorted(maps.Keys(r.Targets)) {
		for _, pkg := range r.Targets[target] {
			name, err := packageFileName(pkg.URL)
			if err != nil {
				return fmt.Errorf("%s: %w", target, err)
			}
			got, err := manifestPackage(filepath.Join(p.releaseDir(), name), pkg.URL, pkg.Kind)
			if err != nil {
				return fmt.Errorf("%s: %w", target, err)
			}
			if got.Size != pkg.Size || got.SHA256 != pkg.SHA256 {
				return fmt.Errorf("%s: %s: size or SHA-256 differs from the release's", target, pkg.URL)
			}
		}
	}
	return nil
}

// packageFileName is the name of the file a package's URL, relative or
// absolute, downloads.
func packageFileName(ref string) (string, error) {
	u, err := url.Parse(ref)
	if err != nil {
		return "", fmt.Errorf("package URL %q: %w", ref, err)
	}
	if strings.HasSuffix(u.Path, "/") {
		return "", fmt.Errorf("package URL %q has no file name", ref)
	}
	name := path.Base(u.Path)
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return "", fmt.Errorf("package URL %q has no file name", ref)
	}
	return name, nil
}

// Keep all occurrences so an empty or repeated element cannot hide a
// schedule the client would treat as an immediate release.
type releaseItem struct {
	appcast.Item
	Intervals  []string            `xml:"http://www.andymatuschak.org/xml-namespaces/sparkle phasedRolloutInterval"`
	Dates      []string            `xml:"pubDate"`
	Enclosures []appcast.Enclosure `xml:"enclosure"`
}

func (item releaseItem) rollout() (int64, time.Time, error) {
	if len(item.Intervals) == 0 {
		return 0, time.Time{}, nil
	}
	seconds, ok := appcast.RolloutSeconds(item.Intervals[0])
	if len(item.Intervals) != 1 || !ok {
		return 0, time.Time{}, errors.New("expected one positive phasedRolloutInterval in seconds")
	}
	if len(item.Dates) == 1 {
		if date, ok := appcast.PubDate(item.Dates[0]); ok {
			return seconds, date, nil
		}
	}
	return 0, time.Time{}, errors.New("phased rollout requires one valid pubDate")
}

// verifyUpdateFeed checks target's legacy appcast. A local build writes
// exactly one release. Inspect every item, including entries that a
// client selecting the newest eligible build would skip.
func (p *project) verifyUpdateFeed(target string, checkInterval bool) error {
	name := p.releaseAppcastName(target)
	data, _, err := p.readReleaseFile(name)
	if err != nil {
		return err
	}
	var feed struct {
		XMLName  xml.Name `xml:"rss"`
		Channels []struct {
			Items []releaseItem `xml:"item"`
		} `xml:"channel"`
	}
	dec := xml.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&feed); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if len(bytes.TrimSpace(data[dec.InputOffset():])) != 0 {
		return fmt.Errorf("%s: unexpected data after </rss>", name)
	}
	if len(feed.Channels) != 1 {
		return fmt.Errorf("%s: got %d RSS channels, expected one", name, len(feed.Channels))
	}
	items := feed.Channels[0].Items
	want := p.appcastInstallers(target)
	if len(items) != len(want) {
		return fmt.Errorf("%s: got %d items, expected %d for %s", name, len(items), len(want), strings.Join(want, ", "))
	}
	system, _, _ := strings.Cut(target, "_")
	var interval int64
	var published time.Time
	for i, item := range items {
		file := want[i]
		if len(item.Enclosures) != 1 {
			return fmt.Errorf("%s: got %d enclosures, expected one for %s", name, len(item.Enclosures), file)
		}
		e := item.Enclosures[0]
		if item.Version != p.BundleVersion() || e.Version != item.Version || item.ShortVersion != p.Version || e.ShortVersion != p.Version {
			return fmt.Errorf("%s: expected version %s (build %s) on both item and enclosure for %s", name, p.Version, p.BundleVersion(), file)
		}
		if item.Channel != p.releaseChannel {
			return fmt.Errorf("%s: release channel %q, expected %q", name, item.Channel, p.releaseChannel)
		}
		seconds, date, err := item.rollout()
		if err != nil {
			return fmt.Errorf("%s: %s: %w", name, file, err)
		}
		if checkInterval && seconds != int64(p.phasedRollout/time.Second) {
			return fmt.Errorf("%s: %s: got rollout interval %ds, expected -phased-rollout %s", name, file, seconds, p.phasedRollout)
		}
		if i == 0 {
			interval, published = seconds, date
		} else if interval != seconds || !published.Equal(date) {
			return fmt.Errorf("%s: %s has a different rollout interval or pubDate from %s", name, file, want[0])
		}
		if e.OS != system || e.URL != p.downloadURL(file) {
			return fmt.Errorf("%s: expected %s installer at %s", name, system, p.downloadURL(file))
		}
		body, sum, err := p.readReleaseFile(file)
		if err != nil {
			return err
		}
		if int64(len(body)) != e.Length || e.SHA256 != sum {
			return fmt.Errorf("%s: size or SHA-256 differs from %s", file, name)
		}
		sig, err := base64.StdEncoding.DecodeString(e.Signature)
		if err != nil || !ed25519.Verify(p.updatesPublic, body, sig) {
			return fmt.Errorf("%s: missing or invalid Ed25519 signature in %s for updates.key", file, name)
		}
	}
	return nil
}

// updateInstallers are the packages the release manifest lists for target: those its legacy appcast lists, then, with windows.portable, the Windows executable alone.
func (p *project) updateInstallers(target string) []string {
	names := p.appcastInstallers(target)
	if system, arch, _ := strings.Cut(target, "_"); system == "windows" && p.Windows.Portable {
		names = append(names, windowsPortableName(p, arch))
	}
	return names
}

// appcastInstallers are the packages target's legacy appcast lists, and the release manifest first. Match buildTarget's order: older Linux clients take the first item.
func (p *project) appcastInstallers(target string) []string {
	system, arch, _ := strings.Cut(target, "_")
	switch system {
	case "macos":
		return []string{dmgName(p, arch)}
	case "windows":
		return []string{windowsSetupName(p, arch)}
	case "android":
		return []string{p.releaseName(target, ".apk")}
	case "linux":
		var names []string
		if p.writesLinuxPackage(linuxPackageDeb) {
			names = append(names, debName(p, goArch(arch)))
		}
		if p.writesLinuxPackage(linuxPackageArch) {
			names = append(names, archPackageName(p, goArch(arch)))
		}
		if p.writesLinuxPackage(linuxPackageAppImage) {
			names = append(names, p.releaseName(target, ".AppImage"))
		}
		return names
	}
	return nil
}

// Read only names derived from the project, never paths from the XML.
func (p *project) readReleaseFile(name string) ([]byte, string, error) {
	path := filepath.Join(p.releaseDir(), name)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	if len(data) == 0 {
		return nil, "", fmt.Errorf("%s is empty", name)
	}
	sum := fmt.Sprintf("%x", sha256.Sum256(data))
	line, err := os.ReadFile(path + ".sha256")
	if err != nil {
		return nil, "", err
	}
	if strings.TrimSpace(string(line)) != sum+"  "+name {
		return nil, "", fmt.Errorf("%s.sha256 does not match %s", name, name)
	}
	return data, sum, nil
}

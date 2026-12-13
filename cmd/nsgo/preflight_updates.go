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
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/appcast"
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
	asJSON := fs.Bool("json", false, "write results as JSON")
	var result updatePreflightResult
	err := parseCommand(fs, args, 1)
	if errors.Is(err, flag.ErrHelp) {
		return err
	}
	if err == nil {
		err = result.check(fs.Arg(0), app, release, *previous)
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
func (result *updatePreflightResult) check(dir string, app *appFlags, release *releaseFlags, previous string) error {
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
		if err := p.verifyUpdateFeed(target); err != nil {
			result.Errors = append(result.Errors, target+": "+err.Error())
		}
	}
	if len(result.Targets) == 0 && len(result.Errors) == 0 {
		result.Errors = append(result.Errors, "no direct update targets selected")
	}
	return nil
}

// A local build writes exactly one release. Inspect every item, including
// entries that a client selecting the newest eligible build would skip.
func (p *project) verifyUpdateFeed(target string) error {
	if err := p.checkUpdateFeed(target); err != nil {
		return err
	}
	name := p.releaseAppcastName(target)
	data, _, err := p.readReleaseFile(name)
	if err != nil {
		return err
	}
	var feed struct {
		XMLName  xml.Name `xml:"rss"`
		Channels []struct {
			Items []struct {
				appcast.Item
				Enclosures []appcast.Enclosure `xml:"enclosure"`
			} `xml:"item"`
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
	want := p.updateInstallers(target)
	if len(items) != len(want) {
		return fmt.Errorf("%s: got %d items, expected %d for %s", name, len(items), len(want), strings.Join(want, ", "))
	}
	system, _, _ := strings.Cut(target, "_")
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

// Match buildTarget's order: older Linux clients take the first item.
func (p *project) updateInstallers(target string) []string {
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

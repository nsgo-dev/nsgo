package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/yuin/goldmark"

	"github.com/nsgo-dev/nsgo/internal/updatemanifest"
	projectcfg "github.com/nsgo-dev/nsgo/project"
	"github.com/nsgo-dev/nsgo/updater/updatekey"
)

// nsgo.yaml's updates have the app update the way its platform and the
// channel it is handed out through do (package updater). On the direct
// channel, nsgo build writes the release manifest, nsgo-update.yaml,
// which macOS, Windows, Linux and Android builds read, and, while
// updates.legacy_appcasts is on, appcast-<target>.xml for each of those
// targets it releases: an RSS feed in Sparkle's format whose items are
// this version's installers, signed with the updates key, which the
// versions before NSGo's own updater read (Sparkle, WinSparkle and v0.6's
// Linux and Android updater). iOS asks the App Store on the direct and
// store channels.

// The channels updates.channel names: the app's own downloads, which
// update themselves; a store, or a package manager, that updates them;
// Steam, which updates depot builds; and none, which checks nothing.
const (
	channelDirect = projectcfg.ChannelDirect
	channelStore  = projectcfg.ChannelStore
	channelSteam  = projectcfg.ChannelSteam
	channelNone   = projectcfg.ChannelNone
)

// keygen prints a key pair for updates on standard output and writes
// nothing: the public key for nsgo.yaml's updates.key, the secret one for
// the user to keep and set in NSGO_UPDATES_KEY. A hybrid pair signs with
// ML-DSA-65 and Ed25519 both.
func keygen(hybrid bool) error {
	alg := updatekey.Ed25519
	if hybrid {
		alg = updatekey.MLDSA65Ed25519
	}
	key, err := updatekey.Generate(alg)
	if err != nil {
		return err
	}
	fmt.Printf("public: %s\nsecret: %s\n", key.Public(), key)
	done("made %s key %s: set updates.key to the public one, and keep the secret one out of the repository, in NSGO_UPDATES_KEY", alg, key.Public().ID())
	return nil
}

// readReleaseNotes reads -release-notes' Markdown, if any, by language, which the update manifest carries, and renders the default notes into the HTML each legacy appcast's item carries as its description.
func (p *project) readReleaseNotes() error {
	notes, err := readReleaseNotes(p.updatesNotes)
	if err != nil || notes == nil {
		return err
	}
	p.updatesNotesText = notes
	var b bytes.Buffer
	if err := goldmark.Convert([]byte(notes[""]), &b); err != nil {
		return fmt.Errorf("-release-notes: %w", err)
	}
	p.updatesNotesHTML = strings.TrimSpace(b.String())
	return nil
}

// resolveUpdatesRuntime decodes updates.key and resolves the GitHub repository
// fallback when updates.feed is unset. Keeping this in cmd/nsgo leaves
// project.Load free of Git and network calls.
func (p *project) resolveUpdatesRuntime(ctx context.Context) error {
	if p.Updates.Key == "" {
		return nil
	}
	key, err := updatekey.ParsePublic(p.Updates.Key)
	if err != nil {
		return fmt.Errorf("updates: key: %w; set it to the public key nsgo keygen prints", err)
	}
	p.updatesKey, p.updatesPublic = key, key.Ed25519()
	if p.Updates.Feed == "" {
		p.updatesRepo = p.githubRepository(ctx)
	}
	return nil
}

// channel is the channel the builds are handed out through.
func (p *project) channel() string {
	return p.Config.Channel()
}

// updatesOn reports whether the app's release builds check for updates.
func (p *project) updatesOn() bool {
	channel := p.channel()
	return !p.devClient && (channel == channelDirect || channel == channelStore)
}

// updates reports whether the app's builds update themselves, on the
// direct channel.
func (p *project) updates() bool { return p.updatesOn() && p.channel() == channelDirect }

// legacyAppcasts reports whether a direct release writes the appcasts the versions before NSGo's own updater read (updates.legacy_appcasts, on by default).
func (p *project) legacyAppcasts() bool { return p.updates() && p.Config.UpdatesLegacyAppcasts() }

// sparkleKeyPlist is the Info.plist entry that keeps a direct macOS app reachable from v0.6, Sparkle's SUPublicEDKey, while the legacy appcasts are on: Sparkle refuses to install a bundle that drops the EdDSA key the running one has, as it supports rotating the key but not removing it, so every v0.6 copy would download the update and never install it. Nothing in NSGo reads it.
func (p *project) sparkleKeyPlist() string {
	if !p.legacyAppcasts() || p.updatesPublic == nil {
		return ""
	}
	return "\t<key>SUPublicEDKey</key><string>" + base64.StdEncoding.EncodeToString(p.updatesPublic) + "</string>"
}

// updatesAutomatic reports whether the app checks on its own.
func (p *project) updatesAutomatic() bool { return p.Config.UpdatesAutomatic() }

// feedTarget reports whether target's releases update themselves from the release manifest, and have a legacy appcast.
func feedTarget(target string) bool {
	for _, prefix := range []string{"macos_", "windows_", "linux_", "android_"} {
		if strings.HasPrefix(target, prefix) {
			return true
		}
	}
	return false
}

// appcastName is target's appcast's file name.
func appcastName(target string) string { return "appcast-" + target + ".xml" }

// releaseAppcastName is the file this release's appcast for target goes in: target's appcast, or on Windows, whose WinSparkle reads no sparkle:channel, the release channel's own beside it, which v0.6's WinSparkle read for a channel.
func (p *project) releaseAppcastName(target string) string {
	if strings.HasPrefix(target, "windows_") && p.releaseChannel != "" {
		return "appcast-" + target + "-" + p.releaseChannel + ".xml"
	}
	return appcastName(target)
}

// releaseChannelName is what -release-channel may name: letters, digits, periods, hyphens and underscores, as it names a Windows legacy appcast's file.
var releaseChannelName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// checkRelease refuses a -release-channel or -phased-rollout a release cannot carry.
func (p *project) checkRelease() error {
	if p.releaseChannel != "" && !releaseChannelName.MatchString(p.releaseChannel) {
		return fmt.Errorf("-release-channel %q: use letters, digits, periods, hyphens and underscores", p.releaseChannel)
	}
	// GitHub's releases/latest/download/ names the latest release alone, so a channel's release published there would replace the default stream's manifest and appcasts, and one published as a prerelease would never be read.
	if p.releaseChannel != "" && p.Updates.Feed == "" {
		return fmt.Errorf("-release-channel %q: a channel needs a feed you maintain: set updates.feed", p.releaseChannel)
	}
	if p.phasedRollout < 0 || (p.phasedRollout > 0 && p.phasedRollout < time.Second) {
		return fmt.Errorf("-phased-rollout %v: give an interval of at least a second, such as 24h", p.phasedRollout)
	}
	return nil
}

// feedBase is the URL the release's files are under, "" when neither
// updates.feed nor a GitHub repository names one.
func (p *project) feedBase() string {
	if p.Updates.Feed != "" {
		return p.Updates.Feed
	}
	if p.updatesRepo != "" {
		return "https://github.com/" + p.updatesRepo + "/releases/latest/download/"
	}
	return ""
}

// checkUpdateFeed refuses to build target's updating package without a
// channel nsgo knows, the key the direct one signs with, or a feed for it
// to read.
func (p *project) checkUpdateFeed(target string) error {
	if err := projectcfg.ValidateChannel(p.Updates.Channel); err != nil {
		return err
	}
	if err := p.checkRelease(); err != nil {
		return err
	}
	if p.updates() && p.updatesPublic == nil {
		return errors.New("updates: the direct channel signs its installers: set updates.key to the public key nsgo keygen prints")
	}
	if p.updates() && feedTarget(target) && p.feedBase() == "" {
		return errors.New("updates: no feed for the release manifest: set updates.feed, or release.github to the repository whose releases hold it")
	}
	return nil
}

// downloadURL is where a release file of this version is: under the feed,
// or in this version's GitHub release.
func (p *project) downloadURL(file string) string {
	if p.Updates.Feed != "" {
		return p.Updates.Feed + url.PathEscape(file)
	}
	return "https://github.com/" + p.updatesRepo + "/releases/download/" + url.PathEscape(p.tagPrefix()+p.Version) + "/" + url.PathEscape(file)
}

// releasePage is this version's GitHub release, "" with a feed of its own.
func (p *project) releasePage() string {
	if p.Updates.Feed != "" || p.updatesRepo == "" {
		return ""
	}
	return "https://github.com/" + p.updatesRepo + "/releases/tag/" + url.PathEscape(p.tagPrefix()+p.Version)
}

// envTarget names the target a go build's environment builds for.
func envTarget(env []string) string {
	goos, goarch := runtime.GOOS, runtime.GOARCH
	for _, e := range env {
		if v, ok := strings.CutPrefix(e, "GOOS="); ok {
			goos = v
		}
		if v, ok := strings.CutPrefix(e, "GOARCH="); ok {
			goarch = v
		}
	}
	if goos == "darwin" {
		goos = "macos"
	}
	return goos + "_" + goArchName(goarch)
}

// updateLdflags give nsgo.Run the updates of a build for env's target:
// on the direct channel the release manifest, its key, the target whose
// packages the build installs and the mirrors, and whether it checks and
// downloads on its own.
func (p *project) updateLdflags(env []string) []string {
	if p.devClient {
		return nil
	}
	// The backend, which nsgo.Run runs the app with, reads them.
	const pkgPath = "github.com/nsgo-dev/nsgo/internal/backend"
	flags := []string{fmt.Sprintf("-X %s.updateChannel=%s", pkgPath, p.channel())}
	if !p.updatesOn() {
		return flags
	}
	target := envTarget(env)
	if p.updateTarget != "" {
		target = p.updateTarget
	}
	if p.updates() && feedTarget(target) && p.feedBase() != "" {
		flags = append(flags, xflag(pkgPath+".updateManifest", p.feedBase()+updatemanifest.FileName),
			xflag(pkgPath+".updateManifestKey", strings.TrimSpace(p.Updates.Key)),
			xflag(pkgPath+".updateTarget", target))
		if len(p.Updates.Mirrors) > 0 {
			flags = append(flags, xflag(pkgPath+".updateMirrors", strings.Join(p.Updates.Mirrors, " ")))
		}
	}
	if p.updatesAutomatic() {
		flags = append(flags, fmt.Sprintf("-X %s.updateAutomatic=1", pkgPath))
	}
	if p.Updates.AutomaticDownloads && p.updates() {
		flags = append(flags, fmt.Sprintf("-X %s.updateAutomaticDownloads=1", pkgPath))
	}
	if p.Updates.Interval != "" {
		flags = append(flags, fmt.Sprintf("-X %s.updateInterval=%d", pkgPath, int64(p.UpdatesInterval()/time.Second)))
	}
	return flags
}

// updatesSecretKeys are the secret keys a release is signed with, NSGO_UPDATES_KEY's, separated by spaces; none without any. One of them must be updates.key's, whose Ed25519 key, or Ed25519 half, signs the installers the legacy appcasts list, as Sparkle and WinSparkle verify only Ed25519; the update manifest carries a signature by each, for apps that trust another key.
func (p *project) updatesSecretKeys() (keys []updatekey.SecretKey, legacy ed25519.PrivateKey, err error) {
	keys, err = envUpdatesKeys()
	if err != nil || len(keys) == 0 {
		return nil, nil, err
	}
	for _, key := range keys {
		if key.Public().Equal(p.updatesKey) {
			return keys, key.Ed25519(), nil
		}
	}
	return nil, nil, errors.New("NSGO_UPDATES_KEY: no secret key is the one of updates.key")
}

// envUpdatesKeys reads NSGO_UPDATES_KEY's secret keys.
func envUpdatesKeys() ([]updatekey.SecretKey, error) {
	var keys []updatekey.SecretKey
	for text := range strings.FieldsSeq(os.Getenv("NSGO_UPDATES_KEY")) {
		key, err := updatekey.ParseSecret(text)
		if err != nil {
			return nil, fmt.Errorf("NSGO_UPDATES_KEY: %w", err)
		}
		keys = append(keys, key)
	}
	return keys, nil
}

// Rebuilding one target keeps the other targets' files. Invalidate its
// legacy appcasts before replacing the first installer, even if a later
// step fails or the new build writes none, as with updates.legacy_appcasts
// off. All Windows streams share one setup.
func (p *project) invalidateAppcasts(target, source string) error {
	if _, err := os.Stat(source); err != nil {
		return err
	}
	dir := p.releaseDir()
	files, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, f := range files {
		name := strings.TrimSuffix(f.Name(), ".sha256")
		if name != appcastName(target) {
			channel, ok := strings.CutPrefix(name, "appcast-"+target+"-")
			channel, xml := strings.CutSuffix(channel, ".xml")
			if !strings.HasPrefix(target, "windows_") || !ok || !xml || !releaseChannelName.MatchString(channel) {
				continue
			}
		}
		if f.IsDir() {
			return fmt.Errorf("expected a release file at %s", filepath.Join(dir, f.Name()))
		}
		if err := os.Remove(filepath.Join(dir, f.Name())); err != nil {
			return err
		}
	}
	return nil
}

// releaseAPK keeps the original APK for -run.
func (p *project) releaseAPK(target, apk string) error {
	if err := p.invalidateAppcasts(target, apk); err != nil {
		return err
	}
	name := p.releaseName(target, ".apk")
	if err := p.releaseCopy(apk, name); err != nil {
		return err
	}
	return p.writeAppcast(target, filepath.Join(p.releaseDir(), name))
}

// releaseInstaller moves target's installers, if any, into the releases
// directory with their checksums, and writes the legacy appcast offering them.
func (p *project) releaseInstaller(target string, paths ...string) error {
	var released []string
	for _, path := range paths {
		// AppImage's delta control ships beside it, but is no installer.
		if path == "" || strings.HasSuffix(path, ".AppImage.zsync") {
			continue
		}
		if len(released) == 0 {
			if err := p.invalidateAppcasts(target, path); err != nil {
				return err
			}
		}
		released = append(released, filepath.Join(p.releaseDir(), filepath.Base(path)))
	}
	if err := p.releaseAssets(paths...); err != nil {
		return err
	}
	return p.writeAppcast(target, released...)
}

// writeAppcast writes target's legacy appcast into the releases directory,
// listing each installer in order, while updates.legacy_appcasts is on.
// Sparkle and WinSparkle install only a signed installer, so without the
// secret key the macOS and Windows appcasts are left out.
func (p *project) writeAppcast(target string, installers ...string) error {
	if !p.legacyAppcasts() || len(installers) == 0 || !feedTarget(target) {
		return nil
	}
	_, key, err := p.updatesSecretKeys()
	if err != nil {
		return err
	}
	system, _, _ := strings.Cut(target, "_")
	if key == nil && (system == "macos" || system == "windows") {
		warn("no %s: sign the installers with updates.key's secret key, in NSGO_UPDATES_KEY", p.releaseAppcastName(target))
		return nil
	}
	name, err := p.displayName()
	if err != nil {
		return err
	}
	now := time.Now()
	items := make([]appcastItem, 0, len(installers))
	for _, installer := range installers {
		if installer == "" {
			continue
		}
		data, err := os.ReadFile(installer)
		if err != nil {
			return err
		}
		item := appcastItem{name: name, version: p.Version, build: p.BundleVersion(), page: p.releasePage(), notes: p.updatesNotesHTML,
			url: p.downloadURL(filepath.Base(installer)), os: system, length: len(data), sha256: fmt.Sprintf("%x", sha256.Sum256(data)), published: now,
			channel: p.releaseChannel, rollout: p.phasedRollout}
		if key != nil {
			item.signature = base64.StdEncoding.EncodeToString(ed25519.Sign(key, data))
		}
		if system == "windows" {
			// WinSparkle runs the setup so: it waits for the app, installs quietly, removes WinSparkle.dll and starts the new version (windowsinstaller/runtime_windows.go).
			item.arguments = "/S /RELAUNCH"
		}
		items = append(items, item)
	}
	if len(items) == 0 {
		return nil
	}
	path := filepath.Join(p.releaseDir(), p.releaseAppcastName(target))
	if err := writeFile(path, appcastFeed(name, items)); err != nil {
		return err
	}
	return p.releaseAssets(path)
}

// appcastItem is one release package an appcast lists.
type appcastItem struct {
	name, version, build string
	// page is the release's page, url its installer's download and os
	// Sparkle's name of its system.
	page, url, os string
	length        int
	sha256        string
	// signature is the installer's EdDSA signature, in base64; "" unsigned.
	signature string
	// arguments are what WinSparkle runs the installer with.
	arguments string
	// notes is the release's notes in HTML, "" without any.
	notes     string
	published time.Time
	// channel is the release channel it is offered on, "" for the default stream, and rollout its phased rollout's interval between groups, 0 for none.
	channel string
	rollout time.Duration
}

// appcastFeed writes the Sparkle RSS appcast listing items. Each item's
// versions are elements and the enclosure's attributes both, which Sparkle's
// older readers take.
func appcastFeed(title string, items []appcastItem) []byte {
	var b bytes.Buffer
	b.WriteString("<?xml version=\"1.0\" encoding=\"utf-8\"?>\n")
	b.WriteString("<rss version=\"2.0\" xmlns:sparkle=\"http://www.andymatuschak.org/xml-namespaces/sparkle\">\n  <channel>\n")
	fmt.Fprintf(&b, "    <title>%s</title>\n", xmlText(title))
	for _, it := range items {
		b.WriteString("    <item>\n")
		fmt.Fprintf(&b, "      <title>%s</title>\n", xmlText(it.name+" "+it.version))
		if it.page != "" {
			fmt.Fprintf(&b, "      <link>%s</link>\n", xmlText(it.page))
		}
		if it.notes != "" {
			// CDATA cannot hold its own end, so one in the notes ends a section and starts the next.
			fmt.Fprintf(&b, "      <description><![CDATA[%s]]></description>\n", strings.ReplaceAll(it.notes, "]]>", "]]]]><![CDATA[>"))
		}
		fmt.Fprintf(&b, "      <pubDate>%s</pubDate>\n", it.published.UTC().Format(time.RFC1123Z))
		fmt.Fprintf(&b, "      <sparkle:version>%s</sparkle:version>\n", xmlText(it.build))
		fmt.Fprintf(&b, "      <sparkle:shortVersionString>%s</sparkle:shortVersionString>\n", xmlText(it.version))
		if it.channel != "" {
			fmt.Fprintf(&b, "      <sparkle:channel>%s</sparkle:channel>\n", xmlText(it.channel))
		}
		if it.rollout > 0 {
			fmt.Fprintf(&b, "      <sparkle:phasedRolloutInterval>%d</sparkle:phasedRolloutInterval>\n", int64(it.rollout/time.Second))
		}
		fmt.Fprintf(&b, "      <enclosure url=\"%s\" length=\"%d\" type=\"application/octet-stream\" sparkle:os=\"%s\" sparkle:version=\"%s\" sparkle:shortVersionString=\"%s\" sparkle:sha256=\"%s\"",
			xmlText(it.url), it.length, xmlText(it.os), xmlText(it.build), xmlText(it.version), xmlText(it.sha256))
		if it.signature != "" {
			fmt.Fprintf(&b, " sparkle:edSignature=\"%s\"", it.signature)
		}
		if it.arguments != "" {
			fmt.Fprintf(&b, " sparkle:installerArguments=\"%s\"", xmlText(it.arguments))
		}
		b.WriteString("/>\n    </item>\n")
	}
	b.WriteString("  </channel>\n</rss>\n")
	return b.Bytes()
}

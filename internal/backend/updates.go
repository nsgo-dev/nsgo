//go:build (darwin && !nsgoembed && !nsgowatch && !nsgotui) || (linux && !nsgotui) || (windows && !nsgotui) || android || nsgoandroidhost

package backend

import (
	"maps"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/dev"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
)

// Set by the nsgo tool with -ldflags -X: updateFeed is this target's appcast, updateKey the public Ed25519 key its downloads are signed with, updateAutomatic "1" when the app checks on its own, updateAutomaticDownloads "1" when it downloads what a check in the background finds and installs it as it quits, and updateInterval the seconds between automatic checks, "" for a day; updateManifest is the release manifest Linux, Windows and Android read, updateManifestKey nsgo.yaml's updates.key it is signed with, updateTarget the target whose packages it lists for this build, and updateMirrors nsgo.yaml's updates.mirrors, separated by spaces. The app's runtime configuration (updater.Configure) takes precedence over each.
var updateFeed, updateKey, updateAutomatic, updateAutomaticDownloads, updateChannel, updateInterval = "", "", "", "", "", ""
var updateManifest, updateManifestKey, updateTarget, updateMirrors = "", "", "", ""

// updateConfig is how the app updates: as the nsgo tool set it from
// nsgo.yaml's updates, then as the app configured it at run time
// (configured); macOS's Sparkle reads its own from Info.plist.
func updateConfig() updates.Config {
	info := core.App()
	c := updates.Config{App: name, ID: id, Version: info.Version, Build: info.Build,
		Feed: updateFeed, Key: updateKey, Automatic: updateAutomatic == "1", AutomaticDownloads: updateAutomaticDownloads == "1", Channel: updateChannel, Development: info.Development,
		Manifest: updateManifest, ManifestKey: updateManifestKey, Target: updateTarget, Mirrors: strings.Fields(updateMirrors)}
	if seconds, err := strconv.ParseInt(updateInterval, 10, 64); err == nil && seconds > 0 {
		c.Interval = time.Duration(seconds) * time.Second
	}
	if rc, ok := core.UpdaterConfigured(); ok {
		c = configured(c, rc, dev.Build)
	}
	return c
}

// configured is c with what the app's runtime configuration rc sets in place of nsgo.yaml's. A build nsgo build did not make, such as a plain go build, whose rc names a feed, reads it as a build of the direct channel would, with its target from the platform it runs on; one nsgo dev made stays a development build, which checks nothing.
func configured(c updates.Config, rc core.UpdaterConfig, devBuild bool) updates.Config {
	if rc.Version != "" {
		c.Version, c.Build = rc.Version, rc.Build
	} else if rc.Build != "" {
		c.Build = rc.Build
	}
	if rc.Feed != "" {
		c.Manifest = rc.Feed
	}
	if rc.Feeds != nil {
		c.Feeds = maps.Clone(rc.Feeds)
	}
	if rc.Keys != nil {
		c.ManifestKey = strings.Join(rc.Keys, " ")
	}
	if rc.Mirrors != nil {
		c.Mirrors = slices.Clone(rc.Mirrors)
	}
	if rc.Channels != nil {
		c.Channels = maps.Clone(rc.Channels)
	}
	if rc.Target != "" {
		c.Target = rc.Target
	}
	if s := rc.Schedule; s != nil {
		c.Automatic, c.AutomaticDownloads, c.Interval = s.Checks, s.Downloads, s.Interval
	}
	if c.Channel == "" && (c.Manifest != "" || len(c.Feeds) > 0) && !devBuild {
		// A build the tool did not stamp: the runtime configuration says it updates itself.
		c.Channel, c.Development = "direct", false
		if c.Target == "" {
			c.Target = runningTarget()
		}
	}
	return c
}

// runningTarget is the nsgo target the app runs as, such as linux_x64, which names its packages in a release manifest.
func runningTarget() string {
	goos, goarch := runtime.GOOS, runtime.GOARCH
	if goos == "darwin" {
		goos = "macos"
	}
	if goarch == "amd64" {
		goarch = "x64"
	}
	return goos + "_" + goarch
}

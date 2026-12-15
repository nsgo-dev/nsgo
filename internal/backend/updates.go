//go:build (darwin && !nsgoembed && !nsgowatch && !nsgotui) || (linux && !nsgotui) || (windows && !nsgotui) || android || nsgoandroidhost

package backend

import (
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
)

// Set by the nsgo tool with -ldflags -X: updateFeed is this target's appcast, updateKey the public Ed25519 key its downloads are signed with, updateAutomatic "1" when the app checks on its own, and updateInterval the seconds between automatic checks, "" for a day; updateManifest is the release manifest Linux and Android read, updateManifestKey nsgo.yaml's updates.key it is signed with, updateTarget the target whose packages it lists for this build, and updateMirrors nsgo.yaml's updates.mirrors, separated by spaces.
var updateFeed, updateKey, updateAutomatic, updateChannel, updateInterval = "", "", "", "", ""
var updateManifest, updateManifestKey, updateTarget, updateMirrors = "", "", "", ""

// updateConfig is how the app updates, as the nsgo tool set it from
// nsgo.yaml's updates; macOS's Sparkle reads its own from Info.plist.
func updateConfig() updates.Config {
	info := core.App()
	c := updates.Config{App: name, ID: id, Version: info.Version, Build: info.Build,
		Feed: updateFeed, Key: updateKey, Automatic: updateAutomatic == "1", Channel: updateChannel, Development: info.Development,
		Manifest: updateManifest, ManifestKey: updateManifestKey, Target: updateTarget, Mirrors: strings.Fields(updateMirrors)}
	if seconds, err := strconv.ParseInt(updateInterval, 10, 64); err == nil && seconds > 0 {
		c.Interval = time.Duration(seconds) * time.Second
	}
	return c
}

package updater

import (
	"math/rand/v2"
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/logging"
)

// Managed identifies who updates an installed copy, without checking a feed.
type Managed = core.UpdaterManaged

const (
	ManagedUnavailable = core.UpdaterUnavailable
	ManagedSelf        = core.UpdaterSelf
	ManagedPage        = core.UpdaterPage
	ManagedDevelopment = core.UpdaterDevelopment
	ManagedChannel     = core.UpdaterChannel
	ManagedStore       = core.UpdaterStore
)

// Capability describes how this copy updates. Store names its installer when ManagedStore. Channels reports whether SetChannel applies: this copy reads a feed where release channels and phased rollouts apply (Sparkle's and WinSparkle's appcasts, and the release manifest direct Linux, Windows, Android and macOS builds read), so an app offers a channel choice only then. Origin is what NSGo found out about where the copy came from, from which the app's update policy chose Managed (Config.Policy).
type Capability struct {
	Managed  Managed
	Store    string
	Channels bool
	Origin   Origin
}

// State is the updater's latest knowledge. Reading Status in a binding tracks changes. AutomaticChecks and AutomaticDownloads are the user's choices (SetAutomaticChecks, SetAutomaticDownloads), else the app's defaults (Config.Schedule, nsgo.yaml's updates). Channel is the release channel the user opted into (SetChannel), "" for the default stream. Available and Notes are the newer version the last check found and its notes. Phase, Loaded and Total follow an in-app update that downloads and installs on Linux, Windows and Android (Download, Install).
type State struct {
	Capability                          Capability
	AutomaticChecks, AutomaticDownloads bool
	Channel                             string
	Available, Notes                    string
	LastCheck                           time.Time
	Phase                               Phase
	Loaded, Total                       int64
}

// Fraction is the download's progress from 0 to 1, or 0 when Total is unknown or no bytes have arrived yet.
func (s State) Fraction() float64 {
	return core.UpdaterState{Loaded: s.Loaded, Total: s.Total}.Fraction()
}

// CapabilityOf reports how this copy updates, synchronously and without network I/O.
func CapabilityOf(cx *core.Scope) Capability {
	s := core.UpdaterStatus(cx)
	return Capability{Managed: s.Managed, Store: s.Store, Channels: releaseChannels(cx, s), Origin: s.Origin}
}

const schedulePartition = "nsgo.updater"
const checkedKey = "checked"
const automaticKey = "automatic"
const automaticDownloadsKey = "automatic-downloads"
const lastCheckKey = "last-check"
const channelKey = "channel"
const rolloutKey = "rollout-id"

// Status returns tracked state and preferences, without checking for updates.
func Status(cx *core.Scope) State {
	s := core.UpdaterStatus(cx)
	result := State{Capability: CapabilityOf(cx), AutomaticChecks: s.AutomaticChecks,
		AutomaticDownloads: s.AutomaticDownloads, Channel: s.Channel, Available: s.Available, Notes: s.Notes, LastCheck: s.LastCheck,
		Phase: s.Phase, Loaded: s.Loaded, Total: s.Total}
	if !s.NativePreferences {
		storage := scheduleStorage(cx)
		if value, ok := storage.GetItem(automaticKey); ok {
			result.AutomaticChecks = value == "true"
		}
		if value, ok := storage.GetItem(automaticDownloadsKey); ok {
			result.AutomaticDownloads = value == "true"
		}
		if releaseChannels(cx, s) {
			result.Channel, _ = storage.GetItem(channelKey)
		}
		if value, ok := storage.GetItem(lastCheckKey); ok {
			if seconds, err := strconv.ParseInt(value, 10, 64); err == nil {
				result.LastCheck = time.Unix(seconds, 0)
			}
		} else if value, ok := storage.GetItem(checkedKey); ok {
			// Keep displaying checks made by releases predating last-check.
			if seconds, err := strconv.ParseInt(value, 10, 64); err == nil {
				result.LastCheck = time.Unix(seconds, 0)
			}
		}
	}
	if s.Managed != ManagedSelf && s.Managed != ManagedPage {
		result.AutomaticChecks = false
		result.Channel = ""
	}
	if s.Managed != ManagedSelf || (!s.NativePreferences && !installs(cx)) {
		// Nothing to download: the copy offers a page, or another updates it.
		result.AutomaticDownloads = false
	}
	return result
}

// SetAutomaticChecks persists the user's choice. Native updaters own their preferences; the daily scheduler on Linux, Android and iOS uses its own partition.
func SetAutomaticChecks(cx *core.Scope, on bool) {
	s := core.UpdaterStatus(cx)
	if s.Managed != ManagedSelf && s.Managed != ManagedPage {
		return
	}
	if s.NativePreferences {
		core.SetUpdaterAutomaticChecks(cx, on)
		return
	}
	if err := scheduleStorage(cx).SetItem(automaticKey, strconv.FormatBool(on)); err != nil {
		logging.Errorf("updater: %v", err)
	}
}

// SetChannel persists the release channel the user opts into, such as "beta", or "" for the default stream. Checks then offer the releases on channel name besides the default stream's, as Sparkle does: an appcast's items whose sparkle:channel is name, or a release manifest's releases whose channel is. Sparkle keeps it in the app's user defaults and allows it through its delegate, from its next check; WinSparkle, which reads no sparkle:channel, reads the channel's own appcast (appcast-<target>-<name>.xml beside the default one) from the next launch; Linux, Android and Windows builds that read the release manifest keep it in the updater's private partition. name takes the letters, digits, periods, hyphens and underscores nsgo build's -release-channel accepts; SetChannel logs and ignores any other name. Store, development and disabled builds, Apple App Store builds and platforms without an appcast have no release channels: they ignore it and report "".
func SetChannel(cx *core.Scope, name string) {
	name = strings.TrimSpace(name)
	if name != "" && !validChannel(name) {
		logging.Warnf("updater: release channel %q: use letters, digits, periods, hyphens and underscores", name)
		return
	}
	s := core.UpdaterStatus(cx)
	if !releaseChannels(cx, s) {
		return
	}
	if s.NativePreferences {
		core.SetUpdaterChannel(cx, name)
		return
	}
	storage := scheduleStorage(cx)
	prev, _ := storage.GetItem(channelKey)
	if name == prev {
		return
	}
	var err error
	if name == "" {
		storage.RemoveItem(channelKey)
		err = storage.Err()
	} else {
		err = storage.SetItem(channelKey, name)
	}
	if err != nil {
		logging.Errorf("updater: %v", err)
		return
	}
	core.ClearUpdaterAvailable(cx)
}

// validChannel reports whether name is a channel nsgo build's -release-channel accepts: a letter or digit, then letters, digits, periods, hyphens and underscores, since WinSparkle's channel names its appcast's file. SetChannel refuses other names, which no release could be published on.
func validChannel(name string) bool {
	for i := range len(name) {
		c := name[i]
		switch {
		case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9':
		case i > 0 && (c == '.' || c == '-' || c == '_'):
		default:
			return false
		}
	}
	return true
}

// releaseChannels reports whether s's updater reads a feed where release channels and phased rollouts apply: Sparkle, WinSparkle, and the release manifest's reader on direct Linux, Windows, Android and macOS builds. Apple App Store builds, which report ManagedPage and keep their preferences in the partition, look the app up in the store instead.
func releaseChannels(cx *core.Scope, s core.UpdaterState) bool {
	if s.Managed != ManagedSelf && s.Managed != ManagedPage {
		return false
	}
	if s.NativePreferences {
		return true
	}
	switch cx.Env().OS() {
	case core.OSIOS:
		return false
	case core.OSMacOS:
		// A direct build reads the release manifest; an App Store build looks the app up in the store.
		return s.ReadsManifest
	}
	return true
}

// rolloutID is the installation's random identifier, kept in the updater's partition, whose group decides when a phased rollout reaches it.
func rolloutID(cx *core.Scope) uint32 {
	storage := scheduleStorage(cx)
	if value, ok := storage.GetItem(rolloutKey); ok {
		if id, err := strconv.ParseUint(value, 10, 32); err == nil {
			return uint32(id)
		}
	}
	id := rand.Uint32()
	if err := storage.SetItem(rolloutKey, strconv.FormatUint(uint64(id), 10)); err != nil {
		logging.Errorf("updater: %v", err)
	}
	return id
}

// SetAutomaticDownloads persists the user's choice of whether a check in the background downloads what it finds without asking: Linux, Windows and macOS then install it as the app quits (InstallOnQuit), Android, whose installer the user confirms, offers to install it, and Sparkle, which keeps the choice itself in macOS builds without a release manifest, installs it as the app quits. Copies that download nothing, which report it false, and WinSparkle ignore it.
func SetAutomaticDownloads(cx *core.Scope, on bool) {
	s := core.UpdaterStatus(cx)
	switch {
	case s.Managed != ManagedSelf:
	case s.NativePreferences:
		if cx.Env().OS() == core.OSMacOS {
			core.SetUpdaterAutomaticDownloads(cx, on)
		}
	case installs(cx):
		if err := scheduleStorage(cx).SetItem(automaticDownloadsKey, strconv.FormatBool(on)); err != nil {
			logging.Errorf("updater: %v", err)
		}
	}
}

// scheduleStorage gets the private partition without moving a caller's bindings under a new owner: GetItem below this call still tracks that caller.
func scheduleStorage(cx *core.Scope) core.Storage {
	part := cx.Child()
	var storage core.Storage
	part.Run(func() { part.ProvideStorage(schedulePartition, 0); storage = part.Storage() })
	part.Dispose()
	return storage
}

// installs reports whether the app downloads and installs packages itself: on Linux and Android, on Windows where it updates itself in Go rather than with WinSparkle, which keeps its own preferences, and in direct macOS builds that read the release manifest, not a web build that runs as them (core.Env.Simulated).
func installs(cx *core.Scope) bool {
	if cx.Env().Simulated() {
		return false
	}
	switch cx.Env().OS() {
	case core.OSLinux, core.OSAndroid:
		return true
	case core.OSWindows:
		return !core.UpdaterStatus(cx).NativePreferences
	case core.OSMacOS:
		return core.UpdaterStatus(cx).ReadsManifest
	}
	return false
}

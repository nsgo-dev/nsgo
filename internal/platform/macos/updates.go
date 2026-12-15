//go:build darwin && !ios && !nsgo_steam && !nsgo_noupdates

package macos

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/updatedownload"
	"github.com/nsgo-dev/nsgo/internal/platform/updatefeed"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
)

const sparkleEnabled = true

var sparkleConfig updates.Config
var sparkleFailure string
var sparkleDelegate objc.ID
var sparkleFound, sparkleNotes string

// ownUpdates is set when the app checks the release manifest and installs from it itself (updates.Config.ReadsManifest) rather than through Sparkle, which it then never loads; checkUpdates runs its check from the default menu, and updateStaged hands a staged update on to be applied as the app exits.
var (
	ownUpdates   bool
	checkUpdates func()
	updateStaged func(bundle, staged string)
)

// stageTimeout bounds staging an update: attaching its disk image, copying and verifying the app.
const stageTimeout = 10 * time.Minute

// channelDefault is the user defaults key that keeps the release channel the user chose, which Sparkle's delegate allows besides the default stream.
const channelDefault = "NSGoReleaseChannel"

// ResolveUpdates finds out, once as the app starts, where the running copy came from, its app bundle, and, for a direct build that reads the release manifest, how it updates, which decide, the app's update policy, chooses (updates.ResolveMac).
func ResolveUpdates(c updates.Config, decide func(driver.UpdateOrigin) driver.UpdateAction) updates.Config {
	exe, _ := os.Executable()
	return updates.ResolveMac(c, exe, decide)
}

// sparkleChannel reads the release channel the user chose, "" for the default stream.
func sparkleChannel() string {
	defaults := objc.ID(apple.Class("NSUserDefaults")).Send(sel("standardUserDefaults"))
	return apple.GoString(defaults.Send(sel("stringForKey:"), apple.NSString(channelDefault)))
}

// startUpdater starts the app's updater before the engine's first view: for a build that reads the release manifest the HTTP client its checks and downloads use, else Sparkle.
func startUpdater(opts Options) {
	c := opts.Updates
	sparkleConfig = c
	sparkleFailure = ""
	sparkleFound, sparkleNotes = "", ""
	ownUpdates, checkUpdates, updateStaged = c.ReadsManifest(), opts.CheckForUpdates, opts.UpdateStaged
	if ownUpdates {
		if c.Checks(false) {
			apple.EnableHTTPToFile()
			updatedownload.Enable()
		}
		return
	}
	startSparkle(c)
}

// startSparkle starts Sparkle, for a direct build that reads no release manifest.
func startSparkle(c updates.Config) {
	if !c.Checks(false) {
		return
	}
	main := objc.ID(apple.Class("NSBundle")).Send(sel("mainBundle"))
	path := apple.GoString(main.Send(sel("privateFrameworksPath"))) + "/Sparkle.framework"
	framework := objc.ID(apple.Class("NSBundle")).Send(sel("bundleWithPath:"), apple.NSString(path))
	controller := objc.Class(0)
	if framework != 0 && objc.Send[bool](framework, sel("load")) {
		controller = apple.Class("SPUStandardUpdaterController")
	}
	if controller == 0 {
		sparkleFailure = "updates: this direct build's Sparkle.framework could not be loaded"
		logging.Errorf("nsgo: %s: %s", sparkleFailure, path)
		return
	}
	cls := register("NsgoUpdaterDelegate", apple.Class("NSObject"), []*objc.Protocol{objc.GetProtocol("SPUUpdaterDelegate")}, []objc.MethodDef{
		{Cmd: sel("updater:didFindValidUpdate:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID, item objc.ID) {
			sparkleFound = apple.GoString(item.Send(sel("displayVersionString")))
			sparkleNotes = updates.NotesText(apple.GoString(item.Send(sel("itemDescription"))))
			reportSparkle()
		}},
		{Cmd: sel("updaterDidNotFindUpdate:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) { sparkleFound, sparkleNotes = "", ""; reportSparkle() }},
		{Cmd: sel("updater:didAbortWithError:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID, _ objc.ID) { apple.OnMain(reportSparkle) }},
		{Cmd: sel("updaterSettingsChanged:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) { apple.OnMain(reportSparkle) }},
		{Cmd: sel("allowedChannelsForUpdater:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) objc.ID {
			set := objc.ID(apple.Class("NSSet"))
			if channel := sparkleChannel(); channel != "" {
				return set.Send(sel("setWithObject:"), apple.NSString(channel))
			}
			return set.Send(sel("set"))
		}},
	})
	sparkleDelegate = objc.ID(cls).Send(selAlloc).Send(sel("init"))
	sparkle = objc.ID(controller).Send(selAlloc).Send(sel("initWithStartingUpdater:updaterDelegate:userDriverDelegate:"), true, sparkleDelegate, objc.ID(0))
	center := objc.ID(apple.Class("NSNotificationCenter")).Send(sel("defaultCenter"))
	center.Send(sel("addObserver:selector:name:object:"), sparkleDelegate, sel("updaterSettingsChanged:"), apple.NSString("NSUserDefaultsDidChangeNotification"), objc.ID(0))
}

// updatesMenu reports whether the default menu offers Check for Updates…: where Sparkle runs, or the app checks the release manifest itself and gave the check to run.
func updatesMenu() bool {
	return sparkle != 0 || ownUpdates && checkUpdates != nil && sparkleConfig.Checks(false)
}

var updatesTarget objc.ID

// updatesMenuTarget is what Check for Updates… sends checkForUpdates: to: Sparkle's controller, or an object of NSGo's that runs the app's check.
func updatesMenuTarget() objc.ID {
	if sparkle != 0 {
		return sparkle
	}
	if updatesTarget == 0 {
		cls := register("NsgoUpdatesMenuTarget", apple.Class("NSObject"), nil, []objc.MethodDef{
			{Cmd: sel("checkForUpdates:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) {
				if checkUpdates != nil {
					checkUpdates()
				}
			}},
		})
		updatesTarget = objc.ID(cls).Send(selAlloc).Send(sel("init"))
	}
	return updatesTarget
}

func sparkleStatus() driver.UpdaterState {
	appStore := sparkleConfig.Channel == "store"
	state := sparkleConfig.State(appStore)
	if appStore {
		return state
	}
	if ownUpdates {
		// package updater keeps the preferences and the schedule, as on Linux.
		state.ReadsManifest = true
		return state
	}
	state.NativePreferences = true
	if sparkleFailure != "" {
		state.Managed = driver.UpdateManagedUnavailable
	}
	if sparkle == 0 {
		return state
	}
	updater := sparkle.Send(sel("updater"))
	state.AutomaticChecks = objc.Send[bool](updater, sel("automaticallyChecksForUpdates"))
	state.AutomaticDownloads = objc.Send[bool](updater, sel("automaticallyDownloadsUpdates"))
	state.Channel = sparkleChannel()
	if date := updater.Send(sel("lastUpdateCheckDate")); date != 0 {
		state.LastCheck = time.UnixMilli(int64(objc.Send[float64](date, sel("timeIntervalSince1970")) * 1000))
	}
	state.Available, state.Notes = sparkleFound, sparkleNotes
	return state
}

func reportSparkle() {
	state := sparkleStatus()
	for surface := range surfaces {
		if surface.engine != nil {
			surface.engine.Dispatch(driver.Event{Kind: driver.EventUpdate, Data: &state})
		}
	}
}

func (s *surface) setUpdatePreference(p *driver.UpdatePreference) {
	if sparkle == 0 {
		return
	}
	updater := sparkle.Send(sel("updater"))
	if p.AutomaticChecks != nil {
		updater.Send(sel("setAutomaticallyChecksForUpdates:"), *p.AutomaticChecks)
	}
	if p.AutomaticDownloads != nil {
		updater.Send(sel("setAutomaticallyDownloadsUpdates:"), *p.AutomaticDownloads)
	}
	channelChanged := false
	if p.Channel != nil && *p.Channel != sparkleChannel() {
		channelChanged = true
		sparkleFound, sparkleNotes = "", ""
		defaults := objc.ID(apple.Class("NSUserDefaults")).Send(sel("standardUserDefaults"))
		if *p.Channel == "" {
			defaults.Send(sel("removeObjectForKey:"), apple.NSString(channelDefault))
		} else {
			defaults.Send(sel("setObject:forKey:"), apple.NSString(*p.Channel), apple.NSString(channelDefault))
		}
	}
	reportSparkle()
	if channelChanged && objc.Send[bool](updater, sel("automaticallyChecksForUpdates")) {
		updater.Send(sel("checkForUpdatesInBackground"))
	}
}

// checkForUpdates answers a check: the Mac App Store's for a store build, the release manifest's, read off the main thread, for one that reads it, choosing the disk image or zip the update policy has the copy install, else Sparkle's, which shows what it finds itself.
func (s *surface) checkForUpdates(background bool, id uint32, r driver.UpdateRequest) {
	if sparkleConfig.Channel == "store" {
		apple.CheckAppStore(sparkleConfig, true, id, s.engine.Dispatch)
		return
	}
	if ownUpdates {
		c := sparkleConfig
		updates.Answer(id, func(ctx context.Context) driver.Update {
			return updatefeed.Find(ctx, c, r, updatefeed.Mac(c))
		}, s.engine.Dispatch)
		return
	}
	state := sparkleStatus()
	update := driver.Update{App: sparkleConfig.App, Current: sparkleConfig.Version, Managed: state.Managed, Store: state.Store, Err: sparkleFailure}
	ev := driver.Event{Kind: driver.EventUpdate, Count: id, Data: &update}
	if sparkle != 0 {
		ev.Finished = true
		if background {
			sparkle.Send(sel("updater")).Send(sel("checkForUpdatesInBackground"))
		} else {
			sparkle.Send(sel("checkForUpdates:"), objc.ID(0))
		}
	}
	s.engine.Dispatch(ev)
}

// installPackage stages the update in the verified package at path off the main thread (installUpdate) and answers request id once it is staged, to be applied as the app exits.
func (s *surface) installPackage(id uint32, path string) {
	if !ownUpdates {
		s.engine.Dispatch(driver.NoPackageInstaller(id))
		return
	}
	dispatch, c, staged := s.engine.Dispatch, sparkleConfig, updateStaged
	go func() {
		err := installUpdate(c, path, staged)
		ev := driver.Event{Kind: driver.EventFiles, Count: id, Finished: err == nil}
		if err != nil {
			ev.Text = err.Error()
		}
		dispatch(ev)
	}()
}

// installUpdate stages the disk image or zip at path, which updatedownload verified against the release manifest's SHA-256, beside the running app's bundle (updates.StageMacUpdate), when the update policy has the copy replace its bundle, and hands the staged bundle to staged, which swaps it in once the app has exited.
func installUpdate(c updates.Config, path string, staged func(bundle, staged string)) error {
	if _, ok := updatedownload.LookupVerified(path); !ok {
		return errors.New("updater: package was not verified by the updater")
	}
	defer updatedownload.ForgetVerified(path)
	if c.Action != driver.UpdateActionReplace || c.Origin.Kind != driver.UpdateOriginBundle || !c.Origin.Writable {
		return errors.New("updater: the update policy does not replace this copy")
	}
	if staged == nil {
		return errors.New("updater: this app cannot apply an update as it quits")
	}
	ctx, cancel := context.WithTimeout(context.Background(), stageTimeout)
	defer cancel()
	running, err := updates.MacIdentityOf(ctx, c.Origin.Path)
	if err != nil {
		return err
	}
	next, err := updates.StageMacUpdate(ctx, path, c.Origin.Path, running, c.CurrentBuild())
	if err != nil {
		return err
	}
	staged(c.Origin.Path, next)
	return nil
}

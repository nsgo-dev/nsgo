//go:build windows && !nsgo_steam && !nsgo_noupdates

package windows

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync/atomic"

	"golang.org/x/sys/windows/registry"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/updatedownload"
	"github.com/nsgo-dev/nsgo/internal/platform/updatefeed"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
)

// ownUpdates is true when the app updates itself in Go from the release manifest (updates.Config.OwnUpdater), as every direct build nsgo build makes does, rather than with WinSparkle from the appcast: a check reads the manifest through the app's mirrors (updatefeed), package updater downloads and verifies the package it lists, and installPackage runs the release's setup once the app quits or replaces a portable executable.
var ownUpdates bool

// ResolveUpdates finds out, once as the app starts, where the running copy came from and how it updates, which decide, the app's update policy, chooses (updates.ResolveWindows): a copy in the directory NSGo's setup registered for the current user is the setup's, any other a portable executable. Only a build that updates itself in Go asks.
func ResolveUpdates(c updates.Config, decide func(driver.UpdateOrigin) driver.UpdateAction) updates.Config {
	if !c.OwnUpdater() {
		return c
	}
	exe, _ := os.Executable()
	return updates.ResolveWindows(c, exe, setupLocation(c.ID), updates.DirWritable, decide)
}

// setupLocation is the directory NSGo's setup registered the app with id as installed in, for the current user, under the uninstall key it shares with the app's earlier NSIS installers; "" for none.
func setupLocation(id string) string {
	if id == "" {
		return ""
	}
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Uninstall\`+id, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer key.Close()
	dir, _, err := key.GetStringValue("InstallLocation")
	if err != nil {
		return ""
	}
	return dir
}

func prepareUpdates(c updates.Config, hwnd uintptr) {
	ownUpdates = c.OwnUpdater()
	if !ownUpdates {
		prepareWinSparkle(c, hwnd)
		return
	}
	winUpdateConfig, winUpdateFailure = c, ""
	// An update that replaced this portable executable moved the one it replaced aside; the process that ran it has exited by now (restart.Await).
	if err := updates.RemoveOldExecutable(c.Origin.Path); err != nil {
		logging.Warnf("nsgo: updates: %v", err)
	}
	if c.Checks(false) {
		enableHTTP()
		enableHTTPToFile()
		if !c.PageOnly {
			updatedownload.Enable()
		}
	}
}

func startUpdates(c updates.Config, w *window, lang func() string) {
	if !ownUpdates {
		startWinSparkle(c, w, lang)
	}
}

func stopUpdates() {
	if !ownUpdates {
		stopWinSparkle()
	}
}

func updaterStatus() driver.UpdaterState {
	if !ownUpdates {
		return winSparkleStatus()
	}
	return winUpdateConfig.State(false)
}

func (w *window) setUpdatePreference(p *driver.UpdatePreference) {
	if !ownUpdates {
		w.setWinSparklePreference(p)
	}
	// Package updater keeps the preferences of an app that updates itself in Go.
}

func (w *window) checkForUpdates(background bool, id uint32, r driver.UpdateRequest) {
	if !ownUpdates {
		w.checkWinSparkle(background, id)
		return
	}
	c := winUpdateConfig
	updates.Answer(id, func(ctx context.Context) driver.Update {
		return updatefeed.Find(ctx, c, r, updatefeed.Windows(c))
	}, w.engine.Dispatch)
}

func (w *window) installPackage(id uint32, path string) {
	if !ownUpdates {
		w.engine.Dispatch(driver.NoPackageInstaller(id))
		return
	}
	c, dispatch := winUpdateConfig, w.engine.Dispatch
	go func() {
		err := installUpdate(c, path)
		ev := driver.Event{Kind: driver.EventFiles, Count: id, Finished: err == nil}
		if err != nil {
			ev.Text = err.Error()
		}
		dispatch(ev)
	}()
}

// installUpdate installs the package at path, which package updater downloaded and verified against the release manifest, as the update policy chose for c's copy: the release's setup becomes what restarting the app runs, so it runs once the app's quit request handlers approve the restart package updater asks for next, or as the app exits without restarting (RunStagedSetup), and a portable executable takes the running one's place now, to start at the next launch. A package the updater did not verify, or one the policy did not choose, fails closed.
func installUpdate(c updates.Config, path string) error {
	verified, ok := updatedownload.LookupVerified(path)
	if !ok {
		return errors.New("updater: package was not verified by the updater")
	}
	defer updatedownload.ForgetVerified(path)
	switch {
	case c.PageOnly:
	case c.Action == driver.UpdateActionPackage && c.Origin.Manager == driver.SetupManager:
		restarter := setupRestarter{setup: path}
		switch prev := driver.AppRestarter.(type) {
		case setupRestarter:
			restarter.then = prev.then
		case driver.Restarter:
			restarter.then = prev
		}
		driver.AppRestarter = restarter
		stagedSetup.Store(&path)
		return nil
	case c.Action == driver.UpdateActionReplace && c.Origin.Kind == driver.UpdateOriginPortable:
		if err := updates.ReplaceExecutable(path, c.Origin.Path, verified.SHA256); err != nil {
			return err
		}
		if err := os.Remove(path); err != nil {
			logging.Warnf("nsgo: updates: %v", err)
		}
		return nil
	}
	return errors.New("updater: the update policy does not install this package over this copy")
}

// restartAfter is the variable internal/restart names the exiting process in, which NSGo's setup waits for before it closes the app's processes.
const restartAfter = "NSGO_RESTART_AFTER"

// setupRestarter restarts an app whose update is the release's setup by running that setup quietly, /S, which replaces the installed files once this process exits and starts the app again, /RELAUNCH. If the setup cannot start, then restarts the app as it was.
type setupRestarter struct {
	setup string
	then  driver.Restarter
}

func (r setupRestarter) RestartApp(args []string) error {
	stagedSetup.Store(nil)
	err := startSetup(r.setup, "/S", "/RELAUNCH")
	if err == nil {
		return nil
	}
	if r.then == nil {
		return err
	}
	logging.Errorf("nsgo: %v", err)
	return r.then.RestartApp(args)
}

// stagedSetup is the release's setup installUpdate staged, until a restart runs it.
var stagedSetup atomic.Pointer[string]

// RunStagedSetup runs the release's setup installUpdate staged quietly, /S, once the app exits without restarting, as when a quit request handler cancelled the restart package updater asked for and the app later quits, or the app installs the update as it quits (updater.InstallOnQuit); it does not start the app again. It runs none as the session ends, which could stop the setup half done.
func RunStagedSetup() {
	setup := stagedSetup.Swap(nil)
	if setup == nil || sessionEnded.Load() {
		return
	}
	if err := startSetup(*setup, "/S"); err != nil {
		logging.Errorf("nsgo: %v", err)
	}
}

// startSetup starts setup with args, telling it this process, which it waits for before it closes the app's processes.
func startSetup(setup string, args ...string) error {
	cmd := exec.Command(setup, args...)
	cmd.Dir = filepath.Dir(setup)
	cmd.Env = append(os.Environ(), restartAfter+"="+strconv.Itoa(os.Getpid()))
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("updates: start the release's setup: %w", err)
	}
	return cmd.Process.Release()
}

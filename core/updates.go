package core

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// UpdateCheck is what the platform's updater answers CheckForUpdates
// with.
type UpdateCheck struct {
	// Shown says the platform's own updater showed what it found in its
	// windows, as Sparkle on macOS and WinSparkle on Windows do: they
	// offer the newer version, install it and restart the app. Version metadata arrives separately through updater.Status; capability is still set.
	Shown bool
	// Restart is updater's signal that the platform has an update ready to apply by restarting. Version may be empty when the platform hides it.
	Restart bool
	// Managed and Store are updater.CapabilityOf's synchronous capability.
	Managed UpdaterManaged
	Store   string
	// App and Current are the app's name and running version.
	App, Current string
	// Version is the newer version found, "" when Current is the newest or Restart is true and the platform exposes no version label, and URL the page that gets it: the App Store's on iOS, the release's elsewhere.
	Version, URL string
	// Notes are Version's release notes as plain text, "" when its feed has none.
	Notes string
	// Download is the package for Version at its origin, when this target can install it itself, and Sources where it is read from, in order: the mirrors, then Download. SHA256 and Size, which the verified release manifest lists, decide whether the bytes read are the package.
	Download string
	Sources  []string
	SHA256   string
	Size     int64
	// Source and Accepted are what package updater keeps for its next check (UpdateRequest).
	Source   string
	Accepted map[string]string
	// Releases lists, where the platform's feed says, the releases since Current, newest first: Version's own first, then those it supersedes.
	Releases []UpdateRelease
	// Err says why the updater could not check.
	Err error
}

// UpdateRelease is the core's part of updater.Release.
type UpdateRelease struct {
	Version, Build, Channel string
	Published               time.Time
	Page, Notes             string
}

// UpdateDownloadProgress reports bytes received by DownloadUpdate.
type UpdateDownloadProgress struct{ Loaded, Total int64 }

// UpdatePhase is what an in-app update is doing on Linux, Windows and Android
// (package updater).
type UpdatePhase uint8

const (
	// UpdateIdle says no update is downloading or installing.
	UpdateIdle UpdatePhase = iota
	// UpdateDownloading says an update package is streaming to disk.
	UpdateDownloading
	// UpdateInstalling says the verified package has been handed to the
	// platform installer.
	UpdateInstalling
	// UpdateReady says a verified package is staged and waits to be installed (InstallStagedUpdate).
	UpdateReady
)

// UpdateActive reports whether an in-app update download or install is
// currently running for this app (package updater), without subscribing.
func (cx *Scope) UpdateActive() bool {
	return cx.rt.updateActive.Load()
}

// setUpdaterProgress records an in-app update's phase and bytes in the updater's tracked state (UpdaterStatus), keeping what the platform reported.
func (cx *Scope) setUpdaterProgress(phase UpdatePhase, loaded, total int64) {
	state := cx.rt.updater.GetUntracked()
	state.Phase, state.Loaded, state.Total = phase, loaded, total
	cx.rt.updater.Set(state)
}

// DownloadUpdate stages an update through the platform's HTTP client.
func DownloadUpdate(ctx context.Context, update UpdateCheck, dir string, progress func(UpdateDownloadProgress)) (string, error) {
	if driver.UpdateDownload == nil {
		return "", errors.New("core: update download is unavailable")
	}
	d := driver.Update{App: update.App, Current: update.Current, Version: update.Version, URL: update.URL, Notes: update.Notes,
		Download: update.Download, Sources: update.Sources, SHA256: update.SHA256, Size: update.Size}
	path, err := driver.UpdateDownload(ctx, d, dir, func(p driver.UpdateDownloadProgress) {
		if progress != nil {
			progress(UpdateDownloadProgress(p))
		}
	})
	return path, err
}

// InstallUpdate is the core's part of updater.Install. It hands a verified
// package to the platform's installer and reports completion or handoff.
func InstallUpdate(cx *Scope, path string, done func(error)) {
	cx.installPackage(SharedFile{Path: path}, func(installed bool, err error) {
		if err == nil && !installed {
			err = errors.New("core: update installer did not start")
		}
		if done != nil {
			done(err)
		}
	})
}

// updateDownloadStallTimeout cancels DownloadUpdateInBackground's download
// when no bytes arrive for this duration. A slow download that keeps making
// progress is never cancelled. Tests may override it.
var (
	updateDownloadStallMu      sync.RWMutex
	updateDownloadStallTimeout = 60 * time.Second
)

func getUpdateDownloadStallTimeout() time.Duration {
	updateDownloadStallMu.RLock()
	d := updateDownloadStallTimeout
	updateDownloadStallMu.RUnlock()
	if d <= 0 {
		return 60 * time.Second
	}
	return d
}

// stagedUpdate is the update DownloadUpdateInBackground staged, which waits to be installed: its package's path, "" for one the platform prepared itself (UpdateCheck.Restart).
type stagedUpdate struct {
	update UpdateCheck
	path   string
}

// StagedUpdate is the update DownloadUpdateInBackground staged and its package's path, if one waits to be installed (package updater).
func StagedUpdate(cx *Scope) (UpdateCheck, string, bool) {
	s := cx.rt.updateStaged
	if s == nil {
		return UpdateCheck{}, "", false
	}
	return s.update, s.path, true
}

// DiscardStagedUpdate forgets the staged update, if any, and any install on quit, as when a check finds the app up to date (package updater); it leaves its file to the caller.
func DiscardStagedUpdate(cx *Scope) {
	rt := cx.rt
	rt.updateOnQuit = nil
	if rt.updateStaged == nil {
		return
	}
	rt.updateStaged = nil
	if rt.updater.GetUntracked().Phase == UpdateReady {
		rt.root.setUpdaterProgress(UpdateIdle, 0, 0)
	}
}

// DownloadUpdateInBackground is the core's part of updater.Download: off the graph's goroutine it streams and verifies update's package into dir (DownloadUpdate), cancelling only if no bytes arrive for updateDownloadStallTimeout, reporting download progress to UpdaterStatus and SetTaskProgress, and stages it, replacing any staged before, for InstallStagedUpdate, with UpdaterStatus's Phase UpdateReady. An update the platform prepared itself (UpdateCheck.Restart) stages at once, with no package. The work belongs to the app's root scope rather than cx, so it finishes though the scope that asked is disposed meanwhile; done runs on the graph's goroutine under the root scope, which it is given, with the package's path and what failed.
func DownloadUpdateInBackground(cx *Scope, update UpdateCheck, dir string, done func(app *Scope, path string, err error)) {
	app := cx.rt.root
	rt := app.rt
	if update.Restart {
		rt.updateStaged = &stagedUpdate{update: update}
		app.setUpdaterProgress(UpdateReady, 0, 0)
		done(app, "", nil)
		return
	}
	rt.updateActive.Store(true)
	rt.updateStaged, rt.updateOnQuit = nil, nil
	initialTotal := max(update.Size, 0)
	app.setUpdaterProgress(UpdateDownloading, 0, initialTotal)
	app.SetTaskProgress(TaskProgress{State: TaskProgressIndeterminate})
	stallTimeout := getUpdateDownloadStallTimeout()

	go func() {
		ctx, cancel := context.WithCancelCause(context.Background())
		var (
			mu         sync.Mutex
			latest     UpdateDownloadProgress
			lastLoaded int64
			posted     bool
			finished   bool
			stalled    bool
		)
		timer := time.AfterFunc(stallTimeout, func() {
			mu.Lock()
			if finished {
				mu.Unlock()
				return
			}
			stalled = true
			mu.Unlock()
			cancel(fmt.Errorf("core: update download stalled for %s", stallTimeout))
		})
		onProgress := func(p UpdateDownloadProgress) {
			mu.Lock()
			if finished || stalled {
				mu.Unlock()
				return
			}
			if p.Loaded > 0 && p.Loaded != lastLoaded {
				lastLoaded = p.Loaded
				timer.Reset(stallTimeout)
			}
			latest = p
			if posted {
				mu.Unlock()
				return
			}
			posted = true
			mu.Unlock()
			app.Post(func() {
				mu.Lock()
				doneNow := finished
				cur := latest
				posted = false
				mu.Unlock()
				if doneNow {
					return
				}
				loaded := max(cur.Loaded, 0)
				total := cur.Total
				if total <= 0 {
					total = initialTotal
				}
				app.setUpdaterProgress(UpdateDownloading, loaded, max(total, 0))
				if state := rt.updater.GetUntracked(); state.Total > 0 {
					app.SetTaskProgress(TaskProgress{State: TaskProgressNormal, Value: state.Fraction()})
				} else {
					app.SetTaskProgress(TaskProgress{State: TaskProgressIndeterminate})
				}
			})
		}

		path, err := DownloadUpdate(ctx, update, dir, onProgress)
		timer.Stop()

		mu.Lock()
		finished = true
		didStall := stalled
		cur := latest
		mu.Unlock()

		if err != nil && didStall {
			if cause := context.Cause(ctx); cause != nil {
				err = cause
			}
		}
		cancel(nil)

		app.Post(func() {
			rt.updateActive.Store(false)
			app.SetTaskProgress(TaskProgress{State: TaskProgressNone})
			if err != nil {
				app.setUpdaterProgress(UpdateIdle, 0, 0)
				done(app, path, err)
				return
			}
			total := max(cur.Total, initialTotal)
			rt.updateStaged = &stagedUpdate{update: update, path: path}
			app.setUpdaterProgress(UpdateReady, max(cur.Loaded, total), total)
			done(app, path, nil)
		})
	}()
}

// InstallStagedUpdate is the core's part of updater.Install: it hands the package DownloadUpdateInBackground staged to the platform's installer (InstallUpdate), with UpdaterStatus's Phase UpdateInstalling meanwhile. done runs on the graph's goroutine under the root scope, which it is given, with the update and its package's path and what failed, nil once Linux's installer finished, Windows replaced its portable executable or staged its setup for the restart, or Android's installer started, which forgets the staged update; a failed install keeps it staged. An update the platform prepared itself has nothing to install, and done hears it at once for the caller to restart.
func InstallStagedUpdate(cx *Scope, done func(app *Scope, update UpdateCheck, path string, err error)) {
	app := cx.rt.root
	rt := app.rt
	s := rt.updateStaged
	switch {
	case rt.updateActive.Load():
		done(app, UpdateCheck{}, "", errors.New("core: an update is already downloading or installing"))
		return
	case s == nil:
		done(app, UpdateCheck{}, "", errors.New("core: no update is ready to install"))
		return
	case s.path == "":
		rt.updateStaged, rt.updateOnQuit = nil, nil
		app.setUpdaterProgress(UpdateIdle, 0, 0)
		done(app, s.update, "", nil)
		return
	}
	rt.updateActive.Store(true)
	state := rt.updater.GetUntracked()
	app.setUpdaterProgress(UpdateInstalling, state.Loaded, state.Total)
	app.SetTaskProgress(TaskProgress{State: TaskProgressIndeterminate})
	InstallUpdate(app, s.path, func(err error) {
		rt.updateActive.Store(false)
		app.SetTaskProgress(TaskProgress{State: TaskProgressNone})
		if err != nil {
			app.setUpdaterProgress(UpdateReady, state.Loaded, state.Total)
		} else {
			if rt.updateStaged == s {
				rt.updateStaged, rt.updateOnQuit = nil, nil
			}
			app.setUpdaterProgress(UpdateIdle, 0, 0)
		}
		done(app, s.update, s.path, err)
	})
}

// InstallStagedUpdateOnQuit is the core's part of updater.InstallOnQuit: once every OnQuitRequest handler approved a quit the user or the system asks for, or RequestQuit or RequestRestart, but before the app quits, it installs the staged update (InstallStagedUpdate) and done hears the result; the app quits either way. A forced quit, as at logout, and Quit, which asks no handler, leave it staged. A new download or DiscardStagedUpdate cancels it, as does nil done.
func InstallStagedUpdateOnQuit(cx *Scope, done func(app *Scope, update UpdateCheck, path string, err error)) {
	cx.rt.updateOnQuit = done
}

// installOnQuit installs the staged update for an approved quit, then replies; without one it replies at once.
func (rt *runtime) installOnQuit(reply func(bool)) {
	done := rt.updateOnQuit
	if done == nil || rt.updateStaged == nil || rt.root == nil {
		reply(true)
		return
	}
	rt.updateOnQuit = nil
	InstallStagedUpdate(rt.root, func(app *Scope, update UpdateCheck, path string, err error) {
		done(app, update, path, err)
		reply(true)
	})
}

// UpdateRequest is what CheckForUpdates asks the platform's updater: Background checks quietly and applies phased rollouts to the installation RolloutID identifies; Channel is the release channel the user opted into, "" for the default stream only. Sparkle and WinSparkle keep their own channel and rollout group, so only Background reaches them.
//
// Where the backend reads the release manifest itself (Linux, Windows and Android), Mirrors are the https URL prefixes it reads the manifest and packages through before their origin, nil for nsgo.yaml's updates.mirrors; Source is the source that served the last check, tried first, and Accepted the newest build each manifest listed when last accepted, so an older one is refused, both as the last UpdateCheck carried them.
type UpdateRequest struct {
	Background bool
	Channel    string
	RolloutID  uint32
	Mirrors    []string
	Source     string
	Accepted   map[string]string
}

// CheckForUpdates is the core's part of updater.Check and updater.CheckInBackground, which apps use: it asks the platform's updater for a newer version of the app as r says, and done hears its answer. A platform with no updater, such as the web, never answers.
func (cx *Scope) CheckForUpdates(r UpdateRequest, done func(UpdateCheck)) {
	t := cx.tree()
	if t == nil {
		return
	}
	item := driver.MountItem{Kind: driver.ItemCheckForUpdates, On: r.Background,
		Payload: &driver.UpdateRequest{Channel: r.Channel, Phased: r.Background, RolloutID: r.RolloutID, Mirrors: r.Mirrors, Source: r.Source, Accepted: r.Accepted}}
	t.request(cx, item, func(ev driver.Event) {
		c := UpdateCheck{Shown: ev.Finished}
		if u, ok := ev.Data.(*driver.Update); ok && u != nil {
			c.Restart = u.Restart
			c.Managed, c.Store = UpdaterManaged(u.Managed), u.Store
			c.App, c.Current, c.Version, c.URL, c.Notes = u.App, u.Current, u.Version, u.URL, u.Notes
			c.Download, c.Sources, c.SHA256, c.Size = u.Download, u.Sources, u.SHA256, u.Size
			c.Source, c.Accepted = u.Source, u.Accepted
			for _, r := range u.Releases {
				c.Releases = append(c.Releases, UpdateRelease(r))
			}
			if u.Err != "" {
				c.Err = errors.New(u.Err)
			}
		}
		done(c)
	})
}

// SetUpdaterHTTP is the core's part of updater/updatehttp's Use: get carries every request for update manifests and packages in place of the platform's HTTP client, nil restoring the platform's. get sends header with one GET of url, follows no redirect, writes the body of a 200 or 206 answer to body while reporting progress, and returns the status and the answer's headers, a redirect's Location among them.
func SetUpdaterHTTP(get func(ctx context.Context, url string, header map[string][]string, body io.Writer, progress func(loaded, total int64)) (status int, respHeader map[string][]string, err error)) {
	driver.SetUpdateHTTP(get)
}

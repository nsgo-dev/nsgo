package core

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestUpdaterStateReportsAreTrackedAcrossScopes(t *testing.T) {
	root := NewRoot(RootOptions{Updater: UpdaterState{Managed: UpdaterSelf}})
	defer root.Dispose()
	tree := NewTree(root, ApproxTextEngine{})
	child := root.Child()
	var got UpdaterState
	child.Effect(func() { got = UpdaterStatus(child) })
	state := driver.UpdaterState{Managed: driver.UpdateManagedSelf, AutomaticChecks: true, Releases: driver.Found("2", "notes"), LastCheck: time.Unix(123, 0)}
	tree.Dispatch(driver.Event{Kind: driver.EventUpdate, Data: &state})
	if len(got.Releases) != 1 || got.Releases[0].Version != "2" || got.Releases[0].Notes[0].Text != "notes" || !got.AutomaticChecks || got.LastCheck.Unix() != 123 {
		t.Fatalf("state=%+v", got)
	}
	child.Dispose()
	if r := UpdaterStatus(root).Releases; len(r) != 1 || r[0].Version != "2" {
		t.Fatal("disposing reader discarded application state")
	}
}

func TestUpdaterReportsKeepTheOriginFoundAtLaunch(t *testing.T) {
	origin := UpdaterOrigin{Kind: UpdaterOriginPackage, Manager: "dpkg", Package: "hello", Path: "/opt/hello/hello"}
	root := NewRoot(RootOptions{Updater: UpdaterState{Managed: UpdaterStore, Store: "dpkg", Origin: origin}})
	defer root.Dispose()
	tree := NewTree(root, ApproxTextEngine{})
	tree.Dispatch(driver.Event{Kind: driver.EventUpdate, Data: &driver.UpdaterState{Managed: driver.UpdateManagedStore, Store: "dpkg", LastCheck: time.Unix(5, 0)}})
	if got := UpdaterStatus(root); got.Origin != origin || got.LastCheck.Unix() != 5 {
		t.Fatalf("a report without an origin left %+v", got)
	}
	other := UpdaterOrigin{Kind: UpdaterOriginAppImage, Path: "/home/u/Hello.AppImage", Writable: true}
	tree.Dispatch(driver.Event{Kind: driver.EventUpdate, Data: &driver.UpdaterState{Managed: driver.UpdateManagedSelf, Origin: other}})
	if got := UpdaterStatus(root).Origin; got != other {
		t.Fatalf("a report naming an origin left %+v", got)
	}
}

func TestClearUpdaterAvailablePreservesProgressAndNotifiesSubscribers(t *testing.T) {
	root := NewRoot(RootOptions{Updater: UpdaterState{
		Managed:  UpdaterSelf,
		Releases: []UpdateRelease{{Version: "2.0-beta1", Notes: []UpdateNotes{{Text: "Beta release notes"}}}},
		Phase:    UpdateDownloading,
		Loaded:   50,
		Total:    100,
	}})
	defer root.Dispose()
	var got UpdaterState
	runs := 0
	root.Effect(func() {
		runs++
		got = UpdaterStatus(root)
	})
	ClearUpdaterAvailable(root)
	if got.Releases != nil {
		t.Fatalf("ClearUpdaterAvailable left %+v", got.Releases)
	}
	if got.Phase != UpdateDownloading || got.Loaded != 50 || got.Total != 100 {
		t.Fatalf("ClearUpdaterAvailable clobbered progress: %+v", got)
	}
	if runs != 2 {
		t.Fatalf("effect ran %d times, want 2", runs)
	}
	// Calling again when already empty is a no-op and does not trigger extra redraws.
	ClearUpdaterAvailable(root)
	if runs != 2 {
		t.Fatalf("second ClearUpdaterAvailable ran effect (%d times)", runs)
	}
}

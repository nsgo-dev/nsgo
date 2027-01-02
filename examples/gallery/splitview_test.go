package main

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestSplitViewPlayground shows mailboxes, messages and a message side by
// side in both forms, follows the visibility knob on non-native desktops, and
// hands the columns to AppKit's NSSplitViewController on macOS and UIKit's
// UISplitViewController on iOS.
func TestSplitViewPlayground(t *testing.T) {
	headless(t)
	app := startDesktop(t, nsgotest.Environment(core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop, Locale: "en-US", ReduceMotion: true}))
	open(app, "SplitView")
	for _, id := range []string{"split-view-sidebar", "split-view-content", "split-view-detail", "split-view-handle-0", "split-view-sidebar-glass"} {
		if !app.Exists("id:" + id) {
			t.Errorf("the %s does not show", id)
		}
	}
	app.Press("id:mailbox-Drafts")
	if !app.Exists("id:split-view-content >> text:Drafts") {
		t.Error("the content does not list the chosen mailbox")
	}
	app.Press("role:tab DetailOnly")
	if app.Exists("id:split-view-sidebar") || app.Exists("id:split-view-content") || !app.Exists("id:split-view-detail") {
		t.Error("DetailOnly shows another column than the detail")
	}
	app.Press("role:tab AllColumns")
	showBase(app, "SplitView")
	if !app.Exists("id:split-view-sidebar >> id:mailbox-Inbox") || !app.Exists("id:split-view-handle-0") {
		t.Error("the base form does not show its columns")
	}
}

func TestSplitViewPlaygroundOnMacOS(t *testing.T) {
	headless(t)
	app := startDesktop(t)
	open(app, "SplitView")
	if !app.Exists("id:split-view-split") {
		t.Fatal("no AppKit split on macOS")
	}
	app.Emit("id:split-view-split", "visibility", "doubleColumn")
	if got := app.Find("id:last-event").Text; got != "OnVisibilityChange(double column)" {
		t.Errorf("the event line says %q", got)
	}
}

func TestSplitViewPlaygroundOnIOS(t *testing.T) {
	headless(t)
	app := startPhone(t)
	openPhone(app, "SplitView")
	if !app.Exists("id:split-view-split") {
		t.Fatal("no UIKit split on iOS")
	}
	app.Emit("id:split-view-split", "compactColumn", 0)
	if got := app.Find("id:last-event").Text; got != "OnVisibilityChange(all)" {
		t.Errorf("the event line says %q", got)
	}
}

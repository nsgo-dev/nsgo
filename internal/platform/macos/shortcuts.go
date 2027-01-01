//go:build darwin && !ios

package macos

import (
	"slices"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// pendingLaunchLinks buffers URLs and Dock shortcut activations that arrive
// before the app's own engine finishes starting in applicationDidFinishLaunching:.
var pendingLaunchLinks []string

// dockShortcutHook lets tests observe shortcut link deliveries without a full
// NSApplication run loop when non-nil.
var dockShortcutHook func(link string)

// startDockShortcuts configures static nsgo.yaml shortcuts for the Dock menu
// and connects core.SetShortcuts on macOS.
func startDockShortcuts(static []driver.AppShortcut) {
	dockMenu.mu.Lock()
	dockMenu.active = true
	dockMenu.static = slices.Clone(static)
	dockMenu.dynamic = nil
	dockMenu.dirty = len(static) > 0
	dockMenu.mu.Unlock()
	if len(static) > 0 {
		syncDockMenu()
	}
	driver.ConnectAppShortcuts(&driver.AppShortcutsHost{
		Set: setMacAppShortcuts,
	})
}

// stopDockShortcuts disconnects core.SetShortcuts and releases any Dock menu
// items when macos.Run finishes.
func stopDockShortcuts() {
	driver.ConnectAppShortcuts(nil)
	dockMenu.mu.Lock()
	dockMenu.active = false
	dockMenu.mu.Unlock()
	clearDockMenu()
}

func setMacAppShortcuts(shortcuts []driver.AppShortcut) error {
	dockMenu.mu.Lock()
	if !dockMenu.active {
		dockMenu.mu.Unlock()
		return driver.ErrShortcutsUnavailable
	}
	dockMenu.dynamic = slices.Clone(shortcuts)
	dockMenu.dirty = true
	dockMenu.mu.Unlock()
	apple.SetIntentShortcuts(shortcuts)

	if apple.IsMainThread() {
		syncDockMenu()
	} else {
		apple.OnMain(syncDockMenu)
	}
	return nil
}

// currentDockMenu returns the up-to-date Dock NSMenu on the main thread for
// applicationDockMenu: and ChooseDockMenu.
func currentDockMenu() objc.ID {
	dockMenu.mu.Lock()
	dirty := dockMenu.dirty
	menu := dockMenu.menu
	dockMenu.mu.Unlock()
	if dirty {
		syncDockMenu()
		dockMenu.mu.Lock()
		menu = dockMenu.menu
		dockMenu.mu.Unlock()
	}
	return menu
}

// syncDockMenu rebuilds dockMenu.menu on the main thread from the current
// SetDockMenu entries and static + dynamic app shortcuts.
func syncDockMenu() {
	apple.WithPool(func() {
		dockMenu.mu.Lock()
		entries := slices.Clone(dockMenu.entries)
		target := dockMenu.target
		shortcuts := driver.MergeAppShortcuts(dockMenu.static, dockMenu.dynamic)
		shTarget := dockMenu.shTarget
		dockMenu.dirty = false
		dockMenu.mu.Unlock()

		var next objc.ID
		if (entries != nil && target != nil) || len(shortcuts) > 0 {
			if entries != nil && target != nil {
				target.ensureMenuTarget()
				next = target.dockSubmenu("", entries)
			} else {
				next = objc.ID(apple.Class("NSMenu")).Send(selAlloc).Send(sel("initWithTitle:"), apple.NSString(""))
			}
			if len(shortcuts) > 0 {
				if shTarget == 0 {
					shTarget = objc.ID(classMenuTarget).Send(selNew)
					dockMenu.mu.Lock()
					if dockMenu.shTarget == 0 {
						dockMenu.shTarget = shTarget
					} else {
						shTarget.Send(selRelease)
						shTarget = dockMenu.shTarget
					}
					dockMenu.mu.Unlock()
				}
				if objc.Send[int](next, sel("numberOfItems")) > 0 {
					sep := objc.ID(apple.Class("NSMenuItem")).Send(sel("separatorItem"))
					sep.Send(selSetIdentifier, ownItem())
					next.Send(sel("addItem:"), sep)
				}
				for _, sc := range shortcuts {
					it := objc.ID(apple.Class("NSMenuItem")).Send(selAlloc).Send(sel("initWithTitle:action:keyEquivalent:"),
						apple.NSString(sc.Title), selDockShortcutChosen, apple.NSString(""))
					it.Send(selSetIdentifier, ownItem())
					it.Send(selSetTarget, shTarget)
					it.Send(sel("setRepresentedObject:"), apple.NSString(sc.Link))
					applyMenuImage(it, sc.Icon, driver.MenuIcon{})
					if sc.Subtitle != "" && objc.Send[bool](it, sel("respondsToSelector:"), sel("setSubtitle:")) {
						it.Send(sel("setSubtitle:"), apple.NSString(sc.Subtitle))
					}
					next.Send(sel("addItem:"), it)
					it.Send(selRelease)
				}
			}
			if target != nil {
				target.directMenu(next)
			}
		}

		dockMenu.mu.Lock()
		old := dockMenu.menu
		dockMenu.menu = next
		dockMenu.mu.Unlock()
		if old != 0 && old != next {
			old.Send(selRelease)
		}
	})
}

// dockShortcutChosen delivers a clicked Dock shortcut's Link to
// core.Scope.OnOpenLinks.
func dockShortcutChosen(_ objc.ID, _ objc.SEL, item objc.ID) {
	if item == 0 {
		return
	}
	rep := item.Send(sel("representedObject"))
	if rep == 0 || !objc.Send[bool](rep, sel("isKindOfClass:"), objc.ID(apple.Class("NSString"))) {
		return
	}
	link := apple.GoString(rep)
	if link == "" {
		return
	}
	if dockShortcutHook != nil {
		dockShortcutHook(link)
	}
	openShortcutLink(link)
}

// openShortcutLink delivers the link of a shortcut, from the Dock's menu or of an App Intent, to core.Scope.OnOpenLinks.
func openShortcutLink(link string) {
	if finished {
		return
	}
	if own == nil || own.engine == nil {
		pendingLaunchLinks = append(pendingLaunchLinks, link)
		return
	}
	deliverLaunch(engine.Launch{Links: []string{link}})
}

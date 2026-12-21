//go:build darwin && !ios

package macos

import (
	"time"
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Tray icons are status items in the menu bar. Their button reports
// primary and secondary clicks (a Control-click is secondary) to the
// surface that added them; an icon that draws itself holds its view's
// surface in the button, which lets the clicks through.

// tray is a status item.
type tray struct {
	cfg   driver.TrayConfig
	item  objc.ID
	owner *surface // the surface that added it, which hears its clicks
	view  *surface // the surface it draws itself with
	// blurred is when a panel shown from it hid as it lost the focus: the
	// click on the icon that made it hide does not show it again.
	blurred time.Time
	// visible is whether the user can see the icon, as last reported: true until found otherwise, as the core starts.
	visible       bool
	stopOcclusion func()
}

// trays are the status items by ID; trayButtons by their button. Only
// the main thread uses them.
var (
	trays       = map[uint32]*tray{}
	trayButtons = map[objc.ID]*tray{}
	classTray   objc.Class
	trayTarget  objc.ID
	selTray     = sel("nsgoTrayClicked:")
	// trayClickButton overrides NSApp.currentEvent during a scripted ClickTray
	// performClick: on the main thread: 1 for primary, 2 for secondary.
	trayClickButton int
)

// applyTray adds, changes or removes the tray icon cfg describes.
func (s *surface) applyTray(cfg driver.TrayConfig) {
	tr := trays[cfg.ID]
	if cfg.Removed {
		if tr != nil {
			tr.remove()
		}
		return
	}
	if tr == nil {
		tr = &tray{owner: s}
		tr.item = ffi.GetID(ffi.GetIDOfFloat(statusBar(), sel("statusItemWithLength:"), float64(-1)), sel("retain"))
		if trayTarget == 0 {
			classTray = register("NsgoTrayTarget", apple.Class("NSObject"), nil, []objc.MethodDef{
				{Cmd: selTray, Fn: trayClicked},
			})
			trayTarget = ffi.GetID(objc.ID(classTray), selNew)
		}
		button := ffi.GetID(tr.item, sel("button"))
		ffi.SendID(button, selSetTarget, trayTarget)
		ffi.SendSel(button, selSetAction, selTray)
		const leftUp, rightUp = 1 << 2, 1 << 4
		ffi.SendUint(button, sel("sendActionOn:"), uint(leftUp|rightUp))
		trays[cfg.ID] = tr
		trayButtons[button] = tr
		// The menu bar hides an item it has no room for, behind a notch or past the other items, by leaving its button's window occluded, and says so only through that window's occlusion.
		tr.visible = true
		center := ffi.GetID(objc.ID(apple.Class("NSNotificationCenter")), sel("defaultCenter"))
		tr.stopOcclusion = apple.Observe(center, apple.Global(appKitPath, "NSWindowDidChangeOcclusionStateNotification"), func(note objc.ID) {
			if tr.item != 0 && ffi.GetID(note, sel("object")) == ffi.GetID(ffi.GetID(tr.item, sel("button")), selWindow) {
				tr.reportVisible()
			}
		})
		// The status bar places the new item after this call returns.
		apple.OnMain(func() {
			if tr.item != 0 {
				tr.reportVisible()
			}
		})
	}
	tr.cfg = cfg
	button := ffi.GetID(tr.item, sel("button"))
	var image objc.ID
	if len(cfg.Icon) > 0 && cfg.View == 0 {
		data := ffi.GetIDOfPtrUint(objc.ID(apple.Class("NSData")), sel("dataWithBytes:length:"), unsafe.Pointer(&cfg.Icon[0]), uint(len(cfg.Icon)))
		image = ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("NSImage")), selAlloc), sel("initWithData:"), data)
		if image != 0 {
			// As tall as the menu bar's icons, keeping its proportions.
			size := ffi.GetSize(image, sel("size"))
			if size.Height > 0 {
				const height = 18
				ffi.SendSize(image, sel("setSize:"), apple.CGSize{Width: size.Width * height / size.Height, Height: height})
			}
			ffi.SendBool(image, sel("setTemplate:"), cfg.Template)
			defer ffi.Send(image, selRelease)
		}
	}
	ffi.SendID(button, sel("setImage:"), image)
	ffi.SendID(button, sel("setTitle:"), apple.NSString(cfg.Title))
	const imageLeft = 2
	ffi.SendInt(button, sel("setImagePosition:"), imageLeft)
	if cfg.Tooltip != "" {
		ffi.SendID(button, sel("setToolTip:"), apple.NSString(cfg.Tooltip))
	} else {
		ffi.SendID(button, sel("setToolTip:"), objc.ID(0))
	}
	if tr.view != nil {
		tr.show(tr.view)
	}
}

// show puts the surface the icon draws itself with in its button.
func (tr *tray) show(view *surface) {
	tr.view = view
	button := ffi.GetID(tr.item, sel("button"))
	size := ffi.GetRect(view.native, selBounds).Size
	// Reserve the drawn view's width as an empty image, so AppKit lays out
	// the title beside it with the menu bar's own spacing and font. A fixed
	// status-item length clips the title and puts it underneath the view.
	image := ffi.GetIDOfSize(ffi.GetID(objc.ID(apple.Class("NSImage")), selAlloc), sel("initWithSize:"), apple.CGSize{Width: size.Width, Height: 18})
	ffi.SendID(button, sel("setImage:"), image)
	ffi.Send(image, selRelease)
	ffi.SendFloat(tr.item, sel("setLength:"), float64(-1))
	if ffi.GetID(view.native, selSuperview) != button {
		ffi.SendID(button, selAddSubview, view.native)
	}
	bounds := ffi.GetRect(button, selBounds)
	icon := ffi.GetRectOfRect(ffi.GetID(button, sel("cell")), sel("imageRectForBounds:"), bounds)
	ffi.SendRect(view.native, selSetFrame, apple.Rect(icon.Origin.X, (bounds.Size.Height-size.Height)/2, size.Width, size.Height))
	view.refresh()
}

// reportVisible tells the engine whether the user can see the icon, when that changed.
func (tr *tray) reportVisible() {
	if tr.owner.engine == nil || tr.owner.closed {
		return
	}
	visible := tr.shown()
	if visible == tr.visible {
		return
	}
	tr.visible = visible
	tr.owner.engine.Dispatch(driver.Event{Kind: driver.EventTrayVisible, Count: tr.cfg.ID, Finished: visible})
}

// shown reports whether the user can see the icon now: the item and its button's window show, and the window is not occluded, as it is behind a notch or below the screen where the menu bar puts an item it has no room for.
func (tr *tray) shown() bool {
	const occlusionVisible = 1 << 1
	window := ffi.GetID(ffi.GetID(tr.item, sel("button")), selWindow)
	return ffi.GetBool(tr.item, sel("isVisible")) && window != 0 && ffi.GetBool(window, sel("isVisible")) &&
		ffi.GetUint(window, sel("occlusionState"))&occlusionVisible != 0
}

// remove takes the icon out of the menu bar.
func (tr *tray) remove() {
	if tr.stopOcclusion != nil {
		tr.stopOcclusion()
	}
	delete(trays, tr.cfg.ID)
	delete(trayButtons, ffi.GetID(tr.item, sel("button")))
	ffi.SendID(statusBar(), sel("removeStatusItem:"), tr.item)
	ffi.Send(tr.item, selRelease)
	tr.item = 0
}

// removeTrays takes every icon away as the app ends.
func removeTrays() {
	for _, tr := range trays {
		tr.remove()
	}
}

func statusBar() objc.ID {
	return ffi.GetID(objc.ID(apple.Class("NSStatusBar")), sel("systemStatusBar"))
}

// trayBlurClick is how long after a panel hid on blur the icon's next click is the one that hid it.
const trayBlurClick = 300 * time.Millisecond

// suppressClick reports whether a click of button index on the icon ends the press that just hid a panel shown from it, spending the mark either way so a right-click does not swallow the primary click after it.
func (tr *tray) suppressClick(index int) bool {
	if tr.blurred.IsZero() {
		return false
	}
	blurred := time.Since(tr.blurred) < trayBlurClick
	tr.blurred = time.Time{}
	return blurred && index == 0
}

// trayClicked reports a click on an icon's button: a right click or a
// Control-click is secondary.
func trayClicked(_ objc.ID, _ objc.SEL, button objc.ID) {
	tr := trayButtons[button]
	if tr == nil || tr.owner.engine == nil || tr.owner.closed {
		return
	}
	index := 0
	if trayClickButton != 0 {
		if trayClickButton == 2 {
			index = 1
		}
	} else {
		event := ffi.GetID(nsApp(), sel("currentEvent"))
		const rightUp, control = 4, 1 << 18
		if event != 0 && (ffi.GetUint(event, sel("type")) == rightUp ||
			ffi.GetUint(event, sel("modifierFlags"))&control != 0) {
			index = 1
		}
	}
	if trayClickButton == 0 && tr.suppressClick(index) {
		return
	}
	var bounds any
	if f := screenWindowFrame(ffi.GetID(button, selWindow)); f.Width > 0 && f.Height > 0 {
		bounds = driver.Bounds{Origin: driver.Point{X: f.X, Y: f.Y}, Size: driver.Size{Width: f.Width, Height: f.Height}}
	}
	tr.owner.engine.Dispatch(driver.Event{Kind: driver.EventTray, Count: tr.cfg.ID, Index: index, Data: bounds})
}

// trayMenu shows entries as icon id's menu, and reports it closed as a
// context menu.
func (s *surface) trayMenu(id uint32, entries []driver.MenuEntry, popup uint32) {
	tr := trays[id]
	if tr == nil {
		s.engine.Dispatch(driver.Event{Kind: driver.EventMenuClosed, Count: popup})
		return
	}
	s.ensureMenuTarget()
	menu := s.submenu("", entries)
	s.directMenu(menu)
	s.closePopup()
	s.popup = menu
	schedulePopup(func() { s.showTrayMenu(tr, menu, popup) })
}

func (s *surface) showTrayMenu(tr *tray, menu objc.ID, popup uint32) {
	if s.tracking {
		s.nextPopups = append(s.nextPopups, func() { s.showTrayMenu(tr, menu, popup) })
		return
	}
	// The status item tracks its own menu, under its button, which
	// returns once it closed.
	if s.popup == menu && tr.item != 0 && !finished {
		s.tracking = true
		ffi.SendID(tr.item, sel("setMenu:"), menu)
		ffi.SendID(ffi.GetID(tr.item, sel("button")), sel("performClick:"), objc.ID(0))
		ffi.SendID(tr.item, sel("setMenu:"), objc.ID(0))
		s.tracking = false
	}
	if s.popup == menu {
		s.popup = 0
	}
	ffi.Send(menu, selRelease)
	s.engine.Dispatch(driver.Event{Kind: driver.EventMenuClosed, Count: popup})
	s.drainNextPopups()
}

//go:build ios

package ios

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// The values of UIKit's enums a view's menu uses.
const (
	menuOptionsDisplayInline     uint = 1 << 0 // UIMenuOptionsDisplayInline
	menuElementAttributeDisabled uint = 1 << 0 // UIMenuElementAttributesDisabled
	menuElementStateOn           int  = 1      // UIMenuElementStateOn
	// menuElementOrderFixed is UIContextMenuConfigurationElementOrderFixed: the elements top to bottom in their order wherever the menu opens, where .automatic puts the first next to the button, reversing a menu that opens upward.
	menuElementOrderFixed int  = 2
	autoresizeFill        uint = 1<<1 | 1<<4 // UIViewAutoresizingFlexibleWidth | FlexibleHeight
)

// setMenu gives v the system's menu of entries (ItemViewMenu), or takes it away when there are none: a clear UIButton over v's content whose primary action is a UIMenu, so UIKit answers the tap itself, draws and places the menu and reports the item chosen as EventMenu.
func (v *view) setMenu(entries []driver.MenuEntry) {
	if len(entries) == 0 {
		v.dropMenu()
		return
	}
	if v.menuButton == 0 {
		const buttonTypeCustom = 0
		b := objc.ID(apple.Class("UIButton")).Send(sel("buttonWithType:"), buttonTypeCustom)
		b.Send(sel("retain"))
		holder := v.children()
		b.Send(selSetFrame, objc.Send[apple.CGRect](holder, selBounds))
		b.Send(sel("setAutoresizingMask:"), autoresizeFill)
		b.Send(sel("setShowsMenuAsPrimaryAction:"), true)
		keepMenuOrder(b)
		// VoiceOver reads and activates v; its activation taps the button (accessibilityActivate).
		b.Send(selSetIsAccessibilityElement, false)
		holder.Send(selAddSubview, b)
		v.menuButton = b
	}
	v.menuButton.Send(sel("setMenu:"), v.surface.menuOf(entries))
}

// dropMenu takes v's menu button away.
func (v *view) dropMenu() {
	if v.menuButton == 0 {
		return
	}
	v.menuButton.Send(sel("setMenu:"), objc.ID(0))
	v.menuButton.Send(selRemoveFromSuperview)
	v.menuButton.Send(selRelease)
	v.menuButton = 0
}

// keepMenuOrder lists a menu's elements in their order even when it opens upward, where UIKit has the setting (iOS 16 and later).
func keepMenuOrder(button objc.ID) {
	if objc.Send[bool](button, sel("respondsToSelector:"), sel("setPreferredMenuElementOrder:")) {
		button.Send(sel("setPreferredMenuElementOrder:"), menuElementOrderFixed)
	}
}

// menuOf makes the UIMenu of entries: a separator splits them into sections shown in place, a submenu is a UIMenu of its own, and an item with an ID reports it when chosen.
func (s *surface) menuOf(entries []driver.MenuEntry) objc.ID {
	return objc.ID(apple.Class("UIMenu")).Send(sel("menuWithTitle:image:identifier:options:children:"),
		apple.NSString(""), objc.ID(0), objc.ID(0), uint(0), s.menuElements(entries))
}

func (s *surface) menuElements(entries []driver.MenuEntry) objc.ID {
	sections := menuSections(entries)
	if len(sections) == 1 {
		return s.menuSection(sections[0])
	}
	out := objc.ID(apple.Class("NSMutableArray")).Send(sel("array"))
	for _, sec := range sections {
		out.Send(sel("addObject:"), objc.ID(apple.Class("UIMenu")).Send(sel("menuWithTitle:image:identifier:options:children:"),
			apple.NSString(""), objc.ID(0), objc.ID(0), menuOptionsDisplayInline, s.menuSection(sec)))
	}
	return out
}

// menuSections splits entries at their separators, leaving out empty sections.
func menuSections(entries []driver.MenuEntry) [][]driver.MenuEntry {
	var out [][]driver.MenuEntry
	start := 0
	for i := 0; i <= len(entries); i++ {
		if i < len(entries) && !entries[i].Separator {
			continue
		}
		if i > start {
			out = append(out, entries[start:i])
		}
		start = i + 1
	}
	return out
}

func (s *surface) menuSection(entries []driver.MenuEntry) objc.ID {
	out := objc.ID(apple.Class("NSMutableArray")).Send(sel("array"))
	for _, e := range entries {
		if len(e.Items) > 0 {
			sub := objc.ID(apple.Class("UIMenu")).Send(sel("menuWithTitle:image:identifier:options:children:"),
				apple.NSString(e.Label), objc.ID(0), objc.ID(0), uint(0), s.menuElements(e.Items))
			out.Send(sel("addObject:"), sub)
			continue
		}
		id := e.ID
		handler := objcblock.New(func(_ objc.Block, _ objc.ID) {
			if id != 0 && !s.closed {
				s.engine.Dispatch(driver.Event{Kind: driver.EventMenu, Count: id})
			}
		})
		action := objc.ID(apple.Class("UIAction")).Send(sel("actionWithTitle:image:identifier:handler:"),
			apple.NSString(e.Label), objc.ID(0), objc.ID(0), handler)
		handler.Release()
		if e.Subtitle != "" {
			action.Send(sel("setSubtitle:"), apple.NSString(e.Subtitle))
		}
		if e.Disabled || id == 0 {
			action.Send(sel("setAttributes:"), menuElementAttributeDisabled)
		}
		if e.Checked {
			action.Send(sel("setState:"), menuElementStateOn)
		}
		out.Send(sel("addObject:"), action)
	}
	return out
}

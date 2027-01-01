//go:build ios

package ios

import (
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// shortcutLinkKey is the UIApplicationShortcutItem.userInfo key holding the app
// URL for both static Info.plist shortcuts and dynamic shortcuts set via
// core.SetShortcuts.
const shortcutLinkKey = "nsgo.link"

var appShortcutsOnce sync.Once

// startAppShortcuts connects core's dynamic app shortcuts host on iPhone and
// iPad (tvOS has no UIApplicationShortcutItem quick actions).
func startAppShortcuts() {
	appShortcutsOnce.Do(func() {
		if onTV() || apple.Class("UIApplicationShortcutItem") == 0 {
			return
		}
		driver.ConnectAppShortcuts(&driver.AppShortcutsHost{
			Set: setIOSAppShortcuts,
		})
	})
}

func setIOSAppShortcuts(shortcuts []driver.AppShortcut) error {
	apple.SetIntentShortcuts(shortcuts)
	var err error
	apple.OnMainSync(func() {
		apple.WithPool(func() {
			itemClass := apple.Class("UIApplicationShortcutItem")
			if itemClass == 0 {
				err = driver.ErrShortcutsUnavailable
				return
			}
			app := objc.ID(apple.Class("UIApplication")).Send(sel("sharedApplication"))
			if app == 0 {
				err = driver.ErrShortcutsUnavailable
				return
			}
			iconClass := apple.Class("UIApplicationShortcutIcon")
			arr := objc.ID(apple.Class("NSMutableArray")).Send(sel("arrayWithCapacity:"), uint(len(shortcuts)))
			for _, s := range shortcuts {
				var subtitle objc.ID
				if s.Subtitle != "" {
					subtitle = apple.NSString(s.Subtitle)
				}
				var icon objc.ID
				if s.Icon != "" && iconClass != 0 {
					icon = objc.ID(iconClass).Send(sel("iconWithSystemImageName:"), apple.NSString(s.Icon))
				}
				userInfo := objc.ID(apple.Class("NSDictionary")).Send(
					sel("dictionaryWithObject:forKey:"),
					apple.NSString(s.Link),
					apple.NSString(shortcutLinkKey),
				)
				item := objc.ID(itemClass).Send(sel("alloc")).Send(
					sel("initWithType:localizedTitle:localizedSubtitle:icon:userInfo:"),
					apple.NSString(s.ID),
					apple.NSString(s.Title),
					subtitle,
					icon,
					userInfo,
				)
				if item != 0 {
					arr.Send(sel("addObject:"), item)
					item.Send(sel("release"))
				}
			}
			app.Send(sel("setShortcutItems:"), arr)
		})
	})
	return err
}

// shortcutItemLink returns the app link stored in a UIApplicationShortcutItem's
// userInfo, or "" when absent.
func shortcutItemLink(item objc.ID) string {
	if item == 0 {
		return ""
	}
	userInfo := item.Send(sel("userInfo"))
	if userInfo == 0 {
		return ""
	}
	val := userInfo.Send(sel("objectForKey:"), apple.NSString(shortcutLinkKey))
	if val == 0 || !objc.Send[bool](val, sel("isKindOfClass:"), objc.ID(apple.Class("NSString"))) {
		return ""
	}
	return apple.GoString(val)
}

// takeConnectionShortcut captures the quick action that cold-launched a scene
// (UISceneConnectionOptions.shortcutItem), if any, so it reaches OnOpenLinks
// once the engine starts.
func takeConnectionShortcut(options objc.ID) {
	if options == 0 || onTV() {
		return
	}
	item := options.Send(sel("shortcutItem"))
	if link := shortcutItemLink(item); link != "" {
		recordOpenedURL(link)
		launchLinks = append(launchLinks, link)
	}
}

// scenePerformShortcutAction handles UIWindowSceneDelegate's
// windowScene:performActionForShortcutItem:completionHandler: when the user
// activates a home-screen quick action while the app is already running.
func scenePerformShortcutAction(_ objc.ID, _ objc.SEL, _, item, completion objc.ID) {
	link := shortcutItemLink(item)
	if link != "" {
		recordOpenedURL(link)
		deliverLink(link)
		if completion != 0 {
			apple.CallBlock(completion, 1)
		}
		return
	}
	if completion != 0 {
		apple.CallBlock(completion, 0)
	}
}

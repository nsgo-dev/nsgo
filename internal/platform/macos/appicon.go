//go:build darwin && !ios

package macos

import (
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// appIconMaxSize is the largest icon side in points that the Dock and the app switcher show.
const appIconMaxSize = 128

// setAppIcon shows the PNG data as the app's icon in the Dock and the app switcher, and empty data the bundle's again: AppKit restores it when applicationIconImage is set to nil, and the bundle is never touched. An image AppKit cannot read leaves the icon as it was and reports false. A Dock tile drawing task progress draws its icon itself, so it takes the new one too.
func setAppIcon(data []byte) bool {
	var image objc.ID
	if len(data) > 0 {
		image = objc.ID(apple.Class("NSImage")).Send(selAlloc).Send(sel("initWithData:"), apple.NSData(data))
		if image == 0 {
			return false
		}
		defer image.Send(selRelease)
		// AppKit snapshots the icon at its point size, so a large image costs
		// memory that the Dock never shows.
		if size := objc.Send[apple.CGSize](image, sel("size")); max(size.Width, size.Height) > appIconMaxSize {
			scale := appIconMaxSize / max(size.Width, size.Height)
			image.Send(sel("setSize:"), apple.CGSize{Width: size.Width * scale, Height: size.Height * scale})
		}
	}
	app := nsApp()
	app.Send(sel("setApplicationIconImage:"), image)
	if dockProgressIcon != 0 {
		dockProgressIcon.Send(sel("setImage:"), app.Send(sel("applicationIconImage")))
		app.Send(sel("dockTile")).Send(sel("display"))
	}
	return true
}

// readAppIcon answers ItemReadAppIcon Count: resolves appID on the main thread
// via NSWorkspace and encodes the resulting CGImage to PNG off the main thread.
func (s *surface) readAppIcon(appID string, count uint32) {
	cg, errCode := resolveAppIconCGImage(appID)
	if errCode != "" || cg == 0 {
		if errCode == "" {
			errCode = driver.AppIconNotFound
		}
		s.engine.Dispatch(driver.Event{Kind: driver.EventAppIcon, Count: count, Text: errCode})
		return
	}
	eng := s.engine
	go func() {
		var data []byte
		var err error
		apple.WithPool(func() {
			defer apple.Release(cg)
			data, err = encodeAppIconCGImage(cg)
		})
		ev := driver.Event{Kind: driver.EventAppIcon, Count: count}
		if err != nil {
			ev.Text = err.Error()
		} else {
			ev.Data = data
		}
		if eng != nil {
			eng.Dispatch(ev)
		}
	}()
}

// readAppIconSync resolves appID on the current (AppKit main) thread and
// returns PNG bytes or an EventAppIcon error code.
func readAppIconSync(appID string) ([]byte, string) {
	cg, errCode := resolveAppIconCGImage(appID)
	if errCode != "" || cg == 0 {
		if errCode == "" {
			errCode = driver.AppIconNotFound
		}
		return nil, errCode
	}
	defer apple.Release(cg)
	data, err := encodeAppIconCGImage(cg)
	if err != nil {
		return nil, err.Error()
	}
	return data, ""
}

// resolveAppIconCGImage locates the application bundle or executable for appID
// and extracts a retained CGImageRef of its icon. Must run on the AppKit main
// thread inside an autorelease pool.
func resolveAppIconCGImage(appID string) (uintptr, string) {
	path := resolveAppIconPath(appID)
	if path == "" {
		return 0, driver.AppIconNotFound
	}
	workspace := objc.ID(apple.Class("NSWorkspace")).Send(sel("sharedWorkspace"))
	icon := workspace.Send(sel("iconForFile:"), apple.NSString(path))
	if icon == 0 {
		return 0, driver.AppIconNotFound
	}
	rect := apple.CGRect{Size: apple.CGSize{Width: driver.DefaultAppIconSize, Height: driver.DefaultAppIconSize}}
	cg := uintptr(icon.Send(sel("CGImageForProposedRect:context:hints:"), unsafe.Pointer(&rect), objc.ID(0), objc.ID(0)))
	if cg == 0 {
		return 0, driver.AppIconNotFound
	}
	return apple.Retain(cg), ""
}

// resolveAppIconPath maps a bundle identifier or absolute executable/bundle
// path (as FrontmostAppInfo.ID reports it) to an existing filesystem path.
func resolveAppIconPath(appID string) string {
	appID = strings.TrimSpace(appID)
	if appID == "" {
		return ""
	}
	if filepath.IsAbs(appID) {
		if bundle := enclosingAppBundle(appID); bundle != "" {
			if _, err := os.Stat(bundle); err == nil {
				return bundle
			}
		}
		if _, err := os.Stat(appID); err == nil {
			return appID
		}
		return ""
	}
	workspace := objc.ID(apple.Class("NSWorkspace")).Send(sel("sharedWorkspace"))
	if url := workspace.Send(sel("URLForApplicationWithBundleIdentifier:"), apple.NSString(appID)); url != 0 {
		if p := apple.GoString(url.Send(sel("path"))); p != "" {
			return p
		}
	}
	apps := objc.ID(apple.Class("NSRunningApplication")).Send(sel("runningApplicationsWithBundleIdentifier:"), apple.NSString(appID))
	if apps != 0 && objc.Send[uint](apps, sel("count")) > 0 {
		app := apps.Send(sel("objectAtIndex:"), uint(0))
		if url := app.Send(sel("bundleURL")); url != 0 {
			if p := apple.GoString(url.Send(sel("path"))); p != "" {
				return p
			}
		}
		if url := app.Send(sel("executableURL")); url != 0 {
			if p := apple.GoString(url.Send(sel("path"))); p != "" {
				return p
			}
		}
	}
	return ""
}

// enclosingAppBundle returns the .app bundle directory containing path (or path
// itself if it ends with .app), or "" if path is not inside an .app bundle.
func enclosingAppBundle(path string) string {
	cur := filepath.Clean(path)
	for {
		if strings.HasSuffix(strings.ToLower(cur), ".app") {
			return cur
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return ""
		}
		cur = parent
	}
}

// encodeAppIconCGImage encodes cg as a PNG, scaling down representations larger
// than 2× DefaultAppIconSize so callers receive a compact icon.
func encodeAppIconCGImage(cg uintptr) ([]byte, error) {
	data, err := apple.PNGImage(cg)
	if err != nil {
		return nil, err
	}
	w, h := apple.ImageSize(cg)
	if max(w, h) > driver.DefaultAppIconSize*2 {
		if scaled, _, serr := apple.Encode(data, driver.DefaultAppIconSize, false, 0); serr == nil && len(scaled) > 0 {
			return scaled, nil
		}
	}
	return data, nil
}

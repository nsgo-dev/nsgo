//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func TestReadFrontmostNamesTheWorkspacesApp(t *testing.T) {
	if !loadWindowList() {
		t.Skip("no window server")
	}
	onMain(func() {
		loadAppKit()
		withPool(func() {
			front := ffi.GetID(ffi.GetID(objc.ID(apple.Class("NSWorkspace")), sel("sharedWorkspace")), sel("frontmostApplication"))
			if front == 0 {
				t.Skip("no application in front, as outside a login session")
			}
			app := readFrontmost()
			if want := int(int32(ffi.GetInt(front, sel("processIdentifier")))); app.PID != want || app.PID <= 0 {
				t.Errorf("PID = %d, want %d", app.PID, want)
			}
			if app.ID == "" || app.Name == "" {
				t.Errorf("frontmost app %+v lacks its ID or name", app)
			}
		})
	})
}

// An activation or a change of Space reads the application in front again: a stale value gives way to what NSWorkspace says, from either notification.
func TestFrontmostFollowsWorkspaceNotifications(t *testing.T) {
	if !loadWindowList() {
		t.Skip("no window server")
	}
	onMain(func() {
		loadAppKit()
		withPool(func() {
			workspace := ffi.GetID(objc.ID(apple.Class("NSWorkspace")), sel("sharedWorkspace"))
			if ffi.GetID(workspace, sel("frontmostApplication")) == 0 {
				t.Skip("no application in front, as outside a login session")
			}
			frontmostApp()
			center := ffi.GetID(workspace, sel("notificationCenter"))
			stale := driver.FrontmostAppInfo{ID: "stale", Name: "stale", PID: -1}
			for _, name := range []string{"NSWorkspaceDidActivateApplicationNotification", "NSWorkspaceActiveSpaceDidChangeNotification"} {
				frontmost = stale
				ffi.SendIDID(center, sel("postNotificationName:object:"), apple.Global(appKitPath, name), workspace)
				if want := readFrontmost(); frontmost != want {
					t.Errorf("after %s, frontmost = %+v, want %+v", name, frontmost, want)
				}
			}
		})
	})
}

// Emitting KVO through Foundation tests the real observer subscription and deferred cache refresh without changing the user's presentation options. Actual fullscreen-player acceptance still needs an interactive desktop.
func TestFrontmostFollowsSystemPresentationKVO(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))
		frontmostApp()
		app := ffi.GetID(objc.ID(apple.Class("NSApplication")), sel("sharedApplication"))
		key := apple.NSString("currentSystemPresentationOptions")
		frontmost = driver.FrontmostAppInfo{ID: "stale", PID: -1}
		ffi.SendID(app, sel("willChangeValueForKey:"), key)
		ffi.SendID(app, sel("didChangeValueForKey:"), key)
		loop := ffi.GetID(objc.ID(apple.Class("NSRunLoop")), sel("mainRunLoop"))
		until := ffi.GetIDOfFloat(objc.ID(apple.Class("NSDate")), sel("dateWithTimeIntervalSinceNow:"), 0.05)
		ffi.SendID(loop, sel("runUntilDate:"), until)
		if want := readFrontmost(); frontmost != want {
			t.Fatal("presentation notification retained a stale cache")
		}
	})
}

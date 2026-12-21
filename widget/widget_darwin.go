//go:build darwin

package widget

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// publish writes the timeline of a kind, or of a configuration of it, where the widget extension reads it and asks WidgetKit to reload the kind.
func publish(kind, config string, entries []Entry, now time.Time) error {
	dir, err := containerDir()
	if err != nil {
		return err
	}
	if err := writeKindTimeline(filepath.Join(dir, kind), config, entries, now); err != nil {
		return fmt.Errorf("widget: %w", err)
	}
	return reload(kind)
}

// publishOptions writes a parameter's options where the extension's configuration intent reads them as the user edits a widget.
func publishOptions(kind, parameter string, options []Option) error {
	dir, err := containerDir()
	if err != nil {
		return err
	}
	if err := writeOptions(filepath.Join(dir, kind), parameter, options); err != nil {
		return fmt.Errorf("widget: %w", err)
	}
	return nil
}

func available() bool {
	_, err := containerDir()
	return err == nil
}

// On macOS and iOS (the darwin build constraint holds for both), the bundle's Info.plist, which nsgo build writes, says where the app and its widget extension keep the timelines: in the container of the app group they share (appGroupKey), or for direct and development macOS builds in a directory of the user's home (widgetsPathKey), which the extension, in the App Sandbox, may read. WidgetKit's WidgetCenter, which reloads widgets, and ActivityKit have no Objective-C interface: a library of Swift that nsgo build puts among the bundle's frameworks calls them (kitLibraries), loaded as the app first needs it.

const (
	appGroupKey    = "NSGoAppGroup"
	widgetsPathKey = "NSGoWidgetsPath"
	// activitiesKey is the Info.plist's NSSupportsLiveActivities, which
	// nsgo build sets in an app with live_activities.
	activitiesKey = "NSSupportsLiveActivities"
)

// kitLibraries are where the bundle's frameworks hold the library of
// Swift, iOS's and macOS's.
var kitLibraries = []string{"NSGoWidgetKit.framework/NSGoWidgetKit", "libNSGoWidgetKit.dylib"}

var native struct {
	setup sync.Once
	dir   string // the directory of the timelines in the container
	err   error
	// frameworks is the bundle's directory of frameworks.
	frameworks string
	// activities is whether the bundle has Live Activities.
	activities bool

	kit    sync.Once
	kitLib uintptr
	kitErr error

	reload    sync.Once
	reloadErr error
}

func load() {
	native.setup.Do(func() {
		if !ffi.LoadObjC() || !ffi.LoadFoundation() {
			native.err = errors.New("widget: cannot load the Objective-C runtime or Foundation")
			return
		}
		withPool(func() {
			bundle := ffi.GetID(class("NSBundle"), sel("mainBundle"))
			info := func(key string) objc.ID {
				return ffi.GetIDOfID(bundle, sel("objectForInfoDictionaryKey:"), ffi.NSString(key))
			}
			group := goString(info(appGroupKey))
			path := goString(info(widgetsPathKey))
			native.frameworks = goString(ffi.GetID(bundle, sel("privateFrameworksPath")))
			native.activities = ffi.GetBool(info(activitiesKey), sel("boolValue"))
			switch {
			case group == "" && path == "":
				native.err = ErrNoWidgets
				return
			case group == "":
				home, err := os.UserHomeDir()
				if err != nil {
					native.err = fmt.Errorf("widget: %w", err)
					return
				}
				native.dir = filepath.Join(home, path)
				return
			}
			fm := ffi.GetID(class("NSFileManager"), sel("defaultManager"))
			url := ffi.GetIDOfID(fm, sel("containerURLForSecurityApplicationGroupIdentifier:"), ffi.NSString(group))
			if url == 0 {
				native.err = fmt.Errorf("widget: the app cannot reach the container of its app group %s: its signature lacks the group", group)
				return
			}
			native.dir = filepath.Join(goString(ffi.GetID(url, sel("path"))), "NSGoWidgets")
		})
	})
}

func containerDir() (string, error) {
	load()
	return native.dir, native.err
}

// kit loads the bundle's library of Swift.
func kit() (uintptr, error) {
	native.kit.Do(func() {
		load()
		for _, name := range kitLibraries {
			lib, err := purego.Dlopen(filepath.Join(native.frameworks, name), purego.RTLD_LOCAL|purego.RTLD_NOW)
			if err == nil {
				native.kitLib = lib
				return
			}
		}
		native.kitErr = fmt.Errorf("widget: the app has no NSGoWidgetKit library in %s", native.frameworks)
	})
	return native.kitLib, native.kitErr
}

// reload asks WidgetKit to read the kind's timeline again.
func reload(kind string) error {
	native.reload.Do(func() {
		lib, err := kit()
		if err == nil {
			if missing := ffi.BindWidgetsReload(lib); missing != "" {
				err = errors.New("its NSGoWidgetKit lacks " + missing)
			}
		}
		if err != nil {
			native.reloadErr = fmt.Errorf("widget: the timeline is written, but the app cannot reload its widgets: %w", err)
		}
	})
	if native.reloadErr != nil {
		return native.reloadErr
	}
	ffi.WidgetsReload(kind)
	return nil
}

func class(name string) objc.ID { return objc.ID(ffi.GetClass(name)) }

func sel(name string) objc.SEL { return ffi.RegisterName(name) }

// withPool runs fn in an autorelease pool, on the thread that pushed it.
func withPool(fn func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := ffi.ObjcAutoreleasePoolPush()
	defer ffi.ObjcAutoreleasePoolPop(pool)
	fn()
}

// goString copies an NSString, or returns "" for anything else.
func goString(str objc.ID) string {
	if str == 0 || !ffi.GetBoolOfClass(str, sel("isKindOfClass:"), ffi.GetClass("NSString")) {
		return ""
	}
	return ffi.GoString(str)
}

// declaredParameters reports that the app does not know its kinds' parameters here.
func declaredParameters(string) ([]string, bool) { return nil, false }

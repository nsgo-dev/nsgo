//go:build darwin

package apple

import (
	"encoding/json"
	"path/filepath"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// intentsKey is the Info.plist's entry of an app whose library of Swift (package widget) has its App Intents, which cmd/nsgo writes.
const intentsKey = "NSGoAppIntents"

// intentLibraries are where the bundle's frameworks hold that library, iOS's and macOS's.
var intentLibraries = []string{"NSGoWidgetKit.framework/NSGoWidgetKit", "libNSGoWidgetKit.dylib"}

// setIntentShortcuts is the library's nsgo_shortcuts_set, nil in an app without shortcuts in nsgo.yaml.
var setIntentShortcuts func(json *byte)

// StartIntents loads the app's App Intents, which the system runs in the app's process and finds no types of before, and has open take their links, on the main thread. Call it once, on the main thread, before the app's loop runs.
func StartIntents(open func(link string)) {
	WithPool(func() {
		bundle := objc.ID(Class("NSBundle")).Send(sel("mainBundle"))
		declared := bundle.Send(sel("objectForInfoDictionaryKey:"), NSString(intentsKey))
		if declared == 0 || !objc.Send[bool](declared, sel("boolValue")) {
			return
		}
		frameworks := GoString(bundle.Send(sel("privateFrameworksPath")))
		for _, name := range intentLibraries {
			lib, err := purego.Dlopen(filepath.Join(frameworks, name), purego.RTLD_LOCAL|purego.RTLD_NOW)
			if err != nil {
				continue
			}
			if links, err := purego.Dlsym(lib, "nsgo_intent_links"); err == nil {
				purego.SyscallN(links, purego.NewCallback(func(link uintptr) { open(cString(link)) }))
			}
			if set, err := purego.Dlsym(lib, "nsgo_shortcuts_set"); err == nil {
				purego.RegisterFunc(&setIntentShortcuts, set)
				setIntentShortcuts(nil)
			}
			return
		}
	})
}

// intentShortcut is a shortcut as widgets/Shortcuts.swift reads it.
type intentShortcut struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	Icon     string `json:"icon"`
	Link     string `json:"link"`
}

// SetIntentShortcuts gives Siri, the Shortcuts app and Spotlight the shortcuts of core.SetShortcuts, in an app with App Intents for them.
func SetIntentShortcuts(shortcuts []driver.AppShortcut) {
	if setIntentShortcuts == nil {
		return
	}
	data, err := encodeIntentShortcuts(shortcuts)
	if err != nil {
		return
	}
	setIntentShortcuts(&append(data, 0)[0])
}

func encodeIntentShortcuts(shortcuts []driver.AppShortcut) ([]byte, error) {
	out := make([]intentShortcut, len(shortcuts))
	for i, s := range shortcuts {
		out[i] = intentShortcut(s)
	}
	return json.Marshal(out)
}

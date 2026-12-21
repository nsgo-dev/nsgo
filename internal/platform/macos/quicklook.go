//go:build darwin && !ios

package macos

import (
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Quick Look previews files in QLPreviewPanel, which takes its items from the controller it finds up the responder chain: the app delegate accepts control (quickLookControl) and hands the panel quickLookSource, which answers the files of the last request as NSURLs, which Quick Look previews themselves.
var (
	quickLookMu    sync.Mutex
	quickLookTried bool
	// quickLookSource is the panel's data source, made once QuickLookUI loads; zero where it does not, where QuickLook is unavailable.
	quickLookSource objc.ID
	// quickLookURLs is the retained NSArray of the files the panel shows, zero before the first request; quickLookIndex is the one it starts at.
	quickLookURLs  objc.ID
	quickLookIndex int
)

// registerQuickLook loads QuickLookUI, which AppKit does not, and makes the panel's data source on first use.
func registerQuickLook() {
	quickLookMu.Lock()
	defer quickLookMu.Unlock()
	if quickLookTried {
		return
	}
	quickLookTried = true
	apple.WithPool(func() {
		if _, err := purego.Dlopen("/System/Library/Frameworks/Quartz.framework/Frameworks/QuickLookUI.framework/QuickLookUI", purego.RTLD_LAZY|purego.RTLD_GLOBAL); err != nil || apple.Class("QLPreviewPanel") == 0 {
			return
		}
		// RegisterClass fails, and register panics, on a protocol the runtime does not have, so a QuickLookUI without it leaves Quick Look unavailable rather than stopping the app.
		protocol := ffi.GetProtocol("QLPreviewPanelDataSource")
		if protocol == nil {
			return
		}
		class := register("NsgoQuickLookSource", apple.Class("NSObject"), []*objc.Protocol{protocol}, []objc.MethodDef{{
			Cmd: sel("numberOfPreviewItemsInPreviewPanel:"),
			Fn: func(objc.ID, objc.SEL, objc.ID) int {
				if quickLookURLs == 0 {
					return 0
				}
				return int(ffi.GetUint(quickLookURLs, sel("count")))
			},
		}, {
			Cmd: sel("previewPanel:previewItemAtIndex:"),
			Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID, index int) objc.ID {
				if quickLookURLs == 0 || index < 0 || index >= int(ffi.GetUint(quickLookURLs, sel("count"))) {
					return 0
				}
				return ffi.GetIDOfUint(quickLookURLs, sel("objectAtIndex:"), uint(index))
			},
		}})
		quickLookSource = ffi.GetID(objc.ID(class), selNew)
	})
}

func quickLookLoaded() bool {
	quickLookMu.Lock()
	defer quickLookMu.Unlock()
	return quickLookTried
}

// quickLookAvailable reports whether QuickLook can show the panel.
func quickLookAvailable() bool {
	registerQuickLook()
	quickLookMu.Lock()
	defer quickLookMu.Unlock()
	return quickLookSource != 0
}

// quickLookControl are the app delegate's methods that make it the panel's controller while the app has files for it, as Finder's window is.
func quickLookControl() []objc.MethodDef {
	return []objc.MethodDef{{
		Cmd: sel("acceptsPreviewPanelControl:"),
		Fn:  func(objc.ID, objc.SEL, objc.ID) bool { return quickLookSource != 0 && quickLookURLs != 0 },
	}, {
		Cmd: sel("beginPreviewPanelControl:"),
		Fn: func(_ objc.ID, _ objc.SEL, panel objc.ID) {
			ffi.SendID(panel, sel("setDataSource:"), quickLookSource)
			ffi.SendInt(panel, sel("setCurrentPreviewItemIndex:"), quickLookIndex)
		},
	}, {
		Cmd: sel("endPreviewPanelControl:"),
		Fn: func(_ objc.ID, _ objc.SEL, panel objc.ID) {
			ffi.SendID(panel, sel("setDataSource:"), objc.ID(0))
		},
	}}
}

// quickLook shows r's files in the preview panel, starting at its index: it opens the panel, or shows the new files in it while it is open, as Finder does when its selection changes.
func quickLook(r *driver.QuickLookRequest) {
	if !quickLookAvailable() || r == nil || len(r.Paths) == 0 {
		return
	}
	setQuickLookFiles(r)
	panel := ffi.GetID(objc.ID(apple.Class("QLPreviewPanel")), sel("sharedPreviewPanel"))
	if ffi.GetBool(panel, sel("isVisible")) && ffi.GetID(panel, sel("dataSource")) == quickLookSource {
		ffi.Send(panel, sel("reloadData"))
		ffi.SendInt(panel, sel("setCurrentPreviewItemIndex:"), quickLookIndex)
		return
	}
	ffi.SendID(panel, sel("makeKeyAndOrderFront:"), objc.ID(0))
}

// setQuickLookFiles makes r's files the ones quickLookSource answers, releasing the last request's.
func setQuickLookFiles(r *driver.QuickLookRequest) {
	urls := ffi.GetID(objc.ID(apple.Class("NSMutableArray")), selNew)
	for _, path := range r.Paths {
		ffi.SendID(urls, sel("addObject:"), ffi.GetIDOfID(objc.ID(apple.Class("NSURL")), sel("fileURLWithPath:"), apple.NSString(path)))
	}
	if quickLookURLs != 0 {
		ffi.Send(quickLookURLs, selRelease)
	}
	quickLookURLs, quickLookIndex = urls, min(max(r.Index, 0), len(r.Paths)-1)
}

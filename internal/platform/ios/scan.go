//go:build ios

package ios

import (
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Scanning a code: an AVCaptureSession of the back camera whose AVCaptureMetadataOutput reads the kinds of code asked for, shown full screen in its AVCaptureVideoPreviewLayer under a navigation bar with the system's Cancel button, which UIKit words in the user's language.

const (
	// UIBarButtonSystemItemCancel, UIModalPresentationFullScreen and UIUserInterfaceStyleDark.
	barButtonCancel        = 1
	presentationFullScreen = 0
	interfaceStyleDark     = 2
)

var (
	scanOnce            sync.Once
	classScanController objc.Class
	classScanDelegate   objc.Class
	scans               = map[objc.ID]*scan{}
)

// scan is a scanner on screen: the request it answers, the session reading codes and the navigation controller showing it.
type scan struct {
	s      *surface
	id     uint32
	r      driver.ScanRequest
	output objc.ID
	nav    objc.ID
	stop   func()
}

// scanCode has the user allow the camera, then shows the scanner, or answers with why it cannot (withCamera).
func (s *surface) scanCode(r driver.ScanRequest, id uint32) {
	fail := func(why string) { s.engine.Dispatch(driver.Event{Kind: driver.EventPick, Count: id, Text: why}) }
	withCamera("scanning a code", fail, func() {
		if why := s.presentScanner(r, id); why != "" {
			fail(why)
		}
	})
}

// presentScanner starts a session of the back camera reading r's codes and presents it, returning why it could not.
func (s *surface) presentScanner(r driver.ScanRequest, id uint32) string {
	device := apple.ScanCamera()
	if device == 0 {
		return driver.NoScanCamera
	}
	scanOnce.Do(registerScanner)
	session, output, why := apple.NewScanCapture(device, r)
	if why != "" {
		return why
	}
	delegate := ffi.GetID(objc.ID(classScanDelegate), selNew)
	ffi.SendIDID(output, sel("setMetadataObjectsDelegate:queue:"), delegate, apple.MainQueue())

	controller := ffi.GetID(objc.ID(classScanController), selNew)
	defer ffi.Send(controller, selRelease)
	view := ffi.GetID(controller, sel("view"))
	ffi.SendID(view, sel("setBackgroundColor:"), ffi.GetID(objc.ID(apple.Class("UIColor")), sel("blackColor")))
	preview := ffi.GetIDOfID(objc.ID(apple.Class("AVCaptureVideoPreviewLayer")), sel("layerWithSession:"), session)
	ffi.SendID(preview, sel("setVideoGravity:"), apple.NSString("AVLayerVideoGravityResizeAspectFill"))
	ffi.SendID(ffi.GetID(view, sel("layer")), sel("addSublayer:"), preview)
	cancel := ffi.GetIDOfIntIDSel(ffi.GetID(objc.ID(apple.Class("UIBarButtonItem")), selAlloc), sel("initWithBarButtonSystemItem:target:action:"), barButtonCancel, delegate, sel("cancel:"))
	ffi.SendID(ffi.GetID(controller, sel("navigationItem")), sel("setLeftBarButtonItem:"), cancel)
	ffi.Send(cancel, selRelease)
	nav := ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("UINavigationController")), selAlloc), sel("initWithRootViewController:"), controller)
	ffi.SendInt(nav, sel("setModalPresentationStyle:"), presentationFullScreen)
	// The bar sits over the camera's picture: dark, so its button reads in either appearance.
	ffi.SendInt(nav, sel("setOverrideUserInterfaceStyle:"), interfaceStyleDark)
	sc := &scan{s: s, id: id, r: r, output: output, nav: nav}
	scans[delegate] = sc
	ffi.SendIDBoolID(s.topController(), sel("presentViewController:animated:completion:"), nav, true, objc.ID(0))
	sc.stop = apple.StartScanCapture(session, nil)
	return ""
}

// registerScanner registers the scanner's view controller, which keeps the camera's picture filling its view, and its delegate, which hears the codes read and the Cancel button.
func registerScanner() {
	classScanController = register("NsgoScanController", apple.Class("UIViewController"), nil, []objc.MethodDef{{
		Cmd: sel("viewDidLayoutSubviews"),
		Fn: func(self objc.ID, _ objc.SEL) {
			view := ffi.GetID(self, sel("view"))
			bounds := ffi.GetRect(view, selBounds)
			apple.ForEach(ffi.GetID(ffi.GetID(view, sel("layer")), sel("sublayers")), func(l objc.ID) { ffi.SendRect(l, selSetFrame, bounds) })
		},
	}})
	var protocols []*objc.Protocol
	if p := ffi.GetProtocol("AVCaptureMetadataOutputObjectsDelegate"); p != nil {
		protocols = append(protocols, p)
	}
	classScanDelegate = register("NsgoScanDelegate", apple.Class("NSObject"), protocols, []objc.MethodDef{{
		Cmd: sel("captureOutput:didOutputMetadataObjects:fromConnection:"),
		Fn: func(self objc.ID, _ objc.SEL, _, objects, _ objc.ID) {
			sc := scans[self]
			if sc == nil {
				return
			}
			if code := apple.CodeFromMetadata(objects, sc.r); code != nil {
				endScan(self, code)
			}
		},
	}, {
		Cmd: sel("cancel:"),
		Fn:  func(self objc.ID, _ objc.SEL, _ objc.ID) { endScan(self, nil) },
	}})
}

// endScan stops the scanner of delegate, dismisses it and answers its request with code, nil for a cancel.
func endScan(delegate objc.ID, code *driver.ScannedCode) {
	sc := scans[delegate]
	if sc == nil {
		return
	}
	delete(scans, delegate)
	// No more codes come to the delegate, which goes now.
	ffi.SendIDID(sc.output, sel("setMetadataObjectsDelegate:queue:"), objc.ID(0), objc.ID(0))
	ffi.Send(sc.output, selRelease)
	sc.stop()
	ffi.SendBoolID(sc.nav, sel("dismissViewControllerAnimated:completion:"), true, objc.ID(0))
	ffi.Send(sc.nav, selRelease)
	ffi.Send(delegate, selRelease)
	ev := driver.Event{Kind: driver.EventPick, Count: sc.id}
	if code != nil {
		ev.Data = code
	}
	sc.s.engine.Dispatch(ev)
}

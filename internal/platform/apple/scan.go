//go:build darwin

package apple

import (
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// metadataTypes are AVFoundation's AVMetadataObjectType values of each kind of code driver.ScanRequest asks for; an UPC-A code reads as an EAN-13 with a leading 0.
var metadataTypes = map[driver.CodeKind]string{
	driver.CodeQR:         "org.iso.QRCode",
	driver.CodeAztec:      "org.iso.Aztec",
	driver.CodeDataMatrix: "org.iso.DataMatrix",
	driver.CodePDF417:     "org.iso.PDF417",
	driver.CodeEAN13:      "org.gs1.EAN-13",
	driver.CodeEAN8:       "org.gs1.EAN-8",
	driver.CodeUPCE:       "org.gs1.UPC-E",
	driver.CodeCode128:    "org.iso.Code128",
	driver.CodeCode39:     "org.iso.Code39",
	driver.CodeCode93:     "com.intermec.Code93",
	driver.CodeITF:        "org.ansi.Interleaved2of5",
}

// MetadataTypes are the AVMetadataObjectTypes r reads.
func MetadataTypes(r driver.ScanRequest) []string {
	var types []string
	for k := driver.CodeQR; k <= driver.CodeITF; k++ {
		if r.Wants(k) {
			types = append(types, metadataTypes[k])
		}
	}
	return types
}

// MetadataKind is the kind of code of an AVMetadataObjectType, and whether it is one.
func MetadataKind(t string) (driver.CodeKind, bool) {
	for k, v := range metadataTypes {
		if v == t {
			return k, true
		}
	}
	return 0, false
}

// MainQueue is the main dispatch queue, as AVFoundation's delegates take it.
func MainQueue() objc.ID { return objc.ID(mainQueue) }

var (
	loadScanCaptureOnce sync.Once
	loadScanCaptureVal  bool
)

func loadScanCapture() bool {
	loadScanCaptureOnce.Do(func() {
		loadScanCaptureVal = func() bool {
			const path = "/System/Library/Frameworks/AVFoundation.framework/AVFoundation"
			_, err := loadOptional(path)
			return err == nil && Class("AVCaptureMetadataOutput") != 0
		}()
	})
	return loadScanCaptureVal
}

// ScanCamera returns the default video capture device, when available.
func ScanCamera() objc.ID {
	if !loadScanCapture() {
		return 0
	}
	return ffi.GetIDOfID(objc.ID(Class("AVCaptureDevice")), sel("defaultDeviceWithMediaType:"), NSString("vide"))
}

// Cameras lists the built-in and external video capture devices, in AVFoundation's order: the default device alone where AVCaptureDeviceDiscoverySession is missing, and none without AVFoundation.
func Cameras() []driver.CameraDevice {
	if !loadScanCapture() {
		return nil
	}
	const path = "/System/Library/Frameworks/AVFoundation.framework/AVFoundation"
	types := ffi.GetID(objc.ID(Class("NSMutableArray")), sel("array"))
	external := Global(path, "AVCaptureDeviceTypeExternal")
	if external == 0 {
		// Before macOS 14 external cameras are this type, deprecated since.
		external = Global(path, "AVCaptureDeviceTypeExternalUnknown")
	}
	for _, t := range []objc.ID{Global(path, "AVCaptureDeviceTypeBuiltInWideAngleCamera"), external} {
		if t != 0 {
			ffi.SendID(types, sel("addObject:"), t)
		}
	}
	device := func(d objc.ID) driver.CameraDevice {
		return driver.CameraDevice{ID: GoString(ffi.GetID(d, sel("uniqueID"))), Name: GoString(ffi.GetID(d, sel("localizedName")))}
	}
	discovery := Class("AVCaptureDeviceDiscoverySession")
	if discovery == 0 || ffi.GetUint(types, sel("count")) == 0 {
		if d := ScanCamera(); d != 0 {
			return []driver.CameraDevice{device(d)}
		}
		return nil
	}
	const positionUnspecified = 0
	session := ffi.GetIDOfIDIDInt(objc.ID(discovery), sel("discoverySessionWithDeviceTypes:mediaType:position:"), types, NSString("vide"), positionUnspecified)
	var cameras []driver.CameraDevice
	ForEach(ffi.GetID(session, sel("devices")), func(d objc.ID) { cameras = append(cameras, device(d)) })
	return cameras
}

// CameraDevice returns the connected video capture device whose uniqueID is id, the default one for "", or 0 when none is connected, such as an unplugged camera's or a microphone's ID.
func CameraDevice(id string) objc.ID {
	if id == "" || !loadScanCapture() {
		return ScanCamera()
	}
	d := ffi.GetIDOfID(objc.ID(Class("AVCaptureDevice")), sel("deviceWithUniqueID:"), NSString(id))
	if d == 0 || !ffi.GetBool(d, sel("isConnected")) || !ffi.GetBoolOfID(d, sel("hasMediaType:"), NSString("vide")) {
		return 0
	}
	return d
}

// CaptureLoaded loads AVFoundation's capture classes, and reports whether they are there.
func CaptureLoaded() bool { return loadScanCapture() }

// NewPreviewCapture configures a session that only shows device, for a camera preview's AVCaptureVideoPreviewLayer. The caller owns the returned session.
func NewPreviewCapture(device objc.ID) (session objc.ID, why string) {
	input := ffi.GetIDOfIDID(objc.ID(Class("AVCaptureDeviceInput")), sel("deviceInputWithDevice:error:"), device, objc.ID(0))
	session = ffi.GetID(objc.ID(Class("AVCaptureSession")), sel("new"))
	if input == 0 || !ffi.GetBoolOfID(session, sel("canAddInput:"), input) {
		ffi.Send(session, sel("release"))
		return 0, "the camera cannot be used"
	}
	ffi.SendID(session, sel("addInput:"), input)
	return session, ""
}

// NewScanCapture configures a session to read the requested metadata
// types. The caller owns the returned session and metadata output.
func NewScanCapture(device objc.ID, r driver.ScanRequest) (session, output objc.ID, why string) {
	input := ffi.GetIDOfIDID(objc.ID(Class("AVCaptureDeviceInput")), sel("deviceInputWithDevice:error:"), device, objc.ID(0))
	session = ffi.GetID(objc.ID(Class("AVCaptureSession")), sel("new"))
	if input == 0 || !ffi.GetBoolOfID(session, sel("canAddInput:"), input) {
		ffi.Send(session, sel("release"))
		return 0, 0, "the camera cannot be used"
	}
	ffi.SendID(session, sel("addInput:"), input)
	output = ffi.GetID(objc.ID(Class("AVCaptureMetadataOutput")), sel("new"))
	if !ffi.GetBoolOfID(session, sel("canAddOutput:"), output) {
		ffi.Send(output, sel("release"))
		ffi.Send(session, sel("release"))
		return 0, 0, "the camera cannot read codes"
	}
	ffi.SendID(session, sel("addOutput:"), output)

	available := map[string]bool{}
	ForEach(ffi.GetID(output, sel("availableMetadataObjectTypes")), func(t objc.ID) { available[GoString(t)] = true })
	types := ffi.GetID(objc.ID(Class("NSMutableArray")), sel("array"))
	for _, t := range MetadataTypes(r) {
		if available[t] {
			ffi.SendID(types, sel("addObject:"), NSString(t))
		}
	}
	if ffi.GetUint(types, sel("count")) == 0 {
		ffi.Send(output, sel("release"))
		ffi.Send(session, sel("release"))
		return 0, 0, "the camera reads none of the codes asked for"
	}
	ffi.SendID(output, sel("setMetadataObjectTypes:"), types)
	return session, output, ""
}

// CodeFromMetadata returns the first requested code with a text value.
func CodeFromMetadata(objects objc.ID, r driver.ScanRequest) *driver.ScannedCode {
	var code *driver.ScannedCode
	ForEach(objects, func(o objc.ID) {
		if code != nil || !ffi.GetBoolOfSel(o, sel("respondsToSelector:"), sel("stringValue")) {
			return
		}
		kind, ok := MetadataKind(GoString(ffi.GetID(o, sel("type"))))
		text := ffi.GetID(o, sel("stringValue"))
		if ok && r.Wants(kind) && text != 0 {
			code = &driver.ScannedCode{Kind: kind, Text: GoString(text)}
		}
	})
	return code
}

// NewPhotoCapture configures a session to take photos with device, for macOS's TakePhoto, which shows the scanner's camera. The caller owns the returned session and photo output.
func NewPhotoCapture(device objc.ID) (session, output objc.ID, why string) {
	if Class("AVCapturePhotoOutput") == 0 {
		return 0, 0, "the camera cannot take photos"
	}
	input := ffi.GetIDOfIDID(objc.ID(Class("AVCaptureDeviceInput")), sel("deviceInputWithDevice:error:"), device, objc.ID(0))
	session = ffi.GetID(objc.ID(Class("AVCaptureSession")), sel("new"))
	if input == 0 || !ffi.GetBoolOfID(session, sel("canAddInput:"), input) {
		ffi.Send(session, sel("release"))
		return 0, 0, "the camera cannot be used"
	}
	if preset := NSString("AVCaptureSessionPresetPhoto"); ffi.GetBoolOfID(session, sel("canSetSessionPreset:"), preset) {
		ffi.SendID(session, sel("setSessionPreset:"), preset)
	}
	ffi.SendID(session, sel("addInput:"), input)
	output = ffi.GetID(objc.ID(Class("AVCapturePhotoOutput")), sel("new"))
	if !ffi.GetBoolOfID(session, sel("canAddOutput:"), output) {
		ffi.Send(output, sel("release"))
		ffi.Send(session, sel("release"))
		return 0, 0, "the camera cannot take photos"
	}
	ffi.SendID(session, sel("addOutput:"), output)
	return session, output, ""
}

// StartScanCapture takes ownership of session and starts it off the main
// thread. Stop releases the session after startup returns, so a quick
// cancellation cannot leave the camera running. Failed runs on main.
func StartScanCapture(session objc.ID, failed func()) (stop func()) {
	return StartCapture(session, nil, failed)
}

// StartCapture is StartScanCapture that also runs running on main once the session runs.
func StartCapture(session objc.ID, running, failed func()) (stop func()) {
	started := make(chan struct{})
	go withPool(func() {
		ffi.Send(session, sel("startRunning"))
		ok := ffi.GetBool(session, sel("isRunning"))
		close(started)
		switch {
		case !ok && failed != nil:
			OnMain(failed)
		case ok && running != nil:
			OnMain(running)
		}
	})
	return func() {
		go func() {
			<-started
			withPool(func() {
				ffi.Send(session, sel("stopRunning"))
				ffi.Send(session, sel("release"))
			})
		}()
	}
}

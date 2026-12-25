//go:build android || nsgoandroidhost

package android

import "github.com/nsgo-dev/nsgo/internal/driver"

// RuntimeInfo reports the image decoder core.DecodeImage uses (core.NativeRuntime): the runtime's ImageDecoder and the types it reads.
func RuntimeInfo() driver.RuntimeInfo {
	d := driver.ImageDecoder{Name: "imagedecoder"}
	if s := imageDecodes.surface.Load(); s == nil || s.protocolFeatures.Load()&featImageDecode == 0 {
		d.Off = errRuntimeLacks.Error()
	} else if list, err := runtimeDecoders(); err != nil {
		d.Off = err.Error()
	} else {
		d.MIMETypes = list.images
	}
	return driver.RuntimeInfo{Images: []driver.ImageDecoder{d}}
}

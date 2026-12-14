//go:build !darwin && !windows && !(linux && !android) && !(js && wasm && !nsgominiprogram && !nsgoharmony)

package microphone

// Supported says this target can record: on Android, that the runtime reports recording support; elsewhere only while nsgotest's fake microphone is connected.
func Supported() bool { return reachable() && recorderSupported() }

// Allowed says the app may record without asking: on Android, that it holds RECORD_AUDIO.
func Allowed() bool { return reachable() && recorderAllowed() }

// Authorize asks for the microphone the first time, waiting for the answer, so call it off the UI. It answers nil once the app may record and ErrDenied when it may not. On Android it asks for RECORD_AUDIO through the visible activity, and answers ErrUnavailable when none is visible; it reports ErrUnsupported on targets that cannot record.
func Authorize() error {
	if !reachable() {
		return ErrUnsupported
	}
	return recorderAuthorize()
}

// CaptureFrom streams bounded 16-bit mono PCM over the recorder bridge on Android (or nsgotest's fake microphone), and reports ErrUnsupported on targets without capture support.
func CaptureFrom(device string, rate int, samples func([]int16)) (*Stream, error) {
	if reachable() {
		return recorderCapture(device, rate, samples)
	}
	return nil, ErrUnsupported
}

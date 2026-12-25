//go:build !((darwin && !ios && !nsgotui && !nsgoandroidhost) || (windows && !nsgotui && !nsgoandroidhost) || (linux && !android && !nsgotui && !nsgoandroidhost) || (js && wasm && !nsgominiprogram && !nsgoharmony))

package screencapture

import "github.com/nsgo-dev/nsgo/core"

func platformSupported() bool { return false }

func platformAudioSupported() bool { return false }

func platformDisplays(done func([]Display, error)) {
	done(nil, ErrUnsupported)
}

func platformWindows(done func([]Window, error)) {
	done(nil, ErrUnsupported)
}

func platformFrames(_ Options, _ func(Frame), done func(error)) (stop func()) {
	done(ErrUnsupported)
	return func() {}
}

func platformPickFrames(_ *core.Scope, _ PickOptions, _ func(Frame), _ func(AudioFrame), done func(error)) (stop func()) {
	done(ErrUnsupported)
	return func() {}
}

func platformRecord(_ string, _ Options, done func(Recording, error)) (stop func()) {
	done(Recording{}, ErrUnsupported)
	return func() {}
}

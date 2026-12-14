//go:build nsgotui || (!nsgoandroidhost && ((ios && nsgowatch) || (js && wasm && (nsgominiprogram || nsgoharmony)) || (!darwin && !windows && !linux && !android && !(js && wasm))))

package camera

func platformSupported() bool { return false }

func platformDevices(done func([]Device, error)) {
	done(nil, ErrUnsupported)
}

func platformFrames(_ Options, _ func(Frame), done func(error)) (stop func()) {
	done(ErrUnsupported)
	return func() {}
}

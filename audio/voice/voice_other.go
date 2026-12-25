//go:build nsgotui || (ios && (tvos || nsgowatch)) || (js && wasm && (nsgominiprogram || nsgoharmony)) || (!darwin && !windows && !android && !nsgoandroidhost && !linux && !(js && wasm))

package voice

import "github.com/nsgo-dev/nsgo/internal/driver"

func platformSupported() bool { return false }

func platformOpen(Config, func(error), func(driver.AudioRouteChange)) (voiceBackend, error) {
	return nil, ErrUnsupported
}

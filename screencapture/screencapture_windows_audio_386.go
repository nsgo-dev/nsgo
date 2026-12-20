//go:build windows && 386 && !nsgotui && !nsgoandroidhost

package screencapture

func platformAudioSupported() bool { return false }

func startWinSystemAudio(_ bool, _ func(AudioFrame), _ <-chan struct{}) <-chan struct{} {
	done := make(chan struct{})
	close(done)
	return done
}

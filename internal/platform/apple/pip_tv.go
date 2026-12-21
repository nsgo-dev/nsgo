//go:build darwin

package apple

import (
	"runtime"
	"sync"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func television() bool {
	if runtime.GOOS != "ios" {
		return false
	}
	device := ffi.GetID(objc.ID(Class("UIDevice")), sel("currentDevice"))
	return ffi.GetInt(device, sel("userInterfaceIdiom")) == 2
}

var (
	tvNowPlayingClassOnce sync.Once
	tvNowPlayingClassVal  objc.Class
)

func tvNowPlayingClass() objc.Class {
	tvNowPlayingClassOnce.Do(func() {
		tvNowPlayingClassVal = func() objc.Class {
			load("/System/Library/Frameworks/MediaPlayer.framework/MediaPlayer")
			return Class("MPNowPlayingSession")
		}()
	})
	return tvNowPlayingClassVal
}

// A custom player layer on tvOS must belong to a Now Playing session. Keep
// that session with the player until its PiP generation finishes stopping.
func newTVNowPlaying(player objc.ID) objc.ID {
	if !television() || player == 0 {
		return 0
	}
	cls := tvNowPlayingClass()
	if cls == 0 {
		return 0
	}
	players := ffi.GetIDOfID(objc.ID(Class("NSArray")), sel("arrayWithObject:"), player)
	session := ffi.GetIDOfID(ffi.GetID(objc.ID(cls), sel("alloc")), sel("initWithPlayers:"), players)
	if session != 0 {
		ffi.SendBool(session, sel("setAutomaticallyPublishesNowPlayingInfo:"), true)
		ffi.SendUintptr(session, sel("becomeActiveIfPossibleWithCompletion:"), uintptr(0))
	}
	return session
}

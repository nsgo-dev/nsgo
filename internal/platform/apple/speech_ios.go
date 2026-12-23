//go:build ios

package apple

import (
	"errors"
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/audiosession"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

const (
	speechIsIOS  = true
	avfAudioPath = "/System/Library/Frameworks/AVFAudio.framework/AVFAudio"
)

// holdSpeechSession holds the shared AVAudioSession at the level that records
// for dictation as long as the session runs, which internal/audiosession weighs
// against its other holders.
func holdSpeechSession() (leave func(), err error) {
	leave, err = audiosession.Hold(audiosession.Dictation)
	if err != nil {
		return nil, errors.New("apple: cannot activate the audio session for speech")
	}
	return leave, nil
}

// markSpeechInterrupted records that iOS interrupted or invalidated the shared
// audio session so subsequent holds reactivate AVAudioSession.
func markSpeechInterrupted() {
	audiosession.MarkInterrupted()
}

// observeSpeechCapture observes AVAudioSession interruptions, audio route
// changes, and AVAudioEngine configuration changes for one recording. The
// callback runs on the notification's posting thread; callers must hop to the
// main queue before tearing down the engine so they never deadlock on
// AVAudioEngine's internal notification queue.
func observeSpeechCapture(engine objc.ID, onInterrupt func()) func() {
	sessionClass := Class("AVAudioSession")
	if sessionClass == 0 || engine == 0 {
		return func() {}
	}
	session := objc.ID(sessionClass).Send(sel("sharedInstance"))
	if session == 0 {
		return func() {}
	}
	center := objc.ID(Class("NSNotificationCenter")).Send(sel("defaultCenter"))
	if center == 0 {
		return func() {}
	}
	interruptionName := Global(avfAudioPath, "AVAudioSessionInterruptionNotification")
	interruptionKey := Global(avfAudioPath, "AVAudioSessionInterruptionTypeKey")
	routeName := Global(avfAudioPath, "AVAudioSessionRouteChangeNotification")
	routeKey := Global(avfAudioPath, "AVAudioSessionRouteChangeReasonKey")
	configName := Global(avfAudioPath, "AVAudioEngineConfigurationChangeNotification")

	var tokens []objc.ID
	add := func(name, object objc.ID, kind speechNotificationKind, key objc.ID) {
		if name == 0 || object == 0 {
			return
		}
		block := objcblock.New(func(_ objc.Block, note objc.ID) {
			var (
				code    uint
				hasCode bool
			)
			if key != 0 && note != 0 {
				if info := note.Send(sel("userInfo")); info != 0 {
					if val := info.Send(selObjectForKey, key); val != 0 &&
						objc.Send[bool](val, sel("respondsToSelector:"), sel("unsignedIntegerValue")) {
						code = objc.Send[uint](val, sel("unsignedIntegerValue"))
						hasCode = true
					}
				}
			}
			if speechNotificationStopsCapture(kind, code, hasCode) {
				onInterrupt()
			}
		})
		// Pass queue=nil so the block reads userInfo synchronously on the
		// posting thread and hops asynchronously via OnMain when tearing down.
		token := center.Send(selAddObserver, name, object, objc.ID(0), block).Send(sel("retain"))
		block.Release()
		if token != 0 {
			tokens = append(tokens, token)
		}
	}
	add(interruptionName, session, speechNotifyInterruption, interruptionKey)
	add(routeName, session, speechNotifyRouteChange, routeKey)
	add(configName, engine, speechNotifyEngineConfig, 0)

	return sync.OnceFunc(func() {
		for _, token := range tokens {
			center.Send(sel("removeObserver:"), token)
			token.Send(sel("release"))
		}
		tokens = nil
	})
}

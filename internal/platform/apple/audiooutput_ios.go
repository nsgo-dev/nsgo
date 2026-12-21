//go:build ios

package apple

import (
	"errors"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/audiosession"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

var (
	errPCMInterrupted = errors.New("nsgo: audio: the PCM output was interrupted")
	errPCMRoute       = errors.New("nsgo: audio: the output route changed")
	errPCMDevice      = errors.New("nsgo: audio: the system's media services stopped")
)

// OutputDevices returns nil on iOS, where output routing is controlled via SetOutputRoute.
func OutputDevices() []driver.AudioOutputDevice { return nil }

func selectOutputDevice(uid string) (uint32, error) {
	if uid != "" {
		return 0, driver.ErrAudioNoDevice
	}
	return 0, nil
}

// SetOutputRoute applies a mobile voice-call audio output route on iOS through internal/audiosession.
func SetOutputRoute(route driver.AudioOutputRoute) error {
	r := audiosession.RouteDefault
	switch route {
	case driver.AudioOutputRouteSpeaker:
		r = audiosession.RouteSpeaker
	case driver.AudioOutputRouteEarpiece:
		r = audiosession.RouteEarpiece
	case driver.AudioOutputRouteBluetooth:
		r = audiosession.RouteBluetooth
	}
	return audiosession.SetOutputRoute(r)
}

func (o *audioOutput) watchRoute() func() {
	if !loadAudio() {
		return nil
	}
	var stopInterruption, stopRoute, stopDevice func()
	withPool(func() {
		center := ffi.GetID(objc.ID(Class("NSNotificationCenter")), sel("defaultCenter"))
		stopInterruption = Observe(center, avName("AVAudioSessionInterruptionNotification"), func(note objc.ID) {
			if interruptionBegan(note) {
				go o.interrupt(errPCMInterrupted)
			}
		})
		stopRoute = Observe(center, avName("AVAudioSessionRouteChangeNotification"), func(note objc.ID) {
			info := ffi.GetID(note, sel("userInfo"))
			value := ffi.GetIDOfID(info, sel("objectForKey:"), avName("AVAudioSessionRouteChangeReasonKey"))
			switch ffi.GetID(value, sel("unsignedIntegerValue")) {
			case 1, 2, 4, 6, 7, 8:
				go o.interrupt(errPCMRoute)
			}
		})
		stopDevice = Observe(center, avName("AVAudioSessionMediaServicesWereLostNotification"), func(objc.ID) {
			go o.interrupt(errPCMDevice)
		})
	})
	return func() {
		OnMain(func() {
			stopInterruption()
			stopRoute()
			stopDevice()
		})
	}
}

func (o *audioOutput) holdSession() (func(), error) {
	level := audiosession.Ambient
	switch o.conf.Session {
	case driver.AudioSessionPlayback:
		level = audiosession.Playback
	case driver.AudioSessionMixWithOthers:
		level = audiosession.Mixing
	case driver.AudioSessionVoiceChat:
		level = audiosession.VoiceChat
	}
	return audiosession.HoldOutput(level, o.conf.Latency)
}

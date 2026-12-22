package apple

import "github.com/nsgo-dev/nsgo/internal/driver"

// This file builds on every system so speech error mapping, stop timeout
// policy, and iOS AVAudioSession interruption/route-change filtering can be
// tested on any host without Apple frameworks.

type speechNotificationKind uint8

const (
	speechNotifyInterruption speechNotificationKind = iota
	speechNotifyRouteChange
	speechNotifyEngineConfig
)

const (
	// AVAudioSessionInterruptionTypeBegan.
	avAudioSessionInterruptionBegan uint = 1
	// AVAudioSessionRouteChangeReason values that invalidate active capture:
	// NewDeviceAvailable (1), OldDeviceUnavailable (2), WakeFromSleep (7),
	// NoSuitableRouteForCategory (8). CategoryChange (3) is ignored.
	avAudioSessionRouteNewDevice        uint = 1
	avAudioSessionRouteOldDevice        uint = 2
	avAudioSessionRouteWakeFromSleep    uint = 7
	avAudioSessionRouteNoSuitableDevice uint = 8
)

// speechNotificationStopsCapture reports whether an AVFAudio notification
// should end an active iOS speech recording with SpeechAudioCapture.
func speechNotificationStopsCapture(kind speechNotificationKind, code uint, hasCode bool) bool {
	switch kind {
	case speechNotifyInterruption:
		return hasCode && code == avAudioSessionInterruptionBegan
	case speechNotifyRouteChange:
		if !hasCode {
			return false
		}
		switch code {
		case avAudioSessionRouteNewDevice,
			avAudioSessionRouteOldDevice,
			avAudioSessionRouteWakeFromSleep,
			avAudioSessionRouteNoSuitableDevice:
			return true
		}
		return false
	case speechNotifyEngineConfig:
		return true
	}
	return false
}

// speechErrorForPlatform maps an SFSpeechRecognizer NSError domain and code to
// a Web Speech API error code. On iOS, our own abort already detaches the
// session before cancelling the task, so any cancellation or stop failure that
// reaches the handler is reported as SpeechFailed rather than promoted to a
// clean final result.
func speechErrorForPlatform(domain string, code int, stopping, isIOS bool) string {
	switch domain {
	case "kAFAssistantErrorDomain":
		switch code {
		case 203, 1110: // nothing recognized, no speech detected
			return driver.SpeechNoSpeech
		case 216, 209, 301: // cancelled
			if isIOS {
				return driver.SpeechFailed
			}
			return ""
		case 1107: // network error
			return driver.SpeechNetwork
		case 1700: // dictation is off
			return driver.SpeechNotAllowed
		}
	case "kLSRErrorDomain":
		switch code {
		case 301: // cancelled
			if isIOS {
				return driver.SpeechFailed
			}
			return ""
		case 102: // the language's assets are missing
			return driver.SpeechLanguageUnsupported
		case 201: // Siri and Dictation are off
			return driver.SpeechNotAllowed
		}
	case "NSURLErrorDomain":
		return driver.SpeechNetwork
	}
	if stopping && !isIOS {
		return ""
	}
	return driver.SpeechFailed
}

// speechStopTimeoutError returns the error reported when SpeechStop times out
// waiting for a final recognizer callback: SpeechFailed on iOS (never promoting
// interim text to final), and "" on macOS.
func speechStopTimeoutError(isIOS bool) string {
	if isIOS {
		return driver.SpeechFailed
	}
	return ""
}

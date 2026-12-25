package apple

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestSpeechNotificationStopsCapture(t *testing.T) {
	// Interruption began stops; interruption ended or missing code does not.
	if !speechNotificationStopsCapture(speechNotifyInterruption, avAudioSessionInterruptionBegan, true) {
		t.Error("interruption began should stop capture")
	}
	if speechNotificationStopsCapture(speechNotifyInterruption, 0, true) {
		t.Error("interruption ended should not stop capture")
	}
	if speechNotificationStopsCapture(speechNotifyInterruption, avAudioSessionInterruptionBegan, false) {
		t.Error("interruption without type key should not stop capture")
	}

	// Hardware route changes stop capture; our own category change (3) does not.
	for _, reason := range []uint{
		avAudioSessionRouteNewDevice,
		avAudioSessionRouteOldDevice,
		avAudioSessionRouteWakeFromSleep,
		avAudioSessionRouteNoSuitableDevice,
	} {
		if !speechNotificationStopsCapture(speechNotifyRouteChange, reason, true) {
			t.Errorf("route change reason %d should stop capture", reason)
		}
	}
	if speechNotificationStopsCapture(speechNotifyRouteChange, 3, true) {
		t.Error("route change reason 3 (CategoryChange) should be ignored")
	}
	if speechNotificationStopsCapture(speechNotifyRouteChange, 1, false) {
		t.Error("route change without reason key should not stop capture")
	}

	// Engine configuration change always stops capture.
	if !speechNotificationStopsCapture(speechNotifyEngineConfig, 0, false) {
		t.Error("engine configuration change should stop capture")
	}
}

func TestSpeechErrorForPlatform(t *testing.T) {
	// Common mappings on both platforms.
	for _, isIOS := range []bool{false, true} {
		if got := speechErrorForPlatform("kAFAssistantErrorDomain", 1110, false, isIOS); got != driver.SpeechNoSpeech {
			t.Errorf("ios=%v 1110 = %q, want %q", isIOS, got, driver.SpeechNoSpeech)
		}
		if got := speechErrorForPlatform("kAFAssistantErrorDomain", 203, false, isIOS); got != driver.SpeechNoSpeech {
			t.Errorf("ios=%v 203 = %q, want %q", isIOS, got, driver.SpeechNoSpeech)
		}
		if got := speechErrorForPlatform("kAFAssistantErrorDomain", 1107, false, isIOS); got != driver.SpeechNetwork {
			t.Errorf("ios=%v 1107 = %q, want %q", isIOS, got, driver.SpeechNetwork)
		}
		if got := speechErrorForPlatform("kLSRErrorDomain", 201, false, isIOS); got != driver.SpeechNotAllowed {
			t.Errorf("ios=%v 201 = %q, want %q", isIOS, got, driver.SpeechNotAllowed)
		}
		if got := speechErrorForPlatform("kLSRErrorDomain", 102, false, isIOS); got != driver.SpeechLanguageUnsupported {
			t.Errorf("ios=%v 102 = %q, want %q", isIOS, got, driver.SpeechLanguageUnsupported)
		}
		if got := speechErrorForPlatform("NSURLErrorDomain", -1009, false, isIOS); got != driver.SpeechNetwork {
			t.Errorf("ios=%v NSURLErrorDomain = %q, want %q", isIOS, got, driver.SpeechNetwork)
		}
	}

	// Cancellations and stop failures: iOS reports SpeechFailed; macOS treats as clean end.
	for _, tc := range []struct {
		domain string
		code   int
	}{
		{"kAFAssistantErrorDomain", 216},
		{"kAFAssistantErrorDomain", 209},
		{"kAFAssistantErrorDomain", 301},
		{"kLSRErrorDomain", 301},
	} {
		for _, stopping := range []bool{false, true} {
			if got := speechErrorForPlatform(tc.domain, tc.code, stopping, true); got != driver.SpeechFailed {
				t.Errorf("iOS %s:%d stopping=%v = %q, want %q", tc.domain, tc.code, stopping, got, driver.SpeechFailed)
			}
			if got := speechErrorForPlatform(tc.domain, tc.code, stopping, false); got != "" {
				t.Errorf("macOS %s:%d stopping=%v = %q, want empty", tc.domain, tc.code, stopping, got)
			}
		}
	}
	if got := speechErrorForPlatform("SomeDomain", 1, true, true); got != driver.SpeechFailed {
		t.Errorf("iOS stopping unknown error = %q, want %q", got, driver.SpeechFailed)
	}
	if got := speechErrorForPlatform("SomeDomain", 1, true, false); got != "" {
		t.Errorf("macOS stopping unknown error = %q, want empty", got)
	}
	if got := speechStopTimeoutError(true); got != driver.SpeechFailed {
		t.Errorf("iOS stop timeout = %q, want %q", got, driver.SpeechFailed)
	}
	if got := speechStopTimeoutError(false); got != "" {
		t.Errorf("macOS stop timeout = %q, want empty", got)
	}
}

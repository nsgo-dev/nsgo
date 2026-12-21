//go:build darwin

package apple

import (
	"strings"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Speaking speaks text for macOS, iOS, tvOS and watchOS with AVSpeechSynthesizer: one synthesizer in the process, as there is one audio output, which speaks one utterance at a time, a new one stopping the one before. Its state is the main thread's; the delegate's reports hop there.
var speaking struct {
	synthesizer objc.ID
	// run is the utterance being spoken, nil for none.
	run *speakRun
}

// speakRun is an utterance being spoken and where it reports.
type speakRun struct {
	id        uint32
	dispatch  func(driver.Event)
	utterance objc.ID
	leave     func()
}

const (
	// avSpeechDefaultRate is AVSpeechUtteranceDefaultSpeechRate, between AVSpeechUtteranceMinimumSpeechRate's 0 and Maximum's 1.
	avSpeechDefaultRate = 0.5
	avfaudioPath        = "/System/Library/Frameworks/AVFAudio.framework/AVFAudio"
)

// Test seams for verifying session acquisition and synthesizer lifecycle without playing audio on test runners.
var (
	ensureSpeakLoaded   = func() bool { return loadSpeak() }
	acquireSpeakSession = holdSpeakSession
	synthSpeak          = func(u objc.ID) { ffi.SendID(speaking.synthesizer, sel("speakUtterance:"), u) }
	synthStop           = func() { ffi.SendInt(speaking.synthesizer, sel("stopSpeakingAtBoundary:"), 0) } // AVSpeechBoundaryImmediate
)

// SpeakAvailable is Environment.Speak: every macOS, iOS, tvOS and watchOS NSGo runs on has AVSpeechSynthesizer, which loads only once the app speaks.
func SpeakAvailable() bool { return true }

// loadSpeak loads AVFoundation/AVFAudio and makes the synthesizer and its delegate, reporting whether it could.
var (
	loadSpeakOnce sync.Once
	loadSpeakVal  bool
)

func loadSpeak() bool {
	loadSpeakOnce.Do(func() {
		loadSpeakVal = func() bool {
			if _, err := purego.Dlopen(avPath, purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
				if _, err := purego.Dlopen(avfaudioPath, purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
					return false
				}
			}
			if Class("AVSpeechSynthesizer") == 0 || Class("AVSpeechUtterance") == 0 || Class("AVSpeechSynthesisVoice") == 0 {
				if _, err := purego.Dlopen(avfaudioPath, purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
					return false
				}
				if Class("AVSpeechSynthesizer") == 0 || Class("AVSpeechUtterance") == 0 || Class("AVSpeechSynthesisVoice") == 0 {
					return false
				}
			}
			var protocols []*objc.Protocol
			if p := ffi.GetProtocol("AVSpeechSynthesizerDelegate"); p != nil {
				protocols = append(protocols, p)
			}
			ended := func(stopped bool) func(objc.ID, objc.SEL, objc.ID, objc.ID) {
				return func(_ objc.ID, _ objc.SEL, _, utterance objc.ID) {
					OnMain(func() { spoken(utterance, stopped) })
				}
			}
			delegate := ffi.GetID(objc.ID(RegisterClass("NsgoSpeechSynthesizerDelegate", Class("NSObject"), protocols, []objc.MethodDef{
				{Cmd: sel("speechSynthesizer:didFinishSpeechUtterance:"), Fn: ended(false)},
				{Cmd: sel("speechSynthesizer:didCancelSpeechUtterance:"), Fn: ended(true)},
			})), sel("new"))
			speaking.synthesizer = ffi.GetID(objc.ID(Class("AVSpeechSynthesizer")), sel("new"))
			if speaking.synthesizer == 0 {
				return false
			}
			if ffi.GetBoolOfSel(speaking.synthesizer, sel("respondsToSelector:"), sel("setUsesApplicationAudioSession:")) {
				ffi.SendBool(speaking.synthesizer, sel("setUsesApplicationAudioSession:"), true)
			}
			ffi.SendID(speaking.synthesizer, sel("setDelegate:"), delegate)
			return true
		}()
	})
	return loadSpeakVal
}

// HandleSpeak carries out an ItemSpeak of utterance or request id, on the main thread, reporting EventSpeak through dispatch.
func HandleSpeak(id uint32, r driver.SpeakRequest, dispatch func(driver.Event)) {
	report := func(e driver.SpeakEvent) { dispatch(driver.Event{Kind: driver.EventSpeak, Count: id, Data: &e}) }
	if !ensureSpeakLoaded() {
		if r.Command != driver.SpeakStop {
			// No synthesizer: an utterance fails, and there are no voices.
			report(driver.SpeakEvent{Error: driver.SpeakUnavailable})
		}
		return
	}
	switch r.Command {
	case driver.SpeakStart:
		stopSpeaking()
		voice, code := speakVoice(r.Lang, r.Voice)
		if voice == 0 {
			report(driver.SpeakEvent{Error: code})
			return
		}
		leave, err := acquireSpeakSession()
		if err != nil {
			report(driver.SpeakEvent{Error: driver.SpeakAudioBusy})
			return
		}
		u := ffi.GetID(ffi.GetIDOfID(objc.ID(Class("AVSpeechUtterance")), sel("speechUtteranceWithString:"), NSString(r.Text)), sel("retain"))
		if u == 0 {
			if leave != nil {
				leave()
			}
			report(driver.SpeakEvent{Error: driver.SpeakFailed})
			return
		}
		ffi.SendID(u, sel("setVoice:"), voice)
		ffi.SendFloat32(u, sel("setRate:"), driver.SpeakScale(r.Rate, avSpeechDefaultRate/2, avSpeechDefaultRate, 1))
		ffi.SendFloat32(u, sel("setPitchMultiplier:"), driver.SpeakScale(r.Pitch, 0.5, 1, 2))
		speaking.run = &speakRun{id: id, dispatch: dispatch, utterance: u, leave: leave}
		synthSpeak(u)
	case driver.SpeakStop:
		if run := speaking.run; run != nil && run.id == id {
			stopSpeaking()
		}
	case driver.SpeakVoices:
		report(driver.SpeakEvent{Voices: speakVoices()})
	}
}

// stopSpeaking stops the utterance being spoken, which reports itself stopped.
func stopSpeaking() {
	run := speaking.run
	if run == nil {
		return
	}
	// The delegate hears the cancel later, of an utterance no longer the one running: the run ends here.
	speaking.run = nil
	synthStop()
	run.end(driver.SpeakEvent{Stopped: true})
}

// spoken is the delegate's report that utterance finished, or was stopped.
func spoken(utterance objc.ID, stopped bool) {
	run := speaking.run
	if run == nil || run.utterance != utterance {
		return
	}
	speaking.run = nil
	run.end(driver.SpeakEvent{Stopped: stopped})
}

// end reports the run's end and lets its utterance and audio session go.
func (run *speakRun) end(e driver.SpeakEvent) {
	ffi.Send(run.utterance, sel("release"))
	if run.leave != nil {
		run.leave()
	}
	run.dispatch(driver.Event{Kind: driver.EventSpeak, Count: run.id, Data: &e})
}

// speakVoice is the voice of id, or the default one of lang, else 0 and why.
func speakVoice(lang, id string) (objc.ID, string) {
	class := objc.ID(Class("AVSpeechSynthesisVoice"))
	if id != "" {
		// Some macOS versions return a default voice for an unknown ID; an explicit choice must resolve to that voice, not a fallback.
		if v := ffi.GetIDOfID(class, sel("voiceWithIdentifier:"), NSString(id)); v != 0 && GoString(ffi.GetID(v, sel("identifier"))) == id {
			return v, ""
		}
		logging.Warnf("nsgo: speak: no voice %q", id)
		return 0, driver.SpeakVoiceUnavailable
	}
	if v := ffi.GetIDOfID(class, sel("voiceWithLanguage:"), NSString(lang)); v != 0 {
		return v, ""
	}
	// voiceWithLanguage: knows "en-US", not "en": the first voice of a tag under lang speaks it.
	all := ffi.GetID(class, sel("speechVoices"))
	prefix := strings.ToLower(lang) + "-"
	for i := range ffi.GetUint(all, sel("count")) {
		v := ffi.GetIDOfUint(all, sel("objectAtIndex:"), i)
		if strings.HasPrefix(strings.ToLower(GoString(ffi.GetID(v, sel("language")))), prefix) {
			return v, ""
		}
	}
	return 0, driver.SpeakLanguageUnavailable
}

// speakVoices lists the voices installed.
func speakVoices() []driver.Voice {
	all := ffi.GetID(objc.ID(Class("AVSpeechSynthesisVoice")), sel("speechVoices"))
	n := ffi.GetUint(all, sel("count"))
	voices := make([]driver.Voice, 0, n)
	for i := range n {
		v := ffi.GetIDOfUint(all, sel("objectAtIndex:"), i)
		voices = append(voices, driver.Voice{ID: GoString(ffi.GetID(v, sel("identifier"))), Name: GoString(ffi.GetID(v, sel("name"))),
			Lang: GoString(ffi.GetID(v, sel("language")))})
	}
	return voices
}

//go:build darwin

package apple

import (
	"sync"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
	"github.com/nsgo-dev/nsgo/internal/platform/privacy"
)

// Speech recognizes speech for macOS and iOS, as NSH's speech.rs: the
// Speech framework's recognizer fed by AVAudioEngine's input, one session
// in the process at a time, as there is one microphone. Its state is the
// main thread's; the recognizer's handler and the permission prompts hop
// there.
var speech speechState

type speechState struct{ run *speechRun }

// speechRun is a session's objects, each retained.
type speechRun struct {
	id                    uint32
	dispatch              func(driver.Event)
	interim               bool
	engine, request, task objc.ID
	recognizer            objc.ID
	stopObservers         func()
	leave                 func()
	stopTimer             *time.Timer
	text                  string
	stopping              bool
	tapInstalled          bool
	done                  bool
}

const speechStopTimeout = 3 * time.Second

const (
	speechPath    = "/System/Library/Frameworks/Speech.framework/Speech"
	avPath        = "/System/Library/Frameworks/AVFoundation.framework/AVFoundation"
	authNotAsked  = 0
	authAllowed   = 3 // SFSpeechRecognizerAuthorizationStatusAuthorized
	speechBufSize = 1024
)

// SpeechAvailable is Environment.Speech: every macOS and iOS NSGo runs on
// has the Speech framework, which loads only once a session starts.
func SpeechAvailable() bool { return true }

// loadSpeech loads the Speech framework and AVFoundation, reporting
// whether they have what a session needs.
var (
	loadSpeechOnce sync.Once
	loadSpeechVal  bool
)

func loadSpeech() bool {
	loadSpeechOnce.Do(func() {
		loadSpeechVal = func() bool {
			if _, err := purego.Dlopen(speechPath, purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
				return false
			}
			if _, err := purego.Dlopen(avPath, purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
				return false
			}
			return Class("SFSpeechRecognizer") != 0 && Class("AVAudioEngine") != 0
		}()
	})
	return loadSpeechVal
}

// HandleSpeech carries out an ItemSpeech for session id, on the main
// thread, reporting EventSpeech through dispatch.
func HandleSpeech(id uint32, r driver.SpeechRequest, dispatch func(driver.Event)) {
	s := &speech
	switch r.Command {
	case driver.SpeechStart:
		if s.run != nil {
			s.teardown(s.run)
		}
		run := &speechRun{id: id, dispatch: dispatch, interim: r.Interim}
		s.run = run
		if !loadSpeech() {
			s.finish(run, driver.SpeechUnavailable)
			return
		}
		for _, key := range []string{"NSMicrophoneUsageDescription", "NSSpeechRecognitionUsageDescription"} {
			if !privacy.DeclaresUsage(key) {
				// The system would end the app as it asks.
				logging.Errorf("nsgo: speech needs %s in the app's Info.plist (nsgo.yaml's apple.info)", key)
				s.finish(run, driver.SpeechNotAllowed)
				return
			}
		}
		s.authorize(run, func() { s.begin(run, r.Lang) })
	case driver.SpeechStop:
		run := s.run
		switch {
		case run == nil || run.id != id || run.done:
		case run.stopping:
			// Already stopping: do not remove the tap or arm the timeout twice.
		case run.engine == 0:
			// Still asking for permission: it ends with nothing heard.
			s.finish(run, "")
		default:
			// The recognizer finishes with what it heard: a final result,
			// or an error when it heard nothing (or times out on iOS).
			run.stopping = true
			s.stopAudio(run)
			run.request.Send(sel("endAudio"))
			run.stopTimer = time.AfterFunc(speechStopTimeout, func() {
				OnMain(func() { s.stopTimeout(run) })
			})
		}
	case driver.SpeechAbort:
		if run := s.run; run != nil && run.id == id {
			run.done = true
			s.teardown(run)
		}
	}
}

// authorize has the user allow speech recognition and the microphone,
// asking once each, then runs next; a refusal ends the session.
func (s *speechState) authorize(run *speechRun, next func()) {
	recognizer := objc.ID(Class("SFSpeechRecognizer"))
	switch objc.Send[int](recognizer, sel("authorizationStatus")) {
	case authAllowed:
	case authNotAsked:
		block := objcblock.New(func(_ objc.Block, status int) {
			OnMain(func() {
				if status != authAllowed {
					s.finish(run, driver.SpeechNotAllowed)
					return
				}
				s.authorize(run, next)
			})
		})
		recognizer.Send(sel("requestAuthorization:"), block)
		block.Release()
		return
	default:
		s.finish(run, driver.SpeechNotAllowed)
		return
	}
	// The microphone's check and prompt are privacy's, which core's permission requests share.
	switch privacy.Status(driver.PermissionMicrophone) {
	case driver.PermissionGranted:
		if !run.done {
			next()
		}
	case driver.PermissionNotAsked:
		privacy.Request(driver.PermissionMicrophone, func(status int) {
			OnMain(func() {
				if status != driver.PermissionGranted {
					s.finish(run, driver.SpeechNotAllowed)
					return
				}
				if !run.done {
					next()
				}
			})
		})
	default:
		s.finish(run, driver.SpeechNotAllowed)
	}
}

// begin starts the recognizer of lang on the microphone's input.
func (s *speechState) begin(run *speechRun, lang string) {
	if run.done || s.run != run {
		return
	}
	alloc := objc.ID(Class("SFSpeechRecognizer")).Send(sel("alloc"))
	if lang != "" {
		locale := objc.ID(Class("NSLocale")).Send(sel("localeWithLocaleIdentifier:"), NSString(lang))
		run.recognizer = alloc.Send(sel("initWithLocale:"), locale)
	} else {
		run.recognizer = alloc.Send(sel("init"))
	}
	if run.recognizer == 0 {
		s.finish(run, driver.SpeechLanguageUnsupported)
		return
	}
	if !objc.Send[bool](run.recognizer, sel("isAvailable")) {
		s.finish(run, driver.SpeechNetwork)
		return
	}
	leave, err := holdSpeechSession()
	if err != nil {
		s.finish(run, driver.SpeechAudioCapture)
		return
	}
	run.leave = leave
	run.engine = objc.ID(Class("AVAudioEngine")).Send(sel("new"))
	run.stopObservers = observeSpeechCapture(run.engine, func() {
		markSpeechInterrupted()
		// Engine notifications can fire on an internal audio queue; hop to the
		// main queue and check session identity so a late callback cannot end a
		// newer recording.
		OnMain(func() {
			if !run.done && s.run == run {
				s.finish(run, driver.SpeechAudioCapture)
			}
		})
	})
	input := run.engine.Send(sel("inputNode"))
	format := input.Send(sel("outputFormatForBus:"), uint(0))
	if input == 0 || format == 0 || objc.Send[float64](format, sel("sampleRate")) == 0 {
		s.finish(run, driver.SpeechAudioCapture)
		return
	}
	run.request = objc.ID(Class("SFSpeechAudioBufferRecognitionRequest")).Send(sel("new"))
	run.request.Send(sel("setShouldReportPartialResults:"), run.interim)
	request := run.request
	// On the audio thread: the request takes buffers from any thread.
	tap := objcblock.New(func(_ objc.Block, buffer, _ objc.ID) { request.Send(sel("appendAudioPCMBuffer:"), buffer) })
	input.Send(sel("installTapOnBus:bufferSize:format:block:"), uint(0), uint32(speechBufSize), format, tap)
	tap.Release()
	run.tapInstalled = true
	run.engine.Send(sel("prepare"))
	if !objc.Send[bool](run.engine, sel("startAndReturnError:"), objc.ID(0)) {
		s.finish(run, driver.SpeechAudioCapture)
		return
	}
	handler := objcblock.New(func(_ objc.Block, result, failure objc.ID) {
		// Read what the objects say here, as they are gone by the time
		// the main thread runs.
		var text, domain string
		var errCode int
		final := false
		if result != 0 {
			text = GoString(result.Send(sel("bestTranscription")).Send(sel("formattedString")))
			final = objc.Send[bool](result, sel("isFinal"))
		} else if failure != 0 {
			domain = GoString(failure.Send(sel("domain")))
			errCode = objc.Send[int](failure, sel("code"))
		}
		OnMain(func() {
			if run.done || s.run != run {
				return
			}
			if result != 0 {
				run.text = text
				s.report(run, driver.SpeechEvent{Phase: driver.SpeechResult, Text: text, Final: final})
				if final {
					s.finish(run, "")
				}
				return
			}
			code := speechErrorForPlatform(domain, errCode, run.stopping, speechIsIOS)
			if code == "" && !speechIsIOS && run.stopping && run.text != "" {
				s.report(run, driver.SpeechEvent{Phase: driver.SpeechResult, Text: run.text, Final: true})
			}
			s.finish(run, code)
		})
	})
	task := run.recognizer.Send(sel("recognitionTaskWithRequest:resultHandler:"), run.request, handler)
	handler.Release()
	if task == 0 {
		s.finish(run, driver.SpeechFailed)
		return
	}
	run.task = task.Send(sel("retain"))
	s.report(run, driver.SpeechEvent{Phase: driver.SpeechStarted})
}

func (s *speechState) stopTimeout(run *speechRun) {
	if run.done || s.run != run {
		return
	}
	code := speechStopTimeoutError(speechIsIOS)
	if code == "" && run.text != "" {
		s.report(run, driver.SpeechEvent{Phase: driver.SpeechResult, Text: run.text, Final: true})
	}
	s.finish(run, code)
}

func (s *speechState) report(run *speechRun, e driver.SpeechEvent) {
	run.dispatch(driver.Event{Kind: driver.EventSpeech, Count: run.id, Data: &e})
}

// finish ends the session with code, "" for none, once.
func (s *speechState) finish(run *speechRun, code string) {
	if run.done {
		return
	}
	run.done = true
	s.teardown(run)
	s.report(run, driver.SpeechEvent{Phase: driver.SpeechEnded, Text: run.text, Error: code})
}

// stopAudio removes capture observers first, stops the microphone and removes
// its tap at most once, then releases the shared audio session last.
func (s *speechState) stopAudio(run *speechRun) {
	if run.stopObservers != nil {
		run.stopObservers()
		run.stopObservers = nil
	}
	if run.engine != 0 {
		if objc.Send[bool](run.engine, sel("isRunning")) {
			run.engine.Send(sel("stop"))
		}
		if run.tapInstalled {
			run.engine.Send(sel("inputNode")).Send(sel("removeTapOnBus:"), uint(0))
			run.tapInstalled = false
		}
		run.engine.Send(sel("release"))
		run.engine = 0
	}
	if run.leave != nil {
		run.leave()
		run.leave = nil
	}
}

// teardown lets the session's objects go, cancelling the recognizer.
func (s *speechState) teardown(run *speechRun) {
	if run.stopTimer != nil {
		run.stopTimer.Stop()
		run.stopTimer = nil
	}
	s.stopAudio(run)
	if run.task != 0 {
		run.task.Send(sel("cancel"))
		run.task.Send(sel("release"))
		run.task = 0
	}
	for _, o := range []*objc.ID{&run.request, &run.recognizer} {
		if *o != 0 {
			(*o).Send(sel("release"))
			*o = 0
		}
	}
	if s.run == run {
		s.run = nil
	}
}

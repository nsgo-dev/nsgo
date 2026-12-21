//go:build windows

package windows

import (
	"sync"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

// Speech recognition through WinRT's Windows.Media.SpeechRecognition.SpeechRecognizer and its ContinuousRecognitionSession: one session in the process at a time, a new one aborting the one before. Its state is the UI thread's; WinRT completion and session callbacks run on worker threads and post extracted values back to the window.

var (
	iidLanguageFactory                 = parseGUID("9b0252ac-0c27-44f8-b792-9793fb66c63e")
	iidLanguage                        = parseGUID("ea79a752-f7c2-4265-b1bd-c4dec4e4f080")
	iidSpeechRecognizerStatics         = parseGUID("87a35eac-a7dc-4b0b-bcc9-24f47c0b7ebf")
	iidSpeechRecognizerFactory         = parseGUID("60c488dd-7fb8-4033-ac70-d046f64818e1")
	iidSpeechRecognizer                = parseGUID("0bc3c9cb-c26a-40f2-aeb5-8096b2e48073")
	iidSpeechRecognizer2               = parseGUID("63c9baf1-91e3-4ea4-86a1-7c3867d084a6")
	iidSpeechContinuousSession         = parseGUID("6a213c04-6614-49f8-99a2-b5e9b3a085c8")
	iidSpeechCompilationResult         = parseGUID("407e6c5d-6ac7-4da4-9cc1-2fce32cf7489")
	iidSpeechRecognitionResult         = parseGUID("4e303157-034e-4652-857e-d0454cc4beec")
	iidSpeechHypothesisArgs            = parseGUID("55161a7a-8023-5866-411d-1213bb271476")
	iidSpeechHypothesis                = parseGUID("7a7b25b0-99c5-4f7d-bf84-10aa1302b634")
	iidSpeechContinuousResultArgs      = parseGUID("19091e1e-6e7e-5a46-40fb-76594f786504")
	iidSpeechContinuousCompletedArgs   = parseGUID("e3d069bb-e30c-5e18-424b-7fbe81f8fbd0")
	iidSpeechCompileCompleted          = parseGUID(speechCompileCompletedIIDString)
	iidSpeechHypothesisGenerated       = parseGUID(speechHypothesisGeneratedIIDString)
	iidSpeechContinuousResultGenerated = parseGUID(speechContinuousResultIIDString)
	iidSpeechContinuousCompleted       = parseGUID(speechContinuousCompletedIIDString)
)

// WinRT vtable slot indices after IInspectable's six methods.
const (
	languageFactoryCreate         = 6
	languageTagSlot               = 6
	speechStaticsSupportedTopic   = 7
	speechFactoryCreate           = 6
	speechCompileConstraintsAsync = 10
	speech2ContinuousSession      = 6
	speech2AddHypothesis          = 9
	speech2RemoveHypothesis       = 10
	continuousStartAsync          = 8
	continuousStopAsync           = 10
	continuousCancelAsync         = 11
	continuousAddCompleted        = 14
	continuousRemoveCompleted     = 15
	continuousAddResult           = 16
	continuousRemoveResult        = 17
	compilationStatusSlot         = 6
	resultStatusSlot              = 6
	resultTextSlot                = 7
	hypothesisArgsHypothesisSlot  = 6
	hypothesisTextSlot            = 6
	continuousResultArgsSlot      = 6
	continuousCompletedStatusSlot = 6
	asyncInfoErrorCodeSlot        = 8
	closableCloseSlot             = 6

	speechLanguageClass   = "Windows.Globalization.Language"
	speechRecognizerClass = "Windows.Media.SpeechRecognition.SpeechRecognizer"
)

type speechRun struct {
	w          *window
	id         uint32
	state      speechTranscript
	listening  bool
	recognizer *comObject
	rec2       *comObject
	session    *comObject

	hasHypothesis bool
	hypothesisTok eventToken
	hasResult     bool
	resultTok     eventToken
	hasCompleted  bool
	completedTok  eventToken
}

var speechSession struct {
	run *speechRun
}

// speechAvailable is Environment.Speech: Windows 10 and later register SpeechRecognizer.
var (
	speechAvailableOnce sync.Once
	speechAvailableVal  bool
)

func speechAvailable() bool {
	speechAvailableOnce.Do(func() {
		withCOMProbe(func() {
			statics := activationFactory(speechRecognizerClass, &iidSpeechRecognizerStatics)
			statics.release()
			speechAvailableVal = statics != nil
		})
	})
	return speechAvailableVal
}

// speech carries out an ItemSpeech for session id on the UI thread.
func (w *window) speech(id uint32, r driver.SpeechRequest) {
	switch r.Command {
	case driver.SpeechStart:
		if speechSession.run != nil {
			speechSession.run.teardown(true)
		}
		run := &speechRun{
			w:     w,
			id:    id,
			state: speechTranscript{interim: r.Interim},
		}
		speechSession.run = run
		run.begin(r.Lang)
	case driver.SpeechStop:
		run := speechSession.run
		if run == nil || run.w != w || run.id != id || run.state.done {
			return
		}
		run.state.stopRequested = true
		if !run.listening || run.session == nil {
			run.complete(speechStatusUserCanceled)
			return
		}
		var stopOp *comObject
		hr := ffi.ContinuousStopAsync(run.session.ptr(), unsafe.Pointer(&stopOp))
		if failed(hr) || stopOp == nil {
			run.complete(speechStatusUserCanceled)
			return
		}
		// If StopAsync fails asynchronously (for instance if the session already stopped), ensure the session finishes rather than hanging.
		stopDone := newHandler(&iidAsyncActionCompleted, func(_ uintptr, status unsafe.Pointer) {
			ok := uintptr(status) == asyncStatusCompleted
			if ok && failed(ffi.AsyncActionGetResults(stopOp.ptr())) {
				ok = false
			}
			stopOp.release()
			if !ok {
				run.w.post(func() {
					if speechSession.run == run && !run.state.done {
						run.complete(speechStatusUserCanceled)
					}
				})
			}
		})
		stopDone.agile = true
		if failed(ffi.AsyncPutCompleted(stopOp.ptr(), stopDone.ptr())) {
			stopOp.release()
		}
		stopDone.release()
	case driver.SpeechAbort:
		if run := speechSession.run; run != nil && run.w == w && run.id == id {
			run.teardown(true)
		}
	}
}

// closeSpeech tears down any active speech session owned by window w as it closes.
func (w *window) closeSpeech() {
	if run := speechSession.run; run != nil && run.w == w {
		run.teardown(true)
	}
}

func (run *speechRun) begin(lang string) {
	comApartment()
	rec, errCode := createWindowsSpeechRecognizer(lang)
	if rec == nil {
		run.fail(errCode)
		return
	}
	run.recognizer = rec
	rec2 := rec.query(&iidSpeechRecognizer2)
	if rec2 == nil {
		run.fail(driver.SpeechUnavailable)
		return
	}
	run.rec2 = rec2
	var session *comObject
	if hr := ffi.Speech2ContinuousSession(rec2.ptr(), unsafe.Pointer(&session)); failed(hr) || session == nil {
		run.fail(speechHResultError(hr))
		return
	}
	run.session = session

	if run.state.interim {
		hyp := newHandler(&iidSpeechHypothesisGenerated, func(_ uintptr, rawArgs unsafe.Pointer) {
			if rawArgs == nil {
				return
			}
			args := (*comObject)(rawArgs)
			var hypothesis *comObject
			if failed(ffi.HypothesisArgsHypothesisSlot(args.ptr(), unsafe.Pointer(&hypothesis))) || hypothesis == nil {
				return
			}
			text := winrtStringProp(hypothesis, hypothesisTextSlot)
			hypothesis.release()
			run.w.post(func() {
				if speechSession.run != run || run.state.done {
					return
				}
				if ev, ok := run.state.onHypothesis(text); ok {
					run.dispatch(ev)
				}
			})
		})
		hyp.agile = true
		var tok eventToken
		hr := ffi.Speech2AddHypothesis(rec2.ptr(), hyp.ptr(), unsafe.Pointer(&tok))
		hyp.release()
		if !failed(hr) {
			run.hasHypothesis = true
			run.hypothesisTok = tok
		}
	}

	resHandler := newHandler(&iidSpeechContinuousResultGenerated, func(_ uintptr, rawArgs unsafe.Pointer) {
		if rawArgs == nil {
			return
		}
		args := (*comObject)(rawArgs)
		var result *comObject
		if failed(ffi.ContinuousResultArgsSlot(args.ptr(), unsafe.Pointer(&result))) || result == nil {
			return
		}
		var status int32
		if failed(ffi.ResultStatusSlot(result.ptr(), &status)) {
			status = speechStatusUnknown
		}
		text := winrtStringProp(result, resultTextSlot)
		result.release()
		run.w.post(func() {
			if speechSession.run != run || run.state.done {
				return
			}
			if ev, ok := run.state.onResult(status, text); ok {
				run.dispatch(ev)
			}
		})
	})
	resHandler.agile = true
	var resTok eventToken
	hr := ffi.ContinuousAddResult(session.ptr(), resHandler.ptr(), unsafe.Pointer(&resTok))
	resHandler.release()
	if failed(hr) {
		run.fail(speechHResultError(hr))
		return
	}
	run.hasResult = true
	run.resultTok = resTok

	doneHandler := newHandler(&iidSpeechContinuousCompleted, func(_ uintptr, rawArgs unsafe.Pointer) {
		status := speechStatusUnknown
		if rawArgs != nil {
			args := (*comObject)(rawArgs)
			var s int32
			if !failed(ffi.ContinuousCompletedStatusSlot(args.ptr(), &s)) {
				status = s
			}
		}
		run.w.post(func() {
			if speechSession.run != run || run.state.done {
				return
			}
			run.complete(status)
		})
	})
	doneHandler.agile = true
	var doneTok eventToken
	hr = ffi.ContinuousAddCompleted(session.ptr(), doneHandler.ptr(), unsafe.Pointer(&doneTok))
	doneHandler.release()
	if failed(hr) {
		run.fail(speechHResultError(hr))
		return
	}
	run.hasCompleted = true
	run.completedTok = doneTok

	var compileOp *comObject
	if hr := ffi.SpeechCompileConstraintsAsync(rec.ptr(), unsafe.Pointer(&compileOp)); failed(hr) || compileOp == nil {
		logging.Errorf("%v", hresultError("nsgo: speech: CompileConstraintsAsync", hr))
		run.fail(speechHResultError(hr))
		return
	}
	compileDone := newHandler(&iidSpeechCompileCompleted, func(_ uintptr, status unsafe.Pointer) {
		var compStatus int32 = speechStatusUnknown
		var errHR uintptr
		if uintptr(status) == asyncStatusCompleted {
			var comp *comObject
			errHR = ffi.AsyncGetResults(compileOp.ptr(), unsafe.Pointer(&comp))
			if !failed(errHR) && comp != nil {
				if failed(ffi.CompilationStatusSlot(comp.ptr(), &compStatus)) {
					compStatus = speechStatusUnknown
				}
				comp.release()
			}
		} else {
			errHR = asyncErrorCode(compileOp)
		}
		compileOp.release()
		run.w.post(func() {
			if speechSession.run != run || run.state.done {
				return
			}
			if failed(errHR) {
				run.fail(speechHResultError(errHR))
				return
			}
			if compStatus != speechStatusSuccess {
				run.fail(speechResultError(compStatus, false, false))
				return
			}
			run.startListening()
		})
	})
	compileDone.agile = true
	hr = ffi.AsyncPutCompleted(compileOp.ptr(), compileDone.ptr())
	compileDone.release()
	if failed(hr) {
		compileOp.release()
		run.fail(speechHResultError(hr))
	}
}

func (run *speechRun) startListening() {
	if speechSession.run != run || run.state.done || run.session == nil {
		return
	}
	var startOp *comObject
	hr := ffi.ContinuousStartAsync(run.session.ptr(), unsafe.Pointer(&startOp))
	if failed(hr) || startOp == nil {
		logging.Errorf("%v", hresultError("nsgo: speech: ContinuousRecognitionSession.StartAsync", hr))
		run.fail(speechHResultError(hr))
		return
	}
	startDone := newHandler(&iidAsyncActionCompleted, func(_ uintptr, status unsafe.Pointer) {
		var errHR uintptr
		if uintptr(status) == asyncStatusCompleted {
			errHR = ffi.AsyncActionGetResults(startOp.ptr())
		} else {
			errHR = asyncErrorCode(startOp)
		}
		startOp.release()
		run.w.post(func() {
			if speechSession.run != run || run.state.done {
				return
			}
			if failed(errHR) {
				run.fail(speechHResultError(errHR))
				return
			}
			run.listening = true
			if ev, ok := run.state.onStart(); ok {
				run.dispatch(ev)
			}
		})
	})
	startDone.agile = true
	hr = ffi.AsyncPutCompleted(startOp.ptr(), startDone.ptr())
	startDone.release()
	if failed(hr) {
		startOp.release()
		run.fail(speechHResultError(hr))
	}
}

func (run *speechRun) dispatch(ev driver.SpeechEvent) {
	run.w.engine.Dispatch(driver.Event{Kind: driver.EventSpeech, Count: run.id, Data: &ev})
}

func (run *speechRun) complete(status int32) {
	events := run.state.onComplete(status)
	run.teardown(false)
	for _, ev := range events {
		run.dispatch(ev)
	}
}

func (run *speechRun) fail(errCode string) {
	if errCode == "" {
		errCode = driver.SpeechFailed
	}
	events := run.state.onFail(errCode)
	run.teardown(false)
	for _, ev := range events {
		run.dispatch(ev)
	}
}

func (run *speechRun) teardown(cancel bool) {
	run.state.done = true
	run.listening = false
	if speechSession.run == run {
		speechSession.run = nil
	}
	if run.rec2 != nil && run.hasHypothesis {
		ffi.Speech2RemoveHypothesis(run.rec2.ptr(), uint64(run.hypothesisTok.value))
		run.hasHypothesis = false
	}
	if run.session != nil {
		if run.hasResult {
			ffi.ContinuousRemoveResult(run.session.ptr(), uint64(run.resultTok.value))
			run.hasResult = false
		}
		if run.hasCompleted {
			ffi.ContinuousRemoveCompleted(run.session.ptr(), uint64(run.completedTok.value))
			run.hasCompleted = false
		}
		if cancel {
			var cancelOp *comObject
			if !failed(ffi.ContinuousCancelAsync(run.session.ptr(), unsafe.Pointer(&cancelOp))) && cancelOp != nil {
				cancelOp.release()
			}
		}
		run.session.release()
		run.session = nil
	}
	if run.rec2 != nil {
		run.rec2.release()
		run.rec2 = nil
	}
	if run.recognizer != nil {
		if closable := run.recognizer.query(&iidClosable); closable != nil {
			ffi.ClosableCloseSlot(closable.ptr())
			closable.release()
		}
		run.recognizer.release()
		run.recognizer = nil
	}
}

// createWindowsSpeechRecognizer creates a SpeechRecognizer for lang (or the system speech language when lang is empty).
func createWindowsSpeechRecognizer(lang string) (*comObject, string) {
	if lang == "" {
		rec := activate(speechRecognizerClass, &iidSpeechRecognizer)
		if rec == nil {
			return nil, driver.SpeechUnavailable
		}
		return rec, ""
	}
	factory := activationFactory(speechRecognizerClass, &iidSpeechRecognizerFactory)
	if factory == nil {
		return nil, driver.SpeechUnavailable
	}
	defer factory.release()

	resolved := lang
	if supported := windowsSpeechTopicLanguages(); len(supported) > 0 {
		if matched := matchSpeechLanguage(lang, supported); matched != "" {
			resolved = matched
		}
	}

	langObj := createWinRTLanguage(resolved)
	if langObj == nil {
		return nil, driver.SpeechLanguageUnsupported
	}
	defer langObj.release()

	var rec *comObject
	hr := ffi.SpeechFactoryCreate(factory.ptr(), langObj.ptr(), unsafe.Pointer(&rec))
	if failed(hr) || rec == nil {
		code := speechHResultError(hr)
		if code == driver.SpeechFailed {
			code = driver.SpeechLanguageUnsupported
		}
		return nil, code
	}
	return rec, ""
}

func createWinRTLanguage(tag string) *comObject {
	factory := activationFactory(speechLanguageClass, &iidLanguageFactory)
	if factory == nil {
		return nil
	}
	defer factory.release()
	h := hstring(tag)
	defer deleteHString(h)
	var lang *comObject
	if failed(ffi.LanguageFactoryCreate(factory.ptr(), h, unsafe.Pointer(&lang))) {
		return nil
	}
	return lang
}

func windowsSpeechTopicLanguages() []string {
	statics := activationFactory(speechRecognizerClass, &iidSpeechRecognizerStatics)
	if statics == nil {
		return nil
	}
	defer statics.release()
	var list *comObject
	if failed(ffi.SpeechStaticsSupportedTopic(statics.ptr(), unsafe.Pointer(&list))) || list == nil {
		return nil
	}
	defer list.release()
	var n uint32
	if failed(ffi.VectorViewSize(list.ptr(), &n)) || n == 0 {
		return nil
	}
	out := make([]string, 0, n)
	for i := range n {
		var item *comObject
		if failed(ffi.VectorViewGetAt(list.ptr(), uintptr(i), unsafe.Pointer(&item))) || item == nil {
			continue
		}
		if tag := winrtStringProp(item, languageTagSlot); tag != "" {
			out = append(out, tag)
		}
		item.release()
	}
	return out
}

func winrtStringProp(obj *comObject, slot int) string {
	var h uintptr
	if failed(ffi.SlotOut(obj.method(slot), obj.ptr(), unsafe.Pointer(&h))) {
		return ""
	}
	defer deleteHString(h)
	return goHString(h)
}

func asyncErrorCode(op *comObject) uintptr {
	info := op.query(&iidAsyncInfo)
	if info == nil {
		return 0x80004005
	}
	defer info.release()
	var errHR int32
	if failed(ffi.AsyncInfoErrorCodeSlot(info.ptr(), &errHR)) || errHR == 0 {
		return 0x80004005
	}
	return uintptr(uint32(errHR))
}

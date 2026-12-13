//go:build windows

package windows

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A text service's side of TSF, enough to compose in a field as a TSF input
// method does, without IMM32's messages: an edit session (ITfEditSession)
// that starts, changes and ends a composition in the focused context.

var (
	iidTfEditSession     = parseGUID("aa80e803-2021-11d2-93e0-0060b067b86e")
	iidTfCompositionSink = parseGUID("a781718c-579a-4b15-a280-32b8577acc5e")

	tsfTestQI = syscall.NewCallback(func(s *tsfTestSession, iid *guid, out *unsafe.Pointer) uintptr {
		if out == nil {
			return ePointer
		}
		if iid != nil && (*iid == iidUnknown || *iid == s.iid) {
			*out = unsafe.Pointer(s)
			s.refs.Add(1)
			return sOK
		}
		*out = nil
		return eNoInterface
	})
	tsfTestAddRef  = syscall.NewCallback(func(s *tsfTestSession) uintptr { return uintptr(s.refs.Add(1)) })
	tsfTestRelease = syscall.NewCallback(func(s *tsfTestSession) uintptr { return uintptr(s.refs.Add(-1)) })

	// Separate vtables so each method matches its exact COM argument count on 386 stdcall.
	tsfTestEditSessionVtbl = [4]uintptr{
		tsfTestQI,
		tsfTestAddRef,
		tsfTestRelease,
		syscall.NewCallback(func(s *tsfTestSession, ec uintptr) uintptr {
			if s.do == nil {
				return sOK
			}
			return s.do(uint32(ec))
		}),
	}
	tsfTestCompSinkVtbl = [4]uintptr{
		tsfTestQI,
		tsfTestAddRef,
		tsfTestRelease,
		syscall.NewCallback(func(s *tsfTestSession, ec, comp uintptr) uintptr {
			return sOK
		}),
	}
)

const (
	threadMgrActivate         = 3 // ITfThreadMgr
	threadMgrDeactivate       = 4 // ITfThreadMgr
	contextRequestEditSession = 3 // ITfContext
	contextStartComposition   = 3 // ITfContextComposition
	rangeSetText              = 4 // ITfRange
	compositionGetRange       = 3 // ITfComposition
	compositionEndComposition = 6 // ITfComposition
	tfESSyncReadWrite         = 0x1 | 0x6
)

// tsfTestSession is an ITfEditSession, whose DoEditSession calls do, or an
// ITfCompositionSink, whose OnCompositionTerminated does nothing.
type tsfTestSession struct {
	vtbl *[4]uintptr
	refs atomic.Int32
	iid  guid
	do   func(ec uint32) uintptr
}

// tsfTestService composes in the window thread's focused TSF context as a
// text service with its own client id. Its methods run on that thread.
type tsfTestService struct {
	threadMgr   *comObject
	client      uint32
	composition *comObject // ITfComposition
	sink        *tsfTestSession
	pin         runtime.Pinner
}

func newTSFTestService() (*tsfTestService, error) {
	s := &tsfTestService{sink: &tsfTestSession{vtbl: &tsfTestCompSinkVtbl, iid: iidTfCompositionSink}}
	s.pin.Pin(s.sink)
	if hr, _, _ := coCreateInstance.Call(uintptr(unsafe.Pointer(&clsidTFThreadMgr)), 0, clsctxInprocServer,
		uintptr(unsafe.Pointer(&iidTfThreadMgr)), uintptr(unsafe.Pointer(&s.threadMgr))); failed(hr) || s.threadMgr == nil {
		return nil, fmt.Errorf("no TSF thread manager: %#x", uint32(hr))
	}
	if hr := s.threadMgr.call(threadMgrActivate, uintptr(unsafe.Pointer(&s.client))); failed(hr) {
		s.threadMgr.release()
		return nil, fmt.Errorf("ITfThreadMgr::Activate: %#x", uint32(hr))
	}
	return s, nil
}

func (s *tsfTestService) close() {
	if s.composition != nil {
		s.composition.release()
	}
	s.threadMgr.call(threadMgrDeactivate)
	s.threadMgr.release()
	s.pin.Unpin()
}

// edit runs fn in a synchronous read-write edit session of the focused
// context.
func (s *tsfTestService) edit(fn func(context *comObject, ec uint32) error) error {
	context := focusedTSFContext()
	if context == nil {
		return fmt.Errorf("no focused TSF context")
	}
	defer context.release()
	var err error
	session := &tsfTestSession{vtbl: &tsfTestEditSessionVtbl, iid: iidTfEditSession}
	session.do = func(ec uint32) uintptr {
		err = fn(context, ec)
		return sOK
	}
	var pin runtime.Pinner
	pin.Pin(session)
	defer pin.Unpin()
	var hrSession uintptr
	if hr := context.call(contextRequestEditSession, uintptr(s.client), uintptr(unsafe.Pointer(session)), tfESSyncReadWrite,
		uintptr(unsafe.Pointer(&hrSession))); failed(hr) || failed(hrSession) {
		return fmt.Errorf("RequestEditSession: %#x, session %#x", uint32(hr), uint32(hrSession))
	}
	return err
}

func setRangeText(rng *comObject, ec uint32, text string) error {
	units := utf16.Encode([]rune(text))
	if hr := rng.call(rangeSetText, uintptr(ec), 0, uintptr(unsafe.Pointer(&units[0])), uintptr(len(units))); failed(hr) {
		return fmt.Errorf("ITfRange::SetText: %#x", uint32(hr))
	}
	return nil
}

// compose starts a composition of text at the selection, or changes the
// composition's text to it.
func (s *tsfTestService) compose(text string) error {
	return s.edit(func(context *comObject, ec uint32) error {
		if s.composition != nil {
			var rng *comObject
			if hr := s.composition.call(compositionGetRange, uintptr(unsafe.Pointer(&rng))); failed(hr) || rng == nil {
				return fmt.Errorf("ITfComposition::GetRange: %#x", uint32(hr))
			}
			defer rng.release()
			return setRangeText(rng, ec, text)
		}
		var sel tfSelection
		var fetched uint32
		if hr := context.call(contextGetSelection, uintptr(ec), tfDefaultSelection, 1, uintptr(unsafe.Pointer(&sel)),
			uintptr(unsafe.Pointer(&fetched))); failed(hr) || fetched == 0 || sel.rng == nil {
			return fmt.Errorf("ITfContext::GetSelection: %#x", uint32(hr))
		}
		defer sel.rng.release()
		compositions := context.query(&iidTfContextComposition)
		if compositions == nil {
			return fmt.Errorf("no ITfContextComposition")
		}
		defer compositions.release()
		if hr := compositions.call(contextStartComposition, uintptr(ec), sel.rng.ptr(), uintptr(unsafe.Pointer(s.sink)),
			uintptr(unsafe.Pointer(&s.composition))); failed(hr) || s.composition == nil {
			return fmt.Errorf("ITfContextComposition::StartComposition: %#x", uint32(hr))
		}
		return setRangeText(sel.rng, ec, text)
	})
}

// end ends the composition, leaving its text.
func (s *tsfTestService) end() error {
	return s.edit(func(_ *comObject, ec uint32) error {
		if hr := s.composition.call(compositionEndComposition, uintptr(ec)); failed(hr) {
			return fmt.Errorf("ITfComposition::EndComposition: %#x", uint32(hr))
		}
		s.composition.release()
		s.composition = nil
		return nil
	})
}

// TestTSFCompositionReachesField composes in a field's RichEdit as a TSF
// input method does, through its text store and without IMM32's messages,
// and checks that the field reports the composition, its changes and its
// end with the committed text; and that a field losing the focus commits
// it before its blur.
func TestTSFCompositionReachesField(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if !richEditAvailable() {
		t.Skip("no RichEdit")
	}
	for by, want := range map[string]string{
		"input method": "focus,comp:ni,comp:nihao,change,end",
		"blur":         "focus,comp:ni,comp:nihao,change,end,blur",
	} {
		t.Run(by, func(t *testing.T) {
			title := "nsgo-tsf-" + map[string]string{"input method": "end", "blur": "blur"}[by]
			app := func(cx *core.Scope) core.Node {
				value, events := core.NewSignal(cx, ""), core.NewSignal(cx, "")
				add := func(event string) {
					events.Update(func(old string) string {
						if old == "" {
							return event
						}
						return old + "," + event
					})
				}
				cx.Effect(func() { cx.SetTitle(fmt.Sprintf("%s|%s|%s", title, value.Get(), events.Get())) })
				return core.View{Style: core.Style{Width: driver.Pt(320), Height: driver.Pt(80), Padding: driver.All(10)}, Children: []core.Node{
					core.Input{Value: value.Get, AutoFocus: true, Style: core.Style{Width: driver.Pt(300), Height: driver.Pt(30)},
						OnChange: func(v string) { value.Set(v); add("change") },
						OnCompositionChange: func(c core.Composition) {
							if c.Composing {
								add("comp:" + c.Text)
							} else {
								add("end")
							}
						},
						OnFocus: func() { add("focus") },
						OnBlur:  func() { add("blur") }},
				}}
			}
			hwnd := startApp(t, title, app, 320, 80)
			waitForTitle(t, hwnd, title+"||focus", 5*time.Second)
			var service *tsfTestService
			step := func(desc string, fn func(w *window) error) {
				t.Helper()
				var err error
				onMain(t, hwnd, func(w *window) {
					if service == nil {
						if service, err = newTSFTestService(); err != nil {
							return
						}
					}
					err = fn(w)
				})
				if err != nil {
					t.Fatalf("%s: %v", desc, err)
				}
			}
			defer onMain(t, hwnd, func(*window) {
				if service != nil {
					service.close()
				}
			})
			step("start", func(*window) error { return service.compose("ni") })
			waitForTitle(t, hwnd, title+"||focus,comp:ni", 5*time.Second)
			step("change", func(*window) error { return service.compose("nihao") })
			waitForTitle(t, hwnd, title+"||focus,comp:ni,comp:nihao", 5*time.Second)
			if by == "blur" {
				step("blur", func(w *window) error { w.setFocus(nil); return nil })
			} else {
				step("end", func(*window) error { return service.end() })
			}
			waitForTitle(t, hwnd, title+"|nihao|"+want, 5*time.Second)
			// Nothing follows.
			time.Sleep(200 * time.Millisecond)
			if got := windowText(hwnd); got != title+"|nihao|"+want {
				t.Fatalf("window title = %q, want %q", got, title+"|nihao|"+want)
			}
		})
	}
}

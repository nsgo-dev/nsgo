//go:build windows

package windows

import (
	"runtime"
	"testing"
	"time"
	"unsafe"
)

var coGetApartmentType = ole32.NewProc("CoGetApartmentType")

// TestMediaEngineCallsLeaveTheWindowThread checks that a media engine's calls run in the multithreaded apartment, on a thread other than the caller's single-threaded one: on the window's thread, the network source's connectivity query pumps the window's messages and deadlocks the app (#4862).
func TestMediaEngineCallsLeaveTheWindowThread(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := initCOM(); err != nil {
		t.Fatal(err)
	}
	if err := mfStarted(); err != nil {
		t.Skip(err)
	}
	var attributes *comObject
	if hr, _, _ := mfCreateAttributes.Call(uintptr(unsafe.Pointer(&attributes)), 1); failed(hr) {
		t.Fatal(hresultError("attributes", hr))
	}
	defer attributes.release()
	notify := newNotify(&iidMediaEngineNotify, func(_, _, _ uintptr) {})
	defer notify.release()
	attributes.call(attributesSetUnknown, uintptr(unsafe.Pointer(&mfMediaEngineCallback)), notify.ptr())
	media, err := newMediaEngineOn(mfMediaAudioOnly, attributes, mediaCallWait)
	if err != nil {
		t.Skip(err)
	}
	defer media.close()
	caller, _, _ := getCurrentThreadID.Call()
	var thread uintptr
	var apartment, qualifier uint32
	var hr uintptr
	if !media.do(func(*comObject) {
		thread, _, _ = getCurrentThreadID.Call()
		hr, _, _ = coGetApartmentType.Call(uintptr(unsafe.Pointer(&apartment)), uintptr(unsafe.Pointer(&qualifier)))
	}) {
		t.Fatal("the engine's thread did not answer")
	}
	if thread == caller {
		t.Fatal("the engine's calls ran on the caller's thread")
	}
	const aptTypeMTA = 1
	if failed(hr) || apartment != aptTypeMTA {
		t.Fatalf("the engine's thread is in apartment %d (HRESULT 0x%08X), want the multithreaded one", apartment, uint32(hr))
	}
}

// TestStuckMediaEngineFreesTheCaller checks that a call that does not return in time gives the engine up, so the window's thread goes on (#4862).
func TestStuckMediaEngineFreesTheCaller(t *testing.T) {
	e, err := startMediaThread(50 * time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	release := make(chan struct{})
	defer close(release)
	stuck := 0
	e.onStuck = func() { stuck++ }
	start := time.Now()
	if e.do(func(*comObject) { <-release }) {
		t.Fatal("a call that never returned reported done")
	}
	if waited := time.Since(start); waited > time.Second {
		t.Fatalf("the caller waited %v for a stuck engine", waited)
	}
	ran := false
	if e.do(func(*comObject) { ran = true }) || ran {
		t.Fatal("a stuck engine took another call")
	}
	if r := e.call(meIsPaused); r != mediaEngineHung {
		t.Fatalf("a stuck engine's call returned 0x%X", r)
	}
	if e.isTrue(meIsEnded) {
		t.Fatal("a stuck engine reported ended")
	}
	if stuck != 1 {
		t.Fatalf("onStuck ran %d times, want 1", stuck)
	}
	done := make(chan struct{})
	go func() { e.close(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("closing a stuck engine waited for it")
	}
}

//go:build linux && !android

package linux

import (
	"testing"
	"unsafe"
)

func TestXRandRStructABI(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("LP64 offset assertions")
	}
	if got := unsafe.Sizeof(xrrScreenResources{}); got != 64 {
		t.Errorf("sizeof(XRRScreenResources) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(xrrScreenResources{}.modes); got != 56 {
		t.Errorf("offsetof(XRRScreenResources.modes) = %d, want 56", got)
	}
	if got := unsafe.Sizeof(xrrOutputInfo{}); got != 96 {
		t.Errorf("sizeof(XRROutputInfo) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(xrrOutputInfo{}.nmode); got != 80 {
		t.Errorf("offsetof(XRROutputInfo.nmode) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(xrrOutputInfo{}.modes); got != 88 {
		t.Errorf("offsetof(XRROutputInfo.modes) = %d, want 88", got)
	}
	if got := unsafe.Sizeof(xrrCrtcInfo{}); got != 64 {
		t.Errorf("sizeof(XRRCrtcInfo) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(xrrCrtcInfo{}.mode); got != 24 {
		t.Errorf("offsetof(XRRCrtcInfo.mode) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(xrrModeInfo{}); got != 80 {
		t.Errorf("sizeof(XRRModeInfo) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(xrrModeInfo{}.modeFlags); got != 72 {
		t.Errorf("offsetof(XRRModeInfo.modeFlags) = %d, want 72", got)
	}
}

func TestDispatchWaylandOutputsReportsDirty(t *testing.T) {
	savedDispatch, savedServer, savedDirty := wlClient.dispatch, wlOutServer, wlOutDirty
	savedCM, savedFrontmost, savedIdle := wlCMServer, frontmostWayland, wlIdleServer
	t.Cleanup(func() {
		wlClient.dispatch, wlOutServer, wlOutDirty = savedDispatch, savedServer, savedDirty
		wlCMServer, frontmostWayland, wlIdleServer = savedCM, savedFrontmost, savedIdle
	})
	calls := 0
	wlClient.dispatch = func(_, _ uintptr) int32 { calls++; return 0 }
	wlCMServer, frontmostWayland, wlIdleServer = nil, nil, nil
	wlOutServer, wlOutDirty = &wlOutputServer{}, true

	dispatchWaylandQueues()
	if calls != 1 {
		t.Fatalf("dispatch calls = %d, want 1", calls)
	}
	if wlOutDirty {
		t.Fatal("wlOutDirty was not cleared after dispatch")
	}

	if keep := waylandHostPollCallback(0); keep != 1 {
		t.Fatalf("host poll with active wlOutServer returned %d, want 1", keep)
	}
	wlOutServer = nil
	if keep := waylandHostPollCallback(0); keep != 0 {
		t.Fatalf("host poll with no active servers returned %d, want 0", keep)
	}
}

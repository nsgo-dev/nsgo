//go:build ios

package ffi

// The watchOS host, NSGo's SwiftUI app, calls these: internal/platform/watchos
// sets each before it hands the host their table (WatchConnect).

var WatchSize func(w, h, scale, top, left, bottom, right float64, flags uint32)

//c0:callback conv=c target=watchSize
type watchSizeCB func(w, h, scale, top, left, bottom, right float64, flags uint32)

func watchSize(w, h, scale, top, left, bottom, right float64, flags uint32) {
	WatchSize(w, h, scale, top, left, bottom, right, flags)
}

// WatchSizeCallback returns the C function calling WatchSize.
func WatchSizeCallback() uintptr { return watchSizeCBAddr() }

var WatchTouch func(phase uint8, x, y, t float64)

//c0:callback conv=c target=watchTouch
type watchTouchCB func(phase uint8, x, y, t float64)

func watchTouch(phase uint8, x, y, t float64) { WatchTouch(phase, x, y, t) }

// WatchTouchCallback returns the C function calling WatchTouch.
func WatchTouchCallback() uintptr { return watchTouchCBAddr() }

var WatchDraw func(id uint32, ctx uintptr, w, h float64)

//c0:callback conv=c target=watchDraw
type watchDrawCB func(id uint32, ctx uintptr, w, h float64)

func watchDraw(id uint32, ctx uintptr, w, h float64) { WatchDraw(id, ctx, w, h) }

// WatchDrawCallback returns the C function calling WatchDraw.
func WatchDrawCallback() uintptr { return watchDrawCBAddr() }

var WatchScroll func(id uint32, x, y float64, phase uint8)

//c0:callback conv=c target=watchScroll
type watchScrollCB func(id uint32, x, y float64, phase uint8)

func watchScroll(id uint32, x, y float64, phase uint8) { WatchScroll(id, x, y, phase) }

// WatchScrollCallback returns the C function calling WatchScroll.
func WatchScrollCallback() uintptr { return watchScrollCBAddr() }

var WatchFrame func(shown float64)

//c0:callback conv=c target=watchFrame
type watchFrameCB func(shown float64)

func watchFrame(shown float64) { WatchFrame(shown) }

// WatchFrameCallback returns the C function calling WatchFrame.
func WatchFrameCallback() uintptr { return watchFrameCBAddr() }

var WatchText func(id uint32, kind uint8, data *byte, n int)

//c0:callback conv=c target=watchText
type watchTextCB func(id uint32, kind uint8, data *byte, n int)

func watchText(id uint32, kind uint8, data *byte, n int) { WatchText(id, kind, data, n) }

// WatchTextCallback returns the C function calling WatchText.
func WatchTextCallback() uintptr { return watchTextCBAddr() }

var WatchAlert func(id uint32, index int32)

//c0:callback conv=c target=watchAlert
type watchAlertCB func(id uint32, index int32)

func watchAlert(id uint32, index int32) { WatchAlert(id, index) }

// WatchAlertCallback returns the C function calling WatchAlert.
func WatchAlertCallback() uintptr { return watchAlertCBAddr() }

var WatchLifecycle func(state uint8)

//c0:callback conv=c target=watchLifecycle
type watchLifecycleCB func(state uint8)

func watchLifecycle(state uint8) { WatchLifecycle(state) }

// WatchLifecycleCallback returns the C function calling WatchLifecycle.
func WatchLifecycleCallback() uintptr { return watchLifecycleCBAddr() }

var WatchSnapshotTaken func(data *byte, n int)

//c0:callback conv=c target=watchSnapshotTaken
type watchSnapshotTakenCB func(data *byte, n int)

func watchSnapshotTaken(data *byte, n int) { WatchSnapshotTaken(data, n) }

// WatchSnapshotTakenCallback returns the C function calling WatchSnapshotTaken.
func WatchSnapshotTakenCallback() uintptr { return watchSnapshotTakenCBAddr() }

var WatchAuth func(id uint32, outcome uint8, data *byte, n int)

//c0:callback conv=c target=watchAuth
type watchAuthCB func(id uint32, outcome uint8, data *byte, n int)

func watchAuth(id uint32, outcome uint8, data *byte, n int) { WatchAuth(id, outcome, data, n) }

// WatchAuthCallback returns the C function calling WatchAuth.
func WatchAuthCallback() uintptr { return watchAuthCBAddr() }

var WatchPermission func(id uint32, status uint8)

//c0:callback conv=c target=watchPermission
type watchPermissionCB func(id uint32, status uint8)

func watchPermission(id uint32, status uint8) { WatchPermission(id, status) }

// WatchPermissionCallback returns the C function calling WatchPermission.
func WatchPermissionCallback() uintptr { return watchPermissionCBAddr() }

var WatchCrown func(phase uint8, delta, velocity float64)

//c0:callback conv=c target=watchCrown
type watchCrownCB func(phase uint8, delta, velocity float64)

func watchCrown(phase uint8, delta, velocity float64) { WatchCrown(phase, delta, velocity) }

// WatchCrownCallback returns the C function calling WatchCrown.
func WatchCrownCallback() uintptr { return watchCrownCBAddr() }

var WatchBackgroundRefresh func(id uint64)

//c0:callback conv=c target=watchBackgroundRefresh
type watchBackgroundRefreshCB func(id uint64)

func watchBackgroundRefresh(id uint64) { WatchBackgroundRefresh(id) }

// WatchBackgroundRefreshCallback returns the C function calling WatchBackgroundRefresh.
func WatchBackgroundRefreshCallback() uintptr { return watchBackgroundRefreshCBAddr() }

var WatchBackgroundRefreshStop func(id uint64)

//c0:callback conv=c target=watchBackgroundRefreshStop
type watchBackgroundRefreshStopCB func(id uint64)

func watchBackgroundRefreshStop(id uint64) { WatchBackgroundRefreshStop(id) }

// WatchBackgroundRefreshStopCallback returns the C function calling WatchBackgroundRefreshStop.
func WatchBackgroundRefreshStopCallback() uintptr { return watchBackgroundRefreshStopCBAddr() }

// The host's functions NSGo calls, found in the process by LoadWatchHost.
// They reenter: the host runs SwiftUI, which calls the callbacks above
// from inside them.
//
//c0:c
type watchHost interface {
	//c0:fn symWatchConnect
	WatchConnect(table *uintptr, n int)
	//c0:fn symWatchMain
	WatchMain()
	//c0:fn symWatchApply
	WatchApply(buf *byte, n int)
	//c0:fn symWatchTick
	WatchTick(on bool)
	//c0:fn symWatchSnapshot
	WatchSnapshot()
	//c0:fn symWatchScheduleRefresh
	WatchScheduleRefresh(delayMs int64)
	//c0:fn symWatchFinishRefresh
	WatchFinishRefresh(id uint64)
}

var symWatchConnect, symWatchMain, symWatchApply, symWatchTick, symWatchSnapshot, symWatchScheduleRefresh, symWatchFinishRefresh uintptr

// LoadWatchHost finds the host's functions, returning the name of the
// first it lacks, or "".
func LoadWatchHost() (missing string) {
	return bindAll(rtldDefault, []binding{
		{&symWatchConnect, "nsgo_watch_connect"}, {&symWatchMain, "nsgo_watch_main"},
		{&symWatchApply, "nsgo_watch_apply"}, {&symWatchTick, "nsgo_watch_tick"},
		{&symWatchSnapshot, "nsgo_watch_snapshot"},
		{&symWatchScheduleRefresh, "nsgo_watch_schedule_refresh"},
		{&symWatchFinishRefresh, "nsgo_watch_finish_refresh"},
	})
}

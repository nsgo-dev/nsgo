//go:build linux && !android

package linux

import "github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"

// Each C callback is one c0 entry point with a fixed address, so the
// backend takes one per callback, shared by every window, view and menu
// item, and tells connections apart by their user data.
var (
	cbCloseRequest   uintptr
	cbApply          uintptr
	cbSyncPopups     uintptr
	cbPresentPainted uintptr
	cbRun            uintptr
	cbPangoWork      uintptr
	cbWindowState    uintptr
	cbMapped         uintptr
	cbLevelMapped    uintptr
	cbWindowMapped   uintptr
	cbActivity       uintptr

	cbPreviewSelection  uintptr
	cbPreviewProperties uintptr
	cbPreviewOwner      uintptr
	cbWaylandExported   uintptr
	cbWaylandHostPoll   uintptr

	cbClickPressed     uintptr
	cbClickReleased    uintptr
	cbMotion           uintptr
	cbLeave            uintptr
	cbDragBegin        uintptr
	cbDragUpdate       uintptr
	cbDragEnd          uintptr
	cbZoomChanged      uintptr
	cbRotateChanged    uintptr
	cbGestureEnd       uintptr
	cbScroll           uintptr
	cbScrollBegin      uintptr
	cbScrollEnd        uintptr
	cbScrollDecelerate uintptr
	cbKeyPressed       uintptr
	cbKeyReleased      uintptr
	cbPinchTimeout     uintptr

	cbCaretBlink                            uintptr
	cbEntryChanged                          uintptr
	cbEntryActivate                         uintptr
	cbEntryFocusEnter                       uintptr
	cbEntryFocusLeave                       uintptr
	cbControlFocus                          uintptr
	cbComponentFocusIn, cbComponentFocusOut uintptr
	cbAlertChosen                           uintptr

	cbWebLoadChanged         uintptr
	cbWebLoadFailed          uintptr
	cbWebProcessTerminated   uintptr
	cbWebNavigationChanged   uintptr
	cbWebHistoryChanged      uintptr
	cbWebResourceStarted     uintptr
	cbWebPolicy              uintptr
	cbWebCreate              uintptr
	cbWebPermission          uintptr
	cbWebMessage             uintptr
	cbWebMap                 uintptr
	cbWebFocusIn             uintptr
	cbWebFocusOut            uintptr
	cbWebKey                 uintptr
	cbWebButton              uintptr
	cbWebMotion              uintptr
	cbWebScroll              uintptr
	cbWebScrollBegin         uintptr
	cbWebScrollEnd           uintptr
	cbWebScrollDecelerate    uintptr
	cbWebDownloadStarted     uintptr
	cbWebDownloadDestination uintptr
	cbWebDownloadReceived    uintptr
	cbWebDownloadFinished    uintptr
	cbWebDownloadFailed      uintptr
	cbWebScheme              uintptr

	cbShield               uintptr
	cbTouch                uintptr
	cbViewClassInit        uintptr
	cbViewPassClassInit    uintptr
	cbViewPassContains     uintptr
	cbViewDispose          uintptr
	cbViewSizeAllocate     uintptr
	cbViewFocus            uintptr
	cbViewSnapshot         uintptr
	cbRangeIfaceInit       uintptr
	cbRangeSetCurrentValue uintptr
	cbVideoPrepared        uintptr
	cbVideoPlaying         uintptr
	cbVideoSize            uintptr
	cbVideoContents        uintptr
	cbVideoEnded           uintptr
	cbVideoError           uintptr
	cbVideoProgress        uintptr
	cbVideoLoadTimeout     uintptr

	cbSettingsChanged       uintptr
	cbAccentChanged         uintptr
	cbPortalAccentChanged   uintptr
	cbDisplaysChanged       uintptr
	cbCurrentDisplayChanged uintptr
	cbMenuActivate          uintptr
	cbMenuIconVisible       uintptr
	cbTick                  uintptr
	cbTickWatch             uintptr
	cbYield                 uintptr
	cbRevealLayout          uintptr

	cbNotificationAction    uintptr
	cbNotificationClosed    uintptr
	cbNotificationReplied   uintptr
	cbGlobalHotKeyResponse  uintptr
	cbGlobalHotKeyActivated uintptr
	cbColorPickResponse     uintptr
	cbFileChoiceResponse    uintptr
	cbX11HotKeyEvent        uintptr
	cbFrontmostEvent        uintptr
	cbSecretPrompt          uintptr

	cbShaderRender    uintptr
	cbShaderUnrealize uintptr

	cbGPURealize   uintptr
	cbGPUResize    uintptr
	cbGPURender    uintptr
	cbGPUUnrealize uintptr
	cbGPUFlush     uintptr

	cbDropMotion uintptr
	cbDropLeave  uintptr
	cbDrop       uintptr
)

func init() {
	cbCloseRequest = ffi.CloseRequestCallback(closeRequestCallback)
	cbMenuIconVisible = ffi.MenuIconVisibleCallback(menuIconVisibleCallback)
	cbApply = ffi.ApplyCallback(applyCallback)
	cbSyncPopups = ffi.SyncPopupsCallback(syncPopupsCallback)
	cbPresentPainted = ffi.PresentPaintedCallback(presentPaintedCallback)
	cbRun = ffi.RunCallback(runCallback)
	cbPangoWork = ffi.PangoWorkCallback(pangoWorkCallback)
	cbWindowState = ffi.WindowStateCallback(windowStateCallback)
	cbMapped = ffi.MappedCallback(mappedCallback)
	cbLevelMapped = ffi.LevelMappedCallback(levelMappedCallback)
	cbWindowMapped = ffi.WindowMappedCallback(windowMappedCallback)
	cbActivity = ffi.ActivityCallback(activityCallback)

	cbClickPressed = ffi.ClickPressedCallback(clickPressedCallback)
	cbClickReleased = ffi.ClickReleasedCallback(clickReleasedCallback)
	cbMotion = ffi.MotionCallback(motionCallback)
	cbLeave = ffi.LeaveCallback(leaveCallback)
	cbDragBegin = ffi.DragBeginCallback(dragBeginCallback)
	cbDragUpdate = ffi.DragUpdateCallback(dragUpdateCallback)
	cbDragEnd = ffi.DragEndCallback(dragEndCallback)
	cbZoomChanged = ffi.ZoomChangedCallback(zoomChangedCallback)
	cbRotateChanged = ffi.RotateChangedCallback(rotateChangedCallback)
	cbGestureEnd = ffi.GestureEndCallback(gestureEndCallback)
	cbScroll = ffi.ScrollCallback(scrollCallback)
	cbScrollBegin = ffi.ScrollBeginCallback(scrollBeginCallback)
	cbScrollEnd = ffi.ScrollEndCallback(scrollEndCallback)
	cbScrollDecelerate = ffi.ScrollDecelerateCallback(scrollDecelerateCallback)
	cbKeyPressed = ffi.KeyPressedCallback(keyPressedCallback)
	cbKeyReleased = ffi.KeyReleasedCallback(keyReleasedCallback)
	cbPinchTimeout = ffi.PinchTimeoutCallback(pinchTimeoutCallback)

	cbCaretBlink = ffi.CaretBlinkCallback(caretBlinkCallback)
	cbEntryChanged = ffi.EntryChangedCallback(entryChangedCallback)
	cbEntryActivate = ffi.EntryActivateCallback(entryActivateCallback)
	cbEntryFocusEnter = ffi.EntryFocusEnterCallback(entryFocusEnterCallback)
	cbEntryFocusLeave = ffi.EntryFocusLeaveCallback(entryFocusLeaveCallback)
	cbControlFocus = ffi.ControlFocusCallback(controlFocusCallback)
	cbComponentFocusIn = ffi.ComponentFocusInCallback(componentFocusInCallback)
	cbComponentFocusOut = ffi.ComponentFocusOutCallback(componentFocusOutCallback)
	cbAlertChosen = ffi.AlertChosenCallback(alertChosenCallback)

	cbShield = ffi.ShieldCallback(shieldCallback)
	cbTouch = ffi.TouchCallback(touchCallback)
	cbViewClassInit = ffi.ViewClassInitCallback(viewClassInitCallback)
	cbViewPassClassInit = ffi.ViewPassClassInitCallback(viewPassClassInitCallback)
	cbViewPassContains = ffi.ViewPassContainsCallback(viewPassContainsCallback)
	cbViewDispose = ffi.ViewDisposeCallback(viewDisposeCallback)
	cbViewSizeAllocate = ffi.ViewSizeAllocateCallback(viewSizeAllocateCallback)
	cbViewFocus = ffi.ViewFocusCallback(viewFocusCallback)
	cbViewSnapshot = ffi.ViewSnapshotCallback(viewSnapshotCallback)
	cbRangeIfaceInit = ffi.RangeIfaceInitCallback(rangeIfaceInitCallback)
	cbRangeSetCurrentValue = ffi.RangeSetCurrentValueCallback(rangeSetCurrentValueCallback)

	cbSettingsChanged = ffi.SettingsChangedCallback(settingsChangedCallback)
	cbAccentChanged = ffi.AccentChangedCallback(accentChangedCallback)
	cbPortalAccentChanged = ffi.PortalAccentChangedCallback(portalAccentChangedCallback)
	cbDisplaysChanged = ffi.DisplaysChangedCallback(displaysChangedCallback)
	cbCurrentDisplayChanged = ffi.CurrentDisplayChangedCallback(currentDisplayChangedCallback)
	cbMenuActivate = ffi.MenuActivateCallback(menuActivateCallback)
	cbTick = ffi.TickCallback(tickCallback)
	cbTickWatch = ffi.TickWatchCallback(tickWatchCallback)
	cbYield = ffi.YieldCallback(yieldCallback)
	cbRevealLayout = ffi.RevealLayoutCallback(revealLayoutCallback)
	cbWaylandExported = ffi.WaylandExportedCallback(waylandExportedCallback)
	cbWaylandHostPoll = ffi.WaylandHostPollCallback(waylandHostPollCallback)
	cbGlobalHotKeyResponse = ffi.GlobalHotKeyResponse(globalHotKeyResponse)
	cbGlobalHotKeyActivated = ffi.GlobalHotKeyActivated(globalHotKeyActivated)
	cbX11HotKeyEvent = ffi.X11HotKeyEvent(x11HotKeyEvent)
	cbFrontmostEvent = ffi.FrontmostEvent(frontmostEvent)
	cbSecretPrompt = ffi.SecretPromptCompleted(secretPromptCompleted)

	cbDropMotion = ffi.DropMotionCallback(dropMotionCallback)
	cbDropLeave = ffi.DropLeaveCallback(dropLeaveCallback)
	cbDrop = ffi.DropCallback(dropCallback)
}

package android

import "github.com/nsgo-dev/nsgo/internal/driver"

// eventIDs translates a runtime's event byte into the driver's kind. A nil
// table means the runtime uses the driver's numbers directly.
type eventIDs [256]driver.EventKind

// Both 0.5 and 0.6 predate the handshake. The 0.5 runtime's environment
// ends at the fourth capability byte; 0.6 already sends the fifth. Decide
// before the first mount, not from an event: 18 means back in 0.5 but a
// load error in 0.6, and 64 means modal dismissed in 0.5 but back in 0.6.
func runtimeEventIDs(handshake bool, afterFourth []byte) *eventIDs {
	if handshake || len(afterFourth) != 0 {
		return nil
	}
	return &events05
}

// mask writes the subscriptions in the same numbering Java uses to report
// them. Before the split, the key binding event doubled as the bit for
// receiving physical key downs (which travel in a separate message).
func (ids *eventIDs) mask(events driver.EventMask) uint64 {
	if ids == nil || events == 0 {
		return uint64(events)
	}
	var mask uint64
	for bit, kind := range ids[:64] {
		if kind == driver.EventKey {
			kind = driver.EventKeyDown
		}
		if events.Has(kind) {
			mask |= 1 << bit
		}
	}
	return mask
}

// The EVENT_* values in the 0.5 release's Protocol.java. Unassigned bytes
// must not be interpreted as current events.
var events05 = eventIDs{
	1: driver.EventPress, 2: driver.EventPressDown, 3: driver.EventPressUp, 4: driver.EventLongPress,
	5: driver.EventMouseEnter, 6: driver.EventMouseLeave, 7: driver.EventFocus, 8: driver.EventBlur,
	9: driver.EventChangeText, 10: driver.EventSubmitEditing, 11: driver.EventScroll,
	12: driver.EventLoadStart, 13: driver.EventProgress, 14: driver.EventLoad, 15: driver.EventError,
	16: driver.EventLoadEnd, 17: driver.EventPressOutside, 18: driver.EventBack, 19: driver.EventAlert,
	20: driver.EventClipboard, 21: driver.EventContextMenu, 22: driver.EventKey,
	23: driver.EventPan, 24: driver.EventPinch, 25: driver.EventRotation, 26: driver.EventMenu,
	27: driver.EventMessage, 28: driver.EventNavigationStateChange, 29: driver.EventEnd, 30: driver.EventBuffer,
	31: driver.EventFileDragEnter, 32: driver.EventFileDragLeave, 33: driver.EventFileDrop,
	34: driver.EventNative, 35: driver.EventNativeSize, 36: driver.EventAnimation,
	37: driver.EventScrollDragStart, 38: driver.EventScrollDragEnd, 39: driver.EventMomentumStart,
	40: driver.EventMomentumEnd, 41: driver.EventRefresh, 42: driver.EventVideoPause,
	43: driver.EventSelectionChange, 44: driver.EventKeyPress, 45: driver.EventCompositionChange,
	46: driver.EventAccessibilityAction, 49: driver.EventMouseMove, 50: driver.EventDownload,
	51: driver.EventTouch, 52: driver.EventCaretMove, 53: driver.EventPaste, 54: driver.EventScreenHeader,
	55: driver.EventOpenURL, 56: driver.EventPick, 57: driver.EventVideoPlay,
	58: driver.EventBackStarted, 59: driver.EventBackCancelled, 60: driver.EventScrollEnd,
	61: driver.EventWheel, 62: driver.EventFiles, 63: driver.EventModalShown,
	64: driver.EventModalDismissed, 65: driver.EventScreenInsets, 73: driver.EventSpeech,
	75: driver.EventInputModality, 76: driver.EventNotification, 77: driver.EventNotificationPress,
	78: driver.EventBiometric, 80: driver.EventOverlayPermission, 82: driver.EventPermission,
	86: driver.EventAuthSession, 87: driver.EventOpenLinks, 90: driver.EventSpeak,
	99: driver.EventSavePreflight, 102: driver.EventShared, 106: driver.EventEditAction,
}

//go:build windows

package windows

import (
	"sync/atomic"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

const (
	wmQueryEndSession = 0x0011
	wmEndSession      = 0x0016
)

// sessionEnded is set once Windows ends the user's session, which forces the app to quit.
var sessionEnded atomic.Bool

func (w *window) appWindow() *window {
	if w.hostWindow != nil {
		return w.hostWindow
	}
	return w
}

func (w *window) requestQuit() {
	w = w.appWindow()
	if !w.embedded && !w.destroying {
		w.engine.Dispatch(driver.Event{Kind: driver.EventQuitRequest})
	}
}

func (w *window) finishQuit() {
	if !w.primary || w.destroying || w.opts.test != nil {
		return
	}
	w.destroying = true
	w.endPopupForDestroy()
	w.cancelDialogs()
	if w.hwnd != 0 {
		ffi.PostMessageW(w.hwnd, wmClose, 0, 0)
	}
}

func (w *window) endSession() {
	if w.sessionEnding || w.destroying || w.engine == nil {
		return
	}
	w.sessionEnding = true
	sessionEnded.Store(true)
	w.engine.CloseForForcedQuit()
	engine.SyncStorage()
	w.finishQuit()
}

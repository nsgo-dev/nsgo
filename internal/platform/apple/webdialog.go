//go:build darwin

package apple

import (
	"strings"
	"sync/atomic"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// WebDialog is what a page asks the user: alert's message, confirm's question or prompt's.
type WebDialog struct {
	// Title names who asks: the origin of the page or frame, or "" for the app's own HTML.
	Title   string
	Message string
	// Cancel gives the dialog a cancel button, which alert has not.
	Cancel bool
	// Input is prompt's text field.
	Input *driver.AlertInput
}

// webDialogs numbers pages' dialogs from the upper half of the IDs, the engine numbering the app's alerts from 1.
var webDialogs atomic.Uint32

// Alert is d as an alert with the language's labels, whose first action accepts.
func (d WebDialog) Alert(ok, cancel string) *driver.AlertConfig {
	a := &driver.AlertConfig{ID: 1<<31 | webDialogs.Add(1), Title: d.Title, Message: d.Message, Input: d.Input, Cancelable: true,
		Actions: []driver.AlertAction{{Label: ok}}}
	if d.Cancel {
		a.Actions = append(a.Actions, driver.AlertAction{Label: cancel, Role: driver.AlertCancel})
	}
	return a
}

// webAsk is a dialog or file panel a page waits for. WebKit raises an exception, which ends the app, when it lets go of a completion handler nobody called, so end cancels it as the view closes.
type webAsk struct {
	block    objc.ID // the handler, copied; 0 once called
	canceled []uintptr
	dismiss  func()
}

func (a *webAsk) answer(args ...uintptr) {
	block := a.block
	if block == 0 {
		return
	}
	a.block = 0
	CallBlock(block, args...)
	block.Send(sel("release"))
}

func (a *webAsk) end() {
	a.answer(a.canceled...)
	if a.dismiss != nil {
		a.dismiss()
	}
}

// ask has show present what the page waits for and gives done, WebKit's completion handler, its answer once, or canceled when show presents nothing or the view closes first.
func (w *Web) ask(done objc.ID, show func(answer func(...uintptr)) (dismiss func()), canceled ...uintptr) {
	a := &webAsk{block: done.Send(sel("copy")), canceled: canceled}
	if w.asks == nil {
		w.asks = map[*webAsk]struct{}{}
	}
	w.asks[a] = struct{}{}
	a.dismiss = show(func(args ...uintptr) {
		delete(w.asks, a)
		a.answer(args...)
	})
	if a.dismiss == nil {
		delete(w.asks, a)
		a.answer(canceled...)
	}
}

// endAsks cancels what the page waits for.
func (w *Web) endAsks() {
	asks := w.asks
	w.asks = nil
	for a := range asks {
		a.end()
	}
}

// askDialog shows the page's dialog d for frame. Without a way to show it the page goes on as if the user canceled.
func (w *Web) askDialog(d WebDialog, frame, done objc.ID, accepted func(text string) []uintptr, canceled ...uintptr) {
	d.Title = w.asker(frame)
	d.Message = driver.WebDialogText(d.Message)
	w.ask(done, func(answer func(...uintptr)) func() {
		if w.ShowDialog == nil {
			return nil
		}
		return w.ShowDialog(d, func(ok bool, text string) {
			if ok {
				answer(accepted(text)...)
			} else {
				answer(canceled...)
			}
		})
	}, canceled...)
}

// asker names frame's page to the user by its origin. One with an opaque origin is "" for the app's own HTML, else the scheme of its URL, such as "data:".
func (w *Web) asker(frame objc.ID) string {
	if origin := frameOrigin(frame); origin != "null" && origin != "" {
		return origin
	}
	if w.ownPage && objc.Send[bool](frame, sel("isMainFrame")) {
		return ""
	}
	scheme, _, _ := strings.Cut(frameURL(frame), ":")
	return scheme + ":"
}

// webDialogMethods are the WKUIDelegate methods for what a page asks the user. Without them WebKit answers at once as if the user canceled. iOS's WebKit opens a file input's picker itself, which implementing its method would replace.
func webDialogMethods(ios bool) []objc.MethodDef {
	methods := []objc.MethodDef{
		{Cmd: sel("webView:runJavaScriptAlertPanelWithMessage:initiatedByFrame:completionHandler:"), Fn: func(self objc.ID, _ objc.SEL, _, message, frame, done objc.ID) {
			w := webHandlers[self]
			if w == nil {
				CallBlock(done)
				return
			}
			w.askDialog(WebDialog{Message: GoString(message)}, frame, done, func(string) []uintptr { return nil })
		}},
		{Cmd: sel("webView:runJavaScriptConfirmPanelWithMessage:initiatedByFrame:completionHandler:"), Fn: func(self objc.ID, _ objc.SEL, _, message, frame, done objc.ID) {
			w := webHandlers[self]
			if w == nil {
				CallBlock(done, 0)
				return
			}
			w.askDialog(WebDialog{Message: GoString(message), Cancel: true}, frame, done, func(string) []uintptr { return []uintptr{1} }, 0)
		}},
		{Cmd: sel("webView:runJavaScriptTextInputPanelWithPrompt:defaultText:initiatedByFrame:completionHandler:"), Fn: func(self objc.ID, _ objc.SEL, _, message, text, frame, done objc.ID) {
			w := webHandlers[self]
			if w == nil {
				CallBlock(done, 0)
				return
			}
			w.askDialog(WebDialog{Message: GoString(message), Cancel: true, Input: &driver.AlertInput{Value: GoString(text), SelectAll: true}}, frame, done,
				func(text string) []uintptr { return []uintptr{uintptr(NSString(text))} }, 0)
		}},
	}
	if ios {
		return methods
	}
	return append(methods, objc.MethodDef{Cmd: sel("webView:runOpenPanelWithParameters:initiatedByFrame:completionHandler:"), Fn: func(self objc.ID, _ objc.SEL, _, parameters, _, done objc.ID) {
		w := webHandlers[self]
		if w == nil {
			CallBlock(done, 0)
			return
		}
		w.ask(done, func(answer func(...uintptr)) func() {
			if w.OpenFiles == nil {
				return nil
			}
			return w.OpenFiles(objc.Send[bool](parameters, sel("allowsMultipleSelection")), objc.Send[bool](parameters, sel("allowsDirectories")),
				func(urls objc.ID) { answer(uintptr(urls)) })
		}, 0)
	}})
}

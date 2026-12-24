//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/desktop/locales"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// showWebDialog shows a page's dialog as a sheet of its window, as apple.Web.ShowDialog says. A page in a window the user cannot see gets none, rather than an alert that brings the app forward.
func (s *surface) showWebDialog(d apple.WebDialog, answer func(ok bool, text string)) func() {
	window := s.panelWindow()
	if window == 0 {
		return nil
	}
	if d.Title == "" {
		d.Title = s.name()
	}
	labels := locales.In(s.language)
	a := d.Alert(labels.Ok(), labels.Cancel())
	s.showAlert(a, func(index int, text string, _ bool) { answer(index == 0, text) })
	return func() {
		if shown, ok := s.alerts[a.ID]; ok {
			window.Send(sel("endSheet:returnCode:"), shown.alert.Send(selWindow), 0)
		}
	}
}

// openWebFiles shows a file input's open panel, as apple.Web.OpenFiles says. WebKit tells no accepted types through its public API.
func (s *surface) openWebFiles(multiple, directories bool, answer func(urls objc.ID)) func() {
	if s.panelWindow() == 0 {
		return nil
	}
	panel := objc.ID(apple.Class("NSOpenPanel")).Send(sel("openPanel"))
	panel.Send(sel("setCanChooseFiles:"), !directories)
	panel.Send(sel("setCanChooseDirectories:"), directories)
	panel.Send(sel("setAllowsMultipleSelection:"), multiple)
	panel.Send(sel("retain"))
	s.beginFilePanel(panel, func(response int) {
		defer panel.Send(selRelease)
		if response == 1 { // NSModalResponseOK
			answer(panel.Send(sel("URLs")))
		} else {
			answer(0)
		}
	})
	return func() {
		if _, ok := s.filePanels[panel]; ok {
			panel.Send(sel("cancel:"), objc.ID(0))
		}
	}
}

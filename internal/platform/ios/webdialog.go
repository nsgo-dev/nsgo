//go:build ios

package ios

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/desktop/locales"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// showWebDialog shows a page's dialog over whatever the window shows, as apple.Web.ShowDialog says.
func (s *surface) showWebDialog(d apple.WebDialog, answer func(ok bool, text string)) func() {
	if s.uiWindow() == 0 {
		return nil
	}
	labels := locales.In(s.language)
	a := d.Alert(labels.Ok(), labels.Cancel())
	answered := false
	ctrl := s.showAlert(a, func(ctrl objc.ID, index int) {
		answered = true
		answer(index == 0, alertAnswer(ctrl, 0, index).Text)
	})
	if ctrl.Send(sel("presentingViewController")) == 0 {
		// UIKit presents nothing over a controller on its way out, and only logs it.
		delete(s.alerts, a.ID)
		return nil
	}
	return func() {
		if !answered {
			delete(s.alerts, a.ID)
			ctrl.Send(sel("presentingViewController")).Send(sel("dismissViewControllerAnimated:completion:"), false, objc.ID(0))
		}
	}
}

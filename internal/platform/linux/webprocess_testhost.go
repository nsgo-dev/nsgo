//go:build linux && !android && (nsgotest || nsgoautomation)

package linux

import (
	"errors"
	"fmt"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var webkitWebViewTerminateWebProcess func(uintptr)

// EndWebProcess ends the web process of the web view id with webkit_web_view_terminate_web_process, which WebKit reports through web-process-terminated as it does a crash, with TERMINATED_BY_API for its reason (testhost.WebProcessSurface).
func (t *testSurface) EndWebProcess(id driver.NodeID) error {
	var err error
	t.onLoop(func() {
		v := t.w.view(id)
		if v == nil || v.web == nil || v.web.widget == 0 {
			err = fmt.Errorf("no WebKitGTK view %d", id)
			return
		}
		if webkitWebViewTerminateWebProcess == nil {
			if sym, e := purego.Dlsym(purego.RTLD_DEFAULT, "webkit_web_view_terminate_web_process"); e != nil || sym == 0 {
				err = errors.New("WebKitGTK has no webkit_web_view_terminate_web_process")
				return
			}
			purego.RegisterLibFunc(&webkitWebViewTerminateWebProcess, purego.RTLD_DEFAULT, "webkit_web_view_terminate_web_process")
		}
		webkitWebViewTerminateWebProcess(v.web.widget)
	})
	return err
}

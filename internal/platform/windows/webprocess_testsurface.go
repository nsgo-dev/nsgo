//go:build windows && (nsgotest || nsgoautomation)

package windows

import (
	"errors"
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

var _ testhost.WebProcessSurface = (*testSurface)(nil)

// EndWebProcess terminates the renderer processes of the WebView2 browser showing the web view id's page, as the system does to reclaim memory; the other web views of its environment lose their pages too.
func (t *testSurface) EndWebProcess(id driver.NodeID) error {
	var pids []uint32
	var err error
	t.onMain(func() {
		v := t.w.view(id)
		if v == nil || v.web == nil || v.web.env == nil {
			err = fmt.Errorf("windows: view %d shows no WebView2 page", id)
			return
		}
		pids = webRendererPIDs(v.web.env)
	})
	if err != nil {
		return err
	}
	if len(pids) == 0 {
		return errors.New("windows: WebView2 lists no renderer process (ICoreWebView2Environment8)")
	}
	for _, pid := range pids {
		if err := terminatePID(pid); err != nil {
			return fmt.Errorf("windows: end renderer %d: %w", pid, err)
		}
	}
	return nil
}

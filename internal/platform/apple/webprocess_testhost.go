//go:build darwin && (nsgotest || nsgoautomation)

package apple

import (
	"errors"
	"fmt"
	"syscall"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// EndProcess ends WebKit's content process showing w's page, as the system does to reclaim memory, for tests: it kills the process by the identifier WebKit's private _webProcessIdentifier gives, so WebKit reports a crash, and where the system refuses the signal, as iOS devices' sandbox does, asks WebKit to end it with the private _killWebContentProcess.
func (w *Web) EndProcess() error {
	if w.web == 0 {
		return errors.New("the web view has no WKWebView yet")
	}
	if ffi.GetBoolOfSel(w.web, sel("respondsToSelector:"), sel("_webProcessIdentifier")) {
		if pid := int32(ffi.GetInt(w.web, sel("_webProcessIdentifier"))); pid > 0 {
			err := syscall.Kill(int(pid), syscall.SIGKILL)
			if err == nil {
				return nil
			}
			if !ffi.GetBoolOfSel(w.web, sel("respondsToSelector:"), sel("_killWebContentProcess")) {
				return fmt.Errorf("killing WebKit's content process %d: %w", pid, err)
			}
		}
	}
	if !ffi.GetBoolOfSel(w.web, sel("respondsToSelector:"), sel("_killWebContentProcess")) {
		return errors.New("WebKit offers no way to end its content process")
	}
	ffi.Send(w.web, sel("_killWebContentProcess"))
	return nil
}

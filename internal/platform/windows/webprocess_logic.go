package windows

import (
	"fmt"
	"strings"
)

// webProcessAction is what a web view does about WebView2's ProcessFailed.
type webProcessAction uint8

const (
	// webProcessKeep leaves the page alone: WebView2 restarts the process, or the page still shows.
	webProcessKeep webProcessAction = iota
	// webProcessReload reloads the page, whose renderer exited.
	webProcessReload
	// webProcessRemake makes the web view anew, as its browser process exited and took every WebView2 object with it.
	webProcessRemake
)

// COREWEBVIEW2_PROCESS_FAILED_KIND
const (
	webProcessFailedBrowserExited = 0
	webProcessFailedRenderExited  = 1
)

// webProcessFailedDomain is the WebError.Domain of a ProcessFailed, whose Code is its COREWEBVIEW2_PROCESS_FAILED_KIND.
const webProcessFailedDomain = "COREWEBVIEW2_PROCESS_FAILED_KIND"

// webProcessFailure decides what ProcessFailed's kind asks of the view, and words its reason (COREWEBVIEW2_PROCESS_FAILED_REASON, -1 for none), exit code and process description for the app. Only the browser and the page's renderer exiting lose the page: an unresponsive renderer still shows it and may recover, a frame's renderer exiting leaves the page in place, and WebView2 restarts the GPU, utility and other processes itself.
func webProcessFailure(kind, reason, exitCode int32, description string) (webProcessAction, string) {
	var action webProcessAction
	switch kind {
	case webProcessFailedBrowserExited:
		action = webProcessRemake
	case webProcessFailedRenderExited:
		action = webProcessReload
	default:
		return webProcessKeep, ""
	}
	var words []string
	switch reason {
	case 0:
		words = append(words, "it exited unexpectedly")
	case 1:
		words = append(words, "it stopped responding")
	case 2:
		words = append(words, "it was terminated")
	case 3:
		words = append(words, "it crashed")
	case 4:
		words = append(words, "it failed to launch")
	case 5:
		words = append(words, "it ran out of memory")
	case 6:
		words = append(words, "its profile was deleted")
	}
	if exitCode != 0 {
		words = append(words, fmt.Sprintf("exit code %#x", uint32(exitCode)))
	}
	if description != "" {
		words = append(words, description)
	}
	return action, strings.Join(words, ", ")
}

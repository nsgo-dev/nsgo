//go:build darwin && !ios

package nsgotest

import (
	"os"
	"runtime"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// Keep Go's startup goroutine on the original thread through TestMain.
func init() { runtime.LockOSThread() }

// prepareMainLoop is apple.PrepareMainLoop, which a test replaces with a slower one.
var prepareMainLoop = apple.PrepareMainLoop

func mainHeadless(run func() int) {
	// Finish the run loop's setup before the tests start: testing.AllocsPerRun counts every goroutine's allocations, and the park allocates nothing.
	park := prepareMainLoop()
	// As in the windowed host, exit from the test goroutine after its deferred teardown, even if a native callback blocks the main thread.
	go func() { os.Exit(run()) }()
	park()
	panic("nsgotest: macOS main run loop returned")
}

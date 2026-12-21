//go:build darwin && !ios

package nsgotest_test

import (
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"

	"github.com/nsgo-dev/nsgo/apple"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestHeadlessOnMainRunsOnTheMainThreadInOrder(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("this test exercises headless TestMain")
	}
	const n = 32
	type call struct {
		index int
		main  bool
	}
	calls := make(chan call, n)
	go func() {
		for i := range n {
			apple.OnMain(func() {
				thread := objc.ID(ffi.GetClass("NSThread"))
				calls <- call{i, ffi.GetBool(thread, ffi.RegisterName("isMainThread"))}
			})
		}
	}()
	timeout := time.NewTimer(5 * time.Second)
	defer timeout.Stop()
	for want := range n {
		select {
		case got := <-calls:
			if got.index != want || !got.main {
				t.Errorf("call %d: got function %d, on the main thread %v", want, got.index, got.main)
			}
		case <-timeout.C:
			t.Fatalf("function %d did not run", want)
		}
	}
}

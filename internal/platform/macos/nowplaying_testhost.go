//go:build darwin && !ios && nsgotest

package macos

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func (t *testSurface) MediaCommand(revision uint32, command driver.MediaCommand) {
	onMainSync(func() {
		if t.own.closed {
			return
		}
		t.own.applyBatches(0, true)
		apple.SendMediaCommand(t.own, revision, command)
	})
}

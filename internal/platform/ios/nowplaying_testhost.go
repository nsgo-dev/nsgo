//go:build ios && nsgotest

package ios

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

var _ testhost.MediaSurface = (*testSurface)(nil)

func (t *testSurface) MediaCommand(revision uint32, command driver.MediaCommand) {
	onMainSync(func() {
		if t.s == nil || t.s.closed {
			return
		}
		t.s.applyQueued()
		apple.SendMediaCommand(t.s, revision, command)
	})
}

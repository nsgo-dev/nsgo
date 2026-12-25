package gpu_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/platform/gputest"
)

// TestHardwareRendererKeepsTheTopRowFirst holds the host's hardware GPU to the software device's orientation, in textures passes draw above all (#5488).
func TestHardwareRendererKeepsTheTopRowFirst(t *testing.T) {
	gputest.CheckOrientation(t, newHardwareRenderer(t, gputest.Width, gputest.Height))
}

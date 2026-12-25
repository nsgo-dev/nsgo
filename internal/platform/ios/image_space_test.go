//go:build ios

package ios

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

type spaceImage struct {
	imageView
	space uintptr
	ratio float64
}

func (i *spaceImage) SetScreenSpace(space uintptr) { i.space = space }
func (i *spaceImage) Start(ratio float64)          { i.ratio = ratio }

// Image views decode in their screen's space, so Core Animation commits
// them without converting them on the main thread.
func TestImagesStartInTheScreensSpace(t *testing.T) {
	for _, wide := range []bool{true, false} {
		s := &surface{}
		s.env.PixelRatio, s.env.WideColor = 3, wide
		img := &spaceImage{}
		v := &view{id: 1, image: img}
		s.views = []*view{nil, v}
		s.images = []*view{v}
		s.startImages()
		if want := apple.TouchScreenSpace(wide); img.space != want || img.space == 0 || img.ratio != 3 {
			t.Errorf("wide gamut %v: started at %v in space %x, want 3 in %x", wide, img.ratio, img.space, want)
		}
		if len(s.images) != 0 {
			t.Errorf("wide gamut %v: %d loads left pending", wide, len(s.images))
		}
	}
}

//go:build darwin

package apple

import (
	"image"
	"image/png"
	"os"
	"runtime"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
)

// TestPathPairs plays each pair of canvastest.PathPairs and compares
// their pixels: a trimmed path against a dash over the same part, and a
// path rebuilt from its segments against the path. NSGO_CANVAS_PNG names
// a directory to write them to.
func TestPathPairs(t *testing.T) {
	for _, s := range canvastest.PathPairs(TextEngine{}) {
		t.Run(s.Name, func(t *testing.T) {
			draw := func(name string, d *driver.Drawing) *image.RGBA {
				ctx, img := bitmap(s.Width, s.Height)
				defer Release(ctx)
				Play(ctx, d, d.Ops, CanvasHost{Ratio: canvastest.Scale})
				runtime.KeepAlive(img)
				if dir := os.Getenv("NSGO_CANVAS_PNG"); dir != "" {
					if f, err := os.Create(dir + "/apple-" + s.Name + "-" + name + ".png"); err == nil {
						png.Encode(f, img)
						f.Close()
					}
				}
				return img
			}
			want, got := draw("want", s.Want), draw("got", s.Got)
			if msg := s.Compare(want, got); msg != "" {
				t.Error(msg)
			}
		})
	}
}

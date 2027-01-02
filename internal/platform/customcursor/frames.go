// Package customcursor keeps and plays the cursors the backends make of custom cursor images (Style.CursorImage): a bounded cache of them and, for APNG, GIF and WebP animations, the timing of their frames, each decoded and made a system cursor once, as it first shows.
package customcursor

import (
	"bytes"
	"image"
	"time"

	"github.com/nsgo-dev/nsgo/internal/exif"
	"github.com/nsgo-dev/nsgo/internal/imageframes"
)

const (
	// maxFrames and maxBytes bound the frames a cursor keeps, as imagedecode bounds an animated image's: a longer file plays those that fit.
	maxFrames = 600
	maxBytes  = 48 << 20
	// maxPixels is the most pixels of a frame, far over what any system shows as a cursor.
	maxPixels = 1024 * 1024
)

// Playable returns how many frames of an animation of frames pictures, each width×height pixels, a cursor plays: 0 for none, as of one that is no animation.
func Playable(frames, width, height int) int {
	if width <= 0 || height <= 0 || width > maxPixels/height {
		return 0
	}
	if n := min(frames, maxFrames, maxBytes/(width*height*4)); n > 1 {
		return n
	}
	return 0
}

// Frames is an animation's frames, in order.
type Frames struct {
	// Width and Height are the frames' size in pixels, upright.
	Width, Height int
	// Delays is how long each frame shows.
	Delays []time.Duration
	// Plays is how many times the animation plays: 0 for ever.
	Plays int

	// next decodes the next frame, and is nil for frames a backend decoded itself (Decoded), so that an app of such a backend links no decoder.
	next func() []byte
}

// Open reads the structure of data, decoding no pixels, and returns nil unless it is an animation of several frames.
func Open(data []byte) *Frames {
	a, err := imageframes.Parse(data, maxPixels)
	if err != nil {
		return nil
	}
	delays := a.Delays()
	n := Playable(len(delays), a.Width, a.Height)
	if n == 0 {
		return nil
	}
	f := &Frames{Delays: delays[:n], Plays: a.Plays}
	f.Width, f.Height = exif.UprightSize(a.Width, a.Height, a.Orientation)
	player := a.Play()
	f.next = func() []byte {
		var pix []byte
		err := player.Next(func(canvas *image.RGBA) {
			if a.Orientation <= 1 {
				pix = bytes.Clone(canvas.Pix)
				return
			}
			b := canvas.Rect
			pix = make([]byte, len(canvas.Pix))
			exif.OrientPixels(pix, canvas.Pix, b.Dx(), b.Dy(), canvas.Stride, a.Orientation)
		})
		if err != nil {
			return nil
		}
		return pix
	}
	return f
}

// Next decodes the next frame, premultiplied RGBA without padding, or returns nil where the file is damaged.
func (f *Frames) Next() []byte { return f.next() }

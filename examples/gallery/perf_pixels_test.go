package main

import (
	"image"
	"image/color"
	"image/draw"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestPerfPixels960 and TestPerfPixels1080 show an image view of a pixel buffer the app rewrites at each display frame, 960×540 and 1920×1080, filling a 960×540 window ([pixel buffers](../../docs/architecture/images.md#pixel-buffers)). They log the frames' continuity, from the app's frame callbacks, and fail on a capture that shows no version; -fps's readings say what the frames cost.
func TestPerfPixels960(t *testing.T)  { perfPixels(t, 960, 540) }
func TestPerfPixels1080(t *testing.T) { perfPixels(t, 1920, 1080) }

// pixelHalves are the colors of a version's left and right halves.
type pixelHalves struct{ left, right color.RGBA }

var pixelPalette = func() []pixelHalves {
	red, green, blue := color.RGBA{R: 255, A: 255}, color.RGBA{G: 255, A: 255}, color.RGBA{B: 255, A: 255}
	return []pixelHalves{{red, green}, {green, blue}, {blue, red}, {green, red}, {red, blue}, {blue, green}}
}()

func perfPixels(t *testing.T, w, h int) {
	perfScenarios(t)
	rect := image.Rect(0, 0, w, h)
	frames := make([]*image.RGBA, len(pixelPalette))
	for i, c := range pixelPalette {
		p := image.NewRGBA(rect)
		draw.Draw(p, image.Rect(0, 0, w/2, h), image.NewUniform(c.left), image.Point{}, draw.Src)
		draw.Draw(p, image.Rect(w/2, 0, w, h), image.NewUniform(c.right), image.Point{}, draw.Src)
		frames[i] = p
	}
	var mu sync.Mutex
	var stamps []time.Time
	recording := false
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		pixels := image.NewRGBA(rect)
		copy(pixels.Pix, frames[0].Pix)
		version := core.NewSignal(cx, uint64(0))
		var step func(time.Time)
		step = func(time.Time) {
			// The app writes the next frame, as a decoder would, then commits its version.
			n := version.Get() + 1
			copy(pixels.Pix, frames[n%uint64(len(frames))].Pix)
			version.Set(n)
			mu.Lock()
			if recording {
				stamps = append(stamps, time.Now())
			}
			mu.Unlock()
			cx.RequestAnimationFrame(step)
		}
		cx.RequestAnimationFrame(step)
		return core.View{Style: core.Style{Width: core.Pct(100), Height: core.Pct(100), Background: core.RGB(0xff00ff)}, Children: []core.Node{
			core.Image{TestID: "perf-pixels", Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}, ResizeMode: core.Stretch,
				SourceFunc: func() core.ImageSource { return core.ImageSource{Pixels: pixels, Version: version.Get()} }},
		}}
	}, nsgotest.Size(960, 540), nsgotest.Measure())
	app.Find("id:perf-pixels")
	app.Advance(time.Second)

	name := rect.Size().String()
	app.Mark("Pixels " + name)
	mu.Lock()
	recording = true
	mu.Unlock()
	app.Advance(perfSeconds(6))
	mu.Lock()
	recording = false
	recorded := slices.Clone(stamps)
	mu.Unlock()
	app.Mark("-")
	logContinuity(t, name, recorded)

	// Captures, which cost a frame or more each, check apart from the timing that every frame shown is a version, never the background or a blank.
	for i := range 30 {
		img := app.Capture()
		b := img.Bounds()
		y := b.Min.Y + b.Dy()/2
		got := pixelHalves{pixelColor(img.At(b.Min.X+b.Dx()/4, y)), pixelColor(img.At(b.Min.X+3*b.Dx()/4, y))}
		if !slices.Contains(pixelPalette, got) {
			app.Screenshot("perf-pixels")
			t.Fatalf("capture %d shows %v, not a version", i, got)
		}
	}
}

// logContinuity logs how regularly the frame callbacks at stamps ran: their rate, the median, 95th percentile and longest interval, and how many intervals missed a frame, longer than one and a half medians.
func logContinuity(t *testing.T, name string, stamps []time.Time) {
	if len(stamps) < 2 {
		t.Fatalf("%s: %d frames ran", name, len(stamps))
	}
	gaps := make([]time.Duration, len(stamps)-1)
	for i := range gaps {
		gaps[i] = stamps[i+1].Sub(stamps[i])
	}
	slices.Sort(gaps)
	median := gaps[len(gaps)/2]
	missed := 0
	for _, g := range gaps {
		if g > median*3/2 {
			missed++
		}
	}
	span := stamps[len(stamps)-1].Sub(stamps[0])
	t.Logf("pixels %s: %d frames in %v (%.1f fps), interval median %v, p95 %v, max %v, %d of %d missed a frame",
		name, len(stamps), span.Round(time.Millisecond), float64(len(gaps))/span.Seconds(),
		median.Round(10*time.Microsecond), gaps[len(gaps)*95/100].Round(10*time.Microsecond), gaps[len(gaps)-1].Round(10*time.Microsecond), missed, len(gaps))
}

// pixelColor names a captured color red, green or blue when one channel dominates, as color management shifts them; otherwise it is the color itself.
func pixelColor(c color.Color) color.RGBA {
	r, g, b, a := c.RGBA()
	r, g, b, a = r>>8, g>>8, b>>8, a>>8
	if a >= 230 {
		switch {
		case r >= 200 && r >= max(g, b)+80:
			return color.RGBA{R: 255, A: 255}
		case g >= 200 && g >= max(r, b)+80:
			return color.RGBA{G: 255, A: 255}
		case b >= 200 && b >= max(r, g)+80:
			return color.RGBA{B: 255, A: 255}
		}
	}
	return color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: uint8(a)}
}

package web

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestEffectPictureSizeScalesWithRenderScale(t *testing.T) {
	pw, ph := effectPictureSize(200, 100, 10, 2, &driver.Shader{})
	if pw != 440 || ph != 240 {
		t.Fatalf("full scale = (%v, %v), want (440, 240)", pw, ph)
	}
	pw, ph = effectPictureSize(200, 100, 10, 2, &driver.Shader{RenderScale: 0.5})
	if pw != 220 || ph != 120 {
		t.Fatalf("half renderScale = (%v, %v), want (220, 120)", pw, ph)
	}
	pw, ph = effectPictureSize(200, 100, 0, 2, &driver.Shader{RenderScale: 0.25})
	if pw != 100 || ph != 50 {
		t.Fatalf("quarter renderScale = (%v, %v), want (100, 50)", pw, ph)
	}
	// Values outside (0, 1) keep full pixelRatio, and huge boxes clamp at 4096.
	pw, ph = effectPictureSize(3000, 100, 0, 2, &driver.Shader{RenderScale: 1})
	if pw != 4096 || ph != 200 {
		t.Fatalf("clamped = (%v, %v), want (4096, 200)", pw, ph)
	}
}

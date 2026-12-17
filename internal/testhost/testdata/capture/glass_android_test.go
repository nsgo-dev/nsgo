package capture_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestAndroidGlass(t *testing.T) {
	const width, height = 320, 240
	var api int
	var ratio float32
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		api = int(cx.Env().OSVersion().Major)
		ratio = cx.Env().PixelRatio()
		pane := func(top core.Points, glass core.GlassEffect) core.View {
			return core.View{Style: core.Style{
				Position: core.Absolute, Left: core.Pt(30), Top: core.Pt(top), Width: core.Pt(260), Height: core.Pt(80),
				CornerRadius: 26, GlassEffect: glass, GlassInteractive: true,
			}}
		}
		return core.View{Style: core.Style{Width: core.Pt(width), Height: core.Pt(height), Background: core.RGB(0x12234b)}, Children: []core.Node{
			core.View{Style: core.Style{Position: core.Absolute, Left: core.Pt(160), Width: core.Pt(160), Height: core.Pt(height),
				Gradients: []core.Gradient{core.LinearGradient(120, core.RGB(0x24d8dd), core.RGB(0x6650cc), core.RGB(0xf64f92))}}},
			pane(24, core.GlassRegular), pane(136, core.GlassClear),
		}}
	}, nsgotest.Size(width, height))
	if api < 33 {
		t.Skip("runtime shaders require Android 13")
	}
	img := app.Capture()
	red := func(y int) uint32 {
		r, _, _, _ := img.At(int(80*ratio), int(float32(y)*ratio)).RGBA()
		return r >> 8
	}
	if regular, clear, base := red(64), red(176), red(120); regular <= clear+8 || clear <= base+2 {
		t.Fatalf("red channel for regular, clear and plain = %d, %d, %d, want distinct glass over the same background", regular, clear, base)
	}
}

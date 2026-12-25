package capture_test

import (
	"image"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestCaptureShowsPopupPanels checks that a macOS capture shows an open menu, which the platform draws in a panel of its own over the window, where the test finds it, and leaves it out once it closes.
func TestCaptureShowsPopupPanels(t *testing.T) {
	if nsgotest.Target() != "macos" {
		t.Skip("checks popups in windows of their own on macOS")
	}
	const page, menu = 0xffffff, 0xd02030
	var ratio float32
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		ratio = cx.Env().PixelRatio()
		return core.View{Style: core.Style{FlexGrow: 1, Background: core.RGB(page)}, Children: []core.Node{
			base.ContextMenu{TestID: "area", Trigger: core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(200)}}, PopupStyle: core.Style{Background: core.RGB(menu), Width: core.Pt(120)},
				Children: []core.Node{base.MenuItem{TestID: "item", Style: core.Style{Height: core.Pt(60)}, Label: "Copy"}}},
		}}
	}, nsgotest.Size(300, 200))
	red := func(img image.Image, at core.Point) bool {
		r, g, b, _ := img.At(img.Bounds().Min.X+int(float32(at.X)*ratio), img.Bounds().Min.Y+int(float32(at.Y)*ratio)).RGBA()
		return r > 0x9000 && g < 0x6000 && b < 0x6000
	}
	app.RightClickAt("id:area", core.Point{X: 40, Y: 40})
	app.Settle()
	box := app.Find("id:item").Bounds()
	center := core.Point{X: box.Origin.X + box.Size.Width/2, Y: box.Origin.Y + box.Size.Height/2}
	app.Screenshot("popup")
	if !red(app.Capture(), center) {
		t.Fatalf("the open menu at %v is not in the picture", box)
	}
	app.Key("escape")
	app.Settle()
	if red(app.Capture(), center) {
		t.Fatal("the closed menu is still in the picture")
	}
}

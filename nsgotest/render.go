package nsgotest

import (
	"errors"
	"image"

	"github.com/nsgo-dev/nsgo/core"
)

// ErrNoPlayer means this target has no windowless canvas player.
var ErrNoPlayer = errors.New("nsgotest: no windowless canvas player on this target")

// DrawingRenderer answers the app's Scope.RenderDrawing with render instead of Render, in every window, and reports Env.CanRenderDrawings true from the first frame, also over an Environment option's and on a host without a windowless player, such as Linux without Pango and Cairo. Use it for a renderer of the test's own that does not depend on the host. Under `nsgo test -target` the platform renders and render is not called.
func DrawingRenderer(render func(d *core.Drawing, size core.Size, scale float64) (*image.RGBA, error)) Option {
	return func(a *App) { a.drawingRenderer = render }
}

// renderDrawing answers a headless ItemRenderDrawing with the app's DrawingRenderer, or else Render. The app's model applies every window's requests (applyAside), so a window's own model never reaches it.
func (a *App) renderDrawing(d *core.Drawing, size core.Size, scale float64) (*image.RGBA, error) {
	if a.drawingRenderer != nil {
		return a.drawingRenderer(d, size, scale)
	}
	return Render(d, size, scale)
}

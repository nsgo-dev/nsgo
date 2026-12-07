//go:build linux && !android

package linux

func init() {
	var w *window
	w.EnableShaders()
	w.EnableCanvas()
	w.EnableCanvasImages()
	w.EnableCanvasVertices()
	w.EnableCanvasShaders()
	w.EnableVideo()
	w.EnableWebView()
	w.EnableNative()
	w.EnableGPU()
}

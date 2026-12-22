//go:build linux && !android

package linux

import (
	"time"

	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/perfhud"
)

// The performance monitor's panel (`nsgo dev` with fps on), as macOS's:
// the readings (engine.PerfSnapshot.Readings) and the trace of the last
// frames' main-thread cost, drawn at the top right of the surface over
// the root view and redrawn twice a second. While it measures, a tick
// callback keeps the surface's frame clock running at every refresh, whose
// after-paint closes the frame (Vsync). The main thread's work is the
// batches applied, the animation ticks, standalone GTK-thread Pango text
// operations, and each frame's layout and paint: from the frame clock's
// layout signal, or the first NsgoView snapshot of a frame that only paints
// and so emits no layout, to its after-paint signal.

var (
	cbPerfTick, cbPerfLayout uintptr
	cbPerfBeforePaint        uintptr
	cbPerfPainted            uintptr
	perfBound                bool
)

func bindPerf() {
	if perfBound {
		return
	}
	perfBound = true
	reg := bindSym
	reg(&ffi.Sym.GtkWidgetGetFrameClock, gtkLib, "gtk_widget_get_frame_clock")
	reg(&ffi.Sym.GdkFrameClockGetRefreshInfo, gtkLib, "gdk_frame_clock_get_refresh_info")
	cbPerfTick = ffi.PerfTickCallback(perfTickCallback)
	cbPerfLayout = ffi.PerfLayoutCallback(perfLayoutCallback)
	cbPerfBeforePaint = ffi.PerfBeforePaintCallback(perfBeforePaintCallback)
	cbPerfPainted = ffi.PerfPaintedCallback(perfPaintedCallback)
}

// hud is a window's performance panel.
type hud struct {
	monitor  *engine.PerfMonitor
	sampler  perfhud.Sampler
	snapshot engine.PerfSnapshot
	text     string
	// node caches the HUD's GskRenderNode between 500 ms updates so
	// unrelated surface snapshots never re-run Cairo/Pango for the panel.
	node      uintptr
	nodeText  string
	nodeWidth float32
	// clock is the frame clock connected to; work tracks active main-thread
	// timing intervals (batches, ticks, layout-to-after-paint) so standalone
	// Pango text work is attributed once without double-counting.
	clock uintptr
	work  perfWork
	done  chan struct{}
	// owner is the window that draws the panel and ticks its frames: the
	// primary window, or a window opened over a hidden primary (adoptPerf);
	// nil while no window shows it. Every window that shares the hud still
	// records its work.
	owner *window
}

func (h *hud) tracker() *perfWork {
	if h == nil || h.monitor == nil {
		return nil
	}
	if h.work.monitor == nil {
		h.work.monitor = h.monitor
	}
	return &h.work
}

func (w *window) perfWork() *perfWork {
	if w == nil || w.hud == nil {
		return nil
	}
	return w.hud.tracker()
}

// startPerf installs w's monitor and shows its panel.
func (w *window) startPerf() *engine.PerfMonitor {
	bindPerf()
	m := engine.NewPerfMonitor()
	h := &hud{monitor: m, work: perfWork{monitor: m}, done: make(chan struct{}), owner: w}
	w.hud = h
	w.textGate.setPerfWork(&h.work)
	startVfuncPerf()
	ffi.GtkWidgetAddTickCallback(w.surface, cbPerfTick, w.handle, 0)
	go func() {
		ticker := time.NewTicker(engine.PerfInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				h.monitor.SetProcess(h.sampler.Sample())
				w.post(h.update)
			case <-h.done:
				return
			}
		}
	}()
	return h.monitor
}

// adoptPerf has w, a window opened over a hidden primary, draw from's panel,
// which the hidden primary never shows.
func (w *window) adoptPerf(from *window) {
	h := from.hud
	prev := h.owner
	h.dropNode()
	h.owner, h.clock = w, 0
	h.work.resetLayout()
	w.hud = h
	w.textGate.setPerfWork(h.tracker())
	if prev != nil && prev != w && !prev.closing.Load() && prev.surface != 0 {
		gtkWidgetQueueDraw(prev.surface)
	}
	if w.surface != 0 {
		ffi.GtkWidgetAddTickCallback(w.surface, cbPerfTick, w.handle, 0)
	}
}

// stopPerf detaches w from the panel as it closes; the primary's closing
// stops sampling.
func (w *window) stopPerf() {
	h := w.hud
	if h == nil {
		return
	}
	if h.owner == w {
		h.dropNode()
		h.owner, h.clock = nil, 0
		h.work.resetLayout()
	}
	if w.primary {
		close(h.done)
	}
	w.textGate.setPerfWork(nil)
	w.hud = nil
}

func (h *hud) dropNode() {
	if h.node != 0 {
		gskRenderNodeUnref(h.node)
		h.node = 0
	}
}

// measuring starts timing main-thread work when a monitor measures, and
// returns what records it; dirty says the work changes what shows.
func (w *window) measuring(dirty bool) func() {
	return w.perfWork().beginInterval(dirty)
}

// update shows the latest readings in the window that draws the panel.
func (h *hud) update() {
	if h.owner == nil || h.owner.closing.Load() || h.owner.surface == 0 {
		return
	}
	h.snapshot = h.monitor.Snapshot()
	logVfuncPerf()
	h.text = h.snapshot.Readings()
	h.dropNode()
	gtkWidgetQueueDraw(h.owner.surface)
}

// perfTickCallback keeps the surface's frame clock running at every
// refresh, so each refresh ends in after-paint, which closes the frame, and
// connects to the clock's phases once.
func perfTickCallback(widget, clock, data uintptr) int32 {
	w := windowOf(data)
	if w == nil || w.closing.Load() || w.hud == nil || w.hud.owner != w {
		return 0
	}
	h := w.hud
	if h.clock != clock {
		h.clock = clock
		gSignalConnect(clock, "before-paint", cbPerfBeforePaint, w.handle)
		gSignalConnect(clock, "layout", cbPerfLayout, w.handle)
		gSignalConnect(clock, "after-paint", cbPerfPainted, w.handle)
	}
	return 1
}

func perfBeforePaintCallback(clock, data uintptr) {
	if w := windowOf(data); w != nil && w.hud != nil && w.hud.owner == w {
		w.hud.tracker().beforePaint()
	}
}

// perfPaint starts the span of a frame that only paints, from the surface's
// first NsgoView snapshot of the frame.
func (w *window) perfPaint() {
	if h := w.hud; h != nil && h.owner == w {
		h.tracker().beginPaint()
	}
}

func perfLayoutCallback(clock, data uintptr) {
	if w := windowOf(data); w != nil && w.hud != nil && w.hud.owner == w {
		w.hud.tracker().beginLayout()
		if p := vfuncObserver; p != nil {
			p.beginFrame()
		}
	}
}

// perfPaintedCallback closes the frame at the end of the refresh that drew
// it: the batches applied since the last frame and the layout and paint
// that show them count together, where a close at the tick, before the
// layout, split a batch from its paint into two frames.
func perfPaintedCallback(clock, data uintptr) {
	w := windowOf(data)
	if w == nil || w.closing.Load() || w.hud == nil || w.hud.owner != w {
		return
	}
	h := w.hud
	h.tracker().endLayout()
	if p := vfuncObserver; p != nil {
		p.endFrame()
	}
	var interval, presentation int64
	ffi.GdkFrameClockGetRefreshInfo(clock, ffi.GdkFrameClockGetFrameTime(clock), &interval, &presentation)
	h.monitor.Vsync(time.Now(), time.Duration(interval)*time.Microsecond)
}

// snapshotPerf draws the panel over the surface's width, caching its render
// node between the 500 ms reading updates so frames that redraw the surface
// reuse the panel without re-running Cairo and Pango.
func (w *window) snapshotPerf(snap uintptr, width float32) {
	h := w.hud
	if h == nil || h.owner != w || h.text == "" {
		return
	}
	const pw, m, pad, graph = engine.PerfWidth, engine.PerfMargin, engine.PerfPadding, engine.PerfGraphHeight
	if width-2*m <= 0 {
		return
	}
	if h.node == 0 || h.nodeText != h.text || h.nodeWidth != width {
		if h.node != 0 {
			gskRenderNodeUnref(h.node)
			h.node = 0
		}
		// The Cairo node covers the panel alone: GSK rasterizes and
		// composites the whole of a Cairo node's bounds every frame it
		// draws, so bounds as wide as the window cost a software renderer
		// the window's width in pixels a frame.
		tw, th := perfTextSize(h.text)
		panelW := min(max(pw, tw+2*pad), float64(width-2*m))
		panelH := 3*pad + graph + th
		x, y := float64(width)-m-panelW, float64(m)
		area := grapheneRect{float32(x), float32(y), float32(panelW), float32(panelH)}
		sub := ffi.GtkSnapshotNew()
		cr := gtkSnapshotAppendCairo(sub, &area)
		layout := perfLayout(cr, h.text)
		setColor(cr, engine.PerfPanelColor)
		roundRect(cr, rect{x: x, y: y, w: panelW, h: panelH, r: engine.PerfRadius})
		ffi.CairoFill(cr)
		for _, b := range engine.PerfTrace(h.snapshot, panelW-2*pad, graph) {
			setColor(cr, b.Color)
			ffi.CairoRectangle(cr, x+pad+b.X, y+pad+b.Y, b.W, b.H)
			ffi.CairoFill(cr)
		}
		ffi.CairoMoveTo(cr, x+pad, y+2*pad+graph)
		setColor(cr, engine.PerfTextColor)
		ffi.PangoCairoShowLayout(cr, layout)
		gObjectUnref(layout)
		ffi.CairoDestroy(cr)
		h.node = ffi.GtkSnapshotFreeToNode(sub)
		h.nodeText = h.text
		h.nodeWidth = width
	}
	if h.node != 0 {
		ffi.GtkSnapshotAppendNode(snap, h.node)
	}
}

// perfTextSize is the size in points of text laid out as the panel lays
// it out, measured on a scratch Cairo context.
func perfTextSize(text string) (w, h float64) {
	const formatARGB32 = 0
	surf := ffi.CairoImageSurfaceCreate(formatARGB32, 1, 1)
	cr := ffi.CairoCreate(surf)
	layout := perfLayout(cr, text)
	var tw, th int32
	ffi.PangoLayoutGetSize(layout, &tw, &th)
	gObjectUnref(layout)
	ffi.CairoDestroy(cr)
	ffi.CairoSurfaceDestroy(surf)
	return float64(fromPango(tw)), float64(fromPango(th))
}

// perfLayout lays the readings out for cr in a monospaced face.
func perfLayout(cr uintptr, text string) uintptr {
	layout := ffi.PangoCairoCreateLayout(cr)
	font := ffi.PangoFontDescriptionFromString(cstr("Monospace"))
	ffi.PangoFontDescriptionSetAbsoluteSize(font, float64(engine.PerfFontSize*pangoScale))
	ffi.PangoLayoutSetFontDescription(layout, font)
	ffi.PangoFontDescriptionFree(font)
	ffi.PangoLayoutSetText(layout, cstr(text), -1)
	return layout
}

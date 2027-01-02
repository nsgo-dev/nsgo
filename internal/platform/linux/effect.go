//go:build linux && !android

package linux

import (
	"cmp"
	"math"
	"slices"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Effects, transitions and navigation shaders (driver.Shader.Role) draw their host's children through a GtkGLArea of their own over them, the box and the overflow around it: as the host draws, its children's render nodes go into a node of their own instead of its snapshot, which the window's renderer renders into a texture of the box and the overflow, downloaded and handed to the area. The children still take input, as the window hit-tests the views. A transition's first picture is taken as it starts, before its batch is applied. A view's own effect hosts on it, a screen shader's on the root view; the host draws again whenever a frame moved anything or a batch changed what it pictures. For a program that reads sample_backdrop, the surface is snapshotted up to the host (walking ancestors directly to leave GTK's cached render nodes untouched) and rendered into the backdrop picture.

// effect is a view's effect, transition or navigation shader.
type effect struct {
	shader *driver.Shader
	gl     *glShaderView // the area over the children
	host   *view
	signal []uint64
	// pics are content, backdrop, from and to; before the picture a
	// transition's start took, which the Shader that follows places.
	pics      [4]glPicture
	before    glPicture
	hasBefore bool
	// stale says the children changed since they were pictured; backdropQueued
	// marks that a shared capture of what is behind the host now is on its way to pics[1].
	stale          bool
	backdropQueued bool
	// dirtyGen increments when setEffect or redrawEffect asks for a fresh
	// picture; capturedGen advances once the async GSK picture render finishes,
	// and renderedGen advances once the GtkGLArea draws that picture.
	dirtyGen       uint64
	capturedGen    uint64
	renderedGen    uint64
	pendingRenders int
}

// glPicture is a picture's pixels, RGBA premultiplied, and their texture
// in the area's context once uploaded.
type glPicture struct {
	pix   []byte
	w, h  int
	fresh bool
	tex   uint32
}

// texture uploads the picture if it changed and returns its texture.
func (p *glPicture) texture() glTexture {
	if p.w == 0 || p.h == 0 {
		return glTexture{}
	}
	if p.tex == 0 {
		glGenTextures(1, &p.tex)
		glBindTexture(glTexture2D, p.tex)
		glTexParameteri(glTexture2D, glMinFilter, glNearest)
		glTexParameteri(glTexture2D, glMagFilter, glNearest)
		glTexParameteri(glTexture2D, glWrapS, glClampToEdge)
		glTexParameteri(glTexture2D, glWrapT, glClampToEdge)
		p.fresh = true
	}
	glBindTexture(glTexture2D, p.tex)
	if p.fresh {
		p.fresh = false
		glTexImage2D(glTexture2D, 0, glRGBA, int32(p.w), int32(p.h), 0, glRGBA, glUnsignedByte, unsafe.Pointer(&p.pix[0]))
	}
	return glTexture{id: p.tex, w: float64(p.w), h: float64(p.h)}
}

var (
	gtkNativeGetRenderer     func(uintptr) uintptr
	gskRendererRenderTexture func(renderer, node uintptr, viewport *grapheneRect) uintptr
	gdkTextureDownload       func(texture uintptr, data unsafe.Pointer, stride uintptr)
	gdkTextureGetWidth       func(uintptr) int32
	gdkTextureGetHeight      func(uintptr) int32
	gtkSnapshotScale         func(uintptr, float32, float32)
	gtkSnapshotTransform     func(uintptr, uintptr)
	gskTransformUnref        func(uintptr)
	effectsBound             bool
)

func bindEffects() {
	if effectsBound {
		return
	}
	effectsBound = true
	purego.RegisterLibFunc(&gtkNativeGetRenderer, gtkLib, "gtk_native_get_renderer")
	purego.RegisterLibFunc(&gskRendererRenderTexture, gtkLib, "gsk_renderer_render_texture")
	purego.RegisterLibFunc(&gdkTextureDownload, gtkLib, "gdk_texture_download")
	purego.RegisterLibFunc(&gdkTextureGetWidth, gtkLib, "gdk_texture_get_width")
	purego.RegisterLibFunc(&gdkTextureGetHeight, gtkLib, "gdk_texture_get_height")
	purego.RegisterLibFunc(&gtkSnapshotScale, gtkLib, "gtk_snapshot_scale")
	purego.RegisterLibFunc(&gtkSnapshotTransform, gtkLib, "gtk_snapshot_transform")
	purego.RegisterLibFunc(&gskTransformUnref, gtkLib, "gsk_transform_unref")
}

// setEffect gives v its effect, transition or navigation shader, or takes
// it away for nil.
func (w *window) setEffect(v *view, sh *driver.Shader) {
	if sh == nil || sh.Program == nil {
		w.endEffect(v)
		return
	}
	fx := v.fx
	if fx == nil {
		fx = &effect{}
		v.fx = fx
		w.keyframeChanged(v)
	}
	if fx.gl == nil {
		if !loadGL() {
			return
		}
		bindEffects()
		g := &glShaderView{area: gtkGLAreaNew()}
		if gtkGLAreaSetAllowedAPIs != nil {
			const both = 1 | 2 // GDK_GL_API_GL | GDK_GL_API_GLES
			gtkGLAreaSetAllowedAPIs(g.area, both)
		}
		gObjectRefSink(g.area)
		gtkWidgetSetCanTarget(g.area, 0)
		w.natives[g.area] = v
		fx.signal = append(fx.signal, gSignalConnect(g.area, "render", cbShaderRender, w.handle),
			gSignalConnect(g.area, "unrealize", cbShaderUnrealize, w.handle))
		g.pictures = [4]*glPicture{&fx.pics[0], &fx.pics[1], &fx.pics[2], &fx.pics[3]}
		fx.gl = g
	}
	was := fx.shader
	fx.shader = sh
	fx.gl.shader = sh
	w.animator.BindShader(v.id, sh.Nodes)
	if sh.Pictures&driver.PictureBackdrop == 0 {
		fx.backdropQueued = false
		fx.pics[1].w, fx.pics[1].h = 0, 0
	}
	if sh.Role.Transitions() {
		switch {
		case sh.Running && fx.hasBefore:
			side := 2
			if sh.Backwards {
				side = 3
			}
			fx.pics[side].pix, fx.pics[side].w, fx.pics[side].h = fx.before.pix, fx.before.w, fx.before.h
			fx.pics[side].fresh = true
			fx.hasBefore = false
		case !sh.Running && was != nil && was.Running:
			fx.pics[2].w, fx.pics[3].w = 0, 0
		}
	}
	if w.effects == nil {
		w.effects = map[*view]bool{}
	}
	w.effects[v] = true
	w.attachEffect(v)
	w.redrawEffect(v)
}

// effectHost is the view v's shader draws over: v, or the root view for
// a screen shader.
func (w *window) effectHost(v *view) *view {
	if v.fx != nil && v.fx.shader != nil && v.fx.shader.Role.Covers() {
		return w.view(w.root)
	}
	return v
}

// attachEffect puts v's area in its host, as the host changes.
func (w *window) attachEffect(v *view) {
	fx := v.fx
	host := w.effectHost(v)
	if host == nil || host.widget == 0 || fx.gl == nil || fx.host == host {
		return
	}
	oldHost := fx.host
	if oldHost != nil {
		if oldHost.fxArea == fx.gl.area {
			oldHost.fxArea = 0
			w.keyframeChanged(oldHost)
		}
		if gtkWidgetGetParent(fx.gl.area) != 0 {
			gtkWidgetUnparent(fx.gl.area)
		}
		w.syncScrollContent(oldHost)
	}
	fx.host = host
	host.fxArea = fx.gl.area
	w.keyframeChanged(host)
	w.syncScrollContent(host)
	gtkWidgetSetParent(fx.gl.area, host.widget)
	w.queueAllocate(host.widget)
}

func (fx *effect) shows() bool {
	return fx.shader != nil && fx.gl != nil && (!fx.shader.Role.Transitions() || fx.shader.Running)
}

// effectOn returns the effect over host's children that shows, if any.
func (w *window) effectOn(host *view) *view {
	for v := range w.effects {
		if v.fx != nil && v.fx.host == host && v.fx.shows() {
			return v
		}
	}
	return nil
}

// redrawEffect draws v's effect again: its host's snapshot pictures the
// children and the area draws.
func (w *window) redrawEffect(v *view) {
	if fx := v.fx; fx != nil {
		fx.stale, fx.backdropQueued = true, false
		fx.dirtyGen++
	}
	if fx := v.fx; fx != nil && fx.host != nil {
		gtkWidgetQueueDraw(fx.host.widget)
		if fx.gl != nil {
			gtkGLAreaQueueRender(fx.gl.area)
		}
	}
}

// staleEffects attaches and draws every effect again, after a frame that moved views or changed the root.
func (w *window) staleEffects() {
	for v := range w.effects {
		w.attachEffect(v)
		w.redrawEffect(v)
	}
}

// staleEffectsFor marks only the effects whose captured content or backdrop
// could be affected by changed (views whose style/layout animated) or
// shaderChanged (views whose shader uniforms animated). An effect whose own
// shader uniform animated does not invalidate its own children or backdrop.
func (w *window) staleEffectsFor(changed, shaderChanged []*view) {
	for e := range w.effects {
		w.attachEffect(e)
		fx := e.fx
		if fx == nil || fx.shader == nil {
			continue
		}
		host := w.effectHost(e)
		if host == nil {
			continue
		}
		wantsBackdrop := fx.shader.Pictures&driver.PictureBackdrop != 0
		need := false
		for _, u := range changed {
			if wantsBackdrop || isViewAncestorOrSame(host, u) {
				need = true
				break
			}
		}
		if !need {
			for _, u := range shaderChanged {
				if u == e {
					continue
				}
				if wantsBackdrop || isViewAncestorOrSame(host, u) {
					need = true
					break
				}
			}
		}
		if need {
			w.redrawEffect(e)
		}
	}
}

// effectPicturesPending reports whether any visible showing effect is still
// waiting to capture its latest picture and draw it through its GtkGLArea.
func (w *window) effectPicturesPending() bool {
	for v := range w.effects {
		fx := v.fx
		if fx == nil || !fx.shows() || fx.host == nil || fx.host.deleted || fx.host.widget == 0 {
			continue
		}
		if gtkGLAreaGetError != nil && gtkGLAreaGetError(fx.gl.area) != 0 {
			continue
		}
		if !w.viewVisible(fx.host.id) {
			continue
		}
		if gtkWidgetGetMapped != nil && gtkWidgetGetMapped(fx.gl.area) == 0 {
			continue
		}
		size := fx.host.shownFrame().Size
		if size.Width <= 0 || size.Height <= 0 {
			continue
		}
		if fx.stale || fx.pendingRenders > 0 || fx.renderedGen < fx.dirtyGen {
			return true
		}
	}
	return false
}

// startTransition pictures what v's transition starts from, before the
// batch that starts it is applied.
func (w *window) startTransition(v *view) {
	if v.fx == nil {
		v.fx = &effect{}
		w.keyframeChanged(v)
	}
	fx := v.fx
	host := w.effectHost(v)
	if host == nil || host.widget == 0 {
		return
	}
	bindEffects()
	ov := 0.0
	if fx.shader != nil {
		ov = fx.shader.Overflow
	}
	var skip uintptr
	if !fx.shows() {
		skip = host.fxArea
	}
	fx.hasBefore = w.picture(&fx.before, host, ov, skip)
}

// picture renders host's children into pic, the box and ov points around
// it, the child widget skip (an effect's area) left out.
func (w *window) picture(pic *glPicture, host *view, ov float64, skip uintptr) bool {
	node, pw, ph := w.childrenNode(host, ov, skip)
	if node == 0 {
		return pw > 0
	}
	defer gskRenderNodeUnref(node)
	return w.render(pic, host, node, pw, ph)
}

// childrenNode snapshots host's children, scaled to pixels, into a node
// pw by ph pixels; 0 where there is nothing to draw.
func (w *window) childrenNode(host *view, ov float64, skip uintptr) (node uintptr, pw, ph int) {
	scale := float64(max(gtkWidgetGetScaleFactor(host.widget), 1))
	size := host.shownFrame().Size
	pw = min(int(math.Ceil((float64(size.Width)+2*ov)*scale)), 4096)
	ph = min(int(math.Ceil((float64(size.Height)+2*ov)*scale)), 4096)
	if pw <= 0 || ph <= 0 {
		return 0, 0, 0
	}
	snap := gtkSnapshotNew()
	gtkSnapshotScale(snap, float32(scale), float32(scale))
	gtkSnapshotTranslate(snap, &graphenePoint{float32(ov), float32(ov)})
	for c := gtkWidgetGetFirstChild(host.widget); c != 0; c = gtkWidgetGetNextSibling(c) {
		if c == skip {
			continue
		}
		if r, ok := lookupWidget(c); ok && r.v != nil && !r.scrollContent {
			if !w.trayWalk && !r.v.allocated &&
				r.v.frame.Size.Width >= 1 && r.v.frame.Size.Height >= 1 &&
				gtkWidgetGetWidth(c) == 0 && gtkWidgetGetHeight(c) == 0 {
				continue
			}
		}
		gtkWidgetSnapshotChild(host.widget, c, snap)
	}
	return gtkSnapshotFreeToNode(snap), pw, ph
}

// backdropPath builds the map from each ancestor of host (starting at root) to the child leading to host, and the transform mapping surface points into host's local points. It reports false when host is root, not under root, or its transform has no inverse.
func backdropPath(root, host *view) (map[*view]*view, driver.Matrix3D, bool) {
	if root == nil || host == nil || host == root {
		return nil, driver.Identity3D, false
	}
	var chain []*view
	for p := host; p != nil; p = p.parent {
		chain = append(chain, p)
		if p == root {
			break
		}
	}
	if len(chain) == 0 || chain[len(chain)-1] != root {
		return nil, driver.Identity3D, false
	}
	path := make(map[*view]*view, len(chain)-1)
	m := root.placedMatrix(0, 0)
	for i := len(chain) - 1; i > 0; i-- {
		parent, child := chain[i], chain[i-1]
		path[parent] = child
		ox, oy := float32(math.Round(float64(parent.offset.X))), float32(math.Round(float64(parent.offset.Y)))
		m = m.Mul(child.placedMatrix(ox, oy))
	}
	inv, ok := m.Invert()
	if !ok {
		return nil, driver.Identity3D, false
	}
	return path, inv, true
}

// backdropNode snapshots what the window drew behind host, scaled to pixels, into a node pw by ph pixels covering host's box and ov points around it; 0 where there is nothing to draw (snapshotBehind).
func (w *window) backdropNode(host *view, ov float64) (node uintptr, pw, ph int) {
	scale := float64(max(gtkWidgetGetScaleFactor(host.widget), 1))
	size := host.shownFrame().Size
	pw = min(int(math.Ceil((float64(size.Width)+2*ov)*scale)), 4096)
	ph = min(int(math.Ceil((float64(size.Height)+2*ov)*scale)), 4096)
	if pw <= 0 || ph <= 0 {
		return 0, 0, 0
	}
	snap := gtkSnapshotNew()
	gtkSnapshotScale(snap, float32(scale), float32(scale))
	gtkSnapshotTranslate(snap, &graphenePoint{float32(ov), float32(ov)})
	if !w.snapshotBehind(host, snap, 0) {
		if node := gtkSnapshotFreeToNode(snap); node != 0 {
			gskRenderNodeUnref(node)
		}
		return 0, 0, 0
	}
	return gtkSnapshotFreeToNode(snap), pw, ph
}

// render renders node with host's window's renderer into pic.
func (w *window) render(pic *glPicture, host *view, node uintptr, pw, ph int) bool {
	native := gtkWidgetGetNative(host.widget)
	if native == 0 {
		return false
	}
	renderer := gtkNativeGetRenderer(native)
	if renderer == 0 {
		return false
	}
	tex := gskRendererRenderTexture(renderer, node, &grapheneRect{0, 0, float32(pw), float32(ph)})
	if tex == 0 {
		return false
	}
	defer gObjectUnref(tex)
	tw, th := int(gdkTextureGetWidth(tex)), int(gdkTextureGetHeight(tex))
	if cap(pic.pix) < tw*th*4 {
		pic.pix = make([]byte, tw*th*4)
	}
	pic.pix = pic.pix[:tw*th*4]
	gdkTextureDownload(tex, unsafe.Pointer(&pic.pix[0]), uintptr(tw*4))
	// Cairo's premultiplied BGRA, as GL's RGBA wants it.
	for i := 0; i+3 < len(pic.pix); i += 4 {
		pic.pix[i], pic.pix[i+2] = pic.pix[i+2], pic.pix[i]
	}
	pic.w, pic.h, pic.fresh = tw, th, true
	return true
}

const reachViewsBudget = 256

type backdropBucketKey struct {
	container *view
	isPopup   bool
	scale     int
}

type backdropReader struct {
	v        *view
	host     *view
	fx       *effect
	area     driver.BackdropArea
	chain    []*view           // [container, ..., host]
	matrices []driver.Matrix3D // matrix at each chain entry in container's parent space
}

func isPureTranslation2D(m driver.Matrix3D) (tx, ty float64, ok bool) {
	a, b, c, d, x, y, affine := m.Affine()
	if !affine || math.Abs(a-1) > 1e-6 || math.Abs(b) > 1e-6 || math.Abs(c) > 1e-6 || math.Abs(d-1) > 1e-6 {
		return 0, 0, false
	}
	return x, y, true
}

// backdropHostCandidate resolves v's backdrop capture rectangle in container's
// parent/surface space when v is an active backdrop reader due for capture and
// placed by pure 2D translations.
func (w *window) backdropHostCandidate(v *view) (key backdropBucketKey, rd backdropReader, ok bool) {
	if v == nil || v.deleted || w.view(v.id) != v || v.fx == nil {
		return backdropBucketKey{}, backdropReader{}, false
	}
	fx := v.fx
	if !fx.shows() || fx.backdropQueued || (gtkGLAreaGetError != nil && gtkGLAreaGetError(fx.gl.area) != 0) {
		return backdropBucketKey{}, backdropReader{}, false
	}
	sh := fx.shader
	if sh == nil || sh.Pictures&driver.PictureBackdrop == 0 || (!fx.stale && !sh.Role.Transitions()) {
		return backdropBucketKey{}, backdropReader{}, false
	}
	host := w.effectHost(v)
	if host == nil || host.deleted || host.widget == 0 {
		return backdropBucketKey{}, backdropReader{}, false
	}
	var container *view
	isPopup := false
	if p := w.popupContaining(host); p != nil {
		container = p.v
		isPopup = true
	} else {
		if w.surface == 0 {
			return backdropBucketKey{}, backdropReader{}, false
		}
		container = w.view(w.root)
	}
	if container == nil || container.deleted || container.widget == 0 || host == container {
		return backdropBucketKey{}, backdropReader{}, false
	}
	var rev []*view
	for p := host; p != nil; p = p.parent {
		rev = append(rev, p)
		if p == container {
			break
		}
	}
	if len(rev) < 2 || rev[len(rev)-1] != container {
		return backdropBucketKey{}, backdropReader{}, false
	}
	chain := make([]*view, len(rev))
	for i := range rev {
		chain[i] = rev[len(rev)-1-i]
	}
	matrices := make([]driver.Matrix3D, len(chain))
	for i, cur := range chain {
		s := w.styleOf(cur)
		k, hasKf := cur.keyframe()
		if s.Hidden || s.Opacity*cur.layoutOpacity()*k.Opacity <= 0 || hasKf {
			return backdropBucketKey{}, backdropReader{}, false
		}
		if s.BackfaceHidden && cur.parent != nil && facingAway(cur.placement(0, 0)) {
			return backdropBucketKey{}, backdropReader{}, false
		}
		if i < len(chain)-1 && cur.kind == driver.KindScroll && cur.zoomScale() != 1 {
			return backdropBucketKey{}, backdropReader{}, false
		}
		if i == 0 {
			matrices[0] = cur.placedMatrix(0, 0)
		} else {
			prev := chain[i-1]
			ox, oy := float32(math.Round(float64(prev.offset.X))), float32(math.Round(float64(prev.offset.Y)))
			matrices[i] = matrices[i-1].Mul(cur.placedMatrix(ox, oy))
		}
	}
	tx, ty, ok := isPureTranslation2D(matrices[len(matrices)-1])
	if !ok {
		return backdropBucketKey{}, backdropReader{}, false
	}
	scale := 1
	if gtkWidgetGetScaleFactor != nil {
		scale = max(int(gtkWidgetGetScaleFactor(host.widget)), 1)
	}
	ov := sh.Overflow
	size := host.shownFrame().Size
	wPt, hPt := float64(size.Width)+2*ov, float64(size.Height)+2*ov
	pw := int(math.Ceil(wPt * float64(scale)))
	ph := int(math.Ceil(hPt * float64(scale)))
	if pw <= 0 || ph <= 0 || pw > 4096 || ph > 4096 {
		return backdropBucketKey{}, backdropReader{}, false
	}
	rect := driver.BackdropRect{X: tx - ov, Y: ty - ov, W: wPt, H: hPt}
	if !driver.BackdropRectFinite(rect) {
		return backdropBucketKey{}, backdropReader{}, false
	}
	return backdropBucketKey{container: container, isPopup: isPopup, scale: scale}, backdropReader{
		v:        v,
		host:     host,
		fx:       fx,
		area:     driver.BackdropArea{Rect: rect, PW: pw, PH: ph},
		chain:    chain,
		matrices: matrices,
	}, true
}

func childDrawRank(parent, child *view) (pinned int, idx int) {
	idx = slices.Index(parent.children, child)
	if fadingEdgeMask(parent) != nil && isPinnedSticky(parent.sticky, child.id) {
		pinned = 1
	}
	return pinned, idx
}

func compareBackdropReaders(a, b backdropReader) int {
	n := min(len(a.chain), len(b.chain))
	for i := 1; i < n; i++ {
		if a.chain[i] != b.chain[i] {
			parent := a.chain[i-1]
			pa, ia := childDrawRank(parent, a.chain[i])
			pb, ib := childDrawRank(parent, b.chain[i])
			if c := cmp.Compare(pa, pb); c != 0 {
				return c
			}
			return cmp.Compare(ia, ib)
		}
	}
	if c := cmp.Compare(len(a.chain), len(b.chain)); c != 0 {
		return c
	}
	return cmp.Compare(a.v.id, b.v.id)
}

func affineMapRect(a, b, c, d, tx, ty, x0, y0, x1, y1 float64) driver.BackdropRect {
	p0x, p0y := a*x0+c*y0+tx, b*x0+d*y0+ty
	p1x, p1y := a*x1+c*y0+tx, b*x1+d*y0+ty
	p2x, p2y := a*x1+c*y1+tx, b*x1+d*y1+ty
	p3x, p3y := a*x0+c*y1+tx, b*x0+d*y1+ty
	minX := min(min(p0x, p1x), min(p2x, p3x))
	minY := min(min(p0y, p1y), min(p2y, p3y))
	maxX := max(max(p0x, p1x), max(p2x, p3x))
	maxY := max(max(p0y, p1y), max(p2y, p3y))
	return driver.BackdropRect{X: minX, Y: minY, W: maxX - minX, H: maxY - minY}
}

// viewReachesBackdropRect conservatively reports whether anything drawn by v's
// subtree (placed by base in container's parent/surface space) can intersect area.
func (w *window) viewReachesBackdropRect(v *view, base driver.Matrix3D, area driver.BackdropRect, budget *int) bool {
	if v == nil || v.deleted {
		return false
	}
	if !driver.BackdropRectFinite(area) || *budget <= 0 {
		return true
	}
	*budget--
	s := w.styleOf(v)
	k, hasKf := v.keyframe()
	if s.Hidden || s.Opacity*v.layoutOpacity()*k.Opacity <= 0 {
		return false
	}
	if hasKf {
		return true
	}
	a, b, c, d, tx, ty, ok := base.Affine()
	if !ok {
		return true
	}
	if e := s.Effects; e != nil && len(e.Filters) > 0 {
		return true
	}
	size := v.shownFrame().Size
	width, height := float64(size.Width), float64(size.Height)
	x0, y0, x1, y1 := 0.0, 0.0, width, height
	if s.ShadowColor&0xff != 0 && (s.ShadowRadius > 0 || s.ShadowOffset != driver.Point{}) {
		reach := 4*max(float64(s.ShadowRadius), 0) + 2
		ox, oy := float64(s.ShadowOffset.X), float64(s.ShadowOffset.Y)
		x0, y0 = min(x0, ox-reach), min(y0, oy-reach)
		x1, y1 = max(x1, width+ox+reach), max(y1, height+oy+reach)
	}
	if e := s.Effects; e != nil {
		for _, sh := range e.Shadows {
			if sh.Inset {
				continue
			}
			reach := max(float64(sh.Spread), 0) + 4*max(float64(sh.Blur), 0) + 2
			ox, oy := float64(sh.Offset.X), float64(sh.Offset.Y)
			x0, y0 = min(x0, ox-reach), min(y0, oy-reach)
			x1, y1 = max(x1, width+ox+reach), max(y1, height+oy+reach)
		}
	}
	if s.Outline.Visible() {
		reach := max(float64(s.Outline.Offset+s.Outline.Width), 0)
		x0, y0 = min(x0, -reach), min(y0, -reach)
		x1, y1 = max(x1, width+reach), max(y1, height+reach)
	}
	if fx := v.fx; fx != nil && fx.shader != nil && fx.shows() {
		ov := max(fx.shader.Overflow, 0)
		x0, y0 = min(x0, -ov), min(y0, -ov)
		x1, y1 = max(x1, width+ov), max(y1, height+ov)
	}
	if width > 0 || height > 0 {
		own := affineMapRect(a, b, c, d, tx, ty, x0, y0, x1, y1)
		if driver.BackdropRectsMeet(own, area) {
			return true
		}
	}
	clips := s.Clip || v.kind == driver.KindScroll || v.kind == driver.KindImage || v.kind == driver.KindInput
	if clips {
		clipRect := affineMapRect(a, b, c, d, tx, ty, 0, 0, width, height)
		if !driver.BackdropRectsMeet(clipRect, area) {
			return false
		}
	}
	if v.kind == driver.KindScroll && v.zoomScale() != 1 {
		return true
	}
	ox, oy := float32(math.Round(float64(v.offset.X))), float32(math.Round(float64(v.offset.Y)))
	for _, child := range v.children {
		if w.viewReachesBackdropRect(child, base.Mul(child.placedMatrix(ox, oy)), area, budget) {
			return true
		}
	}
	return false
}

func isViewAncestorOrSame(anc, v *view) bool {
	for p := v; p != nil; p = p.parent {
		if p == anc {
			return true
		}
	}
	return false
}

// keepShareableBackdrops prunes any reader in group (sorted in draw order) that
// overlaps another member or conflicts with an ancestor wrapper or intervening
// sibling drawn between them.
func (w *window) keepShareableBackdrops(group []backdropReader) []backdropReader {
	members := slices.Clone(group)
	for len(members) >= 2 {
		drop := make([]bool, len(members))
		changed := false
		for i := 0; i < len(members); i++ {
			if drop[i] {
				continue
			}
			for j := i + 1; j < len(members); j++ {
				if drop[j] || drop[i] {
					continue
				}
				ri, rj := members[i], members[j]
				if isViewAncestorOrSame(ri.host, rj.host) || isViewAncestorOrSame(rj.host, ri.host) ||
					driver.BackdropRectsMeet(ri.area.Rect, rj.area.Rect) {
					drop[j] = true
					changed = true
					continue
				}
				lca := 0
				n := min(len(ri.chain), len(rj.chain))
				for lca+1 < n && ri.chain[lca+1] == rj.chain[lca+1] {
					lca++
				}
				parent := ri.chain[lca]
				matP := ri.matrices[lca]
				ca, cb := ri.chain[lca+1], rj.chain[lca+1]
				ox, oy := float32(math.Round(float64(parent.offset.X))), float32(math.Round(float64(parent.offset.Y)))
				budget := reachViewsBudget
				if w.viewReachesBackdropRect(ca, matP.Mul(ca.placedMatrix(ox, oy)), rj.area.Rect, &budget) {
					drop[j] = true
					changed = true
					continue
				}
				budget = reachViewsBudget
				if w.viewReachesBackdropRect(cb, matP.Mul(cb.placedMatrix(ox, oy)), ri.area.Rect, &budget) {
					drop[j] = true
					changed = true
					continue
				}
				pa, ia := childDrawRank(parent, ca)
				pb, ib := childDrawRank(parent, cb)
				for _, sib := range parent.children {
					if sib == ca || sib == cb {
						continue
					}
					ps, is := childDrawRank(parent, sib)
					if ps < pa || (ps == pa && is <= ia) || ps > pb || (ps == pb && is >= ib) {
						continue
					}
					isMemberBranch := false
					for k := i + 1; k < j; k++ {
						if !drop[k] && len(members[k].chain) > lca+1 && members[k].chain[lca+1] == sib {
							isMemberBranch = true
							break
						}
					}
					if isMemberBranch {
						continue
					}
					budget = reachViewsBudget
					if w.viewReachesBackdropRect(sib, matP.Mul(sib.placedMatrix(ox, oy)), ri.area.Rect, &budget) {
						before, after := 0, 0
						for k, m := range members {
							if drop[k] {
								continue
							}
							if len(m.chain) <= lca+1 {
								continue
							}
							pm, im := childDrawRank(parent, m.chain[lca+1])
							if pm < ps || (pm == ps && im < is) {
								before++
							} else if pm > ps || (pm == ps && im > is) {
								after++
							}
						}
						if before >= 2 && after < 2 {
							drop[j] = true
						} else {
							drop[i] = true
						}
						changed = true
						break
					}
				}
			}
		}
		if !changed {
			return members
		}
		kept := members[:0]
		for i, m := range members {
			if !drop[i] {
				kept = append(kept, m)
			}
		}
		members = kept
	}
	return nil
}

func (w *window) sharedBackdropNode(container *view, isPopup bool, group []backdropReader, cut driver.BackdropCut, scale int) uintptr {
	if cut.PW <= 0 || cut.PH <= 0 || len(group) < 2 {
		return 0
	}
	hosts := make([]*view, len(group))
	for i, r := range group {
		hosts[i] = r.host
	}
	snap := gtkSnapshotNew()
	gtkSnapshotScale(snap, float32(scale), float32(scale))
	gtkSnapshotTranslate(snap, &graphenePoint{float32(-cut.Union.X), float32(-cut.Union.Y)})
	if !w.snapshotBehindCluster(container, isPopup, hosts, snap) {
		if node := gtkSnapshotFreeToNode(snap); node != 0 {
			gskRenderNodeUnref(node)
		}
		return 0
	}
	return gtkSnapshotFreeToNode(snap)
}

func (w *window) renderSharedBackdrop(host *view, node uintptr, pw, ph int) (tw, th int, ok bool) {
	native := gtkWidgetGetNative(host.widget)
	if native == 0 {
		return 0, 0, false
	}
	renderer := gtkNativeGetRenderer(native)
	if renderer == 0 {
		return 0, 0, false
	}
	tex := gskRendererRenderTexture(renderer, node, &grapheneRect{0, 0, float32(pw), float32(ph)})
	if tex == 0 {
		return 0, 0, false
	}
	defer gObjectUnref(tex)
	w.backdropRenderCount++
	tw, th = int(gdkTextureGetWidth(tex)), int(gdkTextureGetHeight(tex))
	need := tw * th * 4
	if need <= 0 {
		return 0, 0, false
	}
	if cap(w.sharedBackdrop) < need {
		w.sharedBackdrop = make([]byte, need)
	}
	w.sharedBackdrop = w.sharedBackdrop[:need]
	gdkTextureDownload(tex, unsafe.Pointer(&w.sharedBackdrop[0]), uintptr(tw*4))
	return tw, th, true
}

// copyBackdropSubRect crops (ox, oy, pw, ph) from src (tw by th premultiplied
// BGRA pixels) into pic as premultiplied RGBA pixels.
func copyBackdropSubRect(pic *glPicture, src []byte, tw, th, ox, oy, pw, ph int) bool {
	if pic == nil || ox < 0 || oy < 0 || pw <= 0 || ph <= 0 || ox+pw > tw || oy+ph > th || len(src) < tw*th*4 {
		return false
	}
	need := pw * ph * 4
	if cap(pic.pix) < need {
		pic.pix = make([]byte, need)
	}
	pic.pix = pic.pix[:need]
	srcStride := tw * 4
	dstStride := pw * 4
	for row := range ph {
		sRow := src[(oy+row)*srcStride+ox*4 : (oy+row)*srcStride+(ox+pw)*4]
		dRow := pic.pix[row*dstStride : (row+1)*dstStride]
		for x := 0; x+3 < dstStride; x += 4 {
			dRow[x] = sRow[x+2]
			dRow[x+1] = sRow[x+1]
			dRow[x+2] = sRow[x]
			dRow[x+3] = sRow[x+3]
		}
	}
	pic.w, pic.h, pic.fresh = pw, ph, true
	return true
}

// shareEffectBackdrops clusters active stale backdrop-reading effects using
// driver.ClusterBackdrops / driver.CutBackdrops and queues one shared GSK
// backdrop snapshot and render pass per cluster.
func (w *window) shareEffectBackdrops() {
	if len(w.effects) < 2 {
		return
	}
	var bucketOrder []backdropBucketKey
	buckets := make(map[backdropBucketKey][]backdropReader)
	for v := range w.effects {
		key, rd, ok := w.backdropHostCandidate(v)
		if !ok {
			continue
		}
		if _, exists := buckets[key]; !exists {
			bucketOrder = append(bucketOrder, key)
		}
		buckets[key] = append(buckets[key], rd)
	}
	for _, key := range bucketOrder {
		readers := buckets[key]
		if len(readers) < 2 {
			continue
		}
		slices.SortFunc(readers, compareBackdropReaders)
		scaleF := float64(key.scale)
		areas := make([]driver.BackdropArea, len(readers))
		for i, r := range readers {
			areas[i] = r.area
		}
		var shareGroup func(group []backdropReader)
		shareGroup = func(group []backdropReader) {
			kept := w.keepShareableBackdrops(group)
			if len(kept) < 2 {
				return
			}
			keptAreas := make([]driver.BackdropArea, len(kept))
			for i, r := range kept {
				keptAreas[i] = r.area
			}
			cut, ok := driver.CutBackdrops(keptAreas, scaleF, 4096)
			if !ok {
				return
			}
			if !driver.FitsBackdropSlack(keptAreas, cut.PW, cut.PH) {
				if len(kept) < len(group) {
					for _, sub := range driver.ClusterBackdrops(keptAreas, scaleF, 4096) {
						subGroup := make([]backdropReader, len(sub))
						for i, idx := range sub {
							subGroup[i] = kept[idx]
						}
						shareGroup(subGroup)
					}
				}
				return
			}
			node := w.sharedBackdropNode(key.container, key.isPopup, kept, cut, key.scale)
			if node == 0 {
				return
			}
			gens := make([]uint64, len(kept))
			for i, r := range kept {
				r.fx.backdropQueued = true
				r.fx.pendingRenders++
				gens[i] = r.fx.dirtyGen
				// Cleared as the capture is taken, not once it is rendered, so what changes in between is captured again.
				if sh := r.fx.shader; !sh.Role.Transitions() && sh.Pictures == driver.PictureBackdrop {
					r.fx.stale = false
				}
			}
			if !w.post(func() {
				defer gskRenderNodeUnref(node)
				defer func() {
					for i, r := range kept {
						r.fx.backdropQueued = false
						r.fx.pendingRenders--
						if r.fx.pendingRenders == 0 && r.fx.capturedGen < gens[i] {
							r.fx.capturedGen = gens[i]
						}
					}
				}()
				var renderHost *view
				for _, r := range kept {
					if r.v.fx == r.fx && r.fx.host == r.host && !r.host.deleted && r.host.widget != 0 {
						renderHost = r.host
						break
					}
				}
				if renderHost == nil {
					return
				}
				tw, th, ok := w.renderSharedBackdrop(renderHost, node, cut.PW, cut.PH)
				if !ok {
					return
				}
				for i, r := range kept {
					if r.v.fx != r.fx || r.fx.host != r.host || r.host.deleted {
						continue
					}
					off := cut.Offsets[i]
					if copyBackdropSubRect(&r.fx.pics[1], w.sharedBackdrop, tw, th, off[0], off[1], r.area.PW, r.area.PH) {
						gtkGLAreaQueueRender(r.fx.gl.area)
					}
				}
			}) {
				gskRenderNodeUnref(node)
				for _, r := range kept {
					r.fx.backdropQueued = false
					r.fx.pendingRenders--
				}
			}
		}
		for _, cluster := range driver.ClusterBackdrops(areas, scaleF, 4096) {
			group := make([]backdropReader, len(cluster))
			for i, idx := range cluster {
				group[i] = readers[idx]
			}
			shareGroup(group)
		}
	}
}

// snapshotEffect pictures host's children for effect e in place of
// drawing them, and draws e's area over them; it reports false where e
// cannot draw, and the children are drawn as they are.
func (w *window) snapshotEffect(e, host *view, snap uintptr) bool {
	fx := e.fx
	sh := fx.shader
	if gtkGLAreaGetError(fx.gl.area) != 0 {
		return false
	}
	if w.backdropStop != nil {
		// Capturing another view's backdrop: reuse this effect's area as already rendered without mutating state or nesting captures.
		gtkWidgetSnapshotChild(host.widget, fx.gl.area, snap)
		return true
	}
	live := -1
	switch {
	case sh.Role.Transitions():
		live = 3
		if sh.Backwards {
			live = 2
		}
		if sh.Pictures&(1<<live) == 0 {
			live = -1
		}
	case sh.Pictures&driver.PictureContent != 0:
		live = 0
	}
	wantsBackdrop := sh.Pictures&driver.PictureBackdrop != 0 && host != w.view(w.root)
	if !wantsBackdrop {
		fx.pics[1].w, fx.pics[1].h = 0, 0
	}
	gen := fx.dirtyGen
	wasStale := fx.stale
	var contentNode, backdropNode uintptr
	var cw, ch, bw, bh int
	if (live >= 0 || wantsBackdrop) && (fx.stale || sh.Role.Transitions()) {
		if wantsBackdrop && !fx.backdropQueued {
			w.shareEffectBackdrops()
		}
		fx.stale = false
		// The render nodes are taken as GTK draws them, and rendered after the frame: the renderer is GTK's own during it.
		if live >= 0 {
			contentNode, cw, ch = w.childrenNode(host, sh.Overflow, fx.gl.area)
		}
		if wantsBackdrop && !fx.backdropQueued {
			backdropNode, bw, bh = w.backdropNode(host, sh.Overflow)
			if backdropNode == 0 {
				fx.pics[1].w, fx.pics[1].h = 0, 0
			}
		}
	}
	if contentNode != 0 || backdropNode != 0 {
		liveSlot := live
		fx.pendingRenders++
		if !w.post(func() {
			if contentNode != 0 {
				defer gskRenderNodeUnref(contentNode)
			}
			if backdropNode != 0 {
				defer gskRenderNodeUnref(backdropNode)
			}
			fx.pendingRenders--
			if e.fx == fx && fx.host == host && !host.deleted {
				if contentNode != 0 {
					w.render(&fx.pics[liveSlot], host, contentNode, cw, ch)
				}
				if backdropNode != 0 {
					if w.render(&fx.pics[1], host, backdropNode, bw, bh) {
						w.backdropRenderCount++
					}
				}
				if fx.pendingRenders == 0 && fx.capturedGen < gen {
					fx.capturedGen = gen
				}
				gtkGLAreaQueueRender(fx.gl.area)
			}
		}) {
			fx.pendingRenders--
			if contentNode != 0 {
				gskRenderNodeUnref(contentNode)
			}
			if backdropNode != 0 {
				gskRenderNodeUnref(backdropNode)
			}
		}
	} else if wasStale && fx.pendingRenders == 0 && !fx.backdropQueued && fx.capturedGen < gen {
		fx.capturedGen = gen
	}
	fx.gl.pictures = [4]*glPicture{&fx.pics[0], &fx.pics[1], &fx.pics[2], &fx.pics[3]}
	gtkWidgetSnapshotChild(host.widget, fx.gl.area, snap)
	return true
}

// effectArea is where the area of the effect over host's children goes:
// its box and the overflow around it.
func (w *window) effectArea(host *view) driver.Bounds {
	ov := driver.Points(0)
	for v := range w.effects {
		if v.fx != nil && v.fx.host == host && v.fx.shader != nil {
			ov = driver.Points(v.fx.shader.Overflow)
		}
	}
	size := host.shownFrame().Size
	return driver.Bounds{Origin: driver.Point{X: -ov, Y: -ov}, Size: driver.Size{Width: size.Width + 2*ov, Height: size.Height + 2*ov}}
}

// navigating reports whether a navigation shader runs over host.
func (w *window) navigating(host *view) bool {
	return host != nil && host.fx != nil && host.fx.shader != nil && host.fx.shader.Role == driver.ShaderNav &&
		host.fx.shader.Running && host.fx.gl != nil
}

func (w *window) endEffect(v *view) {
	fx := v.fx
	if fx == nil {
		return
	}
	fx.backdropQueued = false
	v.fx = nil
	delete(w.effects, v)
	if fx.gl != nil {
		fx.gl.free()
		for _, id := range fx.signal {
			gSignalHandlerDisconnect(fx.gl.area, id)
		}
		delete(w.natives, fx.gl.area)
		host := fx.host
		if host != nil {
			if host.fxArea == fx.gl.area {
				host.fxArea = 0
			}
			gtkWidgetQueueDraw(host.widget)
		}
		if gtkWidgetGetParent(fx.gl.area) != 0 {
			gtkWidgetUnparent(fx.gl.area)
		}
		gObjectUnref(fx.gl.area)
		w.syncScrollContent(host)
		// After the host's fxArea is gone: drawKeyframe reads it.
		w.keyframeChanged(host)
	}
	w.syncScrollContent(v)
	w.keyframeChanged(v)
}

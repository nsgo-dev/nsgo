//go:build linux && !android

package linux

import (
	"image"
	"math"
	"slices"
	"strconv"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/glsl"
)

// A shader view hosts a GtkGLArea, which GTK composes with the views
// around it, and draws its program there with OpenGL 3.3 or OpenGL ES
// 3.0, whichever GTK's context has, through libepoxy, which GTK loads:
// when the uniforms, the size, an image or the animated lanes change, as
// the area's render signal asks, never on a timer of its own. Each area
// has its own context, which compiles its program the first time it draws.

// glShaderView is a shader view's area and its GL objects, in the area's
// context.
type glShaderView struct {
	hosted
	area    uintptr
	shader  *driver.Shader
	program *driver.ShaderProgram // what prog was linked from
	failed  bool
	es      bool
	prog    uint32
	ubo     uint32
	vao     uint32
	height  int32 // the location of nsgoHeight
	offsets []int
	types   []shaderir.BasicType
	size    int
	count   int // the images the program reads
	lanes   []float64
	buf     []byte
	// textures are the images' textures, bounded by count and byte budget, by ImageSource.Key, with their sizes in pixels; pictures what a WGSL program reads instead, an effect's (effect.go).
	textures glTextureCache[glTexture]
	bound    []string // keys read by the current draw
	pictures [4]*glPicture
	// pixels are the textures of the images that are pixels, by their place in Images: kept while their size stays and updated in place with each copy the core sends.
	pixels [4]pixelTexture
	// small is where a RenderScale below 1 draws, fbo with its texture,
	// before a linear blit stretches it over the area.
	small smallTarget
}

// smallTarget is a framebuffer over a texture of w by h pixels.
type smallTarget struct {
	fbo, tex uint32
	w, h     int32
}

// bind makes t w by h pixels and binds it to draw into, reporting whether
// it is complete.
func (t *smallTarget) bind(w, h int32) bool {
	if t.fbo == 0 {
		ffi.GLGenFramebuffers(1, &t.fbo)
	}
	ffi.GLBindFramebuffer(glFramebuffer, t.fbo)
	if t.tex == 0 || t.w != w || t.h != h {
		if t.tex != 0 {
			ffi.GLDeleteTextures(1, &t.tex)
		}
		t.w, t.h = w, h
		ffi.GLGenTextures(1, &t.tex)
		ffi.GLBindTexture(glTexture2D, t.tex)
		ffi.GLTexImage2D(glTexture2D, 0, glRGBA, w, h, 0, glRGBA, glUnsignedByte, nil)
		ffi.GLTexParameteri(glTexture2D, glMinFilter, glNearest)
		ffi.GLTexParameteri(glTexture2D, glMagFilter, glNearest)
		ffi.GLFramebufferTexture2D(glFramebuffer, glColorAttachment0, glTexture2D, t.tex, 0)
	}
	return ffi.GLCheckFramebufferStatus(glFramebuffer) == glFramebufferComplete
}

func (t *smallTarget) delete() {
	if t.tex != 0 {
		ffi.GLDeleteTextures(1, &t.tex)
	}
	if t.fbo != 0 {
		ffi.GLDeleteFramebuffers(1, &t.fbo)
	}
	*t = smallTarget{}
}

// pixelTexture is the texture of an image of pixels and the core's copy it holds.
type pixelTexture struct {
	glTexture
	from *image.RGBA
}

type glTexture struct {
	id   uint32
	w, h float64
}

// The GL functions shaders call, from libepoxy's dispatch table.
var (
	glOnce sync.Once
	glOK   bool
)

// GL's enumerations.
const (
	glFragmentShader = 0x8B30
	glVertexShader   = 0x8B31
	glCompileStatus  = 0x8B81
	glLinkStatus     = 0x8B82
	glUniformBuffer  = 0x8A11
	glDynamicDraw    = 0x88E8
	glColorBuffer    = 0x4000
	glTriangles      = 4
	glTexture2D      = 0x0DE1
	glTexture0       = 0x84C0
	glRGBA           = 0x1908
	glUnsignedByte   = 0x1401
	glMinFilter      = 0x2801
	glMagFilter      = 0x2800
	glNearest        = 0x2600
	glWrapS          = 0x2802
	glWrapT          = 0x2803
	glClampToEdge    = 0x812F
	glInvalidIndex   = 0xFFFFFFFF
	glLinear         = 0x2601

	glReadFramebuffer        = 0x8CA8
	glDrawFramebuffer        = 0x8CA9
	glDrawFramebufferBinding = 0x8CA6
)

// loadGL binds the GL functions through libepoxy and GTK's GL area,
// once; it reports whether they are there.
func loadGL() bool {
	glOnce.Do(func() {
		if !loadGLFuncs() {
			return
		}
		bindSym(&ffi.Sym.GtkGlAreaNew, gtkLib, "gtk_gl_area_new")
		bindSym(&ffi.Sym.GtkGlAreaQueueRender, gtkLib, "gtk_gl_area_queue_render")
		bindSym(&ffi.Sym.GtkGlAreaMakeCurrent, gtkLib, "gtk_gl_area_make_current")
		bindSym(&ffi.Sym.GtkGlAreaGetError, gtkLib, "gtk_gl_area_get_error")
		if _, err := purego.Dlsym(gtkLib, "gtk_gl_area_set_allowed_apis"); err == nil {
			bindSym(&ffi.Sym.GtkGlAreaSetAllowedApis, gtkLib, "gtk_gl_area_set_allowed_apis")
		}
		bindSym(&ffi.Sym.GdkGlContextGetUseEs, gtkLib, "gdk_gl_context_get_use_es")
		glOK = true
	})
	return glOK
}

// loadGLFuncs binds the GL functions through libepoxy, once, from any
// goroutine, without GTK: a headless GPU device needs them alone.
var (
	loadGLFuncsOnce sync.Once
	loadGLFuncsVal  bool
)

func loadGLFuncs() bool {
	loadGLFuncsOnce.Do(func() {
		loadGLFuncsVal = func() bool {
			epoxy, err := purego.Dlopen("libepoxy.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
			if err != nil {
				logging.Errorf("nsgo: shader: %v", err)
				return false
			}
			ok := true
			// Each of libepoxy's functions is a pointer variable it resolves on
			// the first call.
			fn := func(out *uintptr, name string) {
				addr, err := purego.Dlsym(epoxy, "epoxy_"+name)
				if err != nil {
					ok = false
					return
				}
				*out = *(*uintptr)(cPointer(addr))
			}
			fn(&ffi.Sym.GLCreateShader, "glCreateShader")
			fn(&ffi.Sym.GLShaderSource, "glShaderSource")
			fn(&ffi.Sym.GLCompileShader, "glCompileShader")
			fn(&ffi.Sym.GLGetShaderiv, "glGetShaderiv")
			fn(&ffi.Sym.GLGetShaderInfoLog, "glGetShaderInfoLog")
			fn(&ffi.Sym.GLDeleteShader, "glDeleteShader")
			fn(&ffi.Sym.GLCreateProgram, "glCreateProgram")
			fn(&ffi.Sym.GLAttachShader, "glAttachShader")
			fn(&ffi.Sym.GLLinkProgram, "glLinkProgram")
			fn(&ffi.Sym.GLGetProgramiv, "glGetProgramiv")
			fn(&ffi.Sym.GLGetProgramInfoLog, "glGetProgramInfoLog")
			fn(&ffi.Sym.GLDeleteProgram, "glDeleteProgram")
			fn(&ffi.Sym.GLUseProgram, "glUseProgram")
			fn(&ffi.Sym.GLGetUniformLocation, "glGetUniformLocation")
			fn(&ffi.Sym.GLUniform1f, "glUniform1f")
			fn(&ffi.Sym.GLUniform1i, "glUniform1i")
			fn(&ffi.Sym.GLGetUniformBlockIndex, "glGetUniformBlockIndex")
			fn(&ffi.Sym.GLUniformBlockBinding, "glUniformBlockBinding")
			fn(&ffi.Sym.GLGenBuffers, "glGenBuffers")
			fn(&ffi.Sym.GLDeleteBuffers, "glDeleteBuffers")
			fn(&ffi.Sym.GLBindBuffer, "glBindBuffer")
			fn(&ffi.Sym.GLBufferData, "glBufferData")
			fn(&ffi.Sym.GLBufferSubData, "glBufferSubData")
			fn(&ffi.Sym.GLBindBufferBase, "glBindBufferBase")
			fn(&ffi.Sym.GLGenVertexArrays, "glGenVertexArrays")
			fn(&ffi.Sym.GLDeleteVertexArrays, "glDeleteVertexArrays")
			fn(&ffi.Sym.GLBindVertexArray, "glBindVertexArray")
			fn(&ffi.Sym.GLViewport, "glViewport")
			fn(&ffi.Sym.GLClearColor, "glClearColor")
			fn(&ffi.Sym.GLClear, "glClear")
			fn(&ffi.Sym.GLDrawArrays, "glDrawArrays")
			fn(&ffi.Sym.GLGenTextures, "glGenTextures")
			fn(&ffi.Sym.GLDeleteTextures, "glDeleteTextures")
			fn(&ffi.Sym.GLBindTexture, "glBindTexture")
			fn(&ffi.Sym.GLActiveTexture, "glActiveTexture")
			fn(&ffi.Sym.GLTexImage2D, "glTexImage2D")
			fn(&ffi.Sym.GLTexSubImage2D, "glTexSubImage2D")
			fn(&ffi.Sym.GLTexParameteri, "glTexParameteri")
			if !ok {
				logging.Errorf("nsgo: shader: libepoxy lacks GL functions")
				return false
			}
			return true
		}()
	})
	return loadGLFuncsVal
}

// glVertexSource is a triangle covering the area.
const glVertexSource = `
void main() {
	vec2 uv = vec2(float((gl_VertexID << 1) & 2), float(gl_VertexID & 2));
	gl_Position = vec4(uv * 2.0 - 1.0, 0.0, 1.0);
}
`

// glMainSource is the fragment stage around the program's function: the
// position counts down from the top, as the program's does.
const glMainSource = `
uniform float nsgoHeight;
out vec4 nsgoColor;

void main() {
	vec2 p = vec2(gl_FragCoord.x, nsgoHeight - gl_FragCoord.y);
	nsgoColor = nsgoShader(vec4(p, gl_FragCoord.z, 1.0), p / U1);
}
`

// setShader gives v what it draws, making its area the first time, and
// binds its animated lanes.
func (w *window) setShader(v *view, sh *driver.Shader) {
	if v.shader == nil {
		if !loadGL() {
			return
		}
		g := &glShaderView{area: ffi.GtkGlAreaNew()}
		v.shader = g
		w.keyframeChanged(v)
		if ffi.Sym.GtkGlAreaSetAllowedApis != 0 {
			const both = 1 | 2 // GDK_GL_API_GL | GDK_GL_API_GLES
			ffi.GtkGlAreaSetAllowedApis(g.area, both)
		}
		// Presses and hovers go to the view, not the area.
		w.host(v, &g.hosted, g.area, false)
		w.connect(v, g.area, "render", cbShaderRender)
		w.connect(v, g.area, "unrealize", cbShaderUnrealize)
	}
	v.shader.shader = sh
	w.animator.BindShader(v.id, sh.Nodes)
	ffi.GtkGlAreaQueueRender(v.shader.area)
}

// changedShaders draws again the shader views whose animated lanes
// changed.
func (w *window) changedShaders() {
	w.animator.ChangedShaders(func(id driver.NodeID) {
		if v := w.view(id); v != nil && v.fx != nil && v.fx.gl != nil {
			ffi.GtkGlAreaQueueRender(v.fx.gl.area)
		} else if v != nil && v.shader != nil {
			ffi.GtkGlAreaQueueRender(v.shader.area)
		}
	})
}

func shaderRenderCallback(area, context, data uintptr) uintptr {
	w, v := nativeOf(data, area)
	if v == nil {
		return 0
	}
	switch {
	case v.fx != nil && v.fx.gl != nil && v.fx.gl.area == area:
		w.drawGL(v.fx.gl, v.id, context)
	case v.shader != nil:
		w.drawShader(v, context)
	default:
		return 0
	}
	return 1
}

// shaderUnrealizeCallback deletes the area's GL objects with its context.
func shaderUnrealizeCallback(area, data uintptr) {
	_, v := nativeOf(data, area)
	if v == nil {
		return
	}
	ffi.GtkGlAreaMakeCurrent(area)
	if v.fx != nil && v.fx.gl != nil && v.fx.gl.area == area {
		v.fx.gl.deleteGL()
	} else if v.shader != nil {
		v.shader.deleteGL()
	}
}

func (g *glShaderView) deleteGL() {
	if ffi.GtkGlAreaGetError(g.area) != 0 {
		return
	}
	if g.prog != 0 {
		ffi.GLDeleteProgram(g.prog)
	}
	if g.ubo != 0 {
		ffi.GLDeleteBuffers(1, &g.ubo)
	}
	if g.vao != 0 {
		ffi.GLDeleteVertexArrays(1, &g.vao)
	}
	g.textures.clear()
	g.small.delete()
	for _, pic := range g.pictures {
		if pic != nil && pic.tex != 0 {
			ffi.GLDeleteTextures(1, &pic.tex)
			pic.tex = 0
		}
	}
	for i := range g.pixels {
		if g.pixels[i].id != 0 {
			ffi.GLDeleteTextures(1, &g.pixels[i].id)
		}
		g.pixels[i] = pixelTexture{}
	}
	g.prog, g.ubo, g.vao, g.program = 0, 0, 0, nil
}

// drawShader draws v's program in its area's context, made current.
func (w *window) drawShader(v *view, context uintptr) { w.drawGL(v.shader, v.id, context) }

// drawGL draws g's program in its area's context, made current, with
// view id's animated lanes.
func (w *window) drawGL(g *glShaderView, id driver.NodeID, context uintptr) {
	if g.shader == nil || ffi.GtkGlAreaGetError(g.area) != 0 {
		return
	}
	g.es = ffi.GdkGlContextGetUseEs(context) != 0
	if g.program != g.shader.Program && !g.link(g.shader.Program) || g.failed {
		ffi.GLClearColor(0, 0, 0, 0)
		ffi.GLClear(glColorBuffer)
		return
	}
	full := float64(max(ffi.GtkWidgetGetScaleFactor(g.area), 1))
	width, height := float64(gtkWidgetGetWidth(g.area)), float64(gtkWidgetGetHeight(g.area))
	areaW, areaH := int32(width*full), int32(height*full)
	// A RenderScale draws fewer pixels into a framebuffer of its own,
	// which a linear blit stretches over the area's.
	scale := g.shader.Ratio(full)
	var area int32
	if scale != full && loadGPUFuncs() {
		ffi.GLGetIntegerv(glDrawFramebufferBinding, &area)
		if !g.small.bind(max(int32(math.Ceil(width*scale)), 1), max(int32(math.Ceil(height*scale)), 1)) {
			ffi.GLBindFramebuffer(glFramebuffer, uint32(area))
			scale = full
		}
	} else {
		scale = full
	}
	pw, ph := areaW, areaH
	if scale != full {
		pw, ph = g.small.w, g.small.h
	}
	bridge := 3 + 2*g.count
	g.lanes = append(g.lanes[:0], make([]float64, bridge+len(g.shader.Lanes))...)
	copy(g.lanes[bridge:], g.shader.Lanes)
	w.animator.ShaderLanes(id, g.lanes[bridge:])
	g.lanes[0], g.lanes[1], g.lanes[2] = width, height, scale
	g.bound = g.bound[:0]
	for i := range g.count {
		ffi.GLActiveTexture(glTexture0 + uint32(i))
		var t glTexture
		if slot := g.shader.PictureSlot(i); slot >= 0 {
			if pic := g.pictures[slot]; pic != nil {
				t = pic.texture()
			}
		} else if i < len(g.shader.Images) && !g.shader.Images[i].Empty() {
			if g.shader.Images[i].Pixels != nil {
				t = g.pixelTexture(i, g.shader.Images[i].Pixels)
			} else {
				t = w.shaderTexture(g, w.view(id), g.shader.Images[i])
			}
		}
		if p := &g.pixels[i]; p.id != 0 && p.id != t.id {
			// The image is no longer pixels.
			ffi.GLDeleteTextures(1, &p.id)
			*p = pixelTexture{}
		}
		ffi.GLBindTexture(glTexture2D, t.id)
		g.lanes[3+2*i], g.lanes[4+2*i] = t.w, t.h
	}
	// A program reading fewer images leaves the others' textures unused.
	for i := g.count; i < len(g.pixels); i++ {
		if p := &g.pixels[i]; p.id != 0 {
			ffi.GLDeleteTextures(1, &p.id)
			*p = pixelTexture{}
		}
	}
	// So do images the view no longer reads, such as an offscreen canvas's earlier versions.
	for key, e := range g.textures.entries {
		if !slices.Contains(g.bound, key) {
			g.textures.release(e.value)
			delete(g.textures.entries, key)
		}
	}
	clear(g.buf)
	shaderir.PutLanes(g.buf, g.offsets, g.types, g.lanes, 4)

	ffi.GLViewport(0, 0, pw, ph)
	ffi.GLUseProgram(g.prog)
	ffi.GLUniform1f(g.height, float32(ph))
	ffi.GLBindBuffer(glUniformBuffer, g.ubo)
	if len(g.buf) > 0 {
		ffi.GLBufferSubData(glUniformBuffer, 0, len(g.buf), unsafe.Pointer(&g.buf[0]))
	}
	ffi.GLBindBufferBase(glUniformBuffer, 0, g.ubo)
	ffi.GLClearColor(0, 0, 0, 0)
	ffi.GLClear(glColorBuffer)
	ffi.GLBindVertexArray(g.vao)
	ffi.GLDrawArrays(glTriangles, 0, 3)
	if scale != full {
		ffi.GLBindFramebuffer(glReadFramebuffer, g.small.fbo)
		ffi.GLBindFramebuffer(glDrawFramebuffer, uint32(area))
		ffi.GLBlitFramebuffer(0, 0, pw, ph, 0, 0, areaW, areaH, glColorBuffer, glLinear)
		ffi.GLBindFramebuffer(glFramebuffer, uint32(area))
	}
	g.textures.endPass(w.isCanvasImageKept)
}

func (g *glShaderView) initTextures(w *window) {
	if g.textures.release == nil {
		g.textures.release = func(t glTexture) {
			if t.id != 0 {
				id := t.id
				ffi.GLDeleteTextures(1, &id)
			}
		}
	}
	if !g.textures.limitSet {
		g.textures.limit = w.canvasImageBytesLimit()
		g.textures.limitSet = true
	}
}

// trimTextures updates the GL texture cache limit or trims newly unpinned textures with the area's GL context made current.
func (g *glShaderView) trimTextures(w *window, setLimit bool, maxBytes int64) {
	if g.prog == 0 || g.area == 0 || ffi.GtkGlAreaGetError(g.area) != 0 {
		if setLimit {
			if maxBytes < 0 {
				maxBytes = 0
			}
			g.textures.limit = maxBytes
			g.textures.limitSet = true
		}
		return
	}
	g.initTextures(w)
	ffi.GtkGlAreaMakeCurrent(g.area)
	if setLimit {
		g.textures.setLimit(maxBytes, w.isCanvasImageKept)
	} else {
		g.textures.trim(w.isCanvasImageKept)
	}
}

func (g *glShaderView) trimAllUnkeptTextures(w *window) {
	if g.prog == 0 || g.area == 0 || ffi.GtkGlAreaGetError(g.area) != 0 {
		return
	}
	g.initTextures(w)
	ffi.GtkGlAreaMakeCurrent(g.area)
	g.textures.trimAllUnkept(w.isCanvasImageKept)
}

// shaderTexture returns image src's texture in g's context, loading the
// image the first time; a zero texture, which reads transparent, until
// it loads and the area draws again.
func (w *window) shaderTexture(g *glShaderView, v *view, src driver.ImageSource) glTexture {
	g.initTextures(w)
	key := src.Key()
	g.bound = append(g.bound, key)
	if t, ok := g.textures.get(key); ok {
		return t
	}
	s := w.canvasImage(src, v)
	if s == nil || s.pic == nil {
		return glTexture{}
	}
	pic := s.pic
	rgba := pic.rgbaPix()
	t := glTexture{w: float64(pic.width), h: float64(pic.height)}
	ffi.GLGenTextures(1, &t.id)
	ffi.GLBindTexture(glTexture2D, t.id)
	ffi.GLTexImage2D(glTexture2D, 0, glRGBA, int32(pic.width), int32(pic.height), 0, glRGBA, glUnsignedByte,
		unsafe.Pointer(&rgba[0]))
	ffi.GLTexParameteri(glTexture2D, glMinFilter, glNearest)
	ffi.GLTexParameteri(glTexture2D, glMagFilter, glNearest)
	ffi.GLTexParameteri(glTexture2D, glWrapS, glClampToEdge)
	ffi.GLTexParameteri(glTexture2D, glWrapT, glClampToEdge)
	bytes := int64(pic.width) * int64(pic.height) * 4
	g.textures.put(key, t, bytes, w.isCanvasImageKept)
	return t
}

// pixelTexture returns the texture of image i, the core's copy px of the app's pixels (premultiplied RGBA, top row first, as shaders read them): uploaded into the texture the image had when its size is the same, and not at all when it holds px already.
func (g *glShaderView) pixelTexture(i int, px *image.RGBA) glTexture {
	p := &g.pixels[i]
	if p.from == px {
		return p.glTexture
	}
	w, h := px.Rect.Dx(), px.Rect.Dy()
	if p.id != 0 && (p.w != float64(w) || p.h != float64(h)) {
		ffi.GLDeleteTextures(1, &p.id)
		p.id = 0
	}
	if p.id == 0 {
		ffi.GLGenTextures(1, &p.id)
		ffi.GLBindTexture(glTexture2D, p.id)
		ffi.GLTexImage2D(glTexture2D, 0, glRGBA, int32(w), int32(h), 0, glRGBA, glUnsignedByte, unsafe.Pointer(&px.Pix[0]))
		ffi.GLTexParameteri(glTexture2D, glMinFilter, glNearest)
		ffi.GLTexParameteri(glTexture2D, glMagFilter, glNearest)
		ffi.GLTexParameteri(glTexture2D, glWrapS, glClampToEdge)
		ffi.GLTexParameteri(glTexture2D, glWrapT, glClampToEdge)
	} else {
		ffi.GLBindTexture(glTexture2D, p.id)
		ffi.GLTexSubImage2D(glTexture2D, 0, 0, 0, int32(w), int32(h), glRGBA, glUnsignedByte, unsafe.Pointer(&px.Pix[0]))
	}
	p.w, p.h, p.from = float64(w), float64(h), px
	return p.glTexture
}

// link translates p for the area's GL and links it, reporting whether it
// can draw.
func (g *glShaderView) link(p *driver.ShaderProgram) bool {
	g.deleteGL()
	g.program, g.failed = p, true
	ir := p.IR
	head := "#version 330 core\n"
	if g.es {
		head = "#version 300 es\nprecision highp float;\nprecision highp int;\n"
	}
	src := head + "\n" + glsl.Fragment(ir, "nsgoShader", glsl.Options{FlipY: "true", Block: "NsgoUniforms"}) +
		glMainSource
	compile := func(kind uint32, src string) uint32 {
		sh := ffi.GLCreateShader(kind)
		cs := cstr(src)
		ffi.GLShaderSource(sh, 1, &cs, nil)
		ffi.GLCompileShader(sh)
		var ok int32
		ffi.GLGetShaderiv(sh, glCompileStatus, &ok)
		if ok == 0 {
			buf := make([]byte, 4096)
			var n int32
			ffi.GLGetShaderInfoLog(sh, int32(len(buf)), &n, &buf[0])
			logging.Errorf("nsgo: shader: GL: %s", buf[:max(n, 0)])
			ffi.GLDeleteShader(sh)
			return 0
		}
		return sh
	}
	vs, fs := compile(glVertexShader, head+glVertexSource), compile(glFragmentShader, src)
	if vs == 0 || fs == 0 {
		return false
	}
	prog := ffi.GLCreateProgram()
	ffi.GLAttachShader(prog, vs)
	ffi.GLAttachShader(prog, fs)
	ffi.GLLinkProgram(prog)
	ffi.GLDeleteShader(vs)
	ffi.GLDeleteShader(fs)
	var ok int32
	ffi.GLGetProgramiv(prog, glLinkStatus, &ok)
	if ok == 0 {
		buf := make([]byte, 4096)
		var n int32
		ffi.GLGetProgramInfoLog(prog, int32(len(buf)), &n, &buf[0])
		logging.Errorf("nsgo: shader: GL: %s", buf[:max(n, 0)])
		ffi.GLDeleteProgram(prog)
		return false
	}
	g.prog = prog
	g.height = ffi.GLGetUniformLocation(prog, cstr("nsgoHeight"))
	g.offsets, g.size = glsl.UniformLanes(ir)
	g.types = ir.LaneTypes()
	g.count = ir.TextureCount
	g.buf = make([]byte, g.size)
	ffi.GLUseProgram(prog)
	for i := range g.count {
		ffi.GLUniform1i(ffi.GLGetUniformLocation(prog, cstr("T"+strconv.Itoa(i))), int32(i))
	}
	if idx := ffi.GLGetUniformBlockIndex(prog, cstr("NsgoUniforms")); idx != glInvalidIndex {
		ffi.GLUniformBlockBinding(prog, idx, 0)
	}
	ffi.GLGenBuffers(1, &g.ubo)
	ffi.GLBindBuffer(glUniformBuffer, g.ubo)
	ffi.GLBufferData(glUniformBuffer, max(g.size, 16), nil, glDynamicDraw)
	ffi.GLGenVertexArrays(1, &g.vao)
	g.failed = false
	return true
}

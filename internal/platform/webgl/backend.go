//go:build js && wasm

package webgl

import (
	"encoding/binary"
	"fmt"
	"math"
	"syscall/js"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir/glsl"
)

type gl2Buffer struct {
	glBuf  js.Value
	target uint32
	size   uint64
	desc   driver.GPUBufferDesc
	shadow []byte // CPU mirror kept for UsageIndirect buffers so WebGL 2 can emulate DrawIndirect/DrawIndexedIndirect
}

type gl2Texture struct {
	glTex  js.Value
	glRB   js.Value
	isRB   bool
	target uint32
	info   glTextureFormatInfo
	desc   driver.GPUTextureDesc
}

// gl2SurfaceColor is an internal top-row-first color target standing in for a
// canvas surface color attachment while a pass also binds offscreen attachments.
// Single-sampled passes use a 2D texture so antialiased canvases can sample it
// directly when flipping rows back to the surface; multisampled passes use a
// renderbuffer matching the pass's offscreen sample count.
type gl2SurfaceColor struct {
	obj     js.Value
	isRB    bool
	width   int
	height  int
	samples int
}

type gl2Sampler struct {
	glSampler    js.Value
	glSamplerMip js.Value
	desc         driver.GPUSamplerDesc
}

type gl2BindGroup struct {
	layoutID driver.GPUID
	entries  map[uint32]driver.GPUBindGroupEntry
}

// gl2UniformBlockSlot and gl2SamplerPair mirror the GLSL writer's types
// without naming its package, so an app that draws no GPU view links none of
// the writer.
type gl2UniformBlockSlot struct {
	Group     uint32
	Binding   uint32
	BlockName string
	Slot      uint32
}

type gl2SamplerPair struct {
	Name           string
	Unit           uint32
	TextureGroup   uint32
	TextureBinding uint32
	SamplerGroup   uint32
	SamplerBinding uint32
}

type gl2Pipeline struct {
	prog          js.Value
	vao           js.Value
	rowsLoc       js.Value // glsl.RowsUniform's location, null in a program without one
	desc          driver.GPUPipelineDesc
	uniformBlocks []gl2UniformBlockSlot
	samplerPairs  []gl2SamplerPair
}

// gl2Blocks copies the writer's block slots into gl2UniformBlockSlot.
func gl2Blocks(blocks []glsl.UniformBlockSlot) []gl2UniformBlockSlot {
	out := make([]gl2UniformBlockSlot, len(blocks))
	for i, b := range blocks {
		out[i] = gl2UniformBlockSlot{b.Group, b.Binding, b.BlockName, b.Slot}
	}
	return out
}

// gl2Pairs copies the writer's sampler pairs into gl2SamplerPair.
func gl2Pairs(pairs []glsl.SamplerPair) []gl2SamplerPair {
	out := make([]gl2SamplerPair, len(pairs))
	for i, sp := range pairs {
		out[i] = gl2SamplerPair{sp.Name, sp.Unit, sp.TextureGroup, sp.TextureBinding, sp.SamplerGroup, sp.SamplerBinding}
	}
	return out
}

type gl2BoundGroup struct {
	id             driver.GPUID
	dynamicOffsets []uint32
}

type gl2BoundVB struct {
	id     driver.GPUID
	offset uint64
}

type gl2BoundIB struct {
	id     driver.GPUID
	format driver.GPUIndexFormat
	offset uint64
}

const gl2MaxPendingTimingFrames = 16

type gl2TimingPass struct {
	label     string
	passIndex int
	queryID   driver.GPUID
	query     js.Value
}

type gl2TimingFrame struct {
	generation uint32
	passes     []gl2TimingPass
}

// Backend runs a KindGPU view's frames on a WebGL 2 context. It draws a frame's swapchain passes into Options.Target, the context's own drawing buffer when that is null, and reports to the view through the controller and emit.
type Backend struct {
	ctrl *Controller
	emit func(*driver.GPUEvent)
	gl   js.Value
	// target is the framebuffer swapchain passes draw into, null for the drawing buffer; shared is set when the context is not the backend's alone.
	target js.Value
	shared bool

	// drawBases adds what vertex_index and instance_index need to each frame.
	drawBases driver.GPUDrawBases

	width, height      int
	hasDepth           bool
	hasStencil         bool
	anisoExt           js.Value
	drawBuffersIndexed js.Value // OES_draw_buffers_indexed, null when missing
	colorBufferFloat   bool     // EXT_color_buffer_float
	floatLinear        bool     // OES_texture_float_linear
	floatBlend         bool     // EXT_float_blend
	maxAniso           float64
	compETC            bool
	compASTC           bool
	compS3TC           bool
	compS3TCSRGB       bool
	compBPTC           bool
	timerExt           js.Value
	hasTimerQueries    bool
	timeElapsedEnum    int
	gpuDisjointEnum    int
	pendingTimings     []gl2TimingFrame
	timingPollTimer    js.Value
	timingPollFunc     js.Func
	hasTimingPollFn    bool

	passFBO           js.Value
	passFBOColorCount int
	readFBO           js.Value
	drawFBO           js.Value
	surfaceColors     []gl2SurfaceColor
	surfaceBlitTex    js.Value
	surfaceBlitW      int
	surfaceBlitH      int
	surfaceBlitProg   js.Value
	surfaceBlitVAO    js.Value

	buffers      map[driver.GPUID]*gl2Buffer
	textures     map[driver.GPUID]*gl2Texture
	samplers     map[driver.GPUID]*gl2Sampler
	layouts      map[driver.GPUID]*driver.GPUBindGroupLayoutDesc
	bindGroups   map[driver.GPUID]*gl2BindGroup
	pipelines    map[driver.GPUID]*gl2Pipeline
	pendingFuncs map[*js.Func]struct{}
	resolveAsset func(string) string

	destroyed bool
}

// Options are how a Backend uses its context.
type Options struct {
	// Target is the framebuffer swapchain passes draw into and the surface is read back from; the zero Value or null draws into the context's drawing buffer. Its depth and stencil buffers are the caller's to attach, as the view's configuration asks.
	Target js.Value
	// Shared says other code draws with the context too, as a mini game's screen: Destroy then leaves the context alive.
	Shared bool
	// ResolveAssetURL turns an "asset:" path (after the scheme) into the URL fetch reads.
	ResolveAssetURL func(path string) string
}

// ContextAttributes are the attributes a view configured with cfg asks getContext("webgl2") for.
func ContextAttributes(cfg driver.GPUViewConfig) map[string]any {
	return map[string]any{
		"alpha":                 true,
		"premultipliedAlpha":    true,
		"depth":                 cfg.DepthFormat.IsDepth(),
		"stencil":               cfg.DepthFormat == driver.GPUFormatDepth24PlusStencil8,
		"antialias":             cfg.SampleCount > 1,
		"preserveDrawingBuffer": true,
	}
}

// New returns a backend over gl for the view ctrl controls, which emit reports to; MarkReady makes the view ready on it.
func New(gl js.Value, ctrl *Controller, emit func(*driver.GPUEvent), opts Options) *Backend {
	target := opts.Target
	if target.IsUndefined() {
		target = js.Null()
	}
	b := &Backend{
		ctrl:         ctrl,
		emit:         emit,
		gl:           gl,
		target:       target,
		shared:       opts.Shared,
		drawBases:    driver.GPUDrawBases{ES: true, DecodesIndirect: true},
		width:        max(ctrl.Width, 1),
		height:       max(ctrl.Height, 1),
		hasDepth:     ctrl.Config.DepthFormat.IsDepth(),
		hasStencil:   ctrl.Config.DepthFormat == driver.GPUFormatDepth24PlusStencil8,
		buffers:      map[driver.GPUID]*gl2Buffer{},
		textures:     map[driver.GPUID]*gl2Texture{},
		samplers:     map[driver.GPUID]*gl2Sampler{},
		layouts:      map[driver.GPUID]*driver.GPUBindGroupLayoutDesc{},
		bindGroups:   map[driver.GPUID]*gl2BindGroup{},
		pipelines:    map[driver.GPUID]*gl2Pipeline{},
		pendingFuncs: map[*js.Func]struct{}{},
		resolveAsset: opts.ResolveAssetURL,
	}
	b.probeExtensions()
	return b
}

// MarkReady makes the view ready on the backend's context, returning the event that says so, nil once the view is destroyed.
func (b *Backend) MarkReady() *driver.GPUEvent {
	return b.ctrl.MarkReady(BackendWebGL2, driver.GPUFormatRGBA8Unorm, b.readLimits(), b.features(), b.readAdapterInfo())
}

// ContextLost forgets the objects of a lost context and returns the event that the view lost its device, nil when that was said already.
func (b *Backend) ContextLost() *driver.GPUEvent {
	if b.destroyed {
		return nil
	}
	b.cancelTimingPoll()
	b.pendingTimings = nil
	b.hasTimerQueries = false
	b.timerExt = js.Undefined()
	b.clearGLObjectMaps()
	return b.ctrl.MarkLost(driver.GPULostReset, "WebGL 2 context lost")
}

// ContextRestored makes the view ready again once the context is restored.
func (b *Backend) ContextRestored() *driver.GPUEvent {
	if b.destroyed {
		return nil
	}
	b.drawBases.Lost()
	b.probeExtensions()
	return b.MarkReady()
}

// Counts are how many of each object the backend holds in its context.
func (b *Backend) Counts() ResourceCounts {
	return ResourceCounts{Buffers: len(b.buffers), Textures: len(b.textures), Samplers: len(b.samplers),
		BindGroupLayouts: len(b.layouts), BindGroups: len(b.bindGroups), Pipelines: len(b.pipelines)}
}

// report emits ev, which is nil once the view is destroyed.
func (b *Backend) report(ev *driver.GPUEvent) {
	if ev != nil {
		b.emit(ev)
	}
}

func (b *Backend) probeExtensions() {
	// Enable floating-point color render targets (RGBA16Float) when supported.
	b.colorBufferFloat = b.gl.Call("getExtension", "EXT_color_buffer_float").Truthy()
	b.floatLinear = b.gl.Call("getExtension", "OES_texture_float_linear").Truthy()
	b.floatBlend = b.gl.Call("getExtension", "EXT_float_blend").Truthy()
	b.gl.Call("getExtension", "EXT_color_buffer_half_float")
	b.drawBuffersIndexed = b.gl.Call("getExtension", "OES_draw_buffers_indexed")
	b.anisoExt = b.gl.Call("getExtension", "EXT_texture_filter_anisotropic")
	if !b.anisoExt.Truthy() {
		b.anisoExt = b.gl.Call("getExtension", "WEBKIT_EXT_texture_filter_anisotropic")
	}
	if b.anisoExt.Truthy() {
		b.maxAniso = b.gl.Call("getParameter", b.anisoExt.Get("MAX_TEXTURE_MAX_ANISOTROPY_EXT")).Float()
	} else {
		b.maxAniso = 1
	}
	b.timerExt = b.gl.Call("getExtension", "EXT_disjoint_timer_query_webgl2")
	b.hasTimerQueries = false
	if b.timerExt.Truthy() &&
		b.gl.Get("createQuery").Type() == js.TypeFunction &&
		b.gl.Get("beginQuery").Type() == js.TypeFunction &&
		b.gl.Get("endQuery").Type() == js.TypeFunction &&
		b.gl.Get("getQueryParameter").Type() == js.TypeFunction &&
		b.gl.Get("deleteQuery").Type() == js.TypeFunction {
		b.timeElapsedEnum = int(glTimeElapsedEXT)
		if v := b.timerExt.Get("TIME_ELAPSED_EXT"); v.Type() == js.TypeNumber {
			b.timeElapsedEnum = v.Int()
		}
		b.gpuDisjointEnum = int(glGPUDisjointEXT)
		if v := b.timerExt.Get("GPU_DISJOINT_EXT"); v.Type() == js.TypeNumber {
			b.gpuDisjointEnum = v.Int()
		}
		b.hasTimerQueries = true
	}
	b.compETC = b.gl.Call("getExtension", "WEBGL_compressed_texture_etc").Truthy()
	b.compASTC = b.gl.Call("getExtension", "WEBGL_compressed_texture_astc").Truthy()
	b.compS3TC = b.gl.Call("getExtension", "WEBGL_compressed_texture_s3tc").Truthy()
	b.compS3TCSRGB = b.gl.Call("getExtension", "WEBGL_compressed_texture_s3tc_srgb").Truthy()
	b.compBPTC = b.gl.Call("getExtension", "EXT_texture_compression_bptc").Truthy()
}

func (b *Backend) readLimits() driver.GPULimits {
	var l driver.GPULimits
	if v := b.gl.Call("getParameter", int(glMaxTextureSize)); v.Type() == js.TypeNumber && v.Int() > 0 {
		l.MaxTextureDimension2D = uint32(v.Int())
	}
	if v := b.gl.Call("getParameter", int(glMax3DTextureSize)); v.Type() == js.TypeNumber && v.Int() > 0 {
		l.MaxTextureDimension3D = uint32(v.Int())
	} else {
		l.MaxTextureDimension3D = 256
	}
	if v := b.gl.Call("getParameter", int(glMaxUniformBlockSize)); v.Type() == js.TypeNumber && v.Float() > 0 {
		l.MaxUniformBufferSize = uint64(v.Float())
	}
	if v := b.gl.Call("getParameter", int(glMaxVertexAttribs)); v.Type() == js.TypeNumber && v.Int() > 0 {
		l.MaxVertexAttributes = uint32(v.Int())
	}
	if v := b.gl.Call("getParameter", int(glUniformBufOffsetAlign)); v.Type() == js.TypeNumber && v.Int() > 0 {
		l.MinUniformBufferAlignment = uint32(v.Int())
	}
	if b.drawBuffersIndexed.Truthy() {
		bufs := b.gl.Call("getParameter", int(glMaxDrawBuffers))
		atts := b.gl.Call("getParameter", int(glMaxColorAttachments))
		if bufs.Type() == js.TypeNumber && atts.Type() == js.TypeNumber {
			l.MaxColorAttachments = uint32(max(min(bufs.Int(), atts.Int(), 8), 1))
		}
	}
	return ClampLimits(l)
}

func (b *Backend) features() driver.GPUFeatures {
	bcAll := b.compS3TC && b.compS3TCSRGB && b.compBPTC
	f := driver.GPUFeatures{
		IndirectFirstInstance:  true, // its arguments are read on the CPU
		StorageBuffers:         false,
		Compute:                false,
		MSAA4x:                 true,
		Depth32Float:           true,
		Anisotropy:             b.anisoExt.Truthy(),
		TimestampQueries:       b.hasTimerQueries,
		Texture3D:              true,
		InstanceStepRate:       true,
		TextureCompressionBC:   bcAll,
		TextureCompressionETC2: b.compETC,
		TextureCompressionASTC: b.compASTC,
		FormatUsages:           b.formatUsages(),
	}
	// If only a subset of BC extensions is present (for instance S3TC without BPTC), enumerate the exact supported compressed formats.
	if !bcAll && (b.compS3TC || b.compS3TCSRGB || b.compBPTC) {
		var formats []driver.GPUTextureFormat
		if b.compS3TC {
			formats = append(formats, driver.GPUFormatBC1RGBAUnorm, driver.GPUFormatBC3RGBAUnorm)
		}
		if b.compS3TCSRGB {
			formats = append(formats, driver.GPUFormatBC1RGBAUnormSRGB, driver.GPUFormatBC3RGBAUnormSRGB)
		}
		if b.compBPTC {
			formats = append(formats, driver.GPUFormatBC6HRGBUfloat, driver.GPUFormatBC6HRGBFloat, driver.GPUFormatBC7RGBAUnorm, driver.GPUFormatBC7RGBAUnormSRGB)
		}
		if b.compETC {
			formats = append(formats,
				driver.GPUFormatETC2RGB8Unorm, driver.GPUFormatETC2RGB8UnormSRGB,
				driver.GPUFormatETC2RGBA8Unorm, driver.GPUFormatETC2RGBA8UnormSRGB,
			)
		}
		if b.compASTC {
			formats = append(formats, driver.GPUFormatASTC4x4Unorm, driver.GPUFormatASTC4x4UnormSRGB)
		}
		f.CompressedFormats = formats
	}
	return f
}

// formatUsages is what the context does with the extended formats. BGRA8UnormSRGB is left out, because WebGL 2 uploads no BGRA pixels, and so are 4x attachments, which a context may refuse for float formats.
func (b *Backend) formatUsages() map[driver.GPUTextureFormat]driver.GPUFormatUsage {
	float32 := driver.GPUFormatSampled
	rg11b10 := driver.GPUFormatSampled | driver.GPUFormatFilterable
	if b.floatLinear {
		float32 |= driver.GPUFormatFilterable
	}
	if b.colorBufferFloat {
		rg11b10 |= driver.GPUFormatRenderable | driver.GPUFormatBlendable
		float32 |= driver.GPUFormatRenderable
		if b.floatBlend {
			float32 |= driver.GPUFormatBlendable
		}
	}
	return map[driver.GPUTextureFormat]driver.GPUFormatUsage{
		driver.GPUFormatRG11B10Float: rg11b10,
		driver.GPUFormatR32Float:     float32,
		driver.GPUFormatRGBA32Float:  float32,
	}
}

// glPixels copies data into the kind of typed array WebGL takes for pixels of type typ.
func glPixels(data []byte, typ uint32) js.Value {
	name, size := "Uint8Array", 1
	switch typ {
	case glHalfFloat:
		name, size = "Uint16Array", 2
	case glFloat:
		name, size = "Float32Array", 4
	case glUnsignedInt, glUnsignedInt248, glUnsignedInt10F11F11F:
		name, size = "Uint32Array", 4
	}
	data = data[:len(data)/size*size]
	bytes := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(bytes, data)
	if size == 1 {
		return bytes
	}
	return js.Global().Get(name).New(bytes.Get("buffer"))
}

func (b *Backend) readAdapterInfo() driver.GPUAdapterInfo {
	const (
		glVendor   = 0x1F00
		glRenderer = 0x1F01
	)
	var info driver.GPUAdapterInfo
	strParam := func(param int) string {
		v := b.gl.Call("getParameter", param)
		if v.Type() == js.TypeString {
			return v.String()
		}
		return ""
	}
	if ext := b.gl.Call("getExtension", "WEBGL_debug_renderer_info"); ext.Truthy() {
		if p := ext.Get("UNMASKED_VENDOR_WEBGL"); p.Type() == js.TypeNumber {
			info.Vendor = strParam(p.Int())
		}
		if p := ext.Get("UNMASKED_RENDERER_WEBGL"); p.Type() == js.TypeNumber {
			info.Description = strParam(p.Int())
		}
	}
	if info.Vendor == "" {
		info.Vendor = strParam(glVendor)
	}
	if info.Description == "" {
		info.Description = strParam(glRenderer)
	}
	return info
}

// Resize sizes the swapchain the backend draws, in pixels.
func (b *Backend) Resize(width, height int) {
	if b.destroyed {
		return
	}
	b.width = max(width, 1)
	b.height = max(height, 1)
}

// PrepareCapture has nothing to do: the drawing buffer is preserved.
func (b *Backend) PrepareCapture() {}

func (b *Backend) ensurePassFBO() js.Value {
	if !b.passFBO.Truthy() {
		b.passFBO = b.gl.Call("createFramebuffer")
	}
	return b.passFBO
}

func (b *Backend) ensureReadFBO() js.Value {
	if !b.readFBO.Truthy() {
		b.readFBO = b.gl.Call("createFramebuffer")
	}
	return b.readFBO
}

func (b *Backend) ensureDrawFBO() js.Value {
	if !b.drawFBO.Truthy() {
		b.drawFBO = b.gl.Call("createFramebuffer")
	}
	return b.drawFBO
}

// ensureSurfaceColor returns the reusable top-row-first color target for color
// attachment index, resizing or recreating it when size or sample count changes.
func (b *Backend) ensureSurfaceColor(index, width, height, samples int) gl2SurfaceColor {
	if samples < 1 {
		samples = 1
	}
	isRB := samples > 1
	for len(b.surfaceColors) <= index {
		b.surfaceColors = append(b.surfaceColors, gl2SurfaceColor{})
	}
	sc := &b.surfaceColors[index]
	if sc.obj.Truthy() && sc.isRB == isRB && sc.width == width && sc.height == height && sc.samples == samples {
		return *sc
	}
	if sc.obj.Truthy() {
		if sc.isRB {
			b.gl.Call("deleteRenderbuffer", sc.obj)
		} else {
			b.gl.Call("deleteTexture", sc.obj)
		}
		*sc = gl2SurfaceColor{}
	}
	if isRB {
		rb := b.gl.Call("createRenderbuffer")
		b.gl.Call("bindRenderbuffer", int(glRenderbuffer), rb)
		b.gl.Call("renderbufferStorageMultisample", int(glRenderbuffer), samples, int(glRGBA8), width, height)
		b.gl.Call("bindRenderbuffer", int(glRenderbuffer), js.Null())
		*sc = gl2SurfaceColor{obj: rb, isRB: true, width: width, height: height, samples: samples}
		return *sc
	}
	tex := b.gl.Call("createTexture")
	b.gl.Call("bindTexture", int(glTexture2D), tex)
	b.gl.Call("texStorage2D", int(glTexture2D), 1, int(glRGBA8), width, height)
	b.gl.Call("texParameteri", int(glTexture2D), int(glTextureMinFilter), int(glNearest))
	b.gl.Call("texParameteri", int(glTexture2D), int(glTextureMagFilter), int(glNearest))
	b.gl.Call("texParameteri", int(glTexture2D), int(glTextureWrapS), int(glClampToEdge))
	b.gl.Call("texParameteri", int(glTexture2D), int(glTextureWrapT), int(glClampToEdge))
	b.gl.Call("bindTexture", int(glTexture2D), js.Null())
	*sc = gl2SurfaceColor{obj: tex, isRB: false, width: width, height: height, samples: 1}
	return *sc
}

func (b *Backend) ensureSurfaceBlitTex(width, height int) js.Value {
	if b.surfaceBlitTex.Truthy() && b.surfaceBlitW == width && b.surfaceBlitH == height {
		return b.surfaceBlitTex
	}
	if b.surfaceBlitTex.Truthy() {
		b.gl.Call("deleteTexture", b.surfaceBlitTex)
		b.surfaceBlitTex = js.Undefined()
	}
	tex := b.gl.Call("createTexture")
	b.gl.Call("bindTexture", int(glTexture2D), tex)
	b.gl.Call("texStorage2D", int(glTexture2D), 1, int(glRGBA8), width, height)
	b.gl.Call("texParameteri", int(glTexture2D), int(glTextureMinFilter), int(glNearest))
	b.gl.Call("texParameteri", int(glTexture2D), int(glTextureMagFilter), int(glNearest))
	b.gl.Call("texParameteri", int(glTexture2D), int(glTextureWrapS), int(glClampToEdge))
	b.gl.Call("texParameteri", int(glTexture2D), int(glTextureWrapT), int(glClampToEdge))
	b.gl.Call("bindTexture", int(glTexture2D), js.Null())
	b.surfaceBlitTex = tex
	b.surfaceBlitW = width
	b.surfaceBlitH = height
	return tex
}

const (
	webgl2SurfaceFlipVS = "#version 300 es\nprecision highp float;\nout vec2 v_uv;\nvoid main() {\n\tvec2 c = vec2(float((gl_VertexID << 1) & 2), float(gl_VertexID & 2));\n\tv_uv = vec2(c.x, 1.0 - c.y);\n\tgl_Position = vec4(c * 2.0 - 1.0, 0.0, 1.0);\n}\n"
	webgl2SurfaceFlipFS = "#version 300 es\nprecision highp float;\nuniform sampler2D u_tex;\nin vec2 v_uv;\nout vec4 o_color;\nvoid main() {\n\to_color = texture(u_tex, v_uv);\n}\n"
)

func (b *Backend) ensureSurfaceBlitProg() (js.Value, js.Value, bool) {
	if b.surfaceBlitProg.Truthy() && b.surfaceBlitVAO.Truthy() {
		return b.surfaceBlitProg, b.surfaceBlitVAO, true
	}
	vs, err := b.compileShader(glVertexShader, webgl2SurfaceFlipVS)
	if err != nil {
		b.report(b.ctrl.MakeError(driver.GPUErrorShaderCompile, err.Error()))
		return js.Null(), js.Null(), false
	}
	fs, err := b.compileShader(glFragmentShader, webgl2SurfaceFlipFS)
	if err != nil {
		b.gl.Call("deleteShader", vs)
		b.report(b.ctrl.MakeError(driver.GPUErrorShaderCompile, err.Error()))
		return js.Null(), js.Null(), false
	}
	prog := b.gl.Call("createProgram")
	b.gl.Call("attachShader", prog, vs)
	b.gl.Call("attachShader", prog, fs)
	b.gl.Call("linkProgram", prog)
	b.gl.Call("deleteShader", vs)
	b.gl.Call("deleteShader", fs)
	if !b.gl.Call("getProgramParameter", prog, int(glLinkStatus)).Truthy() {
		info := b.gl.Call("getProgramInfoLog", prog).String()
		b.gl.Call("deleteProgram", prog)
		b.report(b.ctrl.MakeError(driver.GPUErrorShaderCompile, "webgl2 surface blit link: "+info))
		return js.Null(), js.Null(), false
	}
	b.gl.Call("useProgram", prog)
	if loc := b.gl.Call("getUniformLocation", prog, "u_tex"); loc.Truthy() {
		b.gl.Call("uniform1i", loc, 0)
	}
	b.gl.Call("useProgram", js.Null())
	vao := b.gl.Call("createVertexArray")
	b.surfaceBlitProg = prog
	b.surfaceBlitVAO = vao
	return prog, vao, true
}

func (b *Backend) isTargetMultisampled() bool {
	gl := b.gl
	gl.Call("bindFramebuffer", int(glFramebuffer), b.target)
	if v := gl.Call("getParameter", int(glSampleBuffers)); v.Type() == js.TypeNumber && v.Int() > 0 {
		return true
	}
	if v := gl.Call("getParameter", int(glSamples)); v.Type() == js.TypeNumber && v.Int() > 1 {
		return true
	}
	if (b.target.IsNull() || b.target.IsUndefined()) && gl.Get("getContextAttributes").Type() == js.TypeFunction {
		if attrs := gl.Call("getContextAttributes"); attrs.Truthy() && attrs.Get("antialias").Truthy() {
			return true
		}
	}
	return false
}

func (b *Backend) drawSurfaceFlipBlit(dstFBO, tex js.Value, dstW, dstH int) {
	prog, vao, ok := b.ensureSurfaceBlitProg()
	if !ok {
		return
	}
	gl := b.gl
	gl.Call("bindFramebuffer", int(glFramebuffer), dstFBO)
	gl.Call("disable", int(glScissorTest))
	gl.Call("disable", int(glDepthTest))
	gl.Call("disable", int(glCullFaceEnable))
	gl.Call("disable", int(glBlendEnable))
	gl.Call("disable", int(glPolygonOffsetFill))
	gl.Call("depthMask", false)
	gl.Call("colorMask", true, true, true, true)
	gl.Call("viewport", 0, 0, dstW, dstH)
	gl.Call("useProgram", prog)
	gl.Call("bindVertexArray", vao)
	gl.Call("activeTexture", int(glTexture0))
	gl.Call("bindSampler", 0, js.Null())
	gl.Call("bindTexture", int(glTexture2D), tex)
	gl.Call("drawArrays", int(glTriangles), 0, 3)
	gl.Call("bindTexture", int(glTexture2D), js.Null())
	gl.Call("bindVertexArray", js.Null())
	gl.Call("useProgram", js.Null())
}

func gl2SingleAttachmentDrawBuffers(index int) []any {
	bufs := make([]any, index+1)
	for i := range index {
		bufs[i] = int(glNone)
	}
	bufs[index] = int(glColorAttachment0 + uint32(index))
	return bufs
}

func (b *Backend) copyTargetToBlitTex() js.Value {
	gl := b.gl
	blitTex := b.ensureSurfaceBlitTex(b.width, b.height)
	gl.Call("disable", int(glScissorTest))
	if b.target.IsNull() || b.target.IsUndefined() {
		gl.Call("bindFramebuffer", int(glReadFramebuffer), js.Null())
		gl.Call("activeTexture", int(glTexture0))
		gl.Call("bindTexture", int(glTexture2D), blitTex)
		gl.Call("copyTexSubImage2D", int(glTexture2D), 0, 0, 0, 0, 0, b.width, b.height)
		gl.Call("bindTexture", int(glTexture2D), js.Null())
		return blitTex
	}
	dfbo := b.ensureDrawFBO()
	gl.Call("bindFramebuffer", int(glReadFramebuffer), b.target)
	gl.Call("readBuffer", int(glColorAttachment0))
	gl.Call("bindFramebuffer", int(glDrawFramebuffer), dfbo)
	gl.Call("framebufferTexture2D", int(glDrawFramebuffer), int(glColorAttachment0), int(glTexture2D), blitTex, 0)
	gl.Call("drawBuffers", []any{int(glColorAttachment0)})
	gl.Call("blitFramebuffer", 0, 0, b.width, b.height, 0, 0, b.width, b.height, int(glColorBufferBit), int(glNearest))
	return blitTex
}

func (b *Backend) loadSurfaceColor(index int, passFBO js.Value, surfaceMSAA bool, targetW, targetH int) {
	gl := b.gl
	sc := b.surfaceColors[index]
	if !surfaceMSAA && !sc.isRB {
		gl.Call("disable", int(glScissorTest))
		gl.Call("bindFramebuffer", int(glReadFramebuffer), b.target)
		if !b.target.IsNull() && !b.target.IsUndefined() {
			gl.Call("readBuffer", int(glColorAttachment0))
		}
		gl.Call("bindFramebuffer", int(glDrawFramebuffer), passFBO)
		gl.Call("drawBuffers", gl2SingleAttachmentDrawBuffers(index))
		gl.Call("blitFramebuffer", 0, b.height, b.width, 0, 0, 0, targetW, targetH, int(glColorBufferBit), int(glNearest))
		return
	}
	blitTex := b.copyTargetToBlitTex()
	if !sc.isRB {
		rfbo := b.ensureReadFBO()
		gl.Call("disable", int(glScissorTest))
		gl.Call("bindFramebuffer", int(glReadFramebuffer), rfbo)
		gl.Call("framebufferTexture2D", int(glReadFramebuffer), int(glColorAttachment0), int(glTexture2D), blitTex, 0)
		gl.Call("readBuffer", int(glColorAttachment0))
		gl.Call("bindFramebuffer", int(glDrawFramebuffer), passFBO)
		gl.Call("drawBuffers", gl2SingleAttachmentDrawBuffers(index))
		gl.Call("blitFramebuffer", 0, b.height, b.width, 0, 0, 0, targetW, targetH, int(glColorBufferBit), int(glNearest))
		return
	}
	dfbo := b.ensureDrawFBO()
	gl.Call("bindFramebuffer", int(glFramebuffer), dfbo)
	gl.Call("framebufferRenderbuffer", int(glFramebuffer), int(glColorAttachment0), int(glRenderbuffer), sc.obj)
	gl.Call("drawBuffers", []any{int(glColorAttachment0)})
	b.drawSurfaceFlipBlit(dfbo, blitTex, targetW, targetH)
	gl.Call("bindFramebuffer", int(glFramebuffer), dfbo)
	gl.Call("framebufferRenderbuffer", int(glFramebuffer), int(glColorAttachment0), int(glRenderbuffer), js.Null())
}

func (b *Backend) storeSurfaceColor(index int, passFBO js.Value, surfaceMSAA bool, targetW, targetH int) {
	gl := b.gl
	sc := b.surfaceColors[index]
	if !sc.isRB && !surfaceMSAA {
		gl.Call("disable", int(glScissorTest))
		gl.Call("bindFramebuffer", int(glReadFramebuffer), passFBO)
		gl.Call("readBuffer", int(glColorAttachment0+uint32(index)))
		gl.Call("bindFramebuffer", int(glDrawFramebuffer), b.target)
		gl.Call("blitFramebuffer", 0, targetH, targetW, 0, 0, 0, b.width, b.height, int(glColorBufferBit), int(glNearest))
		return
	}
	if !sc.isRB && surfaceMSAA {
		b.drawSurfaceFlipBlit(b.target, sc.obj, b.width, b.height)
		return
	}
	blitTex := b.ensureSurfaceBlitTex(targetW, targetH)
	dfbo := b.ensureDrawFBO()
	gl.Call("disable", int(glScissorTest))
	gl.Call("bindFramebuffer", int(glReadFramebuffer), passFBO)
	gl.Call("readBuffer", int(glColorAttachment0+uint32(index)))
	gl.Call("bindFramebuffer", int(glDrawFramebuffer), dfbo)
	gl.Call("framebufferTexture2D", int(glDrawFramebuffer), int(glColorAttachment0), int(glTexture2D), blitTex, 0)
	gl.Call("drawBuffers", []any{int(glColorAttachment0)})
	gl.Call("blitFramebuffer", 0, 0, targetW, targetH, 0, 0, targetW, targetH, int(glColorBufferBit), int(glNearest))
	if !surfaceMSAA {
		gl.Call("bindFramebuffer", int(glReadFramebuffer), dfbo)
		gl.Call("readBuffer", int(glColorAttachment0))
		gl.Call("bindFramebuffer", int(glDrawFramebuffer), b.target)
		gl.Call("blitFramebuffer", 0, targetH, targetW, 0, 0, 0, b.width, b.height, int(glColorBufferBit), int(glNearest))
		return
	}
	b.drawSurfaceFlipBlit(b.target, blitTex, b.width, b.height)
}

// Submit runs frame: its resource operations, copies and passes in recorded encoder order, and readbacks.
func (b *Backend) Submit(frame driver.GPUFrame) {
	if b.destroyed || !b.gl.Truthy() {
		return
	}
	b.pollTimings()
	frame, _ = b.drawBases.Lower(frame)
	var readbacks []driver.GPUResourceOp
	for _, op := range frame.Ops {
		if op.Kind == driver.GPUOpReadTexture {
			readbacks = append(readbacks, op)
			continue
		}
		b.execOp(op)
	}
	var timedPasses []gl2TimingPass
	if b.hasTimerQueries && len(b.pendingTimings) == 0 {
		for _, pass := range frame.Passes {
			if pass.TimingLabel != "" || pass.TimestampQueryID != 0 {
				// Clear sticky disjoint bit before recording a fresh timed batch.
				b.gl.Call("getParameter", b.gpuDisjointEnum)
				break
			}
		}
	}
	copyIdx := 0
	for passIdx, pass := range frame.Passes {
		for ; copyIdx < len(frame.Copies) && frame.Copies[copyIdx].PassIndex <= passIdx; copyIdx++ {
			b.execCopy(frame.Copies[copyIdx])
		}
		var q js.Value
		if b.hasTimerQueries && (pass.TimingLabel != "" || pass.TimestampQueryID != 0) {
			q = b.gl.Call("createQuery")
			if q.Truthy() {
				b.gl.Call("beginQuery", b.timeElapsedEnum, q)
			}
		}
		b.execPass(pass)
		if q.Truthy() {
			b.gl.Call("endQuery", b.timeElapsedEnum)
			timedPasses = append(timedPasses, gl2TimingPass{
				label:     pass.TimingLabel,
				passIndex: passIdx,
				queryID:   pass.TimestampQueryID,
				query:     q,
			})
		}
	}
	if len(timedPasses) > 0 {
		tf := gl2TimingFrame{generation: b.ctrl.Generation, passes: timedPasses}
		if len(b.pendingTimings) >= gl2MaxPendingTimingFrames {
			for _, p := range b.pendingTimings[0].passes {
				if p.query.Truthy() {
					b.gl.Call("deleteQuery", p.query)
				}
			}
			copy(b.pendingTimings, b.pendingTimings[1:])
			b.pendingTimings[len(b.pendingTimings)-1] = tf
		} else {
			b.pendingTimings = append(b.pendingTimings, tf)
		}
		b.scheduleTimingPoll()
	}
	for ; copyIdx < len(frame.Copies); copyIdx++ {
		b.execCopy(frame.Copies[copyIdx])
	}
	for _, rb := range readbacks {
		b.execReadTexture(rb)
	}
}

func (b *Backend) cancelTimingPoll() {
	if b.timingPollTimer.Truthy() {
		if clearFn := js.Global().Get("clearTimeout"); clearFn.Type() == js.TypeFunction {
			js.Global().Call("clearTimeout", b.timingPollTimer)
		}
		b.timingPollTimer = js.Undefined()
	}
}

func (b *Backend) scheduleTimingPoll() {
	if b.destroyed || len(b.pendingTimings) == 0 || b.timingPollTimer.Truthy() {
		return
	}
	if setFn := js.Global().Get("setTimeout"); setFn.Type() != js.TypeFunction {
		return
	}
	if !b.hasTimingPollFn {
		b.timingPollFunc = js.FuncOf(func(js.Value, []js.Value) any {
			b.timingPollTimer = js.Undefined()
			b.pollTimings()
			if len(b.pendingTimings) > 0 {
				b.scheduleTimingPoll()
			}
			return nil
		})
		b.hasTimingPollFn = true
	}
	b.timingPollTimer = js.Global().Call("setTimeout", b.timingPollFunc, 16)
}

func (b *Backend) pollTimings() {
	if b.destroyed || !b.gl.Truthy() || !b.hasTimerQueries || len(b.pendingTimings) == 0 {
		return
	}
	consumed := 0
	var disjoint bool
	for _, tf := range b.pendingTimings {
		ready := true
		for _, p := range tf.passes {
			if !b.gl.Call("getQueryParameter", p.query, int(glQueryResultAvailable)).Bool() {
				ready = false
				break
			}
		}
		if !ready {
			break
		}
		if b.gl.Call("getParameter", b.gpuDisjointEnum).Bool() {
			disjoint = true
		}
		var batch []driver.GPUPassTiming
		if !disjoint {
			batch = make([]driver.GPUPassTiming, 0, len(tf.passes))
		}
		for _, p := range tf.passes {
			if !disjoint {
				raw := b.gl.Call("getQueryParameter", p.query, int(glQueryResult)).Float()
				var dur time.Duration
				if raw > 0 {
					if raw >= float64(math.MaxInt64) {
						dur = time.Duration(math.MaxInt64)
					} else {
						dur = time.Duration(int64(raw))
					}
				}
				batch = append(batch, driver.GPUPassTiming{
					Label:     p.label,
					PassIndex: p.passIndex,
					QueryID:   p.queryID,
					Duration:  dur,
				})
			}
			b.gl.Call("deleteQuery", p.query)
		}
		consumed++
		if len(batch) > 0 {
			b.report(&driver.GPUEvent{
				Kind:        driver.GPUEventPassTimings,
				Generation:  tf.generation,
				PassTimings: batch,
			})
		}
	}
	if consumed > 0 {
		copy(b.pendingTimings, b.pendingTimings[consumed:])
		b.pendingTimings = b.pendingTimings[:len(b.pendingTimings)-consumed]
	}
	if len(b.pendingTimings) == 0 {
		b.cancelTimingPoll()
	}
}

func (b *Backend) execOp(op driver.GPUResourceOp) {
	gl := b.gl
	switch op.Kind {
	case driver.GPUOpCreateBuffer:
		if op.Buffer == nil {
			return
		}
		desc := *op.Buffer
		target := glBufferTarget(desc.Usage)
		usage := glStaticDraw
		if desc.Usage&(driver.GPUBufferUniform|driver.GPUBufferCopyDst) != 0 {
			usage = glDynamicDraw
		}
		glBuf := gl.Call("createBuffer")
		gl.Call("bindBuffer", int(target), glBuf)
		if len(desc.Data) > 0 {
			arr := js.Global().Get("Uint8Array").New(len(desc.Data))
			js.CopyBytesToJS(arr, desc.Data)
			if uint64(len(desc.Data)) == desc.Size {
				gl.Call("bufferData", int(target), arr, int(usage))
			} else {
				gl.Call("bufferData", int(target), int(desc.Size), int(usage))
				gl.Call("bufferSubData", int(target), 0, arr)
			}
		} else {
			gl.Call("bufferData", int(target), int(desc.Size), int(usage))
		}
		gl.Call("bindBuffer", int(target), js.Null())
		var shadow []byte
		if desc.Usage&driver.GPUBufferIndirect != 0 {
			shadow = make([]byte, desc.Size)
			copy(shadow, desc.Data)
		}
		b.buffers[op.ID] = &gl2Buffer{glBuf: glBuf, target: target, size: desc.Size, desc: desc, shadow: shadow}

	case driver.GPUOpWriteBuffer:
		buf, ok := b.buffers[op.ID]
		if !ok || len(op.Data) == 0 {
			return
		}
		if buf.shadow != nil && op.Offset < uint64(len(buf.shadow)) {
			copy(buf.shadow[op.Offset:], op.Data)
		}
		arr := js.Global().Get("Uint8Array").New(len(op.Data))
		js.CopyBytesToJS(arr, op.Data)
		gl.Call("bindBuffer", int(buf.target), buf.glBuf)
		gl.Call("bufferSubData", int(buf.target), int(op.Offset), arr)
		gl.Call("bindBuffer", int(buf.target), js.Null())

	case driver.GPUOpDestroyBuffer:
		if buf, ok := b.buffers[op.ID]; ok {
			gl.Call("deleteBuffer", buf.glBuf)
			delete(b.buffers, op.ID)
		}

	case driver.GPUOpCreateTexture:
		if op.Texture == nil {
			return
		}
		if old, ok := b.textures[op.ID]; ok {
			if old.isRB {
				gl.Call("deleteRenderbuffer", old.glRB)
			} else {
				gl.Call("deleteTexture", old.glTex)
			}
			delete(b.textures, op.ID)
		}
		desc := *op.Texture
		info := glFormatInfo(desc.Format)
		samples := max(desc.SampleCount, 1)
		mips := max(desc.MipLevels, 1)
		layers := max(desc.Layers, 1)
		if samples > 1 {
			rb := gl.Call("createRenderbuffer")
			gl.Call("bindRenderbuffer", int(glRenderbuffer), rb)
			gl.Call("renderbufferStorageMultisample", int(glRenderbuffer), samples, int(info.InternalFormat), int(desc.Width), int(desc.Height))
			gl.Call("bindRenderbuffer", int(glRenderbuffer), js.Null())
			b.textures[op.ID] = &gl2Texture{glRB: rb, isRB: true, info: info, desc: desc}
			return
		}
		target := glTextureTarget(desc.Dimension)
		glTex := gl.Call("createTexture")
		gl.Call("bindTexture", int(target), glTex)
		switch desc.Dimension {
		case driver.GPUDim2DArray:
			gl.Call("texStorage3D", int(target), int(mips), int(info.InternalFormat), int(desc.Width), int(desc.Height), int(layers))
		case driver.GPUDim3D:
			gl.Call("texStorage3D", int(target), int(mips), int(info.InternalFormat), int(desc.Width), int(desc.Height), int(max(desc.Depth, 1)))
		default:
			gl.Call("texStorage2D", int(target), int(mips), int(info.InternalFormat), int(desc.Width), int(desc.Height))
		}
		gl.Call("texParameteri", int(target), int(glTextureMinFilter), int(glNearest))
		gl.Call("texParameteri", int(target), int(glTextureMagFilter), int(glNearest))
		gl.Call("texParameteri", int(target), int(glTextureWrapS), int(glClampToEdge))
		gl.Call("texParameteri", int(target), int(glTextureWrapT), int(glClampToEdge))
		if desc.Dimension == driver.GPUDim3D || desc.Dimension == driver.GPUDimCube {
			gl.Call("texParameteri", int(target), int(glTextureWrapR), int(glClampToEdge))
		}
		gl.Call("bindTexture", int(target), js.Null())
		b.textures[op.ID] = &gl2Texture{glTex: glTex, target: target, info: info, desc: desc}

	case driver.GPUOpWriteTexture:
		tex, ok := b.textures[op.ID]
		if !ok || tex.isRB || len(op.Data) == 0 {
			return
		}
		off := int(op.DataLayout.Offset)
		if off >= len(op.Data) {
			return
		}
		src := op.Data[off:]
		mipW := MipDim(tex.desc.Width, op.TextureDst.MipLevel)
		mipH := MipDim(tex.desc.Height, op.TextureDst.MipLevel)
		if tex.info.IsCompressed {
			bw, bh := tex.desc.Format.BlockSize()
			bpb := tex.desc.Format.BytesPerBlock()
			if bw == 0 || bh == 0 || bpb == 0 {
				return
			}
			w := mipW - min(op.TextureDst.OriginX, mipW)
			h := mipH - min(op.TextureDst.OriginY, mipH)
			if op.DataLayout.RowsPerImage > 0 && op.DataLayout.RowsPerImage*bh < h {
				h = op.DataLayout.RowsPerImage * bh
			}
			blocksX := (w + bw - 1) / bw
			bpr := op.DataLayout.BytesPerRow
			if bpr == 0 {
				bpr = blocksX * bpb
			} else if bpr < blocksX*bpb {
				blocksX = bpr / bpb
				w = min(blocksX*bw, w)
			}
			minRow := blocksX * bpb
			if blocksX == 0 || uint64(len(src)) < uint64(minRow) {
				return
			}
			maxBlocksY := (h + bh - 1) / bh
			availBlocksY := min(uint32((uint64(len(src))-uint64(minRow))/uint64(bpr))+1, maxBlocksY)
			if availBlocksY == 0 {
				return
			}
			h = min(availBlocksY*bh, h)
			packed, err := driver.PackCompressedBlocks(tex.desc.Format, w, h, driver.GPUDataLayout{BytesPerRow: bpr}, src)
			if err != nil || len(packed) == 0 {
				return
			}
			arr := js.Global().Get("Uint8Array").New(len(packed))
			js.CopyBytesToJS(arr, packed)
			gl.Call("bindTexture", int(tex.target), tex.glTex)
			switch tex.desc.Dimension {
			case driver.GPUDimCube:
				face := glTextureCubeMapPosX + op.TextureDst.ArrayLayer
				gl.Call("compressedTexSubImage2D", int(face), int(op.TextureDst.MipLevel),
					int(op.TextureDst.OriginX), int(op.TextureDst.OriginY), int(w), int(h),
					int(tex.info.InternalFormat), arr)
			case driver.GPUDim2DArray:
				gl.Call("compressedTexSubImage3D", int(glTexture2DArray), int(op.TextureDst.MipLevel),
					int(op.TextureDst.OriginX), int(op.TextureDst.OriginY), int(op.TextureDst.ArrayLayer),
					int(w), int(h), 1, int(tex.info.InternalFormat), arr)
			default:
				gl.Call("compressedTexSubImage2D", int(glTexture2D), int(op.TextureDst.MipLevel),
					int(op.TextureDst.OriginX), int(op.TextureDst.OriginY), int(w), int(h),
					int(tex.info.InternalFormat), arr)
			}
			gl.Call("bindTexture", int(tex.target), js.Null())
			return
		}
		bpp := tex.info.BytesPerPixel
		if bpp == 0 {
			bpp = 4
		}
		bpr := op.DataLayout.BytesPerRow
		if bpr == 0 {
			bpr = mipW * bpp
		}
		rows := op.DataLayout.RowsPerImage
		if rows == 0 {
			if bpr > 0 {
				rows = uint32(len(src)) / bpr
			}
			if rows == 0 {
				rows = mipH
			}
		}
		w := mipW - min(op.TextureDst.OriginX, mipW)
		if bpr/bpp < w && bpr >= bpp {
			w = bpr / bpp
		}
		h := min(rows, mipH-min(op.TextureDst.OriginY, mipH))
		if w == 0 || h == 0 {
			return
		}
		arr := glPixels(src, tex.info.Type)

		gl.Call("bindTexture", int(tex.target), tex.glTex)
		gl.Call("pixelStorei", int(glUnpackFlipYWebGL), 0)
		gl.Call("pixelStorei", int(glUnpackPremultWebGL), 0)
		gl.Call("pixelStorei", int(glUnpackAlignment), 1)
		rowPixels := int(bpr / bpp)
		if rowPixels > int(w) {
			gl.Call("pixelStorei", int(glUnpackRowLength), rowPixels)
		} else {
			gl.Call("pixelStorei", int(glUnpackRowLength), 0)
		}
		switch tex.desc.Dimension {
		case driver.GPUDimCube:
			face := glTextureCubeMapPosX + op.TextureDst.ArrayLayer
			gl.Call("texSubImage2D", int(face), int(op.TextureDst.MipLevel),
				int(op.TextureDst.OriginX), int(op.TextureDst.OriginY), int(w), int(h),
				int(tex.info.Format), int(tex.info.Type), arr)
		case driver.GPUDim2DArray:
			gl.Call("texSubImage3D", int(glTexture2DArray), int(op.TextureDst.MipLevel),
				int(op.TextureDst.OriginX), int(op.TextureDst.OriginY), int(op.TextureDst.ArrayLayer),
				int(w), int(h), 1,
				int(tex.info.Format), int(tex.info.Type), arr)
		case driver.GPUDim3D:
			mipD := MipDim(max(tex.desc.Depth, 1), op.TextureDst.MipLevel)
			if op.TextureDst.OriginZ < mipD {
				sliceRows := op.DataLayout.RowsPerImage
				if sliceRows == 0 {
					sliceRows = h
				}
				sliceBytes := uint64(bpr) * uint64(max(sliceRows, 1))
				minSlice := uint64(h-1)*uint64(bpr) + uint64(w*bpp)
				if sliceBytes > 0 && uint64(len(src)) >= minSlice {
					d := min(mipD-op.TextureDst.OriginZ, uint32((uint64(len(src))-minSlice)/sliceBytes)+1)
					if sliceRows > h {
						gl.Call("pixelStorei", int(glUnpackImageHeight), int(sliceRows))
					}
					gl.Call("texSubImage3D", int(glTexture3D), int(op.TextureDst.MipLevel),
						int(op.TextureDst.OriginX), int(op.TextureDst.OriginY), int(op.TextureDst.OriginZ),
						int(w), int(h), int(d),
						int(tex.info.Format), int(tex.info.Type), arr)
					if sliceRows > h {
						gl.Call("pixelStorei", int(glUnpackImageHeight), 0)
					}
				}
			}
		default:
			gl.Call("texSubImage2D", int(glTexture2D), int(op.TextureDst.MipLevel),
				int(op.TextureDst.OriginX), int(op.TextureDst.OriginY), int(w), int(h),
				int(tex.info.Format), int(tex.info.Type), arr)
		}
		gl.Call("pixelStorei", int(glUnpackRowLength), 0)
		gl.Call("bindTexture", int(tex.target), js.Null())

	case driver.GPUOpCreateTextureFromSource:
		b.execCreateTextureFromSource(op)

	case driver.GPUOpDestroyTexture:
		if tex, ok := b.textures[op.ID]; ok {
			if tex.isRB {
				gl.Call("deleteRenderbuffer", tex.glRB)
			} else {
				gl.Call("deleteTexture", tex.glTex)
			}
			delete(b.textures, op.ID)
		}

	case driver.GPUOpCreateSampler:
		if op.Sampler == nil {
			return
		}
		desc := *op.Sampler
		b.samplers[op.ID] = &gl2Sampler{
			glSampler:    b.createGLSampler(desc, false),
			glSamplerMip: b.createGLSampler(desc, true),
			desc:         desc,
		}

	case driver.GPUOpDestroySampler:
		if s, ok := b.samplers[op.ID]; ok {
			gl.Call("deleteSampler", s.glSampler)
			gl.Call("deleteSampler", s.glSamplerMip)
			delete(b.samplers, op.ID)
		}

	case driver.GPUOpCreateBindGroupLayout:
		if op.BindGroupLayout == nil {
			return
		}
		cp := *op.BindGroupLayout
		b.layouts[op.ID] = &cp

	case driver.GPUOpDestroyBindGroupLayout:
		delete(b.layouts, op.ID)

	case driver.GPUOpCreateBindGroup:
		if op.BindGroup == nil {
			return
		}
		m := make(map[uint32]driver.GPUBindGroupEntry, len(op.BindGroup.Entries))
		for _, e := range op.BindGroup.Entries {
			m[e.Binding] = e
		}
		b.bindGroups[op.ID] = &gl2BindGroup{
			layoutID: op.BindGroup.Layout,
			entries:  m,
		}

	case driver.GPUOpDestroyBindGroup:
		delete(b.bindGroups, op.ID)

	case driver.GPUOpCreatePipeline:
		if op.Pipeline == nil {
			return
		}
		b.createPipeline(op.ID, *op.Pipeline)

	case driver.GPUOpDestroyPipeline:
		if p, ok := b.pipelines[op.ID]; ok {
			gl.Call("deleteProgram", p.prog)
			gl.Call("deleteVertexArray", p.vao)
			delete(b.pipelines, op.ID)
		}
	}
}

func (b *Backend) createGLSampler(desc driver.GPUSamplerDesc, hasMips bool) js.Value {
	gl := b.gl
	s := gl.Call("createSampler")
	gl.Call("samplerParameteri", s, int(glTextureMinFilter), int(glMinFilter(desc.MinFilter, desc.MipmapFilter, hasMips)))
	gl.Call("samplerParameteri", s, int(glTextureMagFilter), int(glMagFilter(desc.MagFilter)))
	gl.Call("samplerParameteri", s, int(glTextureWrapS), int(glWrapMode(desc.AddressU)))
	gl.Call("samplerParameteri", s, int(glTextureWrapT), int(glWrapMode(desc.AddressV)))
	gl.Call("samplerParameteri", s, int(glTextureWrapR), int(glWrapMode(desc.AddressW)))
	if desc.Compare != driver.GPUCompareUndefined {
		gl.Call("samplerParameteri", s, int(glTextureCompareMode), int(glCompareRefToTexture))
		gl.Call("samplerParameteri", s, int(glTextureCompareFunc), int(glCompareFunc(desc.Compare)))
	}
	if desc.MaxAnisotropy > 1 && b.anisoExt.Truthy() {
		aniso := float64(desc.MaxAnisotropy)
		if b.maxAniso > 0 && aniso > b.maxAniso {
			aniso = b.maxAniso
		}
		gl.Call("samplerParameterf", s, b.anisoExt.Get("TEXTURE_MAX_ANISOTROPY_EXT"), aniso)
	}
	return s
}

func (b *Backend) compileShader(kind uint32, src string) (js.Value, error) {
	gl := b.gl
	sh := gl.Call("createShader", int(kind))
	gl.Call("shaderSource", sh, src)
	gl.Call("compileShader", sh)
	if !gl.Call("getShaderParameter", sh, int(glCompileStatus)).Truthy() {
		info := gl.Call("getShaderInfoLog", sh).String()
		gl.Call("deleteShader", sh)
		return js.Null(), fmt.Errorf("webgl2 shader compile: %s", info)
	}
	return sh, nil
}

func (b *Backend) createPipeline(id driver.GPUID, desc driver.GPUPipelineDesc) {
	gl := b.gl
	compiled, err := compileWebGL2ShadersWithCache(desc.Vertex, desc.Fragment, desc.CachedArtifacts)
	if err != nil {
		b.report(b.ctrl.MakeError(driver.GPUErrorShaderCompile, err.Error()))
		return
	}
	vs, err := b.compileShader(glVertexShader, compiled.VertexSource)
	if err != nil {
		b.report(b.ctrl.MakeError(driver.GPUErrorShaderCompile, err.Error()))
		return
	}
	fs, err := b.compileShader(glFragmentShader, compiled.FragmentSource)
	if err != nil {
		gl.Call("deleteShader", vs)
		b.report(b.ctrl.MakeError(driver.GPUErrorShaderCompile, err.Error()))
		return
	}
	prog := gl.Call("createProgram")
	gl.Call("attachShader", prog, vs)
	gl.Call("attachShader", prog, fs)
	gl.Call("linkProgram", prog)
	gl.Call("deleteShader", vs)
	gl.Call("deleteShader", fs)
	if !gl.Call("getProgramParameter", prog, int(glLinkStatus)).Truthy() {
		info := gl.Call("getProgramInfoLog", prog).String()
		gl.Call("deleteProgram", prog)
		b.report(b.ctrl.MakeError(driver.GPUErrorShaderCompile, "webgl2 program link: "+info))
		return
	}

	// Bind uniform block slots per glsl.CompilePipeline table.
	for _, ub := range compiled.UniformBlocks {
		idx := gl.Call("getUniformBlockIndex", prog, ub.BlockName)
		if idx.Type() == js.TypeNumber && uint32(idx.Int()) != glInvalidIndex {
			gl.Call("uniformBlockBinding", prog, idx.Int(), int(ub.Slot))
		}
	}

	// Bind combined sampler uniforms to their assigned texture units.
	gl.Call("useProgram", prog)
	for _, sp := range compiled.SamplerPairs {
		loc := gl.Call("getUniformLocation", prog, sp.Name)
		if loc.Truthy() {
			gl.Call("uniform1i", loc, int(sp.Unit))
		}
	}

	vao := gl.Call("createVertexArray")
	b.pipelines[id] = &gl2Pipeline{
		prog:          prog,
		vao:           vao,
		rowsLoc:       gl.Call("getUniformLocation", prog, glsl.RowsUniform),
		desc:          desc,
		uniformBlocks: gl2Blocks(compiled.UniformBlocks),
		samplerPairs:  gl2Pairs(compiled.SamplerPairs),
	}
}

func (b *Backend) execCopy(cp driver.GPUCopyOp) {
	gl := b.gl
	switch cp.Kind {
	case driver.GPUCopyBufferToBuffer:
		src, ok1 := b.buffers[cp.SrcID]
		dst, ok2 := b.buffers[cp.DstID]
		if !ok1 || !ok2 {
			return
		}
		if (src.target == glElementArrayBuffer) != (dst.target == glElementArrayBuffer) {
			// WebGL copies nothing between an index buffer and one of another kind, so the bytes go through the CPU.
			data := make([]byte, cp.Size)
			if src.shadow != nil && cp.SrcOffset <= uint64(len(src.shadow)) && cp.Size <= uint64(len(src.shadow))-cp.SrcOffset {
				copy(data, src.shadow[cp.SrcOffset:])
			} else {
				tmp := js.Global().Get("Uint8Array").New(int(cp.Size))
				gl.Call("bindBuffer", int(glCopyReadBuffer), src.glBuf)
				gl.Call("getBufferSubData", int(glCopyReadBuffer), int(cp.SrcOffset), tmp)
				gl.Call("bindBuffer", int(glCopyReadBuffer), js.Null())
				js.CopyBytesToGo(data, tmp)
			}
			b.execOp(driver.GPUResourceOp{Kind: driver.GPUOpWriteBuffer, ID: cp.DstID, Offset: cp.DstOffset, Data: data})
			return
		}
		gl.Call("bindBuffer", int(glCopyReadBuffer), src.glBuf)
		gl.Call("bindBuffer", int(glCopyWriteBuffer), dst.glBuf)
		gl.Call("copyBufferSubData", int(glCopyReadBuffer), int(glCopyWriteBuffer), int(cp.SrcOffset), int(cp.DstOffset), int(cp.Size))
		if dst.shadow != nil && cp.Size > 0 && cp.DstOffset <= uint64(len(dst.shadow)) && cp.Size <= uint64(len(dst.shadow))-cp.DstOffset {
			if src.shadow != nil && cp.SrcOffset <= uint64(len(src.shadow)) && cp.Size <= uint64(len(src.shadow))-cp.SrcOffset {
				copy(dst.shadow[cp.DstOffset:cp.DstOffset+cp.Size], src.shadow[cp.SrcOffset:cp.SrcOffset+cp.Size])
			} else {
				tmp := js.Global().Get("Uint8Array").New(int(cp.Size))
				gl.Call("getBufferSubData", int(glCopyReadBuffer), int(cp.SrcOffset), tmp)
				js.CopyBytesToGo(dst.shadow[cp.DstOffset:cp.DstOffset+cp.Size], tmp)
			}
		}
		gl.Call("bindBuffer", int(glCopyReadBuffer), js.Null())
		gl.Call("bindBuffer", int(glCopyWriteBuffer), js.Null())

	case driver.GPUCopyBufferToTexture:
		src, ok1 := b.buffers[cp.SrcID]
		dst, ok2 := b.textures[cp.DstID]
		if !ok1 || !ok2 || dst.isRB {
			return
		}
		gl.Call("bindBuffer", int(glPixelUnpackBuffer), src.glBuf)
		gl.Call("bindTexture", int(dst.target), dst.glTex)
		gl.Call("pixelStorei", int(glUnpackAlignment), 1)
		bpp := dst.info.BytesPerPixel
		if bpp == 0 {
			bpp = 4
		}
		if cp.SrcLayout.BytesPerRow > 0 {
			gl.Call("pixelStorei", int(glUnpackRowLength), int(cp.SrcLayout.BytesPerRow/bpp))
		}
		switch dst.desc.Dimension {
		case driver.GPUDim2DArray:
			gl.Call("texSubImage3D", int(glTexture2DArray), int(cp.DstTex.MipLevel),
				int(cp.DstTex.OriginX), int(cp.DstTex.OriginY), int(cp.DstTex.ArrayLayer),
				int(cp.Width), int(cp.Height), int(max(cp.Layers, 1)),
				int(dst.info.Format), int(dst.info.Type), int(cp.SrcLayout.Offset))
		case driver.GPUDim3D:
			if cp.SrcLayout.RowsPerImage > 0 {
				gl.Call("pixelStorei", int(glUnpackImageHeight), int(cp.SrcLayout.RowsPerImage))
			}
			gl.Call("texSubImage3D", int(glTexture3D), int(cp.DstTex.MipLevel),
				int(cp.DstTex.OriginX), int(cp.DstTex.OriginY), int(cp.DstTex.OriginZ),
				int(cp.Width), int(cp.Height), int(max(cp.Layers, 1)),
				int(dst.info.Format), int(dst.info.Type), int(cp.SrcLayout.Offset))
			if cp.SrcLayout.RowsPerImage > 0 {
				gl.Call("pixelStorei", int(glUnpackImageHeight), 0)
			}
		default:
			faceTarget := dst.target
			if dst.desc.Dimension == driver.GPUDimCube {
				faceTarget = glTextureCubeMapPosX + cp.DstTex.ArrayLayer
			}
			gl.Call("texSubImage2D", int(faceTarget), int(cp.DstTex.MipLevel),
				int(cp.DstTex.OriginX), int(cp.DstTex.OriginY), int(cp.Width), int(cp.Height),
				int(dst.info.Format), int(dst.info.Type), int(cp.SrcLayout.Offset))
		}
		gl.Call("pixelStorei", int(glUnpackRowLength), 0)
		gl.Call("bindBuffer", int(glPixelUnpackBuffer), js.Null())
		gl.Call("bindTexture", int(dst.target), js.Null())

	case driver.GPUCopyTextureToTexture:
		src, ok1 := b.textures[cp.SrcID]
		dst, ok2 := b.textures[cp.DstID]
		if !ok1 || !ok2 {
			return
		}
		rfbo := b.ensureReadFBO()
		dfbo := b.ensureDrawFBO()
		gl.Call("disable", int(glScissorTest))
		gl.Call("bindFramebuffer", int(glReadFramebuffer), rfbo)
		gl.Call("bindFramebuffer", int(glDrawFramebuffer), dfbo)
		layers := max(cp.Layers, 1)
		for l := range layers {
			srcLayer := cp.SrcTex.ArrayLayer + l
			if src.desc.Dimension == driver.GPUDim3D {
				srcLayer = cp.SrcTex.OriginZ + l
			}
			dstLayer := cp.DstTex.ArrayLayer + l
			if dst.desc.Dimension == driver.GPUDim3D {
				dstLayer = cp.DstTex.OriginZ + l
			}
			b.attachTextureToFBO(glReadFramebuffer, glColorAttachment0, src, cp.SrcTex.MipLevel, srcLayer)
			b.attachTextureToFBO(glDrawFramebuffer, glColorAttachment0, dst, cp.DstTex.MipLevel, dstLayer)
			gl.Call("blitFramebuffer",
				int(cp.SrcTex.OriginX), int(cp.SrcTex.OriginY), int(cp.SrcTex.OriginX+cp.Width), int(cp.SrcTex.OriginY+cp.Height),
				int(cp.DstTex.OriginX), int(cp.DstTex.OriginY), int(cp.DstTex.OriginX+cp.Width), int(cp.DstTex.OriginY+cp.Height),
				int(glColorBufferBit), int(glNearest))
		}
		gl.Call("bindFramebuffer", int(glReadFramebuffer), b.target)
		gl.Call("bindFramebuffer", int(glDrawFramebuffer), b.target)
	}
}

func (b *Backend) attachTextureToFBO(fboTarget, attachment uint32, tex *gl2Texture, mip, layer uint32) {
	gl := b.gl
	if tex == nil {
		gl.Call("framebufferTexture2D", int(fboTarget), int(attachment), int(glTexture2D), js.Null(), 0)
		return
	}
	if tex.isRB {
		gl.Call("framebufferRenderbuffer", int(fboTarget), int(attachment), int(glRenderbuffer), tex.glRB)
		return
	}
	switch tex.desc.Dimension {
	case driver.GPUDimCube:
		gl.Call("framebufferTexture2D", int(fboTarget), int(attachment), int(glTextureCubeMapPosX+layer), tex.glTex, int(mip))
	case driver.GPUDim2DArray, driver.GPUDim3D:
		gl.Call("framebufferTextureLayer", int(fboTarget), int(attachment), tex.glTex, int(mip), int(layer))
	default:
		gl.Call("framebufferTexture2D", int(fboTarget), int(attachment), int(glTexture2D), tex.glTex, int(mip))
	}
}

func (b *Backend) execPass(pass driver.GPUPass) {
	gl := b.gl
	isSwapchain := isSwapchainPass(pass)
	surfaceScratch := passNeedsSurfaceScratch(pass)
	renderOffscreen := !isSwapchain || surfaceScratch
	targetW, targetH := b.width, b.height
	var (
		passFBO     js.Value
		drawBufs    []any
		surfaceMSAA bool
		passSamples = 1
	)

	if !renderOffscreen {
		gl.Call("bindFramebuffer", int(glFramebuffer), b.target)
	} else {
		if surfaceScratch {
			surfaceMSAA = b.isTargetMultisampled()
			passSamples = surfaceScratchSamples(pass, func(id driver.GPUID) int {
				if tex := b.textures[id]; tex != nil {
					return max(tex.desc.SampleCount, 1)
				}
				return 0
			})
		}
		passFBO = b.ensurePassFBO()
		gl.Call("bindFramebuffer", int(glFramebuffer), passFBO)
		if len(pass.ColorAttachments) == 0 {
			for i := range b.passFBOColorCount {
				b.attachTextureToFBO(glFramebuffer, glColorAttachment0+uint32(i), nil, 0, 0)
			}
			b.passFBOColorCount = 0
			drawBufs = []any{int(glNone)}
			gl.Call("drawBuffers", drawBufs)
		} else {
			drawBufs = make([]any, 0, len(pass.ColorAttachments))
			var haveSize bool
			if surfaceScratch {
				haveSize = true
			}
			for i, ca := range pass.ColorAttachments {
				att := glColorAttachment0 + uint32(i)
				if ca.Texture == 0 {
					if !surfaceScratch {
						b.attachTextureToFBO(glFramebuffer, att, nil, 0, 0)
						drawBufs = append(drawBufs, int(glNone))
						continue
					}
					sc := b.ensureSurfaceColor(i, targetW, targetH, passSamples)
					if sc.isRB {
						gl.Call("framebufferRenderbuffer", int(glFramebuffer), int(att), int(glRenderbuffer), sc.obj)
					} else {
						gl.Call("framebufferTexture2D", int(glFramebuffer), int(att), int(glTexture2D), sc.obj, 0)
					}
					drawBufs = append(drawBufs, int(att))
					continue
				}
				tex := b.textures[ca.Texture]
				b.attachTextureToFBO(glFramebuffer, att, tex, ca.MipLevel, ca.ArrayLayer)
				if !haveSize && tex != nil {
					targetW = int(MipDim(tex.desc.Width, ca.MipLevel))
					targetH = int(MipDim(tex.desc.Height, ca.MipLevel))
					haveSize = true
				}
				drawBufs = append(drawBufs, int(att))
			}
			for i := len(drawBufs); i < b.passFBOColorCount; i++ {
				b.attachTextureToFBO(glFramebuffer, glColorAttachment0+uint32(i), nil, 0, 0)
			}
			b.passFBOColorCount = len(drawBufs)
			gl.Call("drawBuffers", drawBufs)
		}
		if pass.DepthStencil != nil && pass.DepthStencil.Texture != 0 {
			dtex := b.textures[pass.DepthStencil.Texture]
			att := glDepthAttachment
			if dtex != nil && dtex.info.HasStencil {
				att = glDepthStencilAttach
			}
			b.attachTextureToFBO(glFramebuffer, att, dtex, 0, 0)
			if len(pass.ColorAttachments) == 0 && dtex != nil {
				targetW = max(int(dtex.desc.Width), 1)
				targetH = max(int(dtex.desc.Height), 1)
			}
		} else {
			gl.Call("framebufferTexture2D", int(glFramebuffer), int(glDepthStencilAttach), int(glTexture2D), js.Null(), 0)
			gl.Call("framebufferTexture2D", int(glFramebuffer), int(glDepthAttachment), int(glTexture2D), js.Null(), 0)
		}
	}

	rows := targetH
	if renderOffscreen {
		rows = glRowsDown
	}
	gl.Call("viewport", 0, 0, targetW, targetH)
	gl.Call("depthRange", 0.0, 1.0)
	gl.Call("disable", int(glScissorTest))

	// Ensure write masks do not block clears.
	gl.Call("colorMask", true, true, true, true)
	gl.Call("depthMask", true)

	if !renderOffscreen {
		var bits uint32
		if len(pass.ColorAttachments) > 0 && pass.ColorAttachments[0].LoadOp == driver.GPULoadClear {
			r, g, bl, a := pass.ColorAttachments[0].ClearColor.Components()
			gl.Call("clearColor", r, g, bl, a)
			bits |= glColorBufferBit
		}
		if pass.DepthStencil != nil {
			if pass.DepthStencil.DepthLoadOp == driver.GPULoadClear {
				gl.Call("clearDepth", float64(pass.DepthStencil.ClearDepth))
				bits |= glDepthBufferBit
			}
			if b.hasStencil && pass.DepthStencil.StencilLoadOp == driver.GPULoadClear {
				gl.Call("clearStencil", int(pass.DepthStencil.ClearStencil))
				bits |= glStencilBufferBit
			}
		}
		if bits != 0 {
			gl.Call("clear", int(bits))
		}
	} else {
		for i, ca := range pass.ColorAttachments {
			if ca.LoadOp == driver.GPULoadClear {
				r, g, bl, a := ca.ClearColor.Components()
				gl.Call("clearBufferfv", int(glColorEnum), i, []any{r, g, bl, a})
			}
		}
		if pass.DepthStencil != nil && pass.DepthStencil.Texture != 0 {
			var bits uint32
			if pass.DepthStencil.DepthLoadOp == driver.GPULoadClear {
				gl.Call("clearDepth", float64(pass.DepthStencil.ClearDepth))
				bits |= glDepthBufferBit
			}
			if pass.DepthStencil.StencilLoadOp == driver.GPULoadClear {
				if dtex := b.textures[pass.DepthStencil.Texture]; dtex != nil && dtex.info.HasStencil {
					gl.Call("clearStencil", int(pass.DepthStencil.ClearStencil))
					bits |= glStencilBufferBit
				}
			}
			if bits != 0 {
				gl.Call("clear", int(bits))
			}
		}
	}

	if surfaceScratch {
		var loaded bool
		for i, ca := range pass.ColorAttachments {
			if ca.Texture != 0 || ca.LoadOp != driver.GPULoadLoad {
				continue
			}
			loaded = true
			b.loadSurfaceColor(i, passFBO, surfaceMSAA, targetW, targetH)
		}
		if loaded {
			gl.Call("bindFramebuffer", int(glFramebuffer), passFBO)
			if len(drawBufs) > 0 {
				gl.Call("drawBuffers", drawBufs)
			} else {
				gl.Call("drawBuffers", []any{int(glNone)})
			}
			gl.Call("viewport", 0, 0, targetW, targetH)
			gl.Call("depthMask", true)
		}
	}

	var (
		activePipe  *gl2Pipeline
		boundGroups = map[uint32]gl2BoundGroup{}
		boundVBs    = map[uint32]gl2BoundVB{}
		boundIB     gl2BoundIB
	)

	for _, c := range pass.Commands {
		switch c.Kind {
		case driver.GPUCmdSetViewport:
			gl.Call("viewport", int(c.F0), glViewportY(c.F1, c.F3, rows), int(c.F2), int(c.F3))
			gl.Call("depthRange", float64(c.F4), float64(c.F5))

		case driver.GPUCmdSetScissor:
			gl.Call("enable", int(glScissorTest))
			gl.Call("scissor", int(c.I0), glScissorY(c.I1, c.I3, rows), int(c.I2), int(c.I3))

		case driver.GPUCmdSetPipeline:
			p, ok := b.pipelines[c.ID]
			if !ok {
				continue
			}
			activePipe = p
			b.applyPipelineState(p, rows)

		case driver.GPUCmdSetBindGroup:
			boundGroups[c.Slot] = gl2BoundGroup{id: c.ID, dynamicOffsets: c.DynamicOffsets}

		case driver.GPUCmdSetVertexBuffer:
			boundVBs[c.Slot] = gl2BoundVB{id: c.ID, offset: c.Offset}

		case driver.GPUCmdSetIndexBuffer:
			boundIB = gl2BoundIB{id: c.ID, format: c.IndexFormat, offset: c.Offset}

		case driver.GPUCmdSetBlendConstant:
			gl.Call("blendColor", float64(c.F0), float64(c.F1), float64(c.F2), float64(c.F3))

		case driver.GPUCmdDraw:
			if activePipe == nil {
				continue
			}
			b.bindDrawState(activePipe, boundGroups, boundVBs, boundIB, false, 0, 0)
			mode := glPrimitiveMode(activePipe.desc.Primitive.Topology)
			gl.Call("drawArrays", int(mode), int(c.U1), int(c.U0))

		case driver.GPUCmdDrawIndexed:
			if activePipe == nil {
				continue
			}
			if !b.bindDrawState(activePipe, boundGroups, boundVBs, boundIB, true, c.I0, 0) {
				continue
			}
			mode := glPrimitiveMode(activePipe.desc.Primitive.Topology)
			idxType, elemBytes := glIndexType(boundIB.format)
			byteOff := boundIB.offset + uint64(c.U1)*elemBytes
			gl.Call("drawElements", int(mode), int(c.U0), int(idxType), int(byteOff))

		case driver.GPUCmdDrawInstanced:
			if activePipe == nil {
				continue
			}
			b.bindDrawState(activePipe, boundGroups, boundVBs, boundIB, false, 0, c.U3)
			mode := glPrimitiveMode(activePipe.desc.Primitive.Topology)
			gl.Call("drawArraysInstanced", int(mode), int(c.U2), int(c.U0), int(c.U1))

		case driver.GPUCmdDrawIndexedInstanced:
			if activePipe == nil {
				continue
			}
			if !b.bindDrawState(activePipe, boundGroups, boundVBs, boundIB, true, c.I0, c.U3) {
				continue
			}
			mode := glPrimitiveMode(activePipe.desc.Primitive.Topology)
			idxType, elemBytes := glIndexType(boundIB.format)
			byteOff := boundIB.offset + uint64(c.U2)*elemBytes
			gl.Call("drawElementsInstanced", int(mode), int(c.U0), int(idxType), int(byteOff), int(c.U1))

		case driver.GPUCmdDrawIndirect:
			if activePipe == nil {
				continue
			}
			buf, ok := b.buffers[c.ID]
			if !ok {
				continue
			}
			vertCount, instCount, firstVert, firstInst, ok := decodeDrawIndirectArgs(buf.shadow, c.Offset)
			if !ok || vertCount == 0 || instCount == 0 {
				continue
			}
			b.bindDrawState(activePipe, boundGroups, boundVBs, boundIB, false, 0, firstInst)
			mode := glPrimitiveMode(activePipe.desc.Primitive.Topology)
			gl.Call("drawArraysInstanced", int(mode), int(firstVert), int(vertCount), int(instCount))

		case driver.GPUCmdDrawIndexedIndirect:
			if activePipe == nil {
				continue
			}
			buf, ok := b.buffers[c.ID]
			if !ok {
				continue
			}
			idxCount, instCount, firstIdx, baseVert, firstInst, ok := decodeDrawIndexedIndirectArgs(buf.shadow, c.Offset)
			if !ok || idxCount == 0 || instCount == 0 {
				continue
			}
			if !b.bindDrawState(activePipe, boundGroups, boundVBs, boundIB, true, baseVert, firstInst) {
				continue
			}
			mode := glPrimitiveMode(activePipe.desc.Primitive.Topology)
			idxType, elemBytes := glIndexType(boundIB.format)
			byteOff := boundIB.offset + uint64(firstIdx)*elemBytes
			gl.Call("drawElementsInstanced", int(mode), int(idxCount), int(idxType), int(byteOff), int(instCount))
		}
	}

	// Perform MSAA resolve blits for offscreen attachments with ResolveTarget.
	if renderOffscreen {
		for _, ca := range pass.ColorAttachments {
			if ca.Texture == 0 || ca.ResolveTarget == 0 {
				continue
			}
			src := b.textures[ca.Texture]
			dst := b.textures[ca.ResolveTarget]
			if src == nil || dst == nil {
				continue
			}
			rfbo := b.ensureReadFBO()
			dfbo := b.ensureDrawFBO()
			gl.Call("bindFramebuffer", int(glReadFramebuffer), rfbo)
			b.attachTextureToFBO(glReadFramebuffer, glColorAttachment0, src, ca.MipLevel, ca.ArrayLayer)
			gl.Call("bindFramebuffer", int(glDrawFramebuffer), dfbo)
			b.attachTextureToFBO(glDrawFramebuffer, glColorAttachment0, dst, 0, 0)
			gl.Call("blitFramebuffer", 0, 0, int(src.desc.Width), int(src.desc.Height),
				0, 0, int(dst.desc.Width), int(dst.desc.Height), int(glColorBufferBit), int(glNearest))
			gl.Call("bindFramebuffer", int(glReadFramebuffer), b.target)
			gl.Call("bindFramebuffer", int(glDrawFramebuffer), b.target)
		}
		if surfaceScratch {
			for i, ca := range pass.ColorAttachments {
				if ca.Texture != 0 || ca.StoreOp == driver.GPUStoreDiscard {
					continue
				}
				b.storeSurfaceColor(i, passFBO, surfaceMSAA, targetW, targetH)
			}
		}
	}

	gl.Call("bindVertexArray", js.Null())
	gl.Call("bindFramebuffer", int(glFramebuffer), b.target)
}

// applyPipelineState makes p current in a pass whose target's glsl.RowsUniform is rows.
func (b *Backend) applyPipelineState(p *gl2Pipeline, rows int) {
	gl := b.gl
	gl.Call("useProgram", p.prog)
	gl.Call("uniform1i", p.rowsLoc, rows)

	// Face culling and winding order.
	gl.Call("frontFace", int(glFrontFace(p.desc.Primitive.FrontFace, rows)))
	if enabled, face := glCullFace(p.desc.Primitive.CullMode); enabled {
		gl.Call("enable", int(glCullFaceEnable))
		gl.Call("cullFace", int(face))
	} else {
		gl.Call("disable", int(glCullFaceEnable))
	}

	// Depth testing and polygon offset.
	if ds := p.desc.DepthStencil; ds != nil {
		gl.Call("enable", int(glDepthTest))
		gl.Call("depthFunc", int(glCompareFunc(ds.DepthCompare)))
		gl.Call("depthMask", ds.DepthWrite)
		if ds.DepthBias != 0 || ds.DepthBiasSlopeScale != 0 {
			gl.Call("enable", int(glPolygonOffsetFill))
			gl.Call("polygonOffset", float64(ds.DepthBiasSlopeScale), float64(ds.DepthBias))
		} else {
			gl.Call("disable", int(glPolygonOffsetFill))
		}
	} else {
		gl.Call("disable", int(glDepthTest))
		gl.Call("depthMask", false)
		gl.Call("disable", int(glPolygonOffsetFill))
	}

	// Blending and color write mask. The calls without an index set every draw buffer, so they also undo applyColorTargets.
	if len(p.desc.Targets) > 1 && b.drawBuffersIndexed.Truthy() {
		b.applyColorTargets(p.desc.Targets)
	} else if len(p.desc.Targets) > 0 {
		t0 := p.desc.Targets[0]
		mask := t0.WriteMask
		if mask == 0 {
			mask = driver.GPUColorWriteAll
		}
		gl.Call("colorMask",
			mask&driver.GPUColorWriteRed != 0,
			mask&driver.GPUColorWriteGreen != 0,
			mask&driver.GPUColorWriteBlue != 0,
			mask&driver.GPUColorWriteAlpha != 0,
		)
		if t0.Blend != nil {
			gl.Call("enable", int(glBlendEnable))
			gl.Call("blendFuncSeparate",
				int(glBlendFactor(t0.Blend.Color.SrcFactor)),
				int(glBlendFactor(t0.Blend.Color.DstFactor)),
				int(glBlendFactor(t0.Blend.Alpha.SrcFactor)),
				int(glBlendFactor(t0.Blend.Alpha.DstFactor)),
			)
			gl.Call("blendEquationSeparate",
				int(glBlendEq(t0.Blend.Color.Operation)),
				int(glBlendEq(t0.Blend.Alpha.Operation)),
			)
		} else {
			gl.Call("disable", int(glBlendEnable))
		}
	} else {
		gl.Call("colorMask", true, true, true, true)
		gl.Call("disable", int(glBlendEnable))
	}
}

// applyColorTargets sets the write mask and blend state of each draw buffer from its own target, through OES_draw_buffers_indexed.
func (b *Backend) applyColorTargets(targets []driver.GPUColorTargetState) {
	ext := b.drawBuffersIndexed
	for i, t := range targets {
		mask := t.WriteMask
		if mask == 0 {
			mask = driver.GPUColorWriteAll
		}
		ext.Call("colorMaskiOES", i,
			mask&driver.GPUColorWriteRed != 0,
			mask&driver.GPUColorWriteGreen != 0,
			mask&driver.GPUColorWriteBlue != 0,
			mask&driver.GPUColorWriteAlpha != 0,
		)
		if t.Blend == nil {
			ext.Call("disableiOES", int(glBlendEnable), i)
			continue
		}
		ext.Call("enableiOES", int(glBlendEnable), i)
		ext.Call("blendFuncSeparateiOES", i,
			int(glBlendFactor(t.Blend.Color.SrcFactor)),
			int(glBlendFactor(t.Blend.Color.DstFactor)),
			int(glBlendFactor(t.Blend.Alpha.SrcFactor)),
			int(glBlendFactor(t.Blend.Alpha.DstFactor)),
		)
		ext.Call("blendEquationSeparateiOES", i,
			int(glBlendEq(t.Blend.Color.Operation)),
			int(glBlendEq(t.Blend.Alpha.Operation)),
		)
	}
}

func (b *Backend) bindDrawState(
	p *gl2Pipeline,
	boundGroups map[uint32]gl2BoundGroup,
	boundVBs map[uint32]gl2BoundVB,
	boundIB gl2BoundIB,
	needIndex bool,
	baseVertex int32,
	firstInstance uint32,
) bool {
	gl := b.gl
	gl.Call("bindVertexArray", p.vao)

	// Bind vertex buffers and attributes into the pipeline's VAO.
	for slot, vbLayout := range p.desc.VertexBuffers {
		bvb, ok := boundVBs[uint32(slot)]
		if !ok {
			continue
		}
		buf, ok := b.buffers[bvb.id]
		if !ok {
			continue
		}
		gl.Call("bindBuffer", int(glArrayBuffer), buf.glBuf)
		divisor := 0
		extraOff := int64(0)
		if vbLayout.StepMode == driver.GPUStepInstance {
			divisor = int(max(vbLayout.StepRate, 1))
			extraOff = int64(firstInstance) * int64(vbLayout.Stride)
		} else if baseVertex != 0 {
			extraOff = int64(baseVertex) * int64(vbLayout.Stride)
		}
		for _, a := range vbLayout.Attributes {
			info := glVertexAttrInfo(a.Format)
			ptrOff := max(int64(bvb.offset)+int64(a.Offset)+extraOff, 0)
			gl.Call("enableVertexAttribArray", int(a.Location))
			if info.Integer {
				gl.Call("vertexAttribIPointer", int(a.Location), info.Components, int(info.GLType), int(vbLayout.Stride), int(ptrOff))
			} else {
				gl.Call("vertexAttribPointer", int(a.Location), info.Components, int(info.GLType), info.Normalized, int(vbLayout.Stride), int(ptrOff))
			}
			gl.Call("vertexAttribDivisor", int(a.Location), divisor)
		}
	}

	if needIndex {
		ibuf, ok := b.buffers[boundIB.id]
		if !ok {
			return false
		}
		gl.Call("bindBuffer", int(glElementArrayBuffer), ibuf.glBuf)
	}

	// Bind uniform buffers according to compiled uniform block slot table.
	for _, ub := range p.uniformBlocks {
		bgRef, ok := boundGroups[ub.Group]
		if !ok {
			continue
		}
		bg, ok := b.bindGroups[bgRef.id]
		if !ok {
			continue
		}
		entry, ok := bg.entries[ub.Binding]
		if !ok || entry.Buffer == 0 {
			continue
		}
		buf, ok := b.buffers[entry.Buffer]
		if !ok {
			continue
		}
		dynOff := uint64(0)
		if len(bgRef.dynamicOffsets) > 0 {
			if layout := b.layouts[bg.layoutID]; layout != nil {
				if dm := resolveDynamicOffsets(layout.Entries, bgRef.dynamicOffsets); dm != nil {
					dynOff = uint64(dm[ub.Binding])
				}
			}
		}
		offset := entry.Offset + dynOff
		size := entry.Size
		if size == 0 && offset < buf.size {
			size = buf.size - offset
		}
		if offset == 0 && (size == 0 || size == buf.size) {
			gl.Call("bindBufferBase", int(glUniformBuffer), int(ub.Slot), buf.glBuf)
		} else {
			gl.Call("bindBufferRange", int(glUniformBuffer), int(ub.Slot), buf.glBuf, int(offset), int(size))
		}
	}

	// Bind combined (texture, sampler) pairs on their assigned texture units.
	for _, sp := range p.samplerPairs {
		gl.Call("activeTexture", int(glTexture0+sp.Unit))
		var boundTex *gl2Texture
		if bgRef, ok := boundGroups[sp.TextureGroup]; ok {
			if bg, ok := b.bindGroups[bgRef.id]; ok {
				if te, ok := bg.entries[sp.TextureBinding]; ok && te.Texture != 0 {
					if tex, ok := b.textures[te.Texture]; ok && !tex.isRB {
						gl.Call("bindTexture", int(tex.target), tex.glTex)
						boundTex = tex
					}
				}
			}
		}
		boundSampler := false
		if bgRef, ok := boundGroups[sp.SamplerGroup]; ok {
			if bg, ok := b.bindGroups[bgRef.id]; ok {
				if se, ok := bg.entries[sp.SamplerBinding]; ok && se.Sampler != 0 {
					if samp, ok := b.samplers[se.Sampler]; ok {
						glSamp := samp.glSampler
						if boundTex != nil && boundTex.desc.MipLevels > 1 {
							glSamp = samp.glSamplerMip
						}
						gl.Call("bindSampler", int(sp.Unit), glSamp)
						boundSampler = true
					}
				}
			}
		}
		if !boundSampler {
			gl.Call("bindSampler", int(sp.Unit), js.Null())
		}
	}

	return true
}

func (b *Backend) execReadTexture(op driver.GPUResourceOp) {
	gl := b.gl
	gen := b.ctrl.Generation
	if op.ReadbackSurface {
		w, h := max(b.width, 1), max(b.height, 1)
		gl.Call("bindFramebuffer", int(glFramebuffer), b.target)
		arr := js.Global().Get("Uint8Array").New(w * h * 4)
		gl.Call("readPixels", 0, 0, w, h, int(glRGBA), int(glUnsignedByte), arr)
		pix := make([]byte, w*h*4)
		js.CopyBytesToGo(pix, arr)
		glFlipRowsRGBA(pix, w, h)
		b.report(&driver.GPUEvent{
			Kind:       driver.GPUEventReadback,
			Generation: gen,
			ReadbackID: op.ReadbackID,
			Pixels:     pix,
		})
		return
	}

	tex, ok := b.textures[op.ID]
	if !ok {
		b.report(&driver.GPUEvent{
			Kind:       driver.GPUEventReadback,
			Generation: gen,
			ReadbackID: op.ReadbackID,
			Message:    fmt.Sprintf("webgl2: readback texture %d not found", op.ID),
		})
		return
	}
	x, y := int(op.ReadbackRegion.X), int(op.ReadbackRegion.Y)
	rw, rh := int(op.ReadbackRegion.Width), int(op.ReadbackRegion.Height)
	texW := int(MipDim(tex.desc.Width, op.ReadbackRegion.MipLevel))
	texH := int(MipDim(tex.desc.Height, op.ReadbackRegion.MipLevel))
	if rw == 0 {
		rw = max(texW-x, 1)
	}
	if rh == 0 {
		rh = max(texH-y, 1)
	}

	fbo := b.ensureReadFBO()
	gl.Call("bindFramebuffer", int(glFramebuffer), fbo)
	layer := op.ReadbackRegion.ArrayLayer
	if tex.desc.Dimension == driver.GPUDim3D {
		layer = op.ReadbackRegion.Z
	}
	b.attachTextureToFBO(glFramebuffer, glColorAttachment0, tex, op.ReadbackRegion.MipLevel, layer)

	if status := gl.Call("checkFramebufferStatus", int(glFramebuffer)).Int(); status != int(glFramebufferComplete) {
		gl.Call("bindFramebuffer", int(glFramebuffer), b.target)
		b.report(&driver.GPUEvent{
			Kind:       driver.GPUEventReadback,
			Generation: gen,
			ReadbackID: op.ReadbackID,
			Message:    fmt.Sprintf("webgl2: this context cannot read back a %s texture", tex.desc.Format),
		})
		return
	}
	var pix []byte
	if tex.desc.Format.IsFloat() {
		pix = b.readFloatPixels(tex.desc.Format, x, y, rw, rh)
	} else {
		arr := js.Global().Get("Uint8Array").New(rw * rh * 4)
		gl.Call("readPixels", x, y, rw, rh, int(glRGBA), int(glUnsignedByte), arr)
		pix = make([]byte, rw*rh*4)
		js.CopyBytesToGo(pix, arr)
	}
	gl.Call("bindFramebuffer", int(glFramebuffer), b.target)
	b.report(&driver.GPUEvent{
		Kind:       driver.GPUEventReadback,
		Generation: gen,
		ReadbackID: op.ReadbackID,
		Pixels:     pix,
	})
}

// readFloatPixels reads the bound framebuffer, which WebGL returns as four 32-bit floats for every float format, as format stores it.
func (b *Backend) readFloatPixels(format driver.GPUTextureFormat, x, y, w, h int) []byte {
	arr := js.Global().Get("Float32Array").New(w * h * 4)
	b.gl.Call("readPixels", x, y, w, h, int(glRGBA), int(glFloat), arr)
	raw := make([]byte, w*h*16)
	js.CopyBytesToGo(raw, js.Global().Get("Uint8Array").New(arr.Get("buffer")))
	bpp := driver.GPUReadbackBytesPerPixel(format)
	pix := make([]byte, w*h*bpp)
	for row := range h {
		for col := range w {
			var c [4]float32
			for i := range c {
				c[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[((row*w+col)*4+i)*4:]))
			}
			driver.EncodeGPUReadbackPixel(pix[(row*w+col)*bpp:], format, c)
		}
	}
	return pix
}

func (b *Backend) clearGLObjectMaps() {
	clear(b.buffers)
	clear(b.textures)
	clear(b.samplers)
	clear(b.layouts)
	clear(b.bindGroups)
	clear(b.pipelines)
	b.drawBases.Lost()
	b.passFBO = js.Undefined()
	b.passFBOColorCount = 0
	b.readFBO = js.Undefined()
	b.drawFBO = js.Undefined()
	b.surfaceColors = nil
	b.surfaceBlitTex = js.Undefined()
	b.surfaceBlitW, b.surfaceBlitH = 0, 0
	b.surfaceBlitProg = js.Undefined()
	b.surfaceBlitVAO = js.Undefined()
}

// Destroy deletes what the backend made in its context, and loses the context unless it is shared.
func (b *Backend) Destroy() {
	if b.destroyed {
		return
	}
	b.destroyed = true
	b.cancelTimingPoll()
	if b.hasTimingPollFn {
		b.timingPollFunc.Release()
		b.hasTimingPollFn = false
	}
	for fn := range b.pendingFuncs {
		fn.Release()
	}
	clear(b.pendingFuncs)
	if b.gl.Truthy() {
		gl := b.gl
		for _, tf := range b.pendingTimings {
			for _, p := range tf.passes {
				if p.query.Truthy() {
					gl.Call("deleteQuery", p.query)
				}
			}
		}
		b.pendingTimings = nil
		for id, buf := range b.buffers {
			gl.Call("deleteBuffer", buf.glBuf)
			delete(b.buffers, id)
		}
		for id, tex := range b.textures {
			if tex.isRB {
				gl.Call("deleteRenderbuffer", tex.glRB)
			} else {
				gl.Call("deleteTexture", tex.glTex)
			}
			delete(b.textures, id)
		}
		for id, s := range b.samplers {
			gl.Call("deleteSampler", s.glSampler)
			gl.Call("deleteSampler", s.glSamplerMip)
			delete(b.samplers, id)
		}
		for id, p := range b.pipelines {
			gl.Call("deleteProgram", p.prog)
			gl.Call("deleteVertexArray", p.vao)
			delete(b.pipelines, id)
		}
		if b.passFBO.Truthy() {
			gl.Call("deleteFramebuffer", b.passFBO)
		}
		if b.readFBO.Truthy() {
			gl.Call("deleteFramebuffer", b.readFBO)
		}
		if b.drawFBO.Truthy() {
			gl.Call("deleteFramebuffer", b.drawFBO)
		}
		for i := range b.surfaceColors {
			if !b.surfaceColors[i].obj.Truthy() {
				continue
			}
			if b.surfaceColors[i].isRB {
				gl.Call("deleteRenderbuffer", b.surfaceColors[i].obj)
			} else {
				gl.Call("deleteTexture", b.surfaceColors[i].obj)
			}
		}
		if b.surfaceBlitTex.Truthy() {
			gl.Call("deleteTexture", b.surfaceBlitTex)
		}
		if b.surfaceBlitProg.Truthy() {
			gl.Call("deleteProgram", b.surfaceBlitProg)
		}
		if b.surfaceBlitVAO.Truthy() {
			gl.Call("deleteVertexArray", b.surfaceBlitVAO)
		}
		if !b.shared {
			if lose := gl.Call("getExtension", "WEBGL_lose_context"); lose.Truthy() {
				lose.Call("loseContext")
			}
		}
		b.gl = js.Undefined()
	}
	b.clearGLObjectMaps()
}

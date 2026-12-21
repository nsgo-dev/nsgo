//go:build darwin

package apple

import (
	"fmt"
	"image"
	"math"
	"strings"
	"structs"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/canvasshade"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/msl"
)

// A canvas op that shades with a program (canvasshade) renders its pass
// with Metal into a texture of its own, which a blit copies into a buffer
// the CPU reads once the GPU finished, and draws the pixels as an image
// in the context's device space, under the clip, the alpha, the operator
// and the shadow Core Graphics keeps. Each program compiles once for the
// process on a goroutine, as a shader view's does; a canvas that drew
// before its program was ready draws again once it is.

// shadeCanvas runs a shaded op, set by EnableCanvasShaders: unset leaves
// DrawShader out and draws shaded images plain.
var shadeCanvas driver.Service[func(p *player, op *driver.DrawOp) bool]

// EnableCanvasShaders links the Metal path of canvas ops that shade with
// programs.
func EnableCanvasShaders() {
	shadeCanvas.Enable((*player).shade)
}

// shaded runs op through its program when it shades with one, reporting
// whether it did; a false report draws an image op plain.
func (p *player) shaded(op *driver.DrawOp) bool {
	fn, ok := shadeCanvas.Get()
	return ok && canvasshade.Shades(p.drawing, op) && fn(p, op)
}

// canvasPipeline is a program compiled for canvas passes: its pipeline
// state, 0 until ready or when it failed, and where its lanes lie.
type canvasPipeline struct {
	state    objc.ID
	ready    bool
	offsets  []int
	types    []shaderir.BasicType
	size     int
	textures int
	waiting  map[any]func()
	// compiled is closed once state and ready are set.
	compiled chan struct{}
}

// canvasPipelines holds each program's pipeline. canvasPipelinesMu guards it and its pipelines' state, ready and waiting: a windowless render (RenderDrawing) shades on its caller's goroutine while views shade on the main thread.
var (
	canvasPipelines   = map[*driver.ShaderProgram]*canvasPipeline{}
	canvasPipelinesMu sync.Mutex
)

// canvasPipeline returns prog's pipeline once it has compiled, or nil while it compiles, after which a view's canvas draws again. A windowless render has no redraw to come back with, so it waits for the compile.
func (p *player) canvasPipeline(prog *driver.ShaderProgram) *canvasPipeline {
	canvasPipelinesMu.Lock()
	pipe := canvasPipelines[prog]
	if pipe == nil {
		pipe = compileCanvasMetal(prog)
		canvasPipelines[prog] = pipe
	}
	if pipe.ready {
		canvasPipelinesMu.Unlock()
		return pipe
	}
	if p.host.image == nil {
		if p.host.Redraw != nil {
			pipe.waiting[p.host.Owner] = p.host.Redraw
		}
		canvasPipelinesMu.Unlock()
		return nil
	}
	canvasPipelinesMu.Unlock()
	<-pipe.compiled
	return pipe
}

func (p *player) shade(op *driver.DrawOp) bool {
	if !loadMetal() {
		return false
	}
	sh := driver.PaintShader(op.Shader)
	pipe := p.canvasPipeline(sh.Program)
	if pipe == nil {
		p.waited = true
		return true
	}
	if pipe.state == 0 {
		return false
	}
	var first *shadeImage
	var size canvasshade.Image
	if op.Kind != driver.DrawShader {
		imgSrc := p.drawing.Image(op)
		if imgSrc == nil {
			return false
		}
		first = p.shadeImage(*imgSrc)
		if first == nil {
			return true
		}
		defer first.done()
		size = canvasshade.Image{W: float64(first.points.Width), H: float64(first.points.Height),
			PixelsW: float64(first.w), PixelsH: float64(first.h)}
	}
	ctm := ffi.CGContextGetCTM(p.ctx)
	m := canvasshade.Affine{A: ctm.A, B: ctm.B, C: ctm.C, D: ctm.D, E: ctm.X, F: ctm.Y}
	clip := ffi.CGContextGetClipBoundingBox(p.ctx)
	x0, y0 := math.Inf(1), math.Inf(1)
	x1, y1 := math.Inf(-1), math.Inf(-1)
	for _, c := range [4][2]float64{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
		x, y := m.Apply(clip.Origin.X+c[0]*clip.Size.Width, clip.Origin.Y+c[1]*clip.Size.Height)
		x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
	}
	bounds := image.Rect(int(math.Floor(x0)), int(math.Floor(y0)), int(math.Ceil(x1)), int(math.Ceil(y1)))
	pass, ok := canvasshade.Plan(p.drawing, op, m, bounds, size)
	if !ok {
		return true
	}
	textures := make([]objc.ID, pipe.textures)
	sizes := make([][2]float64, pipe.textures)
	for i := range textures {
		textures[i] = blankTexture()
		if i == 0 && first != nil {
			textures[i], sizes[i] = first.tex, [2]float64{float64(first.w), float64(first.h)}
			continue
		}
		if pass.HasImage(i) {
			if img := p.shadeImage(pass.Images[i]); img != nil {
				defer img.done()
				textures[i], sizes[i] = img.tex, [2]float64{float64(img.w), float64(img.h)}
			}
		}
	}
	lanes := pass.Lanes(pipe.textures, func(i int) (float64, float64) { return sizes[i][0], sizes[i][1] })
	buf := make([]byte, pipe.size)
	shaderir.PutLanes(buf, pipe.offsets, pipe.types, lanes, 1)
	w, h := pass.Bounds.Dx(), pass.Bounds.Dy()
	img := renderCanvasPass(pipe.state, w, h, pass.Pack(nil, false), len(pass.Vertices), buf, textures)
	if img == 0 {
		return true
	}
	defer Release(img)
	ffi.CGContextSaveGState(p.ctx)
	ffi.CGContextConcatCTM(p.ctx, invert(ctm))
	p.drawImage(img, float64(pass.Bounds.Min.X), float64(pass.Bounds.Min.Y), float64(w), float64(h), driver.ImageSamplingNearest)
	ffi.CGContextRestoreGState(p.ctx)
	return true
}

// shadeImage is an image a pass reads, as a Metal texture of w by h
// pixels and its size in points; done lets a texture made for the pass
// alone go.
type shadeImage struct {
	tex    objc.ID
	w, h   int
	points driver.Size
	owned  bool
}

func (s *shadeImage) done() {
	if s.owned {
		ffi.Send(s.tex, selRelease)
	}
}

// shadeImage returns src's texture, kept with the canvas image while it
// stays, or nil while it loads.
func (p *player) shadeImage(src driver.ImageSource) *shadeImage {
	if src.Offscreen != nil {
		img, width, height, points, waited := offscreenImage(src, p.host)
		p.waited = p.waited || waited
		if img == 0 {
			return nil
		}
		defer Release(img)
		t := textureOf(img, int(width), int(height))
		if t == 0 {
			return nil
		}
		return &shadeImage{tex: t, w: int(width), h: int(height), points: points, owned: true}
	}
	var im *loadedImage
	if p.host.image != nil {
		im = p.host.image(src, p.host.Ratio)
	} else if load, ok := canvasImageLoader.Get(); ok {
		im = load(src, p.host)
	}
	if !im.ready() {
		p.waited = p.waited || im == nil || !im.failed
		return nil
	}
	var w, h int
	if im.image != 0 {
		w, h = int(ffi.CGImageGetWidth(im.image)), int(ffi.CGImageGetHeight(im.image))
	} else {
		w, h = int(im.width), int(im.height)
	}
	if im.metal == 0 {
		im.metal = textureOf(im.image, w, h)
		if im.metal == 0 {
			return nil
		}
	}
	return &shadeImage{tex: im.metal, w: w, h: h, points: im.points}
}

// renderCanvasPass draws count vertices with state into a transparent
// BGRA texture w by h and returns its pixels as an image, premultiplied,
// or 0.
func renderCanvasPass(state objc.ID, w, h int, vertices []float32, count int, uniforms []byte, textures []objc.ID) (img uintptr) {
	withPool(func() { img = encodeCanvasPass(state, w, h, vertices, count, uniforms, textures) })
	return img
}

func encodeCanvasPass(state objc.ID, w, h int, vertices []float32, count int, uniforms []byte, textures []objc.ID) uintptr {
	dev, queue, _ := retainMetalDeviceAndQueue()
	if dev == 0 || queue == 0 {
		if queue != 0 {
			ffi.Send(queue, selRelease)
		}
		if dev != 0 {
			ffi.Send(dev, selRelease)
		}
		return 0
	}
	defer ffi.Send(dev, selRelease)
	defer ffi.Send(queue, selRelease)
	desc := ffi.GetIDOfUintUintUintBool(objc.ID(Class("MTLTextureDescriptor")), sel("texture2DDescriptorWithPixelFormat:width:height:mipmapped:"), uint(mtlPixelFormatBGRA8Unorm), uint(w), uint(h), false)
	const usageShaderRead, usageRenderTarget, storagePrivate = 1, 4, 2
	ffi.SendUint(desc, sel("setUsage:"), uint(usageShaderRead|usageRenderTarget))
	ffi.SendUint(desc, sel("setStorageMode:"), uint(storagePrivate))
	target := ffi.GetIDOfID(dev, sel("newTextureWithDescriptor:"), desc)
	if target == 0 {
		return 0
	}
	defer ffi.Send(target, selRelease)
	row := w * 4
	out := ffi.GetIDOfUintUint(dev, sel("newBufferWithLength:options:"), uint(row*h), uint(0))
	if out == 0 {
		return 0
	}
	defer ffi.Send(out, selRelease)
	pass := ffi.GetID(objc.ID(Class("MTLRenderPassDescriptor")), sel("renderPassDescriptor"))
	att := ffi.GetIDOfUint(ffi.GetID(pass, selColorAttachments), selObjectAtIndexedSubscript, uint(0))
	ffi.SendID(att, sel("setTexture:"), target)
	ffi.SendUint(att, sel("setLoadAction:"), uint(mtlLoadActionClear))
	ffi.SendUint(att, sel("setStoreAction:"), uint(mtlStoreActionStore))
	sendMtlClearColor(att, sel("setClearColor:"), mtlClearColor{})
	cb := ffi.GetID(queue, sel("commandBuffer"))
	enc := ffi.GetIDOfID(cb, sel("renderCommandEncoderWithDescriptor:"), pass)
	ffi.SendID(enc, sel("setRenderPipelineState:"), state)
	vbytes := len(vertices) * 4
	var vbuf, ubuf objc.ID
	if vbytes <= mtlMaxBytes {
		ffi.SendPtrUintUint(enc, sel("setVertexBytes:length:atIndex:"), unsafe.Pointer(&vertices[0]), uint(vbytes), uint(1))
	} else {
		vbuf = ffi.GetIDOfPtrUintUint(dev, sel("newBufferWithBytes:length:options:"), unsafe.Pointer(&vertices[0]), uint(vbytes), uint(0))
		ffi.SendIDUintUint(enc, sel("setVertexBuffer:offset:atIndex:"), vbuf, uint(0), uint(1))
		defer ffi.Send(vbuf, selRelease)
	}
	if len(uniforms) <= mtlMaxBytes {
		ffi.SendPtrUintUint(enc, sel("setFragmentBytes:length:atIndex:"), unsafe.Pointer(&uniforms[0]), uint(len(uniforms)), uint(0))
	} else {
		ubuf = ffi.GetIDOfPtrUintUint(dev, sel("newBufferWithBytes:length:options:"), unsafe.Pointer(&uniforms[0]), uint(len(uniforms)), uint(0))
		ffi.SendIDUintUint(enc, sel("setFragmentBuffer:offset:atIndex:"), ubuf, uint(0), uint(0))
		defer ffi.Send(ubuf, selRelease)
	}
	for i, t := range textures {
		ffi.SendIDUint(enc, sel("setFragmentTexture:atIndex:"), t, uint(i))
	}
	ffi.SendUintUintUint(enc, sel("drawPrimitives:vertexStart:vertexCount:"), uint(mtlPrimitiveTypeTriangle), uint(0), uint(count))
	ffi.Send(enc, sel("endEncoding"))
	blit := ffi.GetID(cb, sel("blitCommandEncoder"))
	sendIDUintUintMtlOriginMtlSizeIDUintUintUint(blit, sel("copyFromTexture:sourceSlice:sourceLevel:sourceOrigin:sourceSize:toBuffer:destinationOffset:destinationBytesPerRow:destinationBytesPerImage:"), target, uint(0), uint(0), mtlOrigin{}, mtlSize{W: uint(w), H: uint(h), D: 1}, out, uint(0), uint(row), uint(row*h))
	ffi.Send(blit, sel("endEncoding"))
	ffi.Send(cb, sel("commit"))
	ffi.Send(cb, sel("waitUntilCompleted"))
	data := ffi.GetPtr(out, sel("contents"))
	if data == nil {
		return 0
	}
	// bgraImage copies the pixels, so the buffer can go.
	return bgraImage(unsafe.Slice((*byte)(data), row*h), w, h)
}

// mtlOrigin and mtlSize are MTLOrigin and MTLSize.
type (
	mtlOrigin struct {
		_       structs.HostLayout
		X, Y, Z uint
	}
	mtlSize struct {
		_       structs.HostLayout
		W, H, D uint
	}
)

// metalCanvasMain is the stage a canvas pass runs the program's fragment
// function in: the vertices' clip positions, and dst, pos and the color
// they carry, which multiplies the program's.
const metalCanvasMain = `
struct NsgoCanvasOut {
	float4 position [[position]];
	float2 dst;
	float2 pos;
	float4 color;
};

vertex NsgoCanvasOut nsgoCanvasVertex(uint vid [[vertex_id]], constant float *v [[buffer(1)]]) {
	constant float *p = v + vid * 10;
	NsgoCanvasOut out;
	out.position = float4(p[0], p[1], 0.0, 1.0);
	out.dst = float2(p[2], p[3]);
	out.pos = float2(p[4], p[5]);
	out.color = float4(p[6], p[7], p[8], p[9]);
	return out;
}

fragment float4 nsgoCanvasFragment(NsgoCanvasOut in [[stage_in]], constant Uniforms& uniforms [[buffer(0)]]{{params}}) {
	return nsgoShader(uniforms{{args}}, float4(in.dst, 0.0, 1.0), in.pos) * in.color;
}
`

// compileCanvasMetal translates prog for canvas passes and compiles it on
// a goroutine, drawing again the canvases waiting for it once it is
// ready.
func compileCanvasMetal(prog *driver.ShaderProgram) *canvasPipeline {
	p := &canvasPipeline{waiting: map[any]func(){}, compiled: make(chan struct{})}
	ir := prog.IR
	p.offsets, p.size = msl.UniformLanes(ir)
	p.size = max(p.size, 16)
	p.types = ir.LaneTypes()
	p.textures = ir.TextureCount
	var params, args strings.Builder
	for i := range ir.TextureCount {
		fmt.Fprintf(&params, ", texture2d<float> T%[1]d [[texture(%[1]d)]]", i)
		fmt.Fprintf(&args, ", T%d", i)
	}
	src := msl.Fragment(ir, "nsgoShader") +
		strings.NewReplacer("{{params}}", params.String(), "{{args}}", args.String()).Replace(metalCanvasMain)
	go withPool(func() {
		state, err := canvasPipelineState(src)
		if err != "" {
			logging.Errorf("nsgo: canvas shader: Metal: %s", err)
		}
		canvasPipelinesMu.Lock()
		p.state, p.ready = state, true
		waiting := p.waiting
		p.waiting = nil
		close(p.compiled)
		canvasPipelinesMu.Unlock()
		if len(waiting) > 0 {
			OnMain(func() {
				for _, fn := range waiting {
					fn()
				}
			})
		}
	})
	return p
}

// canvasPipelineState compiles src into a pipeline state that blends
// premultiplied colors source over, or returns Metal's error.
func canvasPipelineState(src string) (objc.ID, string) {
	dev, _ := retainMetalDevice()
	if dev == 0 {
		return 0, "no Metal device"
	}
	defer ffi.Send(dev, selRelease)
	var errObj objc.ID
	lib := ffi.GetIDOfIDIDPtr(dev, sel("newLibraryWithSource:options:error:"), NSString(src), objc.ID(0), unsafe.Pointer(&errObj))
	if lib == 0 {
		return 0, errorText(errObj)
	}
	defer ffi.Send(lib, selRelease)
	vertex := ffi.GetIDOfID(lib, sel("newFunctionWithName:"), NSString("nsgoCanvasVertex"))
	fragment := ffi.GetIDOfID(lib, sel("newFunctionWithName:"), NSString("nsgoCanvasFragment"))
	defer ffi.Send(vertex, selRelease)
	defer ffi.Send(fragment, selRelease)
	desc := ffi.GetID(objc.ID(Class("MTLRenderPipelineDescriptor")), selNew)
	defer ffi.Send(desc, selRelease)
	ffi.SendID(desc, sel("setVertexFunction:"), vertex)
	ffi.SendID(desc, sel("setFragmentFunction:"), fragment)
	att := ffi.GetIDOfUint(ffi.GetID(desc, selColorAttachments), selObjectAtIndexedSubscript, uint(0))
	ffi.SendUint(att, sel("setPixelFormat:"), uint(mtlPixelFormatBGRA8Unorm))
	const one, oneMinusSourceAlpha = 1, 5
	ffi.SendBool(att, sel("setBlendingEnabled:"), true)
	ffi.SendUint(att, sel("setSourceRGBBlendFactor:"), uint(one))
	ffi.SendUint(att, sel("setSourceAlphaBlendFactor:"), uint(one))
	ffi.SendUint(att, sel("setDestinationRGBBlendFactor:"), uint(oneMinusSourceAlpha))
	ffi.SendUint(att, sel("setDestinationAlphaBlendFactor:"), uint(oneMinusSourceAlpha))
	errObj = 0
	state := ffi.GetIDOfIDPtr(dev, sel("newRenderPipelineStateWithDescriptor:error:"), desc, unsafe.Pointer(&errObj))
	if state == 0 {
		return 0, errorText(errObj)
	}
	return state, ""
}

func sendIDUintUintMtlOriginMtlSizeIDUintUintUint(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uint, a2 uint, a3 mtlOrigin, a4 mtlSize, a5 objc.ID, a6 uint, a7 uint, a8 uint) {
	ffi.SendIDUintUintWords3Words3IDUintUintUint(id, sel, a0, a1, a2, *(*ffi.Words3)(unsafe.Pointer(&a3)), *(*ffi.Words3)(unsafe.Pointer(&a4)), a5, a6, a7, a8)
}

func sendIDUintUintUintMtlSizeIDUintUintMtlOrigin(id objc.ID, sel objc.SEL, a0 objc.ID, a1 uint, a2 uint, a3 uint, a4 mtlSize, a5 objc.ID, a6 uint, a7 uint, a8 mtlOrigin) {
	ffi.SendIDUintUintUintWords3IDUintUintWords3(id, sel, a0, a1, a2, a3, *(*ffi.Words3)(unsafe.Pointer(&a4)), a5, a6, a7, *(*ffi.Words3)(unsafe.Pointer(&a8)))
}

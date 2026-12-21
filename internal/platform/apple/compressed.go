//go:build darwin

package apple

import (
	"encoding/binary"
	"errors"
	"image"
	"math"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/canvasshade"
)

// forceAppleCompressedCPUFallback forces compressed images through the one-time
// CPU RGBA fallback path even on Metal GPUs that support the format natively.
// Used by unit tests to verify both native GPU and CPU fallback paths on Apple Silicon.
var forceAppleCompressedCPUFallback bool

// uploadCompressedMetal uploads c directly into a private block-compressed MTLTexture
// without expanding its blocks to RGBA. Returns 0 when Metal is unavailable or the
// device does not natively support c.Format.
func uploadCompressedMetal(c *driver.CompressedImage) objc.ID {
	if c == nil || forceAppleCompressedCPUFallback || !c.Format.Valid() || c.Width == 0 || c.Height == 0 || c.LevelCount() == 0 {
		return 0
	}
	gpuFmt := driver.CompressedGPUFormat(c.Format)
	if !appleSupportsCompressedFormat(gpuFmt) {
		return 0
	}
	mtlFmt := gpuPixelFormat(gpuFmt)
	if mtlFmt == 0 {
		return 0
	}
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
	var tex objc.ID
	withPool(func() {
		nLevels := c.LevelCount()
		desc := ffi.GetID(objc.ID(Class("MTLTextureDescriptor")), selNew)
		defer ffi.Send(desc, selRelease)
		ffi.SendUint(desc, sel("setTextureType:"), uint(mtlTextureType2D))
		ffi.SendUint(desc, sel("setPixelFormat:"), mtlFmt)
		ffi.SendUint(desc, sel("setWidth:"), uint(c.Width))
		ffi.SendUint(desc, sel("setHeight:"), uint(c.Height))
		ffi.SendUint(desc, sel("setMipmapLevelCount:"), uint(nLevels))
		ffi.SendUint(desc, sel("setUsage:"), uint(mtlTextureUsageShaderRead))
		ffi.SendUint(desc, sel("setStorageMode:"), uint(mtlStorageModePrivate))
		t := ffi.GetIDOfID(dev, sel("newTextureWithDescriptor:"), desc)
		if t == 0 {
			return
		}
		cb := ffi.GetID(queue, sel("commandBuffer"))
		blit := ffi.GetID(cb, sel("blitCommandEncoder"))
		bw, bh := gpuFmt.BlockSize()
		bpb := gpuFmt.BytesPerBlock()
		var staged []objc.ID
		okAll := true
		for i := range nLevels {
			lv, ok := c.Level(i)
			if !ok {
				okAll = false
				break
			}
			packed, err := driver.PackCompressedBlocks(gpuFmt, lv.Width, lv.Height, driver.GPUDataLayout{BytesPerRow: lv.BytesPerRow}, lv.Data)
			if err != nil || len(packed) == 0 {
				okAll = false
				break
			}
			blocksX := (lv.Width + bw - 1) / bw
			blocksY := (lv.Height + bh - 1) / bh
			stride := blocksX * bpb
			buf := ffi.GetIDOfPtrUintUint(dev, sel("newBufferWithBytes:length:options:"), unsafe.Pointer(&packed[0]), uint(len(packed)), uint(0))
			if buf == 0 {
				okAll = false
				break
			}
			staged = append(staged, buf)
			sendIDUintUintUintMtlSizeIDUintUintMtlOrigin(blit, sel("copyFromBuffer:sourceOffset:sourceBytesPerRow:sourceBytesPerImage:sourceSize:toTexture:destinationSlice:destinationLevel:destinationOrigin:"), buf, uint(0), uint(stride), uint(stride*blocksY), mtlSize{W: uint(lv.Width), H: uint(lv.Height), D: 1}, t, uint(0), uint(i), mtlOrigin{})
		}
		ffi.Send(blit, sel("endEncoding"))
		ffi.Send(cb, sel("commit"))
		ffi.Send(cb, sel("waitUntilCompleted"))
		for _, buf := range staged {
			ffi.Send(buf, selRelease)
		}
		if !okAll {
			ffi.Send(t, selRelease)
			return
		}
		tex = t
	})
	return tex
}

// decodeCompressed decodes c into a CGImage (used for Image views and as the
// one-time CPU fallback when the GPU does not support c.Format).
func decodeCompressed(c *driver.CompressedImage, r request) (decoded, error) {
	if c == nil || !c.Format.Valid() || c.Width == 0 || c.Height == 0 {
		return decoded{}, errors.New("apple: invalid compressed image")
	}
	scale := max(r.scale, 1)
	w, h := float64(c.Width), float64(c.Height)
	rgba, err := driver.DecodeCompressedImageToRGBA(c)
	if err != nil {
		return decoded{}, err
	}
	cg := rgbaImage(rgba.Pix, rgba.Rect.Dx(), rgba.Rect.Dy())
	if cg == 0 {
		return decoded{}, errors.New("apple: cannot create compressed fallback image")
	}
	if r.blur > 0 {
		radius := r.blur * max(r.ratio, 1)
		if out := blur(cg, radius); out != 0 {
			Release(cg)
			cg = out
		}
	}
	return decoded{
		image:  cg,
		width:  w,
		height: h,
		scale:  scale,
		points: pointsOf(w, h, scale),
	}, nil
}

// canvasCompressed loads a CompressedImage for canvas drawing: uploads directly to
// a compressed Metal texture when supported (zero RGBA expansion), or decodes once
// to a CGImage otherwise.
func loadCompressedCanvas(im *loadedImage, c *driver.CompressedImage, scale float64, declaredSize driver.Size) error {
	if c == nil || !c.Format.Valid() || c.Width == 0 || c.Height == 0 || c.LevelCount() == 0 {
		return errors.New("apple: invalid compressed image")
	}
	if scale <= 0 {
		scale = 1
	}
	pts := pointsOf(float64(c.Width), float64(c.Height), scale)
	if declaredSize.Width > 0 && declaredSize.Height > 0 {
		pts = declaredSize
	}
	if tex := uploadCompressedMetal(c); tex != 0 {
		im.metal = tex
		im.width = float64(c.Width)
		im.height = float64(c.Height)
		im.points = pts
		im.bytes = c.ByteSize()
		im.compressedFormat = driver.CompressedGPUFormat(c.Format)
		im.premultiplied = c.Premultiplied
		return nil
	}
	d, err := decodeCompressed(c, request{scale: scale})
	if err != nil {
		return err
	}
	im.image = d.image
	im.width = d.width
	im.height = d.height
	im.points = pts
	im.bytes = c.ByteSize()
	return nil
}

// Built-in Metal pipeline for rendering compressed textures (DrawImage*, DrawAtlas,
// DrawVertices) directly into the canvas without expanding the atlas to RGBA.
const metalCompressedCanvasSrc = `
#include <metal_stdlib>
using namespace metal;

struct NsgoCompUniforms {
	float2 texSize;
	uint flags; // bit 0: premultiply RGB by alpha; bit 1: linear->sRGB; bit 2: nearest
	uint pad;
};

struct NsgoCompOut {
	float4 position [[position]];
	float2 uv;
	float4 color;
};

static float nsgoLinearToSRGB1(float c) {
	c = clamp(c, 0.0f, 1.0f);
	return c <= 0.0031308f ? c * 12.92f : 1.055f * pow(c, 1.0f / 2.4f) - 0.055f;
}

vertex NsgoCompOut nsgoCompVertex(uint vid [[vertex_id]], constant float *v [[buffer(1)]], constant NsgoCompUniforms &u [[buffer(0)]]) {
	constant float *p = v + vid * 10;
	NsgoCompOut out;
	out.position = float4(p[0], p[1], 0.0f, 1.0f);
	out.uv = float2(p[2], p[3]) / max(u.texSize, float2(1.0f));
	out.color = float4(p[6], p[7], p[8], p[9]);
	return out;
}

fragment float4 nsgoCompFragment(NsgoCompOut in [[stage_in]], constant NsgoCompUniforms &u [[buffer(0)]], texture2d<float> tex [[texture(0)]]) {
	constexpr sampler sLinear(address::clamp_to_edge, filter::linear, mip_filter::linear);
	constexpr sampler sNearest(address::clamp_to_edge, filter::nearest, mip_filter::nearest);
	float4 c = (u.flags & 4u) != 0u ? tex.sample(sNearest, in.uv) : tex.sample(sLinear, in.uv);
	if ((u.flags & 2u) != 0u) {
		c.rgb = float3(nsgoLinearToSRGB1(c.r), nsgoLinearToSRGB1(c.g), nsgoLinearToSRGB1(c.b));
	}
	if ((u.flags & 1u) != 0u) {
		c.rgb *= c.a;
	}
	return c * in.color;
}
`

var (
	compCanvasPipeMu    sync.Mutex
	compCanvasPipeGen   uint64
	compCanvasPipeTried bool
	compCanvasPipe      objc.ID
)

func resetCompressedCanvasPipeline() {
	compCanvasPipeMu.Lock()
	old := compCanvasPipe
	compCanvasPipe = 0
	compCanvasPipeGen = 0
	compCanvasPipeTried = false
	compCanvasPipeMu.Unlock()
	if old != 0 {
		ffi.Send(old, selRelease)
	}
}

func compressedCanvasPipeline() objc.ID {
	dev, gen := retainMetalDevice()
	if dev == 0 {
		return 0
	}
	defer ffi.Send(dev, selRelease)
	compCanvasPipeMu.Lock()
	if compCanvasPipeTried && compCanvasPipeGen == gen {
		state := compCanvasPipe
		if state != 0 {
			ffi.Send(state, selRetain)
		}
		compCanvasPipeMu.Unlock()
		return state
	}
	compCanvasPipeMu.Unlock()

	var built objc.ID
	withPool(func() {
		var errObj objc.ID
		lib := ffi.GetIDOfIDIDPtr(dev, sel("newLibraryWithSource:options:error:"), NSString(metalCompressedCanvasSrc), objc.ID(0), unsafe.Pointer(&errObj))
		if lib == 0 {
			logging.Errorf("nsgo: compressed canvas: Metal compile: %s", errorText(errObj))
			return
		}
		defer ffi.Send(lib, selRelease)
		vertex := ffi.GetIDOfID(lib, sel("newFunctionWithName:"), NSString("nsgoCompVertex"))
		fragment := ffi.GetIDOfID(lib, sel("newFunctionWithName:"), NSString("nsgoCompFragment"))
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
			logging.Errorf("nsgo: compressed canvas: Metal pipeline: %s", errorText(errObj))
			return
		}
		built = state
	})

	compCanvasPipeMu.Lock()
	if compCanvasPipeTried && compCanvasPipeGen == gen {
		state := compCanvasPipe
		if state != 0 {
			ffi.Send(state, selRetain)
		}
		compCanvasPipeMu.Unlock()
		if built != 0 {
			ffi.Send(built, selRelease)
		}
		return state
	}
	old := compCanvasPipe
	compCanvasPipe = built
	compCanvasPipeGen = gen
	compCanvasPipeTried = true
	if built != 0 {
		ffi.Send(built, selRetain)
	}
	compCanvasPipeMu.Unlock()
	if old != 0 {
		ffi.Send(old, selRelease)
	}
	return built
}

// drawCompressedMetal renders op directly from im's compressed Metal texture into
// a tight-bounds BGRA target and composites it into p.ctx under the current clip,
// alpha, blend mode, and shadow.
func (p *player) drawCompressedMetal(op *driver.DrawOp, im *loadedImage) bool {
	if im == nil || im.metal == 0 {
		return false
	}
	state := compressedCanvasPipeline()
	if state == 0 {
		return false
	}
	defer ffi.Send(state, selRelease)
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
	size := canvasshade.Image{
		W:       float64(im.points.Width),
		H:       float64(im.points.Height),
		PixelsW: im.width,
		PixelsH: im.height,
	}
	pass, ok := canvasshade.PlanImage(p.drawing, op, m, bounds, size)
	if !ok {
		return true
	}
	var flags uint32
	if !im.premultiplied {
		flags |= 1
	}
	if im.compressedFormat.IsSRGB() {
		flags |= 2
	}
	if op.Sampling == driver.ImageSamplingNearest {
		flags |= 4
	}
	var ubuf [16]byte
	binary.LittleEndian.PutUint32(ubuf[0:4], math.Float32bits(float32(im.width)))
	binary.LittleEndian.PutUint32(ubuf[4:8], math.Float32bits(float32(im.height)))
	binary.LittleEndian.PutUint32(ubuf[8:12], flags)

	w, h := pass.Bounds.Dx(), pass.Bounds.Dy()
	img := renderCompressedCanvasPass(state, w, h, pass.Pack(nil, false), len(pass.Vertices), ubuf[:], im.metal)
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

func renderCompressedCanvasPass(state objc.ID, w, h int, vertices []float32, count int, uniforms []byte, tex objc.ID) (img uintptr) {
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
	withPool(func() {
		desc := ffi.GetIDOfUintUintUintBool(objc.ID(Class("MTLTextureDescriptor")), sel("texture2DDescriptorWithPixelFormat:width:height:mipmapped:"), uint(mtlPixelFormatBGRA8Unorm), uint(w), uint(h), false)
		const usageShaderRead, usageRenderTarget, storagePrivate = 1, 4, 2
		ffi.SendUint(desc, sel("setUsage:"), uint(usageShaderRead|usageRenderTarget))
		ffi.SendUint(desc, sel("setStorageMode:"), uint(storagePrivate))
		target := ffi.GetIDOfID(dev, sel("newTextureWithDescriptor:"), desc)
		if target == 0 {
			return
		}
		defer ffi.Send(target, selRelease)
		row := w * 4
		out := ffi.GetIDOfUintUint(dev, sel("newBufferWithLength:options:"), uint(row*h), uint(0))
		if out == 0 {
			return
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
		var vbuf objc.ID
		if vbytes <= mtlMaxBytes {
			ffi.SendPtrUintUint(enc, sel("setVertexBytes:length:atIndex:"), unsafe.Pointer(&vertices[0]), uint(vbytes), uint(1))
		} else {
			vbuf = ffi.GetIDOfPtrUintUint(dev, sel("newBufferWithBytes:length:options:"), unsafe.Pointer(&vertices[0]), uint(vbytes), uint(0))
			ffi.SendIDUintUint(enc, sel("setVertexBuffer:offset:atIndex:"), vbuf, uint(0), uint(1))
			defer ffi.Send(vbuf, selRelease)
		}
		ffi.SendPtrUintUint(enc, sel("setVertexBytes:length:atIndex:"), unsafe.Pointer(&uniforms[0]), uint(len(uniforms)), uint(0))
		ffi.SendPtrUintUint(enc, sel("setFragmentBytes:length:atIndex:"), unsafe.Pointer(&uniforms[0]), uint(len(uniforms)), uint(0))
		ffi.SendIDUint(enc, sel("setFragmentTexture:atIndex:"), tex, uint(0))
		ffi.SendUintUintUint(enc, sel("drawPrimitives:vertexStart:vertexCount:"), uint(mtlPrimitiveTypeTriangle), uint(0), uint(count))
		ffi.Send(enc, sel("endEncoding"))
		blit := ffi.GetID(cb, sel("blitCommandEncoder"))
		sendIDUintUintMtlOriginMtlSizeIDUintUintUint(blit, sel("copyFromTexture:sourceSlice:sourceLevel:sourceOrigin:sourceSize:toBuffer:destinationOffset:destinationBytesPerRow:destinationBytesPerImage:"), target, uint(0), uint(0), mtlOrigin{}, mtlSize{W: uint(w), H: uint(h), D: 1}, out, uint(0), uint(row), uint(row*h))
		ffi.Send(blit, sel("endEncoding"))
		ffi.Send(cb, sel("commit"))
		ffi.Send(cb, sel("waitUntilCompleted"))
		data := ffi.GetPtr(out, sel("contents"))
		if data == nil {
			return
		}
		img = bgraImage(unsafe.Slice((*byte)(data), row*h), w, h)
	})
	return img
}

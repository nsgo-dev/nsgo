//go:build darwin

package apple

import (
	"fmt"
	"image"
	"math"
	"runtime"
	"strings"
	"structs"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/msl"
)

// ShaderLayer draws a shader view with Metal: a CAMetalLayer the view's
// layer holds below its children, drawn when the uniforms, the size or the
// animated lanes change, never on a timer of its own. Metal loads with the
// first shader, and each program compiles once for the process on a
// goroutine of its own, as Metal takes a tenth of a second for a library;
// the layer draws once it is ready.
//
// The main thread only writes the uniforms (Draw); a render goroutine of
// the layer's own waits for a drawable, encodes and presents. Waiting for
// a drawable blocks until the display frees one, a whole refresh when
// frames come faster, so the main thread must never wait for it.
type ShaderLayer struct {
	// Layer is the CAMetalLayer.
	Layer objc.ID
	// Ready is called when the program compiled after Set, to draw.
	Ready func()

	shader *driver.Shader
	pipe   *metalPipeline
	w, h   float64 // points
	scale  float64
	// drawn is the pixels a point the drawable has: scale, or fewer for
	// a RenderScale, which the layer's contents gravity stretches.
	drawn  float64
	lanes  []float64
	buf    []byte
	render *shaderRender
	// textures are the images' Metal textures, made once each loads, and sizes their pixels. An image of pixels keeps its texture while its size stays, and the render goroutine writes each copy the core sends into it.
	textures []objc.ID
	sizes    [][2]float64
	sources  []driver.ImageSource
	// pictures are what a WGSL program reads in place of images: content,
	// backdrop, from and to (SetPictures).
	pictures [4]*Picture
}

// SetPictures gives a WGSL program the pictures it reads; a nil one, or
// one not taken yet, reads as transparent.
func (l *ShaderLayer) SetPictures(p [4]*Picture) { l.pictures = p }

// Drawable reports whether the layer has a program ready to draw.
func (l *ShaderLayer) Drawable() bool {
	return l.shader != nil && l.pipe != nil && l.pipe.state != 0
}

// shaderRender is what the main thread hands a layer's render goroutine:
// the latest frame's pipeline state and uniforms, which replace a frame
// not drawn yet.
type shaderRender struct {
	layer    objc.ID
	wake     chan struct{}
	mu       sync.Mutex
	state    objc.ID
	buf      []byte
	textures []objc.ID // retained for the frame
	fresh    bool
	// uploads are the copies of pixels to write into textures, each retained, before the next frame.
	uploads map[objc.ID]*image.RGBA
}

// upload has the render goroutine write px into texture t before the frame it draws next, in place of a copy not written yet.
func (r *shaderRender) upload(t objc.ID, px *image.RGBA) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.uploads == nil {
		r.uploads = map[objc.ID]*image.RGBA{}
	}
	if _, ok := r.uploads[t]; !ok {
		ffi.Send(t, sel("retain"))
	}
	r.uploads[t] = px
}

// metalPipeline is a program compiled for Metal: its pipeline state, 0
// until it is ready or when it failed, and where its uniforms' lanes lie.
type metalPipeline struct {
	state    objc.ID
	ready    bool
	offsets  []int
	types    []shaderir.BasicType
	size     int
	textures int // the images it reads
	waiting  []*ShaderLayer
}

// mtlClearColor is Metal's MTLClearColor.
type mtlClearColor struct {
	_          structs.HostLayout
	R, G, B, A float64
}

const (
	mtlPixelFormatBGRA8Unorm = 80
	mtlPixelFormatRGBA8Unorm = 70
	mtlLoadActionClear       = 2
	mtlStoreActionStore      = 1
	mtlPrimitiveTypeTriangle = 3
	// mtlMaxBytes is the most setFragmentBytes takes; larger uniforms go
	// in a buffer.
	mtlMaxBytes = 4096
)

var (
	metalMu       sync.Mutex
	metalTried    bool
	metalLibTried bool
	metalLib      uintptr
	metalCreateFn func() objc.ID
	mtlDevice     objc.ID
	mtlQueue      objc.ID
	mtlDeviceGen  atomic.Uint64
	// metalObsOnce registers process-wide Metal device-removal observers once Metal loads.
	metalObsOnce        sync.Once
	metalDeviceObserver objc.ID
	metalNotifToken     objc.ID
	// pipelines are the programs compiled so far, by the program, which
	// apps keep for their lives.
	pipelines = map[*driver.ShaderProgram]*metalPipeline{}

	selNextDrawable             = sel("nextDrawable")
	selColorAttachments         = sel("colorAttachments")
	selObjectAtIndexedSubscript = sel("objectAtIndexedSubscript:")
)

const metalDeviceWasRemovedName = "MTLDeviceWasRemovedNotification"

func ensureMetalFrameworkLocked() bool {
	if metalLibTried {
		return metalCreateFn != nil
	}
	metalLibTried = true
	lib, err := loadOptional("/System/Library/Frameworks/Metal.framework/Metal")
	if err != nil {
		return false
	}
	metalLib = lib
	var create func() objc.ID
	purego.RegisterLibFunc(&create, lib, "MTLCreateSystemDefaultDevice")
	metalCreateFn = create
	return true
}

// loadMetal loads Metal and makes the device and queue every shader view
// shares, once; it reports whether the machine has a Metal device.
func loadMetal() bool {
	dev, _ := retainMetalDevice()
	if dev == 0 {
		return false
	}
	ffi.Send(dev, selRelease)
	return true
}

// retainMetalDevice returns a retained reference to the active Metal device
// and its monotonically increasing device generation, initializing Metal if needed.
func retainMetalDevice() (objc.ID, uint64) {
	metalMu.Lock()
	if !metalTried {
		metalTried = true
		if ensureMetalFrameworkLocked() {
			if dev := metalCreateFn(); dev != 0 {
				mtlDevice = dev
				mtlQueue = ffi.GetID(dev, sel("newCommandQueue"))
				mtlDeviceGen.Add(1)
			}
		}
	}
	dev := mtlDevice
	gen := mtlDeviceGen.Load()
	if dev != 0 {
		ffi.Send(dev, selRetain)
	}
	hasLib := metalLib != 0
	metalMu.Unlock()
	if hasLib {
		installMetalDeviceObservers()
	}
	return dev, gen
}

// retainMetalDeviceAndQueue returns retained references to the active Metal
// device and shared command queue along with the device generation.
func retainMetalDeviceAndQueue() (objc.ID, objc.ID, uint64) {
	metalMu.Lock()
	if !metalTried {
		metalTried = true
		if ensureMetalFrameworkLocked() {
			if dev := metalCreateFn(); dev != 0 {
				mtlDevice = dev
				mtlQueue = ffi.GetID(dev, sel("newCommandQueue"))
				mtlDeviceGen.Add(1)
			}
		}
	}
	dev, queue := mtlDevice, mtlQueue
	gen := mtlDeviceGen.Load()
	if dev != 0 {
		ffi.Send(dev, selRetain)
	}
	if queue != 0 {
		ffi.Send(queue, selRetain)
	}
	hasLib := metalLib != 0
	metalMu.Unlock()
	if hasLib {
		installMetalDeviceObservers()
	}
	return dev, queue, gen
}

// snapshotMetalDevice returns the current device pointer and generation without initializing Metal.
func snapshotMetalDevice() (objc.ID, uint64) {
	metalMu.Lock()
	dev := mtlDevice
	gen := mtlDeviceGen.Load()
	metalMu.Unlock()
	return dev, gen
}

// acquireOrRecreateMetalDevice rotates the shared Metal device when the current
// generation still matches failedGen (or when no device is active), clearing
// device-bound caches before publishing the new generation, and returns a
// retained reference to the new device and generation.
func acquireOrRecreateMetalDevice(failedGen uint64) (objc.ID, uint64) {
	var oldDev, oldQueue objc.ID
	metalMu.Lock()
	curGen := mtlDeviceGen.Load()
	if mtlDevice == 0 || (failedGen != 0 && curGen == failedGen) {
		oldDev, oldQueue = mtlDevice, mtlQueue
		mtlDevice, mtlQueue = 0, 0
		clearMetalLibCache()
		resetMetalTimestampCache()
		resetMetalBlank()
		resetCompressedCanvasPipeline()
		if ensureMetalFrameworkLocked() {
			if dev := metalCreateFn(); dev != 0 {
				mtlDevice = dev
				mtlQueue = ffi.GetID(dev, sel("newCommandQueue"))
			}
		}
		curGen = mtlDeviceGen.Add(1)
	}
	dev := mtlDevice
	if dev != 0 {
		ffi.Send(dev, selRetain)
	}
	hasLib := metalLib != 0
	metalMu.Unlock()
	if oldQueue != 0 {
		ffi.Send(oldQueue, selRelease)
	}
	if oldDev != 0 {
		ffi.Send(oldDev, selRelease)
	}
	if hasLib {
		installMetalDeviceObservers()
	}
	return dev, curGen
}

// installMetalDeviceObservers observes Metal device removal both via macOS's
// MTLCopyAllDevicesWithObserver (when available) and NSNotificationCenter's
// MTLDeviceWasRemovedNotification.
func installMetalDeviceObservers() {
	metalObsOnce.Do(func() {
		withPool(func() {
			metalMu.Lock()
			lib := metalLib
			metalMu.Unlock()
			if lib != 0 {
				if _, err := purego.Dlsym(lib, "MTLCopyAllDevicesWithObserver"); err == nil {
					var copyAll func(observer *objc.ID, handler objc.Block) objc.ID
					purego.RegisterLibFunc(&copyAll, lib, "MTLCopyAllDevicesWithObserver")
					handler := objcblock.New(func(_ objc.Block, dev, notifyName objc.ID) {
						if notifyName != 0 && GoString(notifyName) == metalDeviceWasRemovedName {
							onMetalDeviceWasRemoved(dev)
						}
					})
					var obs objc.ID
					devices := copyAll(&obs, handler)
					metalDeviceObserver = obs
					if devices != 0 {
						ffi.Send(devices, selRelease)
					}
					ffi.BlockRelease(handler)
				}
			}
			center := ffi.GetID(objc.ID(Class("NSNotificationCenter")), sel("defaultCenter"))
			if center != 0 {
				name := Global("/System/Library/Frameworks/Metal.framework/Metal", metalDeviceWasRemovedName)
				if name == 0 {
					name = NSString(metalDeviceWasRemovedName)
				}
				block := objcblock.New(func(_ objc.Block, note objc.ID) {
					var removed objc.ID
					if note != 0 {
						removed = ffi.GetID(note, sel("object"))
					}
					onMetalDeviceWasRemoved(removed)
				})
				// Use a nil queue so delivery is synchronous on the posting thread, working with or without a running main RunLoop.
				metalNotifToken = ffi.GetID(ffi.GetIDOfIDIDIDBlock(center, selAddObserver, name, objc.ID(0), objc.ID(0), block), selRetain)
				ffi.BlockRelease(block)
			}
		})
	})
}

func onMetalDeviceWasRemoved(removedDev objc.ID) {
	curDev, curGen := snapshotMetalDevice()
	if curGen == 0 {
		return
	}
	if removedDev != 0 && curDev != 0 && removedDev != curDev {
		return
	}
	notifyMetalDeviceLost(curGen, driver.GPULostDeviceRemoved, metalDeviceWasRemovedName)
}

// NewShaderLayer returns a shader view's layer at scale pixels a point,
// or nil where the machine has no Metal device: the view stays empty.
func NewShaderLayer(scale float64) *ShaderLayer {
	dev, _ := retainMetalDevice()
	if dev == 0 {
		return nil
	}
	defer ffi.Send(dev, selRelease)
	layer := ffi.GetID(objc.ID(Class("CAMetalLayer")), selNew)
	ffi.SendID(layer, sel("setDevice:"), dev)
	ffi.SendUint(layer, sel("setPixelFormat:"), uint(mtlPixelFormatBGRA8Unorm))
	ffi.SendBool(layer, sel("setFramebufferOnly:"), true)
	ffi.SendBool(layer, sel("setOpaque:"), false)
	// Shaders compute sRGB colors, as the views' styles give them.
	ffi.SendUintptr(layer, sel("setColorspace:"), srgb)
	ffi.SendFloat(layer, sel("setContentsScale:"), scale)
	r := &shaderRender{layer: layer, wake: make(chan struct{}, 1)}
	go r.loop()
	return &ShaderLayer{Layer: layer, scale: scale, drawn: scale, render: r}
}

// Set gives the layer what it draws, compiling its program the first time
// a view shows it.
func (l *ShaderLayer) Set(sh *driver.Shader) {
	l.shader = sh
	l.size()
	l.setImages(sh.Images)
	p := pipelines[sh.Program]
	if p == nil {
		p = compileMetal(sh.Program)
		pipelines[sh.Program] = p
	}
	if l.pipe != p {
		l.unwait()
		l.pipe = p
		if !p.ready {
			p.waiting = append(p.waiting, l)
		}
	}
}

// Resize sizes the layer's drawable for w by h points at scale.
func (l *ShaderLayer) Resize(w, h, scale float64) {
	if w == l.w && h == l.h && scale == l.scale {
		return
	}
	l.w, l.h, l.scale = w, h, scale
	l.drawn = 0
	l.size()
}

// size sizes the drawable at the shader's share of scale.
func (l *ShaderLayer) size() {
	drawn := l.shader.Ratio(l.scale)
	if drawn == l.drawn {
		return
	}
	l.drawn = drawn
	ffi.SendFloat(l.Layer, sel("setContentsScale:"), drawn)
	ffi.SendSize(l.Layer, sel("setDrawableSize:"), CGSize{Width: math.Ceil(l.w * drawn), Height: math.Ceil(l.h * drawn)})
}

// Draw has the render goroutine draw the shader with its uniforms,
// animated writing the lanes animated nodes drive over them. It never
// waits.
func (l *ShaderLayer) Draw(animated func(lanes []float64)) {
	p := l.pipe
	if l.shader == nil || p == nil || p.state == 0 || l.w <= 0 || l.h <= 0 {
		return
	}
	bridge := 3 + 2*p.textures
	n := bridge + len(l.shader.Lanes)
	l.lanes = append(l.lanes[:0], make([]float64, n)...)
	copy(l.lanes[bridge:], l.shader.Lanes)
	if animated != nil {
		animated(l.lanes[bridge:])
	}
	l.lanes[0], l.lanes[1], l.lanes[2] = l.w, l.h, l.drawn
	textures := make([]objc.ID, p.textures)
	for i := range p.textures {
		if slot := l.shader.PictureSlot(i); slot >= 0 {
			if pic := l.pictures[slot]; pic != nil && pic.tex != 0 {
				textures[i] = pic.tex
				ffi.Send(textures[i], selRetain)
				l.lanes[3+2*i], l.lanes[4+2*i] = float64(pic.w), float64(pic.h)
				continue
			}
		} else if i < len(l.textures) && l.textures[i] != 0 {
			textures[i] = l.textures[i]
			ffi.Send(textures[i], selRetain)
			l.lanes[3+2*i], l.lanes[4+2*i] = l.sizes[i][0], l.sizes[i][1]
			continue
		}
		textures[i] = retainBlankTexture()
	}
	if cap(l.buf) < p.size {
		l.buf = make([]byte, p.size)
	}
	l.buf = l.buf[:p.size]
	clear(l.buf)
	shaderir.PutLanes(l.buf, p.offsets, p.types, l.lanes, 1)

	r := l.render
	r.mu.Lock()
	for _, t := range r.textures {
		ffi.Send(t, selRelease)
	}
	r.state, r.buf, r.textures, r.fresh = p.state, append(r.buf[:0], l.buf...), textures, true
	r.mu.Unlock()
	select {
	case r.wake <- struct{}{}:
	default: // a wake is pending, and takes this frame
	}
}

// loop draws the frames the main thread hands over, the latest each time
// a drawable is free, until the layer is released, then lets the layer go.
func (r *shaderRender) loop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// last is the command buffer of the frame drawn last, which may still read the textures pixels are written into.
	var last objc.ID
	defer func() {
		r.mu.Lock()
		for t := range r.uploads {
			ffi.Send(t, selRelease)
		}
		r.uploads = nil
		r.mu.Unlock()
		if last != 0 {
			ffi.Send(last, selRelease)
		}
		ffi.Send(r.layer, selRelease)
	}()
	var buf []byte
	for range r.wake {
		pool := poolPush()
		drawable := ffi.GetID(r.layer, selNextDrawable)
		r.mu.Lock()
		state, fresh, textures, uploads := r.state, r.fresh, r.textures, r.uploads
		buf = append(buf[:0], r.buf...)
		r.fresh, r.textures, r.uploads = false, nil, nil
		r.mu.Unlock()
		if len(uploads) > 0 {
			// The GPU reads a texture while its frame runs, so the pixels go in once the last frame finished.
			if last != 0 {
				ffi.Send(last, sel("waitUntilCompleted"))
			}
			for t, px := range uploads {
				writePixels(t, px)
				ffi.Send(t, selRelease)
			}
		}
		if drawable != 0 && fresh {
			cb := encodeShader(drawable, state, buf, textures)
			if cb != 0 {
				ffi.Send(cb, selRetain)
				if last != 0 {
					ffi.Send(last, selRelease)
				}
				last = cb
			}
		}
		for _, t := range textures {
			ffi.Send(t, selRelease)
		}
		poolPop(pool)
	}
}

// encodeShader draws state with the uniforms in buf into drawable,
// presents it and returns the command buffer it committed.
func encodeShader(drawable, state objc.ID, buf []byte, textures []objc.ID) objc.ID {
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
	pass := ffi.GetID(objc.ID(Class("MTLRenderPassDescriptor")), sel("renderPassDescriptor"))
	att := ffi.GetIDOfUint(ffi.GetID(pass, selColorAttachments), selObjectAtIndexedSubscript, uint(0))
	ffi.SendID(att, sel("setTexture:"), ffi.GetID(drawable, sel("texture")))
	ffi.SendUint(att, sel("setLoadAction:"), uint(mtlLoadActionClear))
	ffi.SendUint(att, sel("setStoreAction:"), uint(mtlStoreActionStore))
	sendMtlClearColor(att, sel("setClearColor:"), mtlClearColor{})
	cb := ffi.GetID(queue, sel("commandBuffer"))
	enc := ffi.GetIDOfID(cb, sel("renderCommandEncoderWithDescriptor:"), pass)
	ffi.SendID(enc, sel("setRenderPipelineState:"), state)
	var buffer objc.ID
	if len(buf) <= mtlMaxBytes {
		ffi.SendPtrUintUint(enc, sel("setFragmentBytes:length:atIndex:"), unsafe.Pointer(&buf[0]), uint(len(buf)), uint(0))
	} else {
		buffer = ffi.GetIDOfPtrUintUint(dev, sel("newBufferWithBytes:length:options:"), unsafe.Pointer(&buf[0]), uint(len(buf)), uint(0))
		ffi.SendIDUintUint(enc, sel("setFragmentBuffer:offset:atIndex:"), buffer, uint(0), uint(0))
	}
	for i, t := range textures {
		ffi.SendIDUint(enc, sel("setFragmentTexture:atIndex:"), t, uint(i))
	}
	ffi.SendUintUintUint(enc, sel("drawPrimitives:vertexStart:vertexCount:"), uint(mtlPrimitiveTypeTriangle), uint(0), uint(3))
	ffi.Send(enc, sel("endEncoding"))
	ffi.SendID(cb, sel("presentDrawable:"), drawable)
	ffi.Send(cb, sel("commit"))
	if buffer != 0 {
		ffi.Send(buffer, selRelease)
	}
	return cb
}

// Release lets the layer go, with the view holding it, once its render
// goroutine finished the frame it draws.
func (l *ShaderLayer) Release() {
	l.unwait()
	l.setImages(nil)
	close(l.render.wake)
	l.Layer = 0
}

// setImages loads the images the shader reads, drawing again as each
// arrives, and lets those it no longer reads go.
func (l *ShaderLayer) setImages(images []driver.ImageSource) {
	if len(images) == len(l.sources) {
		same := true
		for i := range images {
			same = same && images[i].Same(l.sources[i])
		}
		if same {
			return
		}
	}
	old, oldTextures, oldSizes := l.sources, l.textures, l.sizes
	kept := make([]bool, len(oldTextures))
	l.sources = images
	l.textures, l.sizes = make([]objc.ID, len(images)), make([][2]float64, len(images))
	for i, src := range images {
		if src.Empty() {
			continue
		}
		if i < len(oldTextures) && oldTextures[i] != 0 && old[i].Same(src) {
			l.textures[i], l.sizes[i], kept[i] = oldTextures[i], oldSizes[i], true
			continue
		}
		if px := src.Pixels; px != nil {
			size := [2]float64{float64(px.Rect.Dx()), float64(px.Rect.Dy())}
			if i < len(oldTextures) && oldTextures[i] != 0 && old[i].Pixels != nil && oldSizes[i] == size {
				l.textures[i], l.sizes[i], kept[i] = oldTextures[i], size, true
			} else if t := pixelTexture(px.Rect.Dx(), px.Rect.Dy()); t != 0 {
				l.textures[i], l.sizes[i] = t, size
			}
			if l.textures[i] != 0 {
				l.render.upload(l.textures[i], px)
			}
			continue
		}
		l.loadImage(i, src)
	}
	for i, t := range oldTextures {
		if t != 0 && !kept[i] {
			ffi.Send(t, selRelease)
		}
	}
}

// writePixels writes the core's copy px into texture t, which pixelTexture made at its size.
func writePixels(t objc.ID, px *image.RGBA) {
	w, h := px.Rect.Dx(), px.Rect.Dy()
	sendMtlRegionUintPtrUint(t, sel("replaceRegion:mipmapLevel:withBytes:bytesPerRow:"), mtlRegion{W: uint(w), H: uint(h), D: 1}, uint(0), unsafe.Pointer(&px.Pix[0]), uint(w*4))
}

// pixelTexture returns a Metal texture of premultiplied RGBA, w by h, for the core's copies of an image's pixels, or 0.
func pixelTexture(w, h int) objc.ID {
	dev, _ := retainMetalDevice()
	if dev == 0 {
		return 0
	}
	defer ffi.Send(dev, selRelease)
	desc := ffi.GetIDOfUintUintUintBool(objc.ID(Class("MTLTextureDescriptor")), sel("texture2DDescriptorWithPixelFormat:width:height:mipmapped:"), uint(mtlPixelFormatRGBA8Unorm), uint(w), uint(h), false)
	return ffi.GetIDOfID(dev, sel("newTextureWithDescriptor:"), desc)
}

// loadImage makes image i's texture once it loads.
func (l *ShaderLayer) loadImage(i int, src driver.ImageSource) {
	var try func()
	try = func() {
		if i >= len(l.sources) || !l.sources[i].Same(src) || l.textures[i] != 0 {
			return
		}
		load, ok := canvasImageLoader.Get()
		if !ok {
			return
		}
		img := load(src, CanvasHost{Ratio: l.scale, Redraw: try, Owner: l})
		if !img.ready() {
			return
		}
		if img.image == 0 && img.metal != 0 {
			ffi.Send(img.metal, sel("retain"))
			l.textures[i], l.sizes[i] = img.metal, [2]float64{img.width, img.height}
			if l.Ready != nil {
				l.Ready()
			}
			return
		}
		w, h := int(cgImageGetWidth(img.image)), int(cgImageGetHeight(img.image))
		if t := textureOf(img.image, w, h); t != 0 {
			l.textures[i], l.sizes[i] = t, [2]float64{float64(w), float64(h)}
			if l.Ready != nil {
				l.Ready()
			}
		}
	}
	try()
}

var (
	cgBitmapContextCreate  func(data uintptr, w, h, bits, row uintptr, space uintptr, info uint32) uintptr
	cgBitmapContextGetData func(ctx uintptr) uintptr
	bitmapsLoaded          sync.Once
	blankMu                sync.Mutex
	blank                  objc.ID
)

// mtlRegion is MTLRegion: an origin and a size, three each.
type mtlRegion struct {
	_                structs.HostLayout
	X, Y, Z, W, H, D uint
}

func loadBitmaps() {
	cg := load("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics")
	purego.RegisterLibFunc(&cgBitmapContextCreate, cg, "CGBitmapContextCreate")
	purego.RegisterLibFunc(&cgBitmapContextGetData, cg, "CGBitmapContextGetData")
}

// textureOf returns image's pixels, w by h, as a Metal texture of
// premultiplied BGRA, top row first, or 0.
func textureOf(image uintptr, w, h int) objc.ID {
	if w <= 0 || h <= 0 {
		return 0
	}
	bitmapsLoaded.Do(loadBitmaps)
	const premultipliedFirst, byteOrder32Little = 2, 2 << 12
	ctx := cgBitmapContextCreate(0, uintptr(w), uintptr(h), 8, uintptr(w*4), srgb, premultipliedFirst|byteOrder32Little)
	if ctx == 0 {
		return 0
	}
	defer Release(ctx)
	cgContextDrawImage(ctx, Rect(0, 0, float64(w), float64(h)), image)
	dev, _ := retainMetalDevice()
	if dev == 0 {
		return 0
	}
	defer ffi.Send(dev, selRelease)
	desc := ffi.GetIDOfUintUintUintBool(objc.ID(Class("MTLTextureDescriptor")), sel("texture2DDescriptorWithPixelFormat:width:height:mipmapped:"), uint(mtlPixelFormatBGRA8Unorm), uint(w), uint(h), false)
	t := ffi.GetIDOfID(dev, sel("newTextureWithDescriptor:"), desc)
	if t == 0 {
		return 0
	}
	sendMtlRegionUintUintptrUint(t, sel("replaceRegion:mipmapLevel:withBytes:bytesPerRow:"), mtlRegion{W: uint(w), H: uint(h), D: 1}, uint(0), cgBitmapContextGetData(ctx), uint(w*4))
	return t
}

// blankTexture is a transparent 1x1 pixel texture for unloaded images.
func blankTexture() objc.ID {
	dev, _ := retainMetalDevice()
	if dev == 0 {
		return 0
	}
	defer ffi.Send(dev, selRelease)
	blankMu.Lock()
	defer blankMu.Unlock()
	if blank == 0 {
		desc := ffi.GetIDOfUintUintUintBool(objc.ID(Class("MTLTextureDescriptor")), sel("texture2DDescriptorWithPixelFormat:width:height:mipmapped:"), uint(mtlPixelFormatBGRA8Unorm), uint(1), uint(1), false)
		blank = ffi.GetIDOfID(dev, sel("newTextureWithDescriptor:"), desc)
		if blank != 0 {
			var px [4]byte
			sendMtlRegionUintPtrUint(blank, sel("replaceRegion:mipmapLevel:withBytes:bytesPerRow:"), mtlRegion{W: 1, H: 1, D: 1}, uint(0), unsafe.Pointer(&px[0]), uint(4))
		}
	}
	return blank
}

// retainBlankTexture returns a retained transparent 1x1 texture for unloaded images.
func retainBlankTexture() objc.ID {
	dev, _ := retainMetalDevice()
	if dev == 0 {
		return 0
	}
	defer ffi.Send(dev, selRelease)
	blankMu.Lock()
	defer blankMu.Unlock()
	if blank == 0 {
		desc := ffi.GetIDOfUintUintUintBool(objc.ID(Class("MTLTextureDescriptor")), sel("texture2DDescriptorWithPixelFormat:width:height:mipmapped:"), uint(mtlPixelFormatBGRA8Unorm), uint(1), uint(1), false)
		blank = ffi.GetIDOfID(dev, sel("newTextureWithDescriptor:"), desc)
		if blank != 0 {
			var px [4]byte
			sendMtlRegionUintPtrUint(blank, sel("replaceRegion:mipmapLevel:withBytes:bytesPerRow:"), mtlRegion{W: 1, H: 1, D: 1}, uint(0), unsafe.Pointer(&px[0]), uint(4))
		}
	}
	if blank != 0 {
		ffi.Send(blank, selRetain)
	}
	return blank
}

func resetMetalBlank() {
	blankMu.Lock()
	old := blank
	blank = 0
	blankMu.Unlock()
	if old != 0 {
		ffi.Send(old, selRelease)
	}
}

func (l *ShaderLayer) unwait() {
	if p := l.pipe; p != nil {
		for i, w := range p.waiting {
			if w == l {
				p.waiting = append(p.waiting[:i], p.waiting[i+1:]...)
				break
			}
		}
	}
}

// metalMain is what the program's fragment function becomes the
// fragment stage of: a triangle covering the drawable, and the position
// in points from the pixel's; metalTextures adds the textures of a
// program that reads images.
const metalMain = `
struct NsgoVertexOut {
	float4 position [[position]];
};

vertex NsgoVertexOut nsgoVertex(uint vid [[vertex_id]]) {
	float2 uv = float2((vid << 1) & 2, vid & 2);
	NsgoVertexOut out;
	out.position = float4(uv * float2(2.0, -2.0) + float2(-1.0, 1.0), 0.0, 1.0);
	return out;
}

fragment float4 nsgoFragment(NsgoVertexOut in [[stage_in]], constant Uniforms& uniforms [[buffer(0)]]{{params}}) {
	return nsgoShader(uniforms{{args}}, in.position, in.position.xy / uniforms.U1);
}
`

// metalStage is metalMain for a program reading n images.
func metalStage(n int) string {
	var params, args strings.Builder
	for i := range n {
		fmt.Fprintf(&params, ", texture2d<float> T%[1]d [[texture(%[1]d)]]", i)
		fmt.Fprintf(&args, ", T%d", i)
	}
	return strings.NewReplacer("{{params}}", params.String(), "{{args}}", args.String()).Replace(metalMain)
}

// compileMetal translates prog for Metal and starts compiling it on a
// goroutine, which hands the pipeline state to the main thread and draws
// the layers waiting for it.
func compileMetal(prog *driver.ShaderProgram) *metalPipeline {
	p := &metalPipeline{}
	ir := prog.IR
	p.offsets, p.size = msl.UniformLanes(ir)
	p.types = ir.LaneTypes()
	p.textures = ir.TextureCount
	src := msl.Fragment(ir, "nsgoShader") + metalStage(ir.TextureCount)
	go withPool(func() {
		state, err := metalPipelineState(src)
		if err != "" {
			logging.Errorf("nsgo: shader: Metal: %s", err)
		}
		OnMain(func() {
			p.state, p.ready = state, true
			waiting := p.waiting
			p.waiting = nil
			for _, l := range waiting {
				if l.Ready != nil {
					l.Ready()
				}
			}
		})
	})
	return p
}

// metalPipelineState compiles src into a pipeline state, or returns
// Metal's error.
func metalPipelineState(src string) (objc.ID, string) {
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
	vertex := ffi.GetIDOfID(lib, sel("newFunctionWithName:"), NSString("nsgoVertex"))
	fragment := ffi.GetIDOfID(lib, sel("newFunctionWithName:"), NSString("nsgoFragment"))
	defer ffi.Send(vertex, selRelease)
	defer ffi.Send(fragment, selRelease)
	desc := ffi.GetID(objc.ID(Class("MTLRenderPipelineDescriptor")), selNew)
	defer ffi.Send(desc, selRelease)
	ffi.SendID(desc, sel("setVertexFunction:"), vertex)
	ffi.SendID(desc, sel("setFragmentFunction:"), fragment)
	ffi.SendUint(ffi.GetIDOfUint(ffi.GetID(desc, selColorAttachments), selObjectAtIndexedSubscript, uint(0)), sel("setPixelFormat:"), uint(mtlPixelFormatBGRA8Unorm))
	errObj = 0
	state := ffi.GetIDOfIDPtr(dev, sel("newRenderPipelineStateWithDescriptor:error:"), desc, unsafe.Pointer(&errObj))
	if state == 0 {
		return 0, errorText(errObj)
	}
	return state, ""
}

func errorText(err objc.ID) string {
	if err == 0 {
		return "unknown error"
	}
	return GoString(ffi.GetID(err, sel("localizedDescription")))
}

func sendMtlClearColor(id objc.ID, sel objc.SEL, a0 mtlClearColor) {
	ffi.SendDoubles4(id, sel, *(*ffi.Doubles4)(unsafe.Pointer(&a0)))
}

func sendMtlRegionUintPtrUint(id objc.ID, sel objc.SEL, a0 mtlRegion, a1 uint, a2 unsafe.Pointer, a3 uint) {
	ffi.SendWords6UintPtrUint(id, sel, *(*ffi.Words6)(unsafe.Pointer(&a0)), a1, a2, a3)
}

func sendMtlRegionUintUintptrUint(id objc.ID, sel objc.SEL, a0 mtlRegion, a1 uint, a2 uintptr, a3 uint) {
	ffi.SendWords6UintUintptrUint(id, sel, *(*ffi.Words6)(unsafe.Pointer(&a0)), a1, a2, a3)
}

func sendPtrUintMtlRegionUint(id objc.ID, sel objc.SEL, a0 unsafe.Pointer, a1 uint, a2 mtlRegion, a3 uint) {
	ffi.SendPtrUintWords6Uint(id, sel, a0, a1, *(*ffi.Words6)(unsafe.Pointer(&a2)), a3)
}

//go:build windows

package windows

// The graphics devices of the main thread and the window's swap chain,
// as NSH's gfx.rs: one Direct3D 11 device (hardware, else WARP) and the
// Direct2D device and device context on it, and a flip-model swap chain
// the context draws into. When the device is lost (a driver update, a GPU
// reset), deviceLost drops it and bumps gfxGeneration: device resources
// (bitmaps, brushes, shadows) remember the generation they were made in
// and are made again.
//
// DirectWrite's shared factory is free-threaded; the engine goroutine
// lays text out with it.

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// gfx is the main thread's devices.
type gfx struct {
	d3d     *comObject // ID3D11Device: swap chains, and video frames later
	factory *comObject // ID2D1Factory1: geometries, stroke styles
	device  *comObject // ID2D1Device
	dc      *comObject // ID2D1DeviceContext every frame draws with
	// bake is a second context, for what is recorded apart from the
	// frame: shadows' command lists. record is a third, for canvases'
	// lists, whose shadows bake records.
	bake, record *comObject
	// brush is the reusable solid-color brush on dc, avoiding CreateSolidColorBrush
	// every frame; brushColor/brushSet track its last color to skip redundant SetColor calls.
	brush      *comObject
	brushColor driver.Color
	brushSet   bool
	// emojiAtlas caches rasterized Windows 11 COLRv1 color emoji tiles in GPU
	// bitmaps, created lazily on first emoji draw.
	emojiAtlas *emojiAtlas
	// canvasShade holds per-device Direct3D canvas shader state, set and
	// released lazily by canvasshade.go so apps without canvas shaders link none of it.
	canvasShade        any
	releaseCanvasShade func()
	// releaseShaderPrograms frees compiled Direct3D view/effect shader programs
	// on device loss or teardown, set lazily by shader.go so apps without shaders
	// link none of it.
	releaseShaderPrograms func()
	// animatedImages tracks image slots holding per-frame bitmap caches
	// (image_animation.go), released with the device.
	animatedImages map[*imageSlot]struct{}
	animationBytes int
	// outerShadows caches baked nine-sliced outer box-shadow bitmaps across
	// views, bounded by outerShadowCacheMaxBytes / outerShadowCacheMaxCount.
	outerShadows     map[outerShadowKey]*bakedShadow
	outerShadowBytes int
	outerShadowClock uint64
}

var (
	mainGfx *gfx
	// gfxGeneration is bumped whenever the devices are replaced.
	gfxGeneration uint64 = 1
)

// devices returns the main thread's devices, made on first use.
func devices() (*gfx, error) {
	if mainGfx != nil {
		return mainGfx, nil
	}
	g, err := newGfx()
	if err != nil {
		return nil, err
	}
	mainGfx = g
	return g, nil
}

// deviceLost drops the devices: the next devices makes new ones, and
// resources made so far are made again.
func deviceLost() {
	if mainGfx != nil {
		g := mainGfx
		g.release()
		mainGfx = nil
	}
	invalidateRenderingParams()
	gfxGeneration++
}

// releaseMainGfx releases the main thread's shared graphics devices once no
// windows remain, advancing gfxGeneration so package-level device caches
// rebuild cleanly if another Run starts in the same process.
func releaseMainGfx() {
	if mainGfx == nil {
		return
	}
	g := mainGfx
	mainGfx = nil
	g.release()
	invalidateRenderingParams()
	gfxGeneration++
}

func newGfx() (*gfx, error) {
	d3d, err := createD3D(d3dDriverHardware)
	if err != nil {
		if d3d, err = createD3D(d3dDriverWARP); err != nil {
			return nil, err
		}
	}
	g := &gfx{d3d: d3d}
	// Media Foundation's frames are drawn from another thread later: the
	// device's immediate context must take turns.
	if mt := d3d.query(&iidD3D11Multithread); mt != nil {
		mt.call(multithreadSetProtected, 1)
		mt.release()
	}
	const singleThreaded = 0
	if hr, _, _ := d2d1CreateFactory.Call(singleThreaded, uintptr(unsafe.Pointer(&iidD2D1Factory1)), 0,
		uintptr(unsafe.Pointer(&g.factory))); failed(hr) {
		d3d.release()
		return nil, hresultError("Direct2D could not start", hr)
	}
	dxgi := d3d.query(&iidDXGIDevice)
	if dxgi == nil {
		g.release()
		return nil, errors.New("the Direct3D device has no DXGI device")
	}
	hr := g.factory.call(d2dFactoryCreateDevice, dxgi.ptr(), uintptr(unsafe.Pointer(&g.device)))
	dxgi.release()
	if failed(hr) {
		g.release()
		return nil, hresultError("no Direct2D device", hr)
	}
	const optionsNone = 0
	if hr := g.device.call(d2dDeviceCreateDeviceContext, optionsNone, uintptr(unsafe.Pointer(&g.dc))); failed(hr) {
		g.release()
		return nil, hresultError("no Direct2D device context", hr)
	}
	if hr := g.device.call(d2dDeviceCreateDeviceContext, optionsNone, uintptr(unsafe.Pointer(&g.bake))); failed(hr) {
		g.release()
		return nil, hresultError("no Direct2D device context", hr)
	}
	if hr := g.device.call(d2dDeviceCreateDeviceContext, optionsNone, uintptr(unsafe.Pointer(&g.record))); failed(hr) {
		g.release()
		return nil, hresultError("no Direct2D device context", hr)
	}
	return g, nil
}

func (g *gfx) release() {
	for slot := range g.animatedImages {
		slot.releaseAnimationBitmaps()
	}
	g.animatedImages = nil
	g.animationBytes = 0
	for _, sh := range g.outerShadows {
		sh.release()
	}
	g.outerShadows = nil
	g.outerShadowBytes = 0
	if g.emojiAtlas != nil {
		g.emojiAtlas.release()
		g.emojiAtlas = nil
	}
	if g.releaseCanvasShade != nil {
		g.releaseCanvasShade()
		g.releaseCanvasShade = nil
		g.canvasShade = nil
	}
	if g.releaseShaderPrograms != nil {
		g.releaseShaderPrograms()
		g.releaseShaderPrograms = nil
	}
	releaseAll(&g.brush, &g.record, &g.bake, &g.dc, &g.device, &g.factory, &g.d3d)
	g.brushSet = false
}

// createD3D makes a Direct3D 11 device of driver with BGRA support, for Direct2D, and video support, for Media Foundation, which some drivers lack.
func createD3D(driver uintptr) (*comObject, error) {
	return createD3DAt(driver, d3dFeatureLevels[:])
}

// d3dFeatureLevels are the feature levels a device takes the highest it can of. D3D11CreateDevice gives 11_1, which vertex shaders need to write storage buffers and textures, only to a caller that names it.
var d3dFeatureLevels = [...]uint32{d3dFeatureLevel11_1, d3dFeatureLevel11_0, 0xa100, 0xa000, 0x9300, 0x9200, 0x9100}

// createD3DAt is createD3D for a device of the highest of levels, which are in descending order.
func createD3DAt(driver uintptr, levels []uint32) (*comObject, error) {
	var device *comObject
	var hr uintptr
	for _, flags := range []uintptr{d3dBGRASupport | d3dVideoSupport, d3dBGRASupport} {
		hr, _, _ = d3d11CreateDevice.Call(0, driver, 0, flags, uintptr(unsafe.Pointer(&levels[0])), uintptr(len(levels)), d3dSDKVersion,
			uintptr(unsafe.Pointer(&device)), 0, 0)
		if !failed(hr) && device != nil {
			return device, nil
		}
	}
	return nil, hresultError("no Direct3D device", hr)
}

// dwriteFactory is DirectWrite's shared factory, nil when DirectWrite
// cannot start.
var (
	dwriteFactoryOnce sync.Once
	dwriteFactoryVal  *comObject
)

func dwriteFactory() *comObject {
	dwriteFactoryOnce.Do(func() {
		dwriteFactoryVal = func() *comObject {
			var f *comObject
			if hr, _, _ := dwriteCreateFactory.Call(dwFactoryShared, uintptr(unsafe.Pointer(&iidDWriteFactory)),
				uintptr(unsafe.Pointer(&f))); failed(hr) {
				return nil
			}
			return f
		}()
	})
	return dwriteFactoryVal
}

// targetProperties are the properties of a bitmap the context draws into
// at scale pixels per point.
func targetProperties(scale float32, premultiplied bool) bitmapProperties1 {
	alpha := uint32(d2dAlphaIgnore)
	if premultiplied {
		alpha = d2dAlphaPremultiplied
	}
	return bitmapProperties1{format: dxgiFormatBGRA, alphaMode: alpha, dpiX: 96 * scale, dpiY: 96 * scale,
		options: d2dBitmapTarget | d2dBitmapCannotDraw}
}

// swapChain is a window's flip-model swap chain and the bitmap of its back
// buffer. A composed one is a composition swap chain with premultiplied
// alpha, shown through DirectComposition over what DWM draws behind the
// window.
type swapChain struct {
	swap          *comObject // IDXGISwapChain1
	target        *comObject // ID2D1Bitmap1, made on demand
	targetScale   float32
	width, height uint32
	generation    uint64
	composed      bool
	// drawn is set once a frame was presented; usedPresent1 reports whether
	// the last present succeeded with Present1 dirty rects.
	drawn        bool
	usedPresent1 bool
	// edge is the background color last set, where a resize uncovers
	// the window past the last frame.
	edge driver.Color
	// tearing reports that the chain was made with DXGI_SWAP_CHAIN_FLAG_ALLOW_TEARING, so a frame of a GPU view asking for driver.GPUPresentImmediate may show at once rather than at a vertical blank.
	tearing bool
	// buffers is how many buffers the chain has, two when it is made; unsynced asks resize for a third, without which a present that does not wait for the vertical blank would still wait for one of the two buffers the display holds.
	buffers  uint32
	unsynced bool
}

// DXGI values for presenting without waiting for a vertical blank.
const (
	dxgiSwapChainFlagAllowTearing  = 0x800 // DXGI_SWAP_CHAIN_FLAG_ALLOW_TEARING
	dxgiPresentAllowTearing        = 0x200 // DXGI_PRESENT_ALLOW_TEARING
	dxgiFeaturePresentAllowTearing = 0     // DXGI_FEATURE_PRESENT_ALLOW_TEARING
	// dxgiFactoryCheckFeatureSupport is IDXGIFactory5::CheckFeatureSupport.
	dxgiFactoryCheckFeatureSupport = 28
)

var iidDXGIFactory5 = parseGUID("7632e1f5-ee65-4dca-87fd-84cd75f8838d")

// factoryAllowsTearing reports whether factory presents flip-model swap chains with DXGI_PRESENT_ALLOW_TEARING: Windows 10 1703 and later, on a driver that supports it.
func factoryAllowsTearing(factory *comObject) bool {
	f5 := factory.query(&iidDXGIFactory5)
	if f5 == nil {
		return false
	}
	defer f5.release()
	var allow int32
	hr := f5.call(dxgiFactoryCheckFeatureSupport, dxgiFeaturePresentAllowTearing, uintptr(unsafe.Pointer(&allow)), unsafe.Sizeof(allow))
	return !failed(hr) && allow != 0
}

// tearingProbe caches allowsTearing's answer for a device generation.
var tearingProbe struct {
	sync.Mutex
	generation uint64
	known      bool
	allows     bool
}

// allowsTearing reports whether window swap chains made on the current devices present with DXGI_PRESENT_ALLOW_TEARING, which Features.PresentImmediate reports for a GPU view. It probes once per device generation.
func allowsTearing() bool {
	g, err := devices()
	if err != nil {
		return false
	}
	tearingProbe.Lock()
	defer tearingProbe.Unlock()
	if tearingProbe.known && tearingProbe.generation == gfxGeneration {
		return tearingProbe.allows
	}
	factory, err := adapterFactory(g)
	if err != nil {
		return false
	}
	defer factory.release()
	tearingProbe.generation, tearingProbe.known, tearingProbe.allows = gfxGeneration, true, factoryAllowsTearing(factory)
	return tearingProbe.allows
}

// newSwapChain makes the window's swap chain of width by height pixels:
// a flip-model swap chain for hwnd with two buffers, flipped and discarded
// (sequential before Windows 10), or a composition swap chain when
// composed.
func newSwapChain(g *gfx, hwnd uintptr, width, height uint32, composed bool) (*swapChain, error) {
	if composed {
		width, height = max(width, 1), max(height, 1)
		swap, err := compositionSwapChain(g, width, height)
		if err != nil {
			return nil, err
		}
		if d1 := g.d3d.query(&iidDXGIDevice1); d1 != nil {
			d1.call(dxgiDeviceSetMaxFrameLatency, 1)
			d1.release()
		}
		return &swapChain{swap: swap, width: width, height: height, generation: gfxGeneration, composed: true, buffers: 2}, nil
	}
	factory, err := adapterFactory(g)
	if err != nil {
		return nil, err
	}
	defer factory.release()
	width, height = max(width, 1), max(height, 1)
	// Sequential: the back buffer keeps the frame of two presents ago,
	// which a partial frame draws over (damage.go). Unscaled: until a
	// frame of the new size is presented, a resize shows the last one at
	// its pixels against the top left and the background color past it,
	// as other windows do, rather than stretched to the window.
	desc := swapChainDesc1{width: width, height: height, format: dxgiFormatBGRA, sampleCount: 1,
		bufferUsage: dxgiUsageTarget, bufferCount: 2, scaling: dxgiScalingNone, swapEffect: dxgiFlipSequential,
		alphaMode: dxgiAlphaIgnore}
	// Allowing tearing changes nothing while presents wait for the vertical blank, and only the creation flags can grant it.
	tearing := factoryAllowsTearing(factory)
	if tearing {
		desc.flags = dxgiSwapChainFlagAllowTearing
	}
	var swap *comObject
	hr := factory.call(dxgiFactoryCreateSwapChainForHwnd, g.d3d.ptr(), hwnd, uintptr(unsafe.Pointer(&desc)), 0, 0,
		uintptr(unsafe.Pointer(&swap)))
	if failed(hr) {
		return nil, hresultError("no swap chain", hr)
	}
	factory.call(dxgiFactoryMakeWindowAssociation, hwnd, dxgiMWANoAltEnter)
	// One frame queued at most: input is drawn by the next vertical blank.
	if d1 := g.d3d.query(&iidDXGIDevice1); d1 != nil {
		d1.call(dxgiDeviceSetMaxFrameLatency, 1)
		d1.release()
	}
	return &swapChain{swap: swap, width: width, height: height, generation: gfxGeneration, tearing: tearing, buffers: 2}, nil
}

// adapterFactory returns the DXGI factory that made the device's adapter,
// which the caller releases.
func adapterFactory(g *gfx) (*comObject, error) {
	dxgi := g.d3d.query(&iidDXGIDevice)
	if dxgi == nil {
		return nil, errors.New("the Direct3D device has no DXGI device")
	}
	defer dxgi.release()
	var adapter, factory *comObject
	if hr := dxgi.call(dxgiDeviceGetAdapter, uintptr(unsafe.Pointer(&adapter))); failed(hr) {
		return nil, hresultError("no DXGI adapter", hr)
	}
	hr := adapter.call(dxgiGetParent, uintptr(unsafe.Pointer(&iidDXGIFactory2)), uintptr(unsafe.Pointer(&factory)))
	adapter.release()
	if failed(hr) {
		return nil, hresultError("no DXGI 1.2 factory", hr)
	}
	return factory, nil
}

// stale reports whether s was made on devices that are gone.
func (s *swapChain) stale() bool { return s.generation != gfxGeneration }

func (s *swapChain) release() {
	releaseAll(&s.target, &s.swap)
}

// wantBuffers returns how many buffers s presents with: two, and a third while it is unsynced.
func (s *swapChain) wantBuffers() uint32 {
	if s.unsynced {
		return 3
	}
	return 2
}

// resizes reports whether resize to width by height pixels makes new buffers, which hold nothing drawn.
func (s *swapChain) resizes(width, height uint32) bool {
	return s.width != max(width, 1) || s.height != max(height, 1) || max(s.buffers, 2) != s.wantBuffers()
}

// resize resizes the buffers to width by height pixels, as many as
// wantBuffers; the context must hold no target.
func (s *swapChain) resize(width, height uint32) error {
	if !s.resizes(width, height) {
		return nil
	}
	width, height = max(width, 1), max(height, 1)
	buffers := s.wantBuffers()
	releaseAll(&s.target)
	const formatUnknown = 0
	// ResizeBuffers fails if its flags add or drop ALLOW_TEARING.
	if hr := s.swap.call(swapResizeBuffers, uintptr(buffers), uintptr(width), uintptr(height), formatUnknown, s.flags()); failed(hr) {
		return hresultError("the swap chain could not resize", hr)
	}
	s.width, s.height, s.buffers = width, height, buffers
	s.drawn = false
	return nil
}

// setEdge sets the color a resize shows past the last frame to c, opaque,
// unless it is already.
func (s *swapChain) setEdge(c driver.Color) {
	c |= 0xff
	if s.composed || s.edge == c {
		return
	}
	color := colorOf(c)
	if !failed(s.swap.call(swapSetBackgroundColor, uintptr(unsafe.Pointer(&color)))) {
		s.edge = c
	}
}

// targetBitmap returns the back buffer as a bitmap the context draws into
// at scale, the window's DPI.
func (s *swapChain) targetBitmap(g *gfx, scale float32) (*comObject, error) {
	if s.target != nil && s.targetScale == scale {
		return s.target, nil
	}
	releaseAll(&s.target)
	var surface *comObject
	if hr := s.swap.call(swapGetBuffer, 0, uintptr(unsafe.Pointer(&iidDXGISurface)), uintptr(unsafe.Pointer(&surface))); failed(hr) {
		return nil, hresultError("no back buffer", hr)
	}
	defer surface.release()
	props := targetProperties(scale, s.composed)
	if hr := g.dc.call(dcCreateBitmapFromDxgiSurface, surface.ptr(), uintptr(unsafe.Pointer(&props)),
		uintptr(unsafe.Pointer(&s.target))); failed(hr) {
		return nil, hresultError("no back buffer bitmap", hr)
	}
	s.targetScale = scale
	return s.target, nil
}

// presentParameters is DXGI_PRESENT_PARAMETERS.
type presentParameters struct {
	dirtyRects   uint32
	rects        *rect
	scrollRect   *rect
	scrollOffset uintptr
}

// flags returns the DXGI_SWAP_CHAIN_FLAG values s was made with.
func (s *swapChain) flags() uintptr {
	if s.tearing {
		return dxgiSwapChainFlagAllowTearing
	}
	return 0
}

// presentArgs returns the sync interval and DXGI_PRESENT flags a frame presents with when the window's GPU views ask for mode. A composition swap chain presents at the compositor's next frame whatever the mode. A window swap chain waits for the vertical blank under VSync. Under mailbox and immediate it does not wait, so the window thread keeps taking the views' frames: the flip model shows the newest frame at the next refresh, or at once, tearing, where the chain allows it and mode is immediate.
func (s *swapChain) presentArgs(mode driver.GPUPresentMode) (sync, flags uintptr) {
	switch {
	case s.composed:
		return 0, 0
	case mode == driver.GPUPresentImmediate && s.tearing:
		return 0, dxgiPresentAllowTearing
	case mode == driver.GPUPresentVSync:
		return 1, 0
	default:
		return 0, 0
	}
}

// present shows the frame drawn as presentArgs has it for mode, the
// present mode the window's GPU views ask for; changed are the areas that
// differ from the last frame unless all did.
func (s *swapChain) present(changed []rect, all bool, mode driver.GPUPresentMode) uintptr {
	sync, flags := s.presentArgs(mode)
	if all || len(changed) == 0 || !s.drawn {
		s.usedPresent1 = false
		hr := s.swap.call(swapPresent, sync, flags)
		s.drawn = s.drawn || presentedOK(hr)
		return hr
	}
	params := presentParameters{dirtyRects: uint32(len(changed)), rects: &changed[0]}
	hr := s.swap.call(swapPresent1, sync, flags, uintptr(unsafe.Pointer(&params)))
	if failed(hr) && !isDeviceLostHR(hr) {
		s.usedPresent1 = false
		hr = s.swap.call(swapPresent, sync, flags)
		s.drawn = s.drawn || presentedOK(hr)
		return hr
	}
	s.usedPresent1 = presentedOK(hr)
	return hr
}

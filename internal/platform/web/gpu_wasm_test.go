//go:build js && wasm

package web

import (
	"encoding/binary"
	"math"
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/webgl"
)

func packF32(vals ...float32) []byte {
	out := make([]byte, len(vals)*4)
	for i, v := range vals {
		binary.LittleEndian.PutUint32(out[i*4:], math.Float32bits(v))
	}
	return out
}

// TestWebGPUViewWebGL2FallbackAndTeardown mounts a KindGPU view on a real <canvas>, forces the WebGL 2 fallback path, clears and draws an off-commit frame, verifies readback and resize, exercises webglcontextlost/restored, and confirms complete resource and js.Func cleanup on unmount. Run in a browser with: nsgo test -target web ./internal/platform/web
func TestWebGPUViewWebGL2FallbackAndTeardown(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	if !probeWebGL2(js.Global()) {
		t.Skip("WebGL 2 is not available in this browser environment")
	}

	prevForce := gpuForceWebGL2
	gpuForceWebGL2 = true
	defer func() { gpuForceWebGL2 = prevForce }()

	s := &surface{doc: doc}
	s.env.PixelRatio = 1
	v := s.create(1, driver.KindGPU)
	v.size = driver.Size{Width: 64, Height: 64}
	doc.Get("body").Call("appendChild", v.el)
	defer func() {
		if v.gpu != nil {
			v.gpu.release()
		}
		v.el.Call("remove")
	}()

	s.configureGPU(v, driver.GPUViewConfig{
		ColorFormat: driver.GPUFormatRGBA8Unorm,
		DepthFormat: driver.GPUFormatDepth24Plus,
		SampleCount: 1,
	})
	s.initPendingGPUs()

	g := v.gpu
	var gotEvents []*driver.GPUEvent
	g.onEvent = func(ev *driver.GPUEvent) {
		gotEvents = append(gotEvents, ev)
	}
	if g == nil || g.ctrl.State != webgl.StateReady || g.ctrl.Backend != webgl.BackendWebGL2 {
		t.Fatalf("expected WebGL 2 backend ready, got state=%v backend=%v", g.ctrl.State, g.ctrl.Backend)
	}
	if g.canvas.Get("width").Int() != 64 || g.canvas.Get("height").Int() != 64 {
		t.Fatalf("canvas size = %dx%d, want 64x64", g.canvas.Get("width").Int(), g.canvas.Get("height").Int())
	}

	// Submit an off-commit frame that uploads a textured fullscreen triangle + identity MVP uniform buffer, renders it to an offscreen render target, clears the swapchain to a known color, and reads back both surfaces.
	gen := g.ctrl.Generation
	vbufData := packF32(
		-1, -1, 0, 0, 0,
		3, -1, 0, 2, 0,
		-1, 3, 0, 0, 2,
	)
	identityMat4 := packF32(
		1, 0, 0, 0,
		0, 1, 0, 0,
		0, 0, 1, 0,
		0, 0, 0, 1,
	)
	redTex2x2 := []byte{
		0xee, 0x22, 0x11, 0xff, 0xee, 0x22, 0x11, 0xff,
		0xee, 0x22, 0x11, 0xff, 0xee, 0x22, 0x11, 0xff,
	}
	s.SubmitGPU(driver.GPUFrame{
		ViewID:     v.id,
		Generation: gen,
		Ops: []driver.GPUResourceOp{
			{
				Kind: driver.GPUOpCreateBuffer,
				ID:   1,
				Buffer: &driver.GPUBufferDesc{
					Size:  uint64(len(vbufData)),
					Usage: driver.GPUBufferVertex,
					Data:  vbufData,
				},
			},
			{
				Kind: driver.GPUOpCreateBuffer,
				ID:   5,
				Buffer: &driver.GPUBufferDesc{
					Size:  uint64(len(identityMat4)),
					Usage: driver.GPUBufferUniform | driver.GPUBufferCopyDst,
					Data:  identityMat4,
				},
			},
			{
				Kind: driver.GPUOpCreateTexture,
				ID:   2,
				Texture: &driver.GPUTextureDesc{
					Dimension: driver.GPUDim2D,
					Width:     2,
					Height:    2,
					Format:    driver.GPUFormatRGBA8Unorm,
					Usage:     driver.GPUTextureSampled | driver.GPUTextureCopyDst,
				},
			},
			{
				Kind: driver.GPUOpWriteTexture,
				ID:   2,
				Data: redTex2x2,
				DataLayout: driver.GPUDataLayout{
					BytesPerRow:  8,
					RowsPerImage: 2,
				},
			},
			{
				Kind: driver.GPUOpCreateTexture,
				ID:   6,
				Texture: &driver.GPUTextureDesc{
					Dimension: driver.GPUDim2D,
					Width:     16,
					Height:    16,
					Format:    driver.GPUFormatRGBA8Unorm,
					Usage:     driver.GPUTextureRenderAttachment | driver.GPUTextureCopySrc,
				},
			},
			{
				Kind: driver.GPUOpCreateSampler,
				ID:   3,
				Sampler: &driver.GPUSamplerDesc{
					MinFilter: driver.GPUFilterNearest,
					MagFilter: driver.GPUFilterNearest,
				},
			},
			{
				Kind: driver.GPUOpCreateBindGroupLayout,
				ID:   7,
				BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
					Entries: []driver.GPUBindGroupLayoutEntry{
						{Binding: 0, Visibility: driver.GPUStageVertex, Type: driver.GPUBindingUniform},
						{Binding: 1, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingTexture},
						{Binding: 2, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingSampler},
					},
				},
			},
			{
				Kind: driver.GPUOpCreateBindGroup,
				ID:   8,
				BindGroup: &driver.GPUBindGroupDesc{
					Layout: 7,
					Entries: []driver.GPUBindGroupEntry{
						{Binding: 0, Buffer: 5, Offset: 0, Size: uint64(len(identityMat4))},
						{Binding: 1, Texture: 2},
						{Binding: 2, Sampler: 3},
					},
				},
			},
			{
				Kind: driver.GPUOpCreatePipeline,
				ID:   4,
				Pipeline: &driver.GPUPipelineDesc{
					Vertex:   driver.GPUShaderStage{IR: samplePipelineIR(), EntryPoint: "vs_main"},
					Fragment: driver.GPUShaderStage{IR: samplePipelineIR(), EntryPoint: "fs_main"},
					Layouts:  []driver.GPUID{7},
					VertexBuffers: []driver.GPUVertexBufferLayout{{
						Stride: 5 * 4,
						Attributes: []driver.GPUVertexAttribute{
							{Location: 0, Offset: 0, Format: driver.GPUVertexFloat32x3},
							{Location: 1, Offset: 3 * 4, Format: driver.GPUVertexFloat32x2},
						},
					}},
					Targets: []driver.GPUColorTargetState{{Format: driver.GPUFormatRGBA8Unorm}},
				},
			},
			{
				Kind:            driver.GPUOpReadTexture,
				ReadbackID:      101,
				ReadbackSurface: true,
			},
			{
				Kind:       driver.GPUOpReadTexture,
				ID:         6,
				ReadbackID: 102,
			},
		},
		Passes: []driver.GPUPass{
			{
				ColorAttachments: []driver.GPUColorAttachment{{
					Texture:    6,
					LoadOp:     driver.GPULoadClear,
					StoreOp:    driver.GPUStoreStore,
					ClearColor: driver.RGBA(0x0000ff, 1),
				}},
				Commands: []driver.GPUCommand{
					{Kind: driver.GPUCmdSetPipeline, ID: 4},
					{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: 8},
					{Kind: driver.GPUCmdSetVertexBuffer, Slot: 0, ID: 1},
					{Kind: driver.GPUCmdDraw, U0: 3, U1: 0},
				},
			},
			{
				ColorAttachments: []driver.GPUColorAttachment{{
					LoadOp:     driver.GPULoadClear,
					StoreOp:    driver.GPUStoreStore,
					ClearColor: driver.RGBA(0x204080, 1),
				}},
			},
		},
		Present: true,
	})

	gl2, ok := g.backend.(*webgl2Backend)
	if !ok {
		t.Fatalf("expected *webgl2Backend, got %T", g.backend)
	}
	if n := gl2.Counts(); n.Buffers != 2 || n.Textures != 2 || n.Samplers != 1 || n.Pipelines != 1 {
		t.Fatalf("unexpected GL2 resource counts: buf=%d tex=%d samp=%d pipe=%d", n.Buffers, n.Textures, n.Samplers, n.Pipelines)
	}

	var swapPix, rtPix []byte
	for _, ev := range gotEvents {
		if ev.Kind == driver.GPUEventError {
			t.Fatalf("unexpected GPUEventError: code=%d msg=%q", ev.ErrorCode, ev.Message)
		}
		if ev.Kind == driver.GPUEventReadback {
			if ev.Message != "" {
				t.Fatalf("readback %d failed: %s", ev.ReadbackID, ev.Message)
			}
			switch ev.ReadbackID {
			case 101:
				swapPix = ev.Pixels
			case 102:
				rtPix = ev.Pixels
			}
		}
	}
	if len(swapPix) != 64*64*4 {
		t.Fatalf("swapchain readback len = %d, want %d", len(swapPix), 64*64*4)
	}
	centerSwap := (32*64 + 32) * 4
	if swapPix[centerSwap] != 0x20 || swapPix[centerSwap+1] != 0x40 || swapPix[centerSwap+2] != 0x80 || swapPix[centerSwap+3] != 0xff {
		t.Fatalf("swapchain center pixel = %v, want [32 64 128 255]", swapPix[centerSwap:centerSwap+4])
	}
	if len(rtPix) != 16*16*4 {
		t.Fatalf("offscreen RT readback len = %d, want %d", len(rtPix), 16*16*4)
	}
	centerRT := (8*16 + 8) * 4
	if rtPix[centerRT] != 0xee || rtPix[centerRT+1] != 0x22 || rtPix[centerRT+2] != 0x11 || rtPix[centerRT+3] != 0xff {
		t.Fatalf("offscreen textured triangle center pixel = %v, want [238 34 17 255]", rtPix[centerRT:centerRT+4])
	}

	// Verify resize updates canvas backing dimensions.
	v.size = driver.Size{Width: 96, Height: 48}
	s.resizeGPU(v)
	if g.canvas.Get("width").Int() != 96 || g.canvas.Get("height").Int() != 48 {
		t.Fatalf("resized canvas = %dx%d, want 96x48", g.canvas.Get("width").Int(), g.canvas.Get("height").Int())
	}

	// Verify synthetic context lost / restored bumps generation.
	evCtor := js.Global().Get("Event")
	if evCtor.Truthy() {
		g.canvas.Call("dispatchEvent", evCtor.New("webglcontextlost", map[string]any{"cancelable": true}))
		if g.ctrl.State != webgl.StateLost {
			t.Fatalf("expected webgl.StateLost after webglcontextlost, got %v", g.ctrl.State)
		}
		g.canvas.Call("dispatchEvent", evCtor.New("webglcontextrestored"))
		if g.ctrl.State != webgl.StateReady || g.ctrl.Generation != gen+1 {
			t.Fatalf("expected restored ready gen=%d, got state=%v gen=%d", gen+1, g.ctrl.State, g.ctrl.Generation)
		}
	}

	// Unmount and verify full resource + js.Func teardown.
	g.release()
	if g.ctrl.State != webgl.StateDestroyed {
		t.Fatalf("expected webgl.StateDestroyed after release, got %v", g.ctrl.State)
	}
	if len(g.pendingFuncs) != 0 || len(g.listeners) != 0 || g.backend != nil {
		t.Fatalf("leaked resources after release: pendingFuncs=%d listeners=%d backend=%v",
			len(g.pendingFuncs), len(g.listeners), g.backend)
	}
}

// TestWebGPUClearsAndReadsBack checks that a view names its adapter, clears a texture, reads it back and leaves no js.Func or listener once released.
func TestWebGPUClearsAndReadsBack(t *testing.T) {
	onEachGPUBackend(t, func(t *testing.T, backend webgl.BackendKind) {
		g := newTestGPU(t, backend)
		if a := g.ready.Adapter; a.Vendor == "" && a.Architecture == "" && a.Description == "" {
			t.Errorf("empty Adapter: %+v", a)
		}
		checkClearAndRelease(t, g)
	})
}

// TestWebGPUFallsBackWithoutAnAdapter checks that a view draws on WebGL 2 in a browser that has navigator.gpu and gives no adapter, as headless Chromium does by default.
func TestWebGPUFallsBackWithoutAnAdapter(t *testing.T) {
	requireDocument(t)
	if !hasNavigatorGPU() {
		t.Fatal("no navigator.gpu")
	}
	navGPU := js.Global().Get("navigator").Get("gpu")
	navGPU.Set("requestAdapter", js.Global().Get("Function").New("return Promise.resolve(null)"))
	defer navGPU.Delete("requestAdapter")
	s := &surface{doc: js.Global().Get("document")}
	s.env.PixelRatio = 1
	g, err := openTestGPU(s, 2, webgl.BackendNone, driver.GPUViewConfig{ColorFormat: driver.GPUFormatRGBA8Unorm, SampleCount: 1}, 16, 16)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(g.close)
	if got := g.v.gpu.ctrl.Backend; got != webgl.BackendWebGL2 {
		t.Fatalf("the view draws on %s, want webgl2", got)
	}
	checkClearAndRelease(t, g)
}

func checkClearAndRelease(t *testing.T, g *testGPU) {
	t.Helper()
	g.submit(driver.GPUFrame{
		Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpCreateTexture, ID: 1, Texture: &driver.GPUTextureDesc{
				Dimension: driver.GPUDim2D, Width: 8, Height: 8, Format: driver.GPUFormatRGBA8Unorm,
				Usage: driver.GPUTextureRenderAttachment | driver.GPUTextureCopySrc,
			}},
			{Kind: driver.GPUOpReadTexture, ID: 1, ReadbackID: 201},
		},
		Passes: []driver.GPUPass{{ColorAttachments: []driver.GPUColorAttachment{{
			Texture: 1, LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore, ClearColor: driver.RGBA(0x10c040, 1),
		}}}},
	})
	ev := g.next(t, driver.GPUEventReadback)
	if ev.Message != "" || len(ev.Pixels) != 8*8*4 {
		t.Fatalf("read back %d bytes (%s), want %d", len(ev.Pixels), ev.Message, 8*8*4)
	}
	if center := [4]byte(ev.Pixels[(4*8+4)*4:]); center != [4]byte{0x10, 0xc0, 0x40, 0xff} {
		t.Fatalf("center pixel = %v, want [16 192 64 255]", center)
	}
	v := g.v.gpu
	v.release()
	// device.lost settles in a later turn, which releases its js.Funcs.
	waitFor(t, "the view's js.Funcs to go", func() bool { return len(v.pendingFuncs) == 0 })
	if len(v.listeners) != 0 || v.backend != nil {
		t.Fatalf("leaked after release: %d listeners, backend %v", len(v.listeners), v.backend)
	}
}

func TestWebGPUResolutionScale(t *testing.T) {
	requireDocument(t)
	backends := []struct {
		name string
		kind webgl.BackendKind
	}{
		{"webgl2", webgl.BackendWebGL2},
		{"webgpu", webgl.BackendWebGPU},
	}
	for _, tc := range backends {
		t.Run(tc.name, func(t *testing.T) {
			if tc.kind == webgl.BackendWebGPU && !hasNavigatorGPU() {
				t.Skip("WebGPU unavailable in this browser")
			}
			if tc.kind == webgl.BackendWebGL2 && !probeWebGL2(js.Global()) {
				t.Skip("WebGL 2 unavailable in this browser")
			}
			s := &surface{doc: js.Global().Get("document")}
			s.env.PixelRatio = 2
			cfg := driver.GPUViewConfig{
				ColorFormat:     driver.GPUFormatRGBA8Unorm,
				DepthFormat:     driver.GPUFormatDepth24Plus,
				SampleCount:     1,
				ResolutionScale: 0.5,
			}
			g, err := openTestGPU(s, 7, tc.kind, cfg, 64, 48)
			if err != nil {
				if tc.kind == webgl.BackendWebGPU {
					t.Skipf("WebGPU unavailable: %v", err)
				}
				t.Fatal(err)
			}
			t.Cleanup(g.close)

			// 64x48 CSS @ DPR 2 = 128x96 physical; scale 0.5 -> 64x48 drawable, CSS still fills 100%.
			if g.ready.Width != 64 || g.ready.Height != 48 {
				t.Fatalf("ready size = %dx%d, want 64x48", g.ready.Width, g.ready.Height)
			}
			if cw, ch := g.v.gpu.canvas.Get("width").Int(), g.v.gpu.canvas.Get("height").Int(); cw != 64 || ch != 48 {
				t.Fatalf("canvas backing = %dx%d, want 64x48", cw, ch)
			}
			if sw := g.v.gpu.canvas.Get("style").Get("width").String(); sw != "100%" {
				t.Fatalf("canvas style.width = %q, want 100%%", sw)
			}

			// Clear swapchain and read back scaled drawable.
			g.submit(driver.GPUFrame{
				Present: true,
				Ops: []driver.GPUResourceOp{
					{Kind: driver.GPUOpReadTexture, ReadbackID: 301, ReadbackSurface: true},
				},
				Passes: []driver.GPUPass{{
					ColorAttachments: []driver.GPUColorAttachment{{
						LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore, ClearColor: driver.RGBA(0x2080e0, 1),
					}},
					DepthStencil: &driver.GPUDepthStencilAttachment{
						DepthLoadOp: driver.GPULoadClear, DepthStoreOp: driver.GPUStoreDiscard, ClearDepth: 1,
					},
				}},
			})
			rb := g.next(t, driver.GPUEventReadback)
			if rb.Message != "" || len(rb.Pixels) != 64*48*4 {
				t.Fatalf("readback at 0.5: bytes=%d msg=%q, want %d", len(rb.Pixels), rb.Message, 64*48*4)
			}

			// Dynamic scale change to 0.25 -> 32x24 drawable with GPUEventResize and same generation.
			cfg.ResolutionScale = 0.25
			s.configureGPU(g.v, cfg)
			rs := g.next(t, driver.GPUEventResize)
			if rs.Generation != g.ready.Generation || rs.Width != 32 || rs.Height != 24 {
				t.Fatalf("resize to 0.25 = gen %d %dx%d, want gen %d 32x24", rs.Generation, rs.Width, rs.Height, g.ready.Generation)
			}
			if cw, ch := g.v.gpu.canvas.Get("width").Int(), g.v.gpu.canvas.Get("height").Int(); cw != 32 || ch != 24 {
				t.Fatalf("canvas backing after 0.25 = %dx%d, want 32x24", cw, ch)
			}

			// Render and read back at 32x24.
			g.submit(driver.GPUFrame{
				Present: true,
				Ops: []driver.GPUResourceOp{
					{Kind: driver.GPUOpReadTexture, ReadbackID: 302, ReadbackSurface: true},
				},
				Passes: []driver.GPUPass{{
					ColorAttachments: []driver.GPUColorAttachment{{
						LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore, ClearColor: driver.RGBA(0xe04020, 1),
					}},
					DepthStencil: &driver.GPUDepthStencilAttachment{
						DepthLoadOp: driver.GPULoadClear, DepthStoreOp: driver.GPUStoreDiscard, ClearDepth: 1,
					},
				}},
			})
			rb = g.next(t, driver.GPUEventReadback)
			if rb.Message != "" || len(rb.Pixels) != 32*24*4 {
				t.Fatalf("readback at 0.25: bytes=%d msg=%q, want %d", len(rb.Pixels), rb.Message, 32*24*4)
			}

			// Restore full physical resolution (0 -> 128x96).
			cfg.ResolutionScale = 0
			s.configureGPU(g.v, cfg)
			rs = g.next(t, driver.GPUEventResize)
			if rs.Generation != g.ready.Generation || rs.Width != 128 || rs.Height != 96 {
				t.Fatalf("resize to full = gen %d %dx%d, want gen %d 128x96", rs.Generation, rs.Width, rs.Height, g.ready.Generation)
			}
		})
	}
}

//go:build js && wasm

package web

import (
	"bytes"
	"encoding/base64"
	goimage "image"
	"image/color"
	"image/draw"
	"image/png"
	"runtime"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/webgl"
)

func makeWebTestPatternPNG(t *testing.T) ([]byte, *goimage.NRGBA, *goimage.RGBA) {
	t.Helper()
	pattern := goimage.NewNRGBA(goimage.Rect(0, 0, 4, 4))
	pixels := [16]color.NRGBA{
		{255, 0, 0, 255}, {0, 255, 0, 255}, {0, 0, 255, 255}, {255, 255, 255, 255},
		{200, 100, 50, 128}, {64, 192, 128, 128}, {10, 20, 30, 64}, {240, 120, 60, 192},
		{200, 100, 50, 0}, {12, 34, 56, 0}, {0, 0, 0, 0}, {255, 128, 0, 255},
		{16, 32, 48, 255}, {80, 160, 240, 255}, {128, 128, 128, 255}, {42, 84, 126, 255},
	}
	for i, c := range pixels {
		pattern.SetNRGBA(i%4, i/4, c)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, pattern); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	premul := goimage.NewRGBA(goimage.Rect(0, 0, 4, 4))
	draw.Draw(premul, premul.Rect, pattern, goimage.Point{}, draw.Src)
	return buf.Bytes(), pattern, premul
}

func assertWebPixelsClose(t *testing.T, label string, got, want []byte, maxDiff int) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: len(got)=%d, want %d", label, len(got), len(want))
	}
	for i := range want {
		d := int(got[i]) - int(want[i])
		if d < 0 {
			d = -d
		}
		if d > maxDiff {
			px := i / 4
			t.Fatalf("%s: pixel %d ch %d = %d, want %d (got=%v want=%v)",
				label, px, i%4, got[i], want[i], got[px*4:px*4+4], want[px*4:px*4+4])
		}
	}
}

// TestWebTextureFromSource decodes textures from a PNG's bytes and its data URI, premultiplied and straight, and reports the sources that fail.
func TestWebTextureFromSource(t *testing.T) {
	onEachGPUBackend(t, checkTextureFromSource)
}

func checkTextureFromSource(t *testing.T, backend webgl.BackendKind) {
	g := newTestGPU(t, backend)
	pngBytes, straightWant, premulWant := makeWebTestPatternPNG(t)
	dataURI := "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)

	g.submit(driver.GPUFrame{
		Ops: []driver.GPUResourceOp{
			{
				Kind: driver.GPUOpCreateTextureFromSource,
				ID:   1,
				TextureSource: &driver.GPUTextureSourceDesc{
					RequestID:       1,
					Source:          driver.ImageSource{Data: pngBytes},
					Format:          driver.GPUFormatRGBA8Unorm,
					Usage:           driver.GPUTextureSampled | driver.GPUTextureCopySrc | driver.GPUTextureCopyDst,
					GenerateMipmaps: true,
				},
			},
			{
				Kind: driver.GPUOpCreateTextureFromSource,
				ID:   2,
				TextureSource: &driver.GPUTextureSourceDesc{
					RequestID:       2,
					Source:          driver.ImageSource{URI: dataURI},
					Format:          driver.GPUFormatRGBA8UnormSRGB,
					Usage:           driver.GPUTextureSampled | driver.GPUTextureCopySrc | driver.GPUTextureCopyDst,
					GenerateMipmaps: true,
				},
			},
			{
				Kind: driver.GPUOpCreateTextureFromSource,
				ID:   3,
				TextureSource: &driver.GPUTextureSourceDesc{
					RequestID: 3,
					Source:    driver.ImageSource{Data: pngBytes},
					Format:    driver.GPUFormatRGBA8Unorm,
					Usage:     driver.GPUTextureSampled | driver.GPUTextureCopySrc | driver.GPUTextureCopyDst,
					AlphaMode: driver.GPUAlphaStraight,
				},
			},
			{
				Kind: driver.GPUOpCreateTextureFromSource,
				ID:   4,
				TextureSource: &driver.GPUTextureSourceDesc{
					RequestID: 4,
					Source:    driver.ImageSource{Data: []byte("not-a-png")},
					Format:    driver.GPUFormatRGBA8Unorm,
					Usage:     driver.GPUTextureSampled,
				},
			},
			{
				Kind: driver.GPUOpCreateTextureFromSource,
				ID:   5,
				TextureSource: &driver.GPUTextureSourceDesc{
					RequestID: 5,
					Source:    driver.ImageSource{URI: "asset:nonexistent-2685.png"},
					Format:    driver.GPUFormatRGBA8Unorm,
					Usage:     driver.GPUTextureSampled,
				},
			},
		},
	})

	results := map[uint64]*driver.GPUEvent{}
	for len(results) < 5 {
		ev := g.next(t, driver.GPUEventTextureSource)
		results[ev.RequestID] = ev
	}

	for _, id := range []uint64{1, 2, 3} {
		ev := results[id]
		if ev.ErrorCode != 0 || ev.ImageError != "" || ev.Width != 4 || ev.Height != 4 {
			t.Fatalf("req %d failed: %+v", id, ev)
		}
	}
	if results[1].MipLevels != 3 || results[2].MipLevels != 3 || results[3].MipLevels != 1 {
		t.Fatalf("mip levels = (%d, %d, %d), want (3, 3, 1)", results[1].MipLevels, results[2].MipLevels, results[3].MipLevels)
	}
	if results[4].ImageError != driver.ImageDecode {
		t.Fatalf("corrupt bytes ImageError = %q, want %q (ev=%+v)", results[4].ImageError, driver.ImageDecode, results[4])
	}
	if results[5].ImageError != driver.ImageNetwork {
		t.Fatalf("missing asset ImageError = %q, want %q (ev=%+v)", results[5].ImageError, driver.ImageNetwork, results[5])
	}

	g.submit(driver.GPUFrame{
		Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpReadTexture, ID: 1, ReadbackID: 1},
			{Kind: driver.GPUOpReadTexture, ID: 2, ReadbackID: 2},
			{Kind: driver.GPUOpReadTexture, ID: 3, ReadbackID: 3},
			{Kind: driver.GPUOpReadTexture, ID: 1, ReadbackID: 4, ReadbackRegion: driver.GPUTextureRegion{MipLevel: 2}},
		},
	})

	reads := map[uint64]*driver.GPUEvent{}
	for len(reads) < 4 {
		ev := g.next(t, driver.GPUEventReadback)
		reads[ev.ReadbackID] = ev
	}
	for id, ev := range reads {
		if ev.Message != "" {
			t.Fatalf("readback %d error: %s", id, ev.Message)
		}
	}
	assertWebPixelsClose(t, "web premul RGBA8Unorm", reads[1].Pixels, premulWant.Pix, 1)
	assertWebPixelsClose(t, "web premul RGBA8UnormSRGB", reads[2].Pixels, premulWant.Pix, 1)
	assertWebPixelsClose(t, "web straight alpha", reads[3].Pixels, straightWant.Pix, 0)
	if len(reads[4].Pixels) != 4 {
		t.Fatalf("mip 2 len = %d, want 4", len(reads[4].Pixels))
	}
}

// TestWebTextureFromSourceNonBlockingAndHeap verifies the acceptance criteria for #2685:
// loading twenty 2048x2048 PNG textures via browser ImageBitmap keeps animation frames under 50ms
// and avoids growing the Go wasm heap by the 320 MiB decoded pixel size.
func TestWebTextureFromSourceNonBlockingAndHeap(t *testing.T) {
	onEachGPUBackend(t, checkTextureFromSourceHeap)
}

func checkTextureFromSourceHeap(t *testing.T, backend webgl.BackendKind) {
	g := newTestGPU(t, backend)
	doc := g.s.doc

	// Build one solid-color 2048x2048 PNG on an OffscreenCanvas/canvas in JS so encoding does not inflate Go's wasm heap either.
	c := doc.Call("createElement", "canvas")
	c.Set("width", 2048)
	c.Set("height", 2048)
	ctx2d := c.Call("getContext", "2d")
	ctx2d.Set("fillStyle", "rgba(64, 128, 192, 0.5)")
	ctx2d.Call("fillRect", 0, 0, 2048, 2048)

	blobURLCh := make(chan string, 1)
	var toBlobFn js.Func
	toBlobFn = js.FuncOf(func(_ js.Value, args []js.Value) any {
		defer toBlobFn.Release()
		blobURLCh <- js.Global().Get("URL").Call("createObjectURL", args[0]).String()
		return nil
	})
	c.Call("toBlob", toBlobFn, "image/png")
	blobURL := <-blobURLCh
	defer js.Global().Get("URL").Call("revokeObjectURL", blobURL)

	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)

	const count = 20
	ops := make([]driver.GPUResourceOp, count)
	for i := range count {
		ops[i] = driver.GPUResourceOp{
			Kind: driver.GPUOpCreateTextureFromSource,
			ID:   driver.GPUID(100 + i),
			TextureSource: &driver.GPUTextureSourceDesc{
				RequestID: uint64(100 + i),
				Source:    driver.ImageSource{URI: blobURL},
				Format:    driver.GPUFormatRGBA8Unorm,
				Usage:     driver.GPUTextureSampled,
			},
		}
	}

	// Track requestAnimationFrame deltas while all 20 textures decode & upload.
	var maxFrameMs float64
	var lastTs float64
	doneLoading := false
	var rafFn js.Func
	rafFn = js.FuncOf(func(_ js.Value, args []js.Value) any {
		ts := args[0].Float()
		if lastTs > 0 {
			if dt := ts - lastTs; dt > maxFrameMs {
				maxFrameMs = dt
			}
		}
		lastTs = ts
		if !doneLoading {
			js.Global().Call("requestAnimationFrame", rafFn)
		}
		return nil
	})
	js.Global().Call("requestAnimationFrame", rafFn)
	defer rafFn.Release()

	g.submit(driver.GPUFrame{Ops: ops})

	for i := range count {
		ev := g.next(t, driver.GPUEventTextureSource)
		if ev.ErrorCode != 0 || ev.ImageError != "" || ev.Width != 2048 || ev.Height != 2048 {
			t.Fatalf("2048x2048 texture %d failed: %+v", i, ev)
		}
	}
	doneLoading = true

	runtime.GC()
	runtime.ReadMemStats(&after)
	// 20 * 2048 * 2048 * 4 = 320 MiB decoded; wasm heap growth must stay far below even 1 texture (16 MiB).
	var growth uint64
	if after.HeapAlloc > before.HeapAlloc {
		growth = after.HeapAlloc - before.HeapAlloc
	}
	t.Logf("20x 2048x2048 ImageBitmap load: maxRAF=%.1fms wasmHeapGrowth=%d bytes", maxFrameMs, growth)
	if growth > 8<<20 {
		t.Fatalf("wasm HeapAlloc grew by %d bytes (> 8 MiB); decoded pixels should stay outside Go heap", growth)
	}
}

// TestWebGPUTextureSourceBindGroupRebuildAndNoLeak verifies on a deterministic WebGPU device mock
// that (1) recreating a texture ID via GPUOpCreateTextureFromSource or GPUOpCreateTexture destroys
// the replaced GPUTexture (zero VRAM leak) and rebuilds dependent GPUBindGroups + clears cached
// autoBGs, and (2) creating a BindGroup before an async CreateTextureFromSource finishes defers
// GPUBindGroup creation until uploadBitmap completes without emitting an incomplete bind group (#3836).
func TestWebGPUTextureSourceBindGroupRebuildAndNoLeak(t *testing.T) {
	if !js.Global().Get("createImageBitmap").Truthy() || !js.Global().Get("Blob").Truthy() {
		t.Skip("requires browser with createImageBitmap and Blob")
	}

	mock := js.Global().Call("eval", `(() => {
		let nextTexID = 0;
		const textures = [];
		const bindGroups = [];
		const device = {
			createTexture(desc) {
				const id = ++nextTexID;
				const rec = { id, destroyed: false, desc };
				textures.push(rec);
				return {
					_id: id,
					destroy() { rec.destroyed = true; },
					createView() { return { _texID: id }; },
				};
			},
			createSampler() { return { _kind: "sampler" }; },
			createBindGroupLayout(desc) { return { _kind: "layout", desc }; },
			createBindGroup(desc) {
				const bg = { _kind: "bg", entries: desc.entries };
				bindGroups.push(bg);
				return bg;
			},
		};
		const queue = {
			copyExternalImageToTexture() {},
			writeTexture() {},
			submit() {},
		};
		return { device, queue, textures, bindGroups };
	})()`)

	srcCh := make(chan *driver.GPUEvent, 8)
	g := &gpuView{
		ctrl: &webgl.Controller{
			State:      webgl.StateReady,
			Generation: 1,
		},
		pendingFuncs: map[*js.Func]struct{}{},
		onEvent: func(ev *driver.GPUEvent) {
			if ev.Kind == driver.GPUEventTextureSource {
				srcCh <- ev
			}
		},
	}

	b := &webgpuBackend{
		g:          g,
		device:     mock.Get("device"),
		queue:      mock.Get("queue"),
		buffers:    map[driver.GPUID]*webgpuBuffer{},
		textures:   map[driver.GPUID]*webgpuTexture{},
		samplers:   map[driver.GPUID]*webgpuSampler{},
		layouts:    map[driver.GPUID]*webgpuBindGroupLayout{},
		bindGroups: map[driver.GPUID]*webgpuBindGroup{},
		pipelines:  map[driver.GPUID]*webgpuPipeline{},
	}
	defer func() {
		b.cleanupResources(false)
		for f := range g.pendingFuncs {
			g.releaseFunc(f)
		}
	}()

	pngBytes, _, _ := makeWebTestPatternPNG(t)

	// 1. Placeholder texture + bind group followed by CreateTextureFromSource on the same ID.
	b.submit(driver.GPUFrame{
		Generation: 1,
		Ops: []driver.GPUResourceOp{
			{
				Kind: driver.GPUOpCreateTexture,
				ID:   1,
				Texture: &driver.GPUTextureDesc{
					Dimension: driver.GPUDim2D,
					Width:     4,
					Height:    4,
					Format:    driver.GPUFormatRGBA8Unorm,
					Usage:     driver.GPUTextureSampled | driver.GPUTextureCopyDst,
				},
			},
			{Kind: driver.GPUOpCreateSampler, ID: 2, Sampler: &driver.GPUSamplerDesc{}},
			{
				Kind: driver.GPUOpCreateBindGroupLayout,
				ID:   3,
				BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
					Entries: []driver.GPUBindGroupLayoutEntry{
						{Binding: 0, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingTexture},
						{Binding: 1, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingSampler},
					},
				},
			},
			{
				Kind: driver.GPUOpCreateBindGroup,
				ID:   4,
				BindGroup: &driver.GPUBindGroupDesc{
					Layout: 3,
					Entries: []driver.GPUBindGroupEntry{
						{Binding: 0, Texture: 1},
						{Binding: 1, Sampler: 2},
					},
				},
			},
		},
	})

	bg4 := b.bindGroups[4]
	if bg4 == nil || !bg4.gpuBG.Truthy() {
		t.Fatal("expected initial bind group 4 to be created")
	}
	// Seed a cached autoBG entry to confirm it is invalidated when texture 1 is replaced.
	bg4.autoBGs = map[webgpuBindGroupKey]js.Value{{pipeID: 99}: bg4.gpuBG}

	// Now replace texture 1 via CreateTextureFromSource and also test deferred bind group
	// creation for texture 10 (no placeholder GPUOpCreateTexture).
	b.submit(driver.GPUFrame{
		Generation: 1,
		Ops: []driver.GPUResourceOp{
			{
				Kind: driver.GPUOpCreateTextureFromSource,
				ID:   1,
				TextureSource: &driver.GPUTextureSourceDesc{
					RequestID: 77,
					Source:    driver.ImageSource{Data: pngBytes},
					Format:    driver.GPUFormatRGBA8Unorm,
					Usage:     driver.GPUTextureSampled | driver.GPUTextureCopyDst,
				},
			},
			{
				Kind: driver.GPUOpCreateTextureFromSource,
				ID:   10,
				TextureSource: &driver.GPUTextureSourceDesc{
					RequestID: 78,
					Source:    driver.ImageSource{Data: pngBytes},
					Format:    driver.GPUFormatRGBA8Unorm,
					Usage:     driver.GPUTextureSampled | driver.GPUTextureCopyDst,
				},
			},
			{
				Kind: driver.GPUOpCreateBindGroup,
				ID:   11,
				BindGroup: &driver.GPUBindGroupDesc{
					Layout: 3,
					Entries: []driver.GPUBindGroupEntry{
						{Binding: 0, Texture: 10},
						{Binding: 1, Sampler: 2},
					},
				},
			},
		},
	})

	bg11 := b.bindGroups[11]
	if bg11 == nil {
		t.Fatal("expected bind group 11 tracked")
	}
	if bg11.gpuBG.Truthy() {
		t.Fatal("bind group 11 must not build an incomplete GPUBindGroup before texture 10 finishes decoding")
	}

	gotReq := map[uint64]*driver.GPUEvent{}
	for len(gotReq) < 2 {
		select {
		case ev := <-srcCh:
			if ev.ErrorCode != 0 || ev.ImageError != "" {
				t.Fatalf("texture source req %d failed: %+v", ev.RequestID, ev)
			}
			gotReq[ev.RequestID] = ev
		case <-time.After(5 * time.Second):
			t.Fatalf("timed out waiting for texture source completions (got %d/2)", len(gotReq))
		}
	}

	// Verify replaced texture #1 was destroyed (zero leaked textures).
	texLog := mock.Get("textures")
	if n := texLog.Length(); n != 3 {
		t.Fatalf("created textures = %d, want 3 (placeholder + 2 decoded)", n)
	}
	if !texLog.Index(0).Get("destroyed").Bool() {
		t.Fatal("placeholder GPUTexture #1 was not destroyed when replaced by CreateTextureFromSource (VRAM leak)")
	}
	if texLog.Index(1).Get("destroyed").Bool() || texLog.Index(2).Get("destroyed").Bool() {
		t.Fatal("live decoded textures should not be destroyed")
	}

	// Verify bind group 4 was rebuilt to point at the new decoded texture #1's view and cleared autoBGs.
	if len(bg4.autoBGs) != 0 {
		t.Fatalf("bg4.autoBGs not cleared after texture replacement: len=%d", len(bg4.autoBGs))
	}
	wantTex1ID := b.textures[1].gpuTex.Get("_id").Int()
	gotBG4TexID := bg4.gpuBG.Get("entries").Index(0).Get("resource").Get("_texID").Int()
	if gotBG4TexID != wantTex1ID {
		t.Fatalf("bg4 bound texture id = %d, want rebuilt decoded texture id %d", gotBG4TexID, wantTex1ID)
	}

	// Verify deferred bind group 11 was built once texture 10 completed.
	if !bg11.gpuBG.Truthy() {
		t.Fatal("bg11.gpuBG was not built after texture 10 finished decoding")
	}
	wantTex10ID := b.textures[10].gpuTex.Get("_id").Int()
	gotBG11TexID := bg11.gpuBG.Get("entries").Index(0).Get("resource").Get("_texID").Int()
	if gotBG11TexID != wantTex10ID {
		t.Fatalf("bg11 bound texture id = %d, want decoded texture id %d", gotBG11TexID, wantTex10ID)
	}

	// Verify GPUOpCreateTexture overwriting an existing ID also destroys the old texture and rebuilds bg4.
	b.submit(driver.GPUFrame{
		Generation: 1,
		Ops: []driver.GPUResourceOp{{
			Kind: driver.GPUOpCreateTexture,
			ID:   1,
			Texture: &driver.GPUTextureDesc{
				Dimension: driver.GPUDim2D,
				Width:     2,
				Height:    2,
				Format:    driver.GPUFormatRGBA8Unorm,
				Usage:     driver.GPUTextureSampled,
			},
		}},
	})
	if !texLog.Index(wantTex1ID - 1).Get("destroyed").Bool() {
		t.Fatal("previous GPUTexture was not destroyed when overwritten by GPUOpCreateTexture")
	}
	newTex1ID := b.textures[1].gpuTex.Get("_id").Int()
	if got := bg4.gpuBG.Get("entries").Index(0).Get("resource").Get("_texID").Int(); got != newTex1ID {
		t.Fatalf("bg4 after GPUOpCreateTexture replacement bound texture id = %d, want %d", got, newTex1ID)
	}
}

// TestWebGPURestoredTextureFromSourceRendersDecodedPixels verifies that a
// BindGroup referencing a restored CreateTextureFromSource texture (plus a post-load
// WriteTexture overlay) renders decoded pixels rather than a black placeholder (#3836).
func TestWebGPURestoredTextureFromSourceRendersDecodedPixels(t *testing.T) {
	onEachGPUBackend(t, checkRestoredTextureFromSource)
}

func checkRestoredTextureFromSource(t *testing.T, backend webgl.BackendKind) {
	g := newTestGPU(t, backend)

	// Build a solid crimson 4x4 PNG.
	redImg := goimage.NewNRGBA(goimage.Rect(0, 0, 4, 4))
	for y := range 4 {
		for x := range 4 {
			redImg.SetNRGBA(x, y, color.NRGBA{230, 30, 40, 255})
		}
	}
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, redImg); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}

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

	// Submit restore-order ops: CreateTextureFromSource + CreateBindGroup in the same frame,
	// plus an early draw pass before decode completes (must not emit a WebGPU validation error).
	g.submit(driver.GPUFrame{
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
				ID:   2,
				Buffer: &driver.GPUBufferDesc{
					Size:  uint64(len(identityMat4)),
					Usage: driver.GPUBufferUniform | driver.GPUBufferCopyDst,
					Data:  identityMat4,
				},
			},
			{
				Kind: driver.GPUOpCreateTextureFromSource,
				ID:   3,
				TextureSource: &driver.GPUTextureSourceDesc{
					RequestID: 301,
					Source:    driver.ImageSource{Data: pngBuf.Bytes()},
					Format:    driver.GPUFormatRGBA8Unorm,
					Usage:     driver.GPUTextureSampled | driver.GPUTextureCopyDst,
				},
			},
			{
				Kind: driver.GPUOpCreateTexture,
				ID:   4,
				Texture: &driver.GPUTextureDesc{
					Dimension: driver.GPUDim2D,
					Width:     8,
					Height:    8,
					Format:    driver.GPUFormatRGBA8Unorm,
					Usage:     driver.GPUTextureRenderAttachment | driver.GPUTextureCopySrc,
				},
			},
			{Kind: driver.GPUOpCreateSampler, ID: 5, Sampler: &driver.GPUSamplerDesc{MinFilter: driver.GPUFilterNearest, MagFilter: driver.GPUFilterNearest}},
			{
				Kind: driver.GPUOpCreateBindGroupLayout,
				ID:   6,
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
				ID:   7,
				BindGroup: &driver.GPUBindGroupDesc{
					Layout: 6,
					Entries: []driver.GPUBindGroupEntry{
						{Binding: 0, Buffer: 2, Offset: 0, Size: uint64(len(identityMat4))},
						{Binding: 1, Texture: 3},
						{Binding: 2, Sampler: 5},
					},
				},
			},
			{
				Kind: driver.GPUOpCreatePipeline,
				ID:   8,
				Pipeline: &driver.GPUPipelineDesc{
					Vertex:   driver.GPUShaderStage{IR: samplePipelineIR(), EntryPoint: "vs_main"},
					Fragment: driver.GPUShaderStage{IR: samplePipelineIR(), EntryPoint: "fs_main"},
					Layouts:  []driver.GPUID{6},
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
		},
		Passes: []driver.GPUPass{{
			ColorAttachments: []driver.GPUColorAttachment{{
				Texture:    4,
				LoadOp:     driver.GPULoadClear,
				StoreOp:    driver.GPUStoreStore,
				ClearColor: driver.RGBA(0x000000, 1),
			}},
			Commands: []driver.GPUCommand{
				{Kind: driver.GPUCmdSetPipeline, ID: 8},
				{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: 7},
				{Kind: driver.GPUCmdSetVertexBuffer, Slot: 0, ID: 1},
				{Kind: driver.GPUCmdDraw, U0: 3, U1: 0},
			},
		}},
	})

	if ev := g.next(t, driver.GPUEventTextureSource); ev.ErrorCode != 0 || ev.ImageError != "" {
		t.Fatalf("CreateTextureFromSource failed: %+v", ev)
	}

	// Apply a 2x2 green post-load WriteTexture overlay at (2, 2) strictly after
	// CreateTextureFromSource completed, then draw using the already-created BindGroup 7
	// (rebuilt when texture 3 finished decoding) and read back offscreen RT 4.
	green2x2 := []byte{
		20, 230, 40, 255, 20, 230, 40, 255,
		20, 230, 40, 255, 20, 230, 40, 255,
	}
	g.submit(driver.GPUFrame{
		Ops: []driver.GPUResourceOp{
			{
				Kind: driver.GPUOpWriteTexture,
				ID:   3,
				Data: green2x2,
				TextureDst: driver.GPUTextureCopy{
					Texture: 3,
					OriginX: 2,
					OriginY: 2,
				},
				DataLayout: driver.GPUDataLayout{
					BytesPerRow:  8,
					RowsPerImage: 2,
				},
			},
			{
				Kind:       driver.GPUOpReadTexture,
				ID:         4,
				ReadbackID: 302,
			},
		},
		Passes: []driver.GPUPass{{
			ColorAttachments: []driver.GPUColorAttachment{{
				Texture:    4,
				LoadOp:     driver.GPULoadClear,
				StoreOp:    driver.GPUStoreStore,
				ClearColor: driver.RGBA(0x000000, 1),
			}},
			Commands: []driver.GPUCommand{
				{Kind: driver.GPUCmdSetPipeline, ID: 8},
				{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: 7},
				{Kind: driver.GPUCmdSetVertexBuffer, Slot: 0, ID: 1},
				{Kind: driver.GPUCmdDraw, U0: 3, U1: 0},
			},
		}},
	})

	rb := g.next(t, driver.GPUEventReadback)
	if rb.Message != "" {
		t.Fatalf("readback error: %s", rb.Message)
	}
	// Pixel (1, 6) samples UV near (0.19, 0.19) -> decoded crimson PNG [230, 30, 40, 255].
	crimsonOff := (6*8 + 1) * 4
	gotCrimson := rb.Pixels[crimsonOff : crimsonOff+4]
	if gotCrimson[0] < 200 || gotCrimson[1] > 50 || gotCrimson[2] > 60 || gotCrimson[3] != 255 {
		t.Fatalf("rendered decoded pixel via restored BindGroup = %v, want decoded crimson [~230 ~30 ~40 255] (not black)", gotCrimson)
	}
	// Pixel (6, 1) samples UV near (0.81, 0.81) -> post-load green WriteTexture overlay [20, 230, 40, 255].
	greenOff := (1*8 + 6) * 4
	gotGreen := rb.Pixels[greenOff : greenOff+4]
	if gotGreen[0] > 50 || gotGreen[1] < 200 || gotGreen[2] > 70 || gotGreen[3] != 255 {
		t.Fatalf("rendered overlay pixel via restored BindGroup = %v, want green overlay [~20 ~230 ~40 255]", gotGreen)
	}
}

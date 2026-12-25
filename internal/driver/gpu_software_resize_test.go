package driver

import (
	"bytes"
	"math"
	"testing"
)

func assertClearedSwapBuffers(t *testing.T, dev *GPUSoftwareDevice, w, h, samples int) {
	t.Helper()
	gotW, gotH := dev.Size()
	if gotW != w || gotH != h {
		t.Fatalf("Size() = (%d, %d), want (%d, %d)", gotW, gotH, w, h)
	}
	wantColor := w * h * 4
	wantSamp := w * h * samples
	if len(dev.colorBuf) != wantColor {
		t.Fatalf("len(colorBuf) = %d, want %d", len(dev.colorBuf), wantColor)
	}
	if len(dev.swapColor) != wantSamp*4 {
		t.Fatalf("len(swapColor) = %d, want %d", len(dev.swapColor), wantSamp*4)
	}
	if len(dev.depthBuf) != wantSamp {
		t.Fatalf("len(depthBuf) = %d, want %d", len(dev.depthBuf), wantSamp)
	}
	if len(dev.stencilBuf) != wantSamp {
		t.Fatalf("len(stencilBuf) = %d, want %d", len(dev.stencilBuf), wantSamp)
	}
	for i, v := range dev.colorBuf {
		if v != 0 {
			t.Fatalf("colorBuf[%d] = %d, want 0", i, v)
		}
	}
	for i, v := range dev.swapColor {
		if v != 0 {
			t.Fatalf("swapColor[%d] = %v, want 0", i, v)
		}
	}
	for i, v := range dev.depthBuf {
		if v != 1.0 {
			t.Fatalf("depthBuf[%d] = %v, want 1.0", i, v)
		}
	}
	for i, v := range dev.stencilBuf {
		if v != 0 {
			t.Fatalf("stencilBuf[%d] = %d, want 0", i, v)
		}
	}
}

func dirtySwapBuffers(dev *GPUSoftwareDevice) {
	for i := range dev.colorBuf {
		dev.colorBuf[i] = 0xAA
	}
	for i := range dev.swapColor {
		dev.swapColor[i] = 0.75
	}
	for i := range dev.depthBuf {
		dev.depthBuf[i] = 0.25
	}
	for i := range dev.stencilBuf {
		dev.stencilBuf[i] = 0x55
	}
}

func TestGPUSoftwareDeviceResizeBufferReuseAndContents(t *testing.T) {
	for _, samples := range []int{1, 4} {
		name := "1x"
		if samples == 4 {
			name = "msaa4"
		}
		t.Run(name, func(t *testing.T) {
			dev := NewGPUSoftwareDevice(64, 48, GPUViewConfig{
				ColorFormat: GPUFormatRGBA8Unorm,
				DepthFormat: GPUFormatDepth24PlusStencil8,
				SampleCount: samples,
			})
			defer dev.Close()
			assertClearedSwapBuffers(t, dev, 64, 48, samples)

			// Initial allocation uses exact capacity (no excess memory for fixed-size devices).
			if cap(dev.colorBuf) != 64*48*4 || cap(dev.depthBuf) != 64*48*samples {
				t.Fatalf("initial caps = (%d, %d), want exact (%d, %d)",
					cap(dev.colorBuf), cap(dev.depthBuf), 64*48*4, 64*48*samples)
			}

			colorPtr := &dev.colorBuf[0]
			swapPtr := &dev.swapColor[0]
			depthPtr := &dev.depthBuf[0]
			stencilPtr := &dev.stencilBuf[0]

			// Same-size Resize must be a no-op and preserve existing contents.
			dirtySwapBuffers(dev)
			dev.Resize(64, 48)
			if dev.colorBuf[0] != 0xAA || dev.swapColor[0] != 0.75 || dev.depthBuf[0] != 0.25 || dev.stencilBuf[0] != 0x55 {
				t.Fatal("same-size Resize cleared existing buffer contents")
			}

			// Shrink within >= cap/4 reuses backing arrays and clears active slices.
			dev.Resize(48, 40)
			assertClearedSwapBuffers(t, dev, 48, 40, samples)
			if &dev.colorBuf[0] != colorPtr || &dev.swapColor[0] != swapPtr || &dev.depthBuf[0] != depthPtr || &dev.stencilBuf[0] != stencilPtr {
				t.Fatal("shrink within cap/4 reallocated instead of reusing backing arrays")
			}

			// Grow back to previously seen size reuses backing arrays and clears both
			// the previously active region and the previously shrunk tail.
			dirtySwapBuffers(dev)
			dev.Resize(64, 48)
			assertClearedSwapBuffers(t, dev, 64, 48, samples)
			if &dev.colorBuf[0] != colorPtr || &dev.swapColor[0] != swapPtr || &dev.depthBuf[0] != depthPtr || &dev.stencilBuf[0] != stencilPtr {
				t.Fatal("grow within existing cap reallocated instead of reusing backing arrays")
			}

			// Grow past existing capacity allocates with headroom so subsequent small
			// growth steps reuse without reallocating.
			dirtySwapBuffers(dev)
			dev.Resize(70, 48)
			assertClearedSwapBuffers(t, dev, 70, 48, samples)
			if cap(dev.depthBuf) <= 70*48*samples {
				t.Fatalf("growth did not reserve headroom: cap=%d len=%d", cap(dev.depthBuf), len(dev.depthBuf))
			}
			growColorPtr := &dev.colorBuf[0]
			growSwapPtr := &dev.swapColor[0]
			growDepthPtr := &dev.depthBuf[0]
			growStencilPtr := &dev.stencilBuf[0]

			dirtySwapBuffers(dev)
			dev.Resize(75, 48)
			assertClearedSwapBuffers(t, dev, 75, 48, samples)
			if &dev.colorBuf[0] != growColorPtr || &dev.swapColor[0] != growSwapPtr || &dev.depthBuf[0] != growDepthPtr || &dev.stencilBuf[0] != growStencilPtr {
				t.Fatal("incremental growth within headroom reallocated instead of reusing")
			}

			// Shrink well below cap/4 releases oversized backing arrays.
			dirtySwapBuffers(dev)
			dev.Resize(16, 16)
			assertClearedSwapBuffers(t, dev, 16, 16, samples)
			if cap(dev.colorBuf) != 16*16*4 || cap(dev.swapColor) != 16*16*samples*4 || cap(dev.depthBuf) != 16*16*samples || cap(dev.stencilBuf) != 16*16*samples {
				t.Fatalf("oversized shrink did not release excess capacity: caps=(%d,%d,%d,%d)",
					cap(dev.colorBuf), cap(dev.swapColor), cap(dev.depthBuf), cap(dev.stencilBuf))
			}

			// Non-positive dimensions clamp to 1.
			dirtySwapBuffers(dev)
			dev.Resize(0, -5)
			assertClearedSwapBuffers(t, dev, 1, 1, samples)
		})
	}
}

func TestGPUSoftwareDeviceResizeSteadyStateAllocs(t *testing.T) {
	for _, tc := range []struct {
		name    string
		maxW, h int
		minW    int
		samples int
	}{
		{"1220_1320x800", 1320, 800, 1220, 1},
		{"msaa4_300_360x200", 360, 200, 300, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dev := NewGPUSoftwareDevice(tc.maxW, tc.h, GPUViewConfig{
				ColorFormat: GPUFormatRGBA8Unorm,
				DepthFormat: GPUFormatDepth24PlusStencil8,
				SampleCount: tc.samples,
			})
			defer dev.Close()
			span := tc.maxW - tc.minW + 1
			i := 0
			allocs := testing.AllocsPerRun(20, func() {
				dev.Resize(tc.minW+(i%span), tc.h)
				i++
			})
			if allocs != 0 {
				t.Fatalf("steady-state Resize allocated %.1f times/op, want 0", allocs)
			}
		})
	}
}

func TestGPUSoftwareDeviceResizeRenderParity(t *testing.T) {
	cfg := GPUViewConfig{
		ColorFormat: GPUFormatRGBA8Unorm,
		DepthFormat: GPUFormatDepth24PlusStencil8,
	}
	reused := NewGPUSoftwareDevice(96, 64, cfg)
	defer reused.Close()

	pass := func(c Color, d float32, st uint32) GPUFrame {
		return GPUFrame{
			Passes: []GPUPass{{
				ColorAttachments: []GPUColorAttachment{{
					LoadOp:     GPULoadClear,
					StoreOp:    GPUStoreStore,
					ClearColor: c,
				}},
				DepthStencil: &GPUDepthStencilAttachment{
					DepthLoadOp:    GPULoadClear,
					DepthStoreOp:   GPUStoreStore,
					ClearDepth:     d,
					StencilLoadOp:  GPULoadClear,
					StencilStoreOp: GPUStoreStore,
					ClearStencil:   st,
				},
			}},
		}
	}

	if _, err := reused.Submit(pass(RGB(0xcc3344), 0.25, 7)); err != nil {
		t.Fatalf("initial Submit: %v", err)
	}
	reused.Resize(64, 48)
	if _, err := reused.Submit(pass(RGB(0x2288dd), 0.6, 3)); err != nil {
		t.Fatalf("post-shrink Submit: %v", err)
	}
	reused.Resize(80, 56)
	if _, err := reused.Submit(pass(RGB(0x33aa55), 0.4, 9)); err != nil {
		t.Fatalf("post-grow Submit: %v", err)
	}

	fresh := NewGPUSoftwareDevice(80, 56, cfg)
	defer fresh.Close()
	if _, err := fresh.Submit(pass(RGB(0x33aa55), 0.4, 9)); err != nil {
		t.Fatalf("fresh Submit: %v", err)
	}

	if !bytes.Equal(reused.SurfaceImage().Pix, fresh.SurfaceImage().Pix) {
		t.Fatal("rendered image after reused Resize differs from fresh device")
	}
	for i := range fresh.depthBuf {
		if reused.depthBuf[i] != fresh.depthBuf[i] {
			t.Fatalf("depthBuf[%d] = %v, want %v", i, reused.depthBuf[i], fresh.depthBuf[i])
		}
	}
	if !bytes.Equal(reused.stencilBuf, fresh.stencilBuf) {
		t.Fatal("stencilBuf after reused Resize differs from fresh device")
	}
}

func TestGPUSoftwareClearAndFillHelpers(t *testing.T) {
	negZero := float32(math.Copysign(0, -1))
	for _, n := range []int{0, 1, 2, 3, 4, 5, 7, 15, 16, 17, 1003} {
		fbuf := make([]float32, n)
		for i := range fbuf {
			fbuf[i] = 9.5
		}
		fillFloat32(fbuf, 1.0)
		for i, v := range fbuf {
			if v != 1.0 {
				t.Fatalf("fillFloat32(len=%d, 1.0)[%d] = %v", n, i, v)
			}
		}
		fillFloat32(fbuf, 0)
		for i, v := range fbuf {
			if math.Float32bits(v) != 0 {
				t.Fatalf("fillFloat32(len=%d, 0)[%d] = %x", n, i, math.Float32bits(v))
			}
		}
		fillFloat32(fbuf, negZero)
		for i, v := range fbuf {
			if math.Float32bits(v) != math.Float32bits(negZero) {
				t.Fatalf("fillFloat32(len=%d, -0)[%d] = %x, want %x", n, i, math.Float32bits(v), math.Float32bits(negZero))
			}
		}

		ubuf := make([]uint8, n)
		for i := range ubuf {
			ubuf[i] = 0xFF
		}
		fillUint8(ubuf, 0x2A)
		for i, v := range ubuf {
			if v != 0x2A {
				t.Fatalf("fillUint8(len=%d, 0x2A)[%d] = %d", n, i, v)
			}
		}
		fillUint8(ubuf, 0)
		for i, v := range ubuf {
			if v != 0 {
				t.Fatalf("fillUint8(len=%d, 0)[%d] = %d", n, i, v)
			}
		}

		cbuf := make([]float32, n)
		for i := range cbuf {
			cbuf[i] = 0.5
		}
		clearColorBuffer(cbuf, GPUFormatRGBA8Unorm, [4]float32{0.2, 0.4, 0.6, 0.8})
		want := quantizeColorForFormat(GPUFormatRGBA8Unorm, [4]float32{0.2, 0.4, 0.6, 0.8})
		aligned := n &^ 3
		for i := 0; i < aligned; i += 4 {
			if cbuf[i] != want[0] || cbuf[i+1] != want[1] || cbuf[i+2] != want[2] || cbuf[i+3] != want[3] {
				t.Fatalf("clearColorBuffer(len=%d) pixel %d = %v, want %v", n, i/4, cbuf[i:i+4], want)
			}
		}
		for i := aligned; i < n; i++ {
			if cbuf[i] != 0.5 {
				t.Fatalf("clearColorBuffer(len=%d) modified tail index %d: got %v, want 0.5", n, i, cbuf[i])
			}
		}
		clearColorBuffer(cbuf, GPUFormatRGBA8Unorm, [4]float32{0, 0, 0, 0})
		for i := 0; i < aligned; i++ {
			if cbuf[i] != 0 {
				t.Fatalf("clearColorBuffer(len=%d, zero)[%d] = %v, want 0", n, i, cbuf[i])
			}
		}
		for i := aligned; i < n; i++ {
			if cbuf[i] != 0.5 {
				t.Fatalf("clearColorBuffer(len=%d, zero) modified tail index %d: got %v, want 0.5", n, i, cbuf[i])
			}
		}
	}
}

func BenchmarkGPUSoftwareDeviceResize(b *testing.B) {
	b.Run("oscillate/1220_1320x800", func(b *testing.B) {
		dev := NewGPUSoftwareDevice(1320, 800, GPUViewConfig{
			ColorFormat: GPUFormatRGBA8Unorm,
			DepthFormat: GPUFormatDepth24PlusStencil8,
		})
		defer dev.Close()
		b.ReportAllocs()
		b.ResetTimer()
		i := 0
		for b.Loop() {
			dev.Resize(1220+(i%101), 800)
			i++
		}
	})

	b.Run("oscillate_msaa4/640_700x400", func(b *testing.B) {
		dev := NewGPUSoftwareDevice(700, 400, GPUViewConfig{
			ColorFormat: GPUFormatRGBA8Unorm,
			DepthFormat: GPUFormatDepth24PlusStencil8,
			SampleCount: 4,
		})
		defer dev.Close()
		b.ReportAllocs()
		b.ResetTimer()
		i := 0
		for b.Loop() {
			dev.Resize(640+(i%61), 400)
			i++
		}
	})
}

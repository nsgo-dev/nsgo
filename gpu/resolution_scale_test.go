package gpu_test

import (
	"encoding/binary"
	"image/color"
	"math"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

const resolutionScaleTestWGSL = `
struct VertexIn {
	@location(0) pos: vec3<f32>,
	@location(1) color: vec4<f32>,
}

struct VertexOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) color: vec4<f32>,
}

@vertex
fn vs_main(in: VertexIn) -> VertexOut {
	var out: VertexOut;
	out.pos = vec4<f32>(in.pos, 1.0);
	out.color = in.color;
	return out;
}

@fragment
fn fs_main(in: VertexOut) -> @location(0) vec4<f32> {
	return in.color;
}
`

func packResF32(vals ...float32) []byte {
	out := make([]byte, len(vals)*4)
	for i, v := range vals {
		binary.LittleEndian.PutUint32(out[i*4:], math.Float32bits(v))
	}
	return out
}

// TestGPUViewResolutionScale verifies gpu.View.ResolutionScale and
// ResolutionScaleFunc: initial scaled drawable sizing, depth-tested rendering,
// stretching the smaller drawable to full view physical bounds, dynamic scale
// updates without recreating the device or losing GPU resources, clamping of
// zero/out-of-range/tiny values (min 1x1), and proportional scaling across view
// layout resizes.
func TestGPUViewResolutionScale(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("checks headless software gpu.View resolution scaling")
	}
	mod := gpu.MustCompileWGSL(resolutionScaleTestWGSL)

	// Near red left half at z=0.2 drawn BEFORE far blue fullscreen quad at z=0.8.
	// Depth testing keeps the left half red and the right half blue.
	verts := packResF32(
		// Left half red quad (z = 0.2)
		-1.0, -1.0, 0.2, 1, 0, 0, 1,
		0.0, -1.0, 0.2, 1, 0, 0, 1,
		0.0, 1.0, 0.2, 1, 0, 0, 1,
		-1.0, -1.0, 0.2, 1, 0, 0, 1,
		0.0, 1.0, 0.2, 1, 0, 0, 1,
		-1.0, 1.0, 0.2, 1, 0, 0, 1,
		// Fullscreen blue quad (z = 0.8)
		-1.0, -1.0, 0.8, 0, 0, 1, 1,
		1.0, -1.0, 0.8, 0, 0, 1, 1,
		1.0, 1.0, 0.8, 0, 0, 1, 1,
		-1.0, -1.0, 0.8, 0, 0, 1, 1,
		1.0, 1.0, 0.8, 0, 0, 1, 1,
		-1.0, 1.0, 0.8, 0, 0, 1, 1,
	)

	var (
		scaleSig  *core.Signal[float32]
		device    *gpu.Device
		vb        *gpu.Buffer
		pipe      *gpu.Pipeline
		readyRuns int
		resizes   [][2]int
		readPix   []byte
		readErr   error
		gpuErrs   []gpu.Error
	)

	drawAndRead := func(dev *gpu.Device) {
		enc := dev.BeginEncoder()
		pass := enc.BeginRenderPass(gpu.RenderPassDesc{
			ColorAttachments: []gpu.ColorAttachment{{
				LoadOp:     gpu.LoadClear,
				StoreOp:    gpu.StoreStore,
				ClearColor: core.RGB(0x000000),
			}},
			DepthStencil: &gpu.DepthStencilAttachment{
				DepthLoadOp:  gpu.LoadClear,
				DepthStoreOp: gpu.StoreDiscard,
				ClearDepth:   1.0,
			},
		})
		pass.SetPipeline(pipe)
		pass.SetVertexBuffer(0, vb, 0)
		pass.Draw(12, 0)
		pass.End()
		dev.Submit(enc.Finish())
		dev.ReadSurface(func(pix []byte, err error) {
			readPix, readErr = slices.Clone(pix), err
		})
	}

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scaleSig = core.NewSignal(cx, float32(0.5))
		return gpu.View(cx, gpu.ViewProps{
			TestID:              "viewport",
			Style:               core.Style{FlexGrow: 1},
			DepthFormat:         gpu.FormatDepth24Plus,
			ResolutionScaleFunc: scaleSig.Get,
			OnError:             func(err gpu.Error) { gpuErrs = append(gpuErrs, err) },
			OnReady: func(dev *gpu.Device) {
				readyRuns++
				device = dev
				var err error
				vb, err = dev.CreateBuffer(cx, gpu.BufferDesc{
					Usage: gpu.UsageVertex,
					Data:  verts,
				})
				if err != nil {
					t.Errorf("CreateBuffer: %v", err)
					return
				}
				pipe, err = dev.CreatePipeline(cx, gpu.PipelineDesc{
					Vertex:   gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
					Fragment: gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
					VertexBuffers: []gpu.VertexBufferLayout{{
						Stride: 7 * 4,
						Attributes: []gpu.VertexAttribute{
							{Format: gpu.VertexFloat32x3, Offset: 0, Location: 0},
							{Format: gpu.VertexFloat32x4, Offset: 12, Location: 1},
						},
					}},
					DepthStencil: &gpu.DepthStencilState{
						Format:       gpu.FormatDepth24Plus,
						DepthWrite:   true,
						DepthCompare: gpu.CompareLess,
					},
					Targets: []gpu.ColorTargetState{{Format: dev.SurfaceFormat()}},
				})
				if err != nil {
					t.Errorf("CreatePipeline: %v", err)
					return
				}
				drawAndRead(dev)
			},
			OnResize: func(w, h int) {
				resizes = append(resizes, [2]int{w, h})
				if device != nil {
					drawAndRead(device)
				}
			},
		})
	}, nsgotest.Environment(core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop, PixelRatio: 2}), nsgotest.Size(80, 60))

	if len(gpuErrs) != 0 {
		t.Fatalf("unexpected GPU errors: %v", gpuErrs)
	}
	if readyRuns != 1 || device == nil {
		t.Fatalf("readyRuns=%d device=%v, want 1 ready device", readyRuns, device)
	}
	initGen := device.Generation()

	checkHalfSplit := func(label string, wantDrawW, wantDrawH, wantPhysW, wantPhysH int, wantScale float32) {
		t.Helper()
		if v := app.Find("id:viewport"); v.ResolutionScale != wantScale {
			t.Fatalf("%s: View.ResolutionScale = %v, want %v", label, v.ResolutionScale, wantScale)
		}
		if sw, sh := device.SurfaceSize(); sw != wantDrawW || sh != wantDrawH {
			t.Fatalf("%s: SurfaceSize = %dx%d, want %dx%d", label, sw, sh, wantDrawW, wantDrawH)
		}
		if readErr != nil || len(readPix) != wantDrawW*wantDrawH*4 {
			t.Fatalf("%s: ReadSurface bytes=%d err=%v, want %d", label, len(readPix), readErr, wantDrawW*wantDrawH*4)
		}
		if wantDrawW >= 4 {
			midY := wantDrawH / 2
			lx := wantDrawW / 4
			rx := wantDrawW - 1 - wantDrawW/4
			lOff := (midY*wantDrawW + lx) * 4
			rOff := (midY*wantDrawW + rx) * 4
			if readPix[lOff] < 240 || readPix[lOff+2] > 15 {
				t.Fatalf("%s: ReadSurface left(%d,%d) = %v, want red", label, lx, midY, readPix[lOff:lOff+4])
			}
			if readPix[rOff+2] < 240 || readPix[rOff] > 15 {
				t.Fatalf("%s: ReadSurface right(%d,%d) = %v, want blue", label, rx, midY, readPix[rOff:rOff+4])
			}
		}
		img, err := app.GPUReadPixels("id:viewport")
		if err != nil {
			t.Fatalf("%s: GPUReadPixels: %v", label, err)
		}
		if img.Bounds().Dx() != wantPhysW || img.Bounds().Dy() != wantPhysH {
			t.Fatalf("%s: stretched GPUReadPixels = %dx%d, want %dx%d", label, img.Bounds().Dx(), img.Bounds().Dy(), wantPhysW, wantPhysH)
		}
		if wantDrawW >= 4 {
			midY := wantPhysH / 2
			left := img.RGBAAt(wantPhysW/8, midY)
			right := img.RGBAAt(wantPhysW-1-wantPhysW/8, midY)
			if left != (color.RGBA{R: 255, G: 0, B: 0, A: 255}) {
				t.Fatalf("%s: stretched left pixel = %v, want red", label, left)
			}
			if right != (color.RGBA{R: 0, G: 0, B: 255, A: 255}) {
				t.Fatalf("%s: stretched right pixel = %v, want blue", label, right)
			}
		}
	}

	// 80x60 pt @ PixelRatio 2 = 160x120 physical; scale 0.5 -> 80x60 drawable stretched to 160x120.
	checkHalfSplit("initial 0.5", 80, 60, 160, 120, 0.5)

	// Dynamic scale change to 0.25 -> 40x30 drawable without recreating device or losing resources.
	app.Post(func() { scaleSig.Set(0.25) })
	app.Settle()
	if readyRuns != 1 || device.Generation() != initGen {
		t.Fatalf("scale change recreated device: readyRuns=%d gen=%d (was %d)", readyRuns, device.Generation(), initGen)
	}
	if !vb.Valid() || !pipe.Valid() {
		t.Fatal("existing GPU resources became invalid after ResolutionScale change")
	}
	if len(resizes) != 1 || resizes[0] != [2]int{40, 30} {
		t.Fatalf("resizes after 0.25 = %v, want [[40 30]]", resizes)
	}
	checkHalfSplit("dynamic 0.25", 40, 30, 160, 120, 0.25)

	// Zero restores full physical resolution (160x120); out-of-range values keep full physical resolution without spurious resizes.
	app.Post(func() { scaleSig.Set(0) })
	app.Settle()
	if len(resizes) != 2 || resizes[1] != [2]int{160, 120} {
		t.Fatalf("resizes after 0 = %v, want [..., [160 120]]", resizes)
	}
	checkHalfSplit("dynamic 0 (full)", 160, 120, 160, 120, 1)

	for _, invalid := range []float32{1, 1.5, -0.5, float32(math.NaN()), float32(math.Inf(1))} {
		app.Post(func() { scaleSig.Set(invalid) })
		app.Settle()
		if len(resizes) != 2 {
			t.Fatalf("invalid scale %v triggered unexpected resize: %v", invalid, resizes)
		}
		if sw, sh := device.SurfaceSize(); sw != 160 || sh != 120 {
			t.Fatalf("invalid scale %v changed SurfaceSize to %dx%d, want 160x120", invalid, sw, sh)
		}
		if v := app.Find("id:viewport"); v.ResolutionScale != 1 {
			t.Fatalf("invalid scale %v reported View.ResolutionScale=%v, want 1", invalid, v.ResolutionScale)
		}
	}

	// Tiny positive scale clamps cleanly to minimum 1x1 physical pixel drawable and still stretches to 160x120.
	app.Post(func() { scaleSig.Set(0.001) })
	app.Settle()
	if len(resizes) != 3 || resizes[2] != [2]int{1, 1} {
		t.Fatalf("resizes after 0.001 = %v, want [..., [1 1]]", resizes)
	}
	checkHalfSplit("tiny 0.001 min 1x1", 1, 1, 160, 120, 0.001)

	// Layout resize while scaled (0.5): 100x80 pt @ 2x = 200x160 physical -> 100x80 drawable.
	app.Post(func() { scaleSig.Set(0.5) })
	app.Settle()
	app.Resize(100, 80)
	checkHalfSplit("resized 100x80 @ 0.5", 100, 80, 200, 160, 0.5)

	if len(gpuErrs) != 0 {
		t.Fatalf("unexpected GPU errors: %v", gpuErrs)
	}
}

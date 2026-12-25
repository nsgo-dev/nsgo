package gpupixels_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	_ "github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

const colorWGSL = `
struct VertexOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) color: vec4<f32>,
}

@vertex
fn vs_main(@location(0) pos: vec2<f32>, @location(1) color: vec4<f32>) -> VertexOut {
	var out: VertexOut;
	out.pos = vec4<f32>(pos, 0.0, 1.0);
	out.color = color;
	return out;
}

@fragment
fn fs_main(in: VertexOut) -> @location(0) vec4<f32> {
	return in.color;
}
`

// TestViewShowsFramesInWindow checks what a GPU view shows in a real window, on macOS and on iOS, absolutely placed in a parent that clips it, as a video player places its picture: its clear color, a pipeline's draw over its left half, and nothing past its parent (#2760).
func TestViewShowsFramesInWindow(t *testing.T) {
	if target := nsgotest.Target(); target != "macos" && target != "ios_simulator" && target != "ios" {
		t.Skip("checks Metal's output in a macOS or iOS window")
	}
	mod := gpu.MustCompileWGSL(colorWGSL)
	// The left half of the view in clip space, green, as two triangles.
	var quad []byte
	for _, p := range [][2]float32{{-1, -1}, {0, -1}, {0, 1}, {-1, -1}, {0, 1}, {-1, 1}} {
		for _, v := range []float32{p[0], p[1], 0, 1, 0, 1} {
			quad = binary.LittleEndian.AppendUint32(quad, math.Float32bits(v))
		}
	}
	var supported bool
	var errs []gpu.Error
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		supported = cx.Env().SupportsGPU()
		var pipe *gpu.Pipeline
		var vb *gpu.Buffer
		return core.View{Style: core.Style{FlexGrow: 1, Padding: core.All(20), Background: core.RGB(0x000000)}, Children: []core.Node{
			core.View{Style: core.Style{Width: core.Pt(160), Height: core.Pt(120), Overflow: core.Hidden, Background: core.RGB(0x0000ff)}, Children: []core.Node{
				gpu.View(cx, gpu.ViewProps{
					TestID: "viewport",
					StyleFunc: func() core.Style {
						return core.Style{Position: core.Absolute, Left: core.Pt(40), Top: core.Pt(20), Width: core.Pt(200), Height: core.Pt(80)}
					},
					OnReady: func(dev *gpu.Device) {
						var err error
						if vb, err = dev.CreateBuffer(cx, gpu.BufferDesc{Usage: gpu.UsageVertex, Data: quad}); err != nil {
							t.Errorf("CreateBuffer: %v", err)
						}
						pipe, err = dev.CreatePipeline(cx, gpu.PipelineDesc{
							Vertex:   gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
							Fragment: gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
							VertexBuffers: []gpu.VertexBufferLayout{{Stride: 24, Attributes: []gpu.VertexAttribute{
								{Format: gpu.VertexFloat32x2, Offset: 0, Location: 0},
								{Format: gpu.VertexFloat32x4, Offset: 8, Location: 1},
							}}},
							Targets: []gpu.ColorTargetState{{Format: dev.SurfaceFormat()}},
						})
						if err != nil {
							t.Errorf("CreatePipeline: %v", err)
						}
					},
					OnFrame: func(f *gpu.Frame) {
						pass := f.BeginRenderPass(gpu.RenderPassDesc{})
						pass.ClearColor(core.RGB(0xff0000))
						if pipe != nil && vb != nil {
							pass.SetPipeline(pipe)
							pass.SetVertexBuffer(0, vb, 0)
							pass.Draw(6, 0)
						}
						pass.End()
						f.Submit()
					},
					OnError: func(err gpu.Error) { errs = append(errs, err) },
				}),
			}},
		}}
	}, nsgotest.Size(300, 200), nsgotest.Measure())
	if !supported {
		t.Skip("no Metal device here")
	}

	// Across the view's middle row, in points from its left edge: the draw, the clear color, then the window's background past the parent's edge at 120.
	want := []struct {
		x     int
		color color.RGBA
	}{{50, color.RGBA{G: 255, A: 255}}, {110, color.RGBA{R: 255, A: 255}}, {170, color.RGBA{A: 255}}}
	var wrong string
	for deadline := time.Now().Add(5 * time.Second); ; {
		img, err := app.GPUReadPixels("id:viewport")
		if err != nil {
			t.Fatal(err)
		}
		wrong = ""
		s := img.Bounds().Size()
		for _, w := range want {
			p := image.Pt(s.X*w.x/200, s.Y/2)
			if got := img.RGBAAt(p.X, p.Y); !near(got, w.color) {
				wrong = fmt.Sprintf("pixel %v of %v is %v, want %v", p, s, got, w.color)
				break
			}
		}
		if wrong == "" || time.Now().After(deadline) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if wrong != "" {
		app.Screenshot("gpu-view-window")
		t.Fatal(wrong)
	}
	if len(errs) != 0 {
		t.Fatalf("OnError: %v", errs)
	}
}

const targetsWGSL = `
struct Out {
	@location(0) a: vec4<f32>,
	@location(1) b: vec4<f32>,
	@location(2) c: vec4<f32>,
}

@vertex
fn vs_main(@builtin(vertex_index) i: u32) -> @builtin(position) vec4<f32> {
	let x = f32(i & 1u) * 4.0 - 1.0;
	let y = f32(i >> 1u) * 4.0 - 1.0;
	return vec4<f32>(x, y, 0.5, 1.0);
}

@fragment
fn fs_main() -> Out {
	let v = vec4<f32>(0.2, 0.2, 0.2, 1.0);
	return Out(v, v, v);
}
`

// TestViewColorTargetsKeepTheirOwnState draws to three targets whose load op, clear color, blend state and write mask all differ, on the device of a view in the app. It is the only such check of Android's renderer, which has no offscreen device.
func TestViewColorTargetsKeepTheirOwnState(t *testing.T) {
	mod := gpu.MustCompileWGSL(targetsWGSL)
	want := [3]color.RGBA{{51, 51, 51, 255}, {151, 51, 51, 255}, {10, 20, 30, 255}}
	type result struct {
		target int
		data   []byte
		err    error
	}
	results := make(chan result, 8)
	limit := make(chan uint32, 1)
	var supported bool
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		supported = cx.Env().SupportsGPU()
		var draw func(f *gpu.Frame)
		return gpu.View(cx, gpu.ViewProps{
			Style: core.Style{Width: core.Pt(50), Height: core.Pt(50)},
			OnReady: func(dev *gpu.Device) {
				n := dev.Limits().MaxColorAttachments
				select {
				case limit <- n:
				default:
					return
				}
				if n < 3 {
					return
				}
				var tex [3]*gpu.Texture
				for i := range tex {
					var err error
					if tex[i], err = dev.CreateTexture(cx, gpu.TextureDesc{Width: 4, Height: 4, Format: gpu.FormatRGBA8Unorm, Usage: gpu.TextureRenderAttachment | gpu.TextureCopySrc}); err != nil {
						results <- result{i, nil, err}
						return
					}
				}
				add := gpu.BlendComponent{SrcFactor: gpu.BlendOne, DstFactor: gpu.BlendOne, Operation: gpu.BlendAdd}
				pipe, err := dev.CreatePipeline(cx, gpu.PipelineDesc{
					Vertex:   gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
					Fragment: gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
					Targets: []gpu.ColorTargetState{
						{Format: gpu.FormatRGBA8Unorm},
						{Format: gpu.FormatRGBA8Unorm, Blend: &gpu.BlendState{Color: add, Alpha: add}},
						{Format: gpu.FormatRGBA8Unorm, WriteMask: gpu.ColorWriteNone},
					},
				})
				if err != nil {
					results <- result{0, nil, err}
					return
				}
				clearTo := func(tex *gpu.Texture, c core.Color) gpu.ColorAttachment {
					return gpu.ColorAttachment{Texture: tex, LoadOp: gpu.LoadClear, StoreOp: gpu.StoreStore, ClearColor: c}
				}
				// Drawn from the first frame, because a device drops what is submitted before the app is active.
				draw = func(f *gpu.Frame) {
					f.BeginRenderPass(gpu.RenderPassDesc{ColorAttachments: []gpu.ColorAttachment{clearTo(tex[1], core.RGBA(0x640000, 0))}}).End()
					p := f.BeginRenderPass(gpu.RenderPassDesc{ColorAttachments: []gpu.ColorAttachment{
						clearTo(tex[0], core.RGB(0xc8c8c8)),
						{Texture: tex[1], LoadOp: gpu.LoadLoad, StoreOp: gpu.StoreStore},
						clearTo(tex[2], core.RGB(0x0a141e)),
					}})
					p.SetPipeline(pipe)
					p.Draw(3, 0)
					p.End()
					f.Submit()
					for i := range tex {
						dev.ReadTexture(tex[i], gpu.TextureRegion{Width: 4, Height: 4}, func(data []byte, err error) { results <- result{i, data, err} })
					}
				}
			},
			OnFrame: func(f *gpu.Frame) {
				if d := draw; d != nil {
					draw = nil
					d(f)
				}
			},
			OnError: func(err gpu.Error) { results <- result{0, nil, err} },
		})
	}, nsgotest.Size(300, 200), nsgotest.Measure())
	if !supported {
		t.Skip("no GPU device here")
	}
	app.WaitUntil(10*time.Second, func() bool { return len(limit) == 1 })
	n := <-limit
	t.Logf("%d color attachments", n)
	if n < 3 {
		t.Skip("this device shares one blend state between color targets")
	}
	for range want {
		app.WaitUntil(10*time.Second, func() bool { return len(results) > 0 })
		r := <-results
		if r.err != nil || len(r.data) < 4 {
			t.Fatalf("target %d: %d bytes, %v", r.target, len(r.data), r.err)
		}
		if got := (color.RGBA{r.data[0], r.data[1], r.data[2], r.data[3]}); got != want[r.target] {
			t.Errorf("target %d = %v, want %v", r.target, got, want[r.target])
		}
	}
}

const floatWGSL = `
@group(0) @binding(0) var data: texture_2d<f32>;

@vertex
fn vs_main(@builtin(vertex_index) i: u32) -> @builtin(position) vec4<f32> {
	let x = f32(i & 1u) * 4.0 - 1.0;
	let y = f32(i >> 1u) * 4.0 - 1.0;
	return vec4<f32>(x, y, 0.5, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return textureLoad(data, vec2<i32>(0, 0), 0);
}
`

// TestViewFloatTexturesKeepTheirBits copies an RGBA32F data texture with textureLoad to each float format the device of a view draws to, and reads it back. It is the only such check of Android's renderer.
func TestViewFloatTexturesKeepTheirBits(t *testing.T) {
	mod := gpu.MustCompileWGSL(floatWGSL)
	src := make([]byte, 16)
	for i, v := range []float32{1.0000001, 2.25, 0.5, 1} {
		binary.LittleEndian.PutUint32(src[i*4:], math.Float32bits(v))
	}
	want := map[gpu.TextureFormat][]byte{
		gpu.FormatRGBA16F:  {0x00, 0x3c, 0x80, 0x40, 0x00, 0x38, 0x00, 0x3c},
		gpu.FormatR32F:     src[:4],
		gpu.FormatRGBA32F:  src,
		gpu.FormatRG11B10F: {0xc0, 0x43, 0x20, 0x70}, // 0x3c0 | 0x408<<11 | 0x1c0<<22
	}
	type result struct {
		format gpu.TextureFormat
		data   []byte
		err    error
	}
	results := make(chan result, len(want))
	drawn := make(chan int, 1)
	var supported bool
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		supported = cx.Env().SupportsGPU()
		var draw func(f *gpu.Frame)
		return gpu.View(cx, gpu.ViewProps{
			Style:   core.Style{Width: core.Pt(50), Height: core.Pt(50)},
			OnError: func(err gpu.Error) { t.Errorf("GPU error: %v", err) },
			OnReady: func(dev *gpu.Device) {
				if !dev.SupportsFormatUsage(gpu.FormatRGBA32F, gpu.FormatUsageSampled) {
					t.Error("RGBA32F cannot be sampled")
					drawn <- 0
					return
				}
				data, err := dev.CreateTexture(nil, gpu.TextureDesc{Width: 1, Height: 1, Format: gpu.FormatRGBA32F, Usage: gpu.TextureSampled | gpu.TextureCopyDst})
				if err != nil {
					t.Error(err)
				}
				dev.WriteTexture(data, gpu.TextureCopy{}, src, gpu.DataLayout{BytesPerRow: 16})
				bgl, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{{Visibility: gpu.StageFragment, Type: gpu.BindingTexture}})
				if err != nil {
					t.Error(err)
				}
				group, err := dev.CreateBindGroup(nil, bgl, []gpu.BindGroupEntry{{Texture: data}})
				if err != nil {
					t.Error(err)
				}
				draw = func(f *gpu.Frame) {
					targets := map[gpu.TextureFormat]*gpu.Texture{}
					for format := range want {
						if !dev.SupportsFormatUsage(format, gpu.FormatUsageRenderable) {
							t.Logf("%s cannot be drawn to", format)
							continue
						}
						tex, err := dev.CreateTexture(nil, gpu.TextureDesc{Width: 1, Height: 1, Format: format, Usage: gpu.TextureRenderAttachment | gpu.TextureCopySrc})
						if err != nil {
							t.Error(err)
							continue
						}
						pipe, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
							Vertex:   gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
							Fragment: gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
							Layouts:  []*gpu.BindGroupLayout{bgl},
							Targets:  []gpu.ColorTargetState{{Format: format}},
						})
						if err != nil {
							t.Error(err)
							continue
						}
						p := f.BeginRenderPass(gpu.RenderPassDesc{ColorAttachments: []gpu.ColorAttachment{{Texture: tex, LoadOp: gpu.LoadClear, StoreOp: gpu.StoreStore}}})
						p.SetPipeline(pipe)
						p.SetBindGroup(0, group)
						p.Draw(3, 0)
						p.End()
						targets[format] = tex
					}
					f.Submit()
					for format, tex := range targets {
						dev.ReadTexture(tex, gpu.TextureRegion{Width: 1, Height: 1}, func(data []byte, err error) { results <- result{format, data, err} })
					}
					drawn <- len(targets)
				}
			},
			OnFrame: func(f *gpu.Frame) {
				if d := draw; d != nil {
					draw = nil
					d(f)
				}
			},
		})
	}, nsgotest.Size(300, 200), nsgotest.Measure())
	if !supported {
		t.Skip("GPUView does not draw in this environment")
	}
	app.WaitUntil(10*time.Second, func() bool { return len(drawn) == 1 })
	for range <-drawn {
		app.WaitUntil(10*time.Second, func() bool { return len(results) > 0 })
		r := <-results
		if r.err != nil || !bytes.Equal(r.data, want[r.format]) {
			t.Errorf("%s = %x (%v), want %x", r.format, r.data, r.err, want[r.format])
		}
	}
}

const storageWGSL = `
@group(0) @binding(0) var dst: texture_storage_2d<rgba8unorm, write>;

@compute @workgroup_size(4, 4)
fn red(@builtin(global_invocation_id) gid: vec3<u32>) {
	textureStore(dst, vec2<i32>(gid.xy), vec4<f32>(1.0, 0.0, 0.0, 1.0));
}

@compute @workgroup_size(4, 4)
fn green(@builtin(global_invocation_id) gid: vec3<u32>) {
	textureStore(dst, vec2<i32>(gid.xy), vec4<f32>(0.0, 1.0, 0.0, 1.0));
}
`

// TestViewStorageSubresources writes two mip levels and two array layers of a texture in passes of one frame and reads both back. A device that reports no StorageSubresources must refuse the second with ErrUnsupported, and still write level 0 of layer 0: ANGLE before google/angle@57524dc99ea5 put the second write in the first level instead (#6023).
func TestViewStorageSubresources(t *testing.T) {
	mod := gpu.MustCompileWGSL(storageWGSL)
	type result struct {
		sub  gpu.TextureRegion
		want []byte
		data []byte
		err  error
	}
	results := make(chan result, 6)
	drawn := make(chan int, 1)
	var supported bool
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		supported = cx.Env().SupportsGPU()
		var draw func(f *gpu.Frame)
		return gpu.View(cx, gpu.ViewProps{
			Style:   core.Style{Width: core.Pt(50), Height: core.Pt(50)},
			OnError: func(err gpu.Error) { t.Errorf("GPU error: %v", err) },
			OnReady: func(dev *gpu.Device) {
				features := dev.Capabilities().Features
				t.Logf("StorageTextures %t, StorageSubresources %t", features.StorageTextures, features.StorageSubresources)
				if !features.StorageTextures {
					drawn <- 0
					return
				}
				layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{{Visibility: gpu.StageCompute, Type: gpu.BindingStorageTexture}})
				if err != nil {
					t.Error(err)
				}
				var pipes [2]*gpu.ComputePipeline
				for i, entry := range []string{"red", "green"} {
					pipes[i], err = dev.CreateComputePipeline(nil, gpu.ComputePipelineDesc{Compute: gpu.ShaderStage{Module: mod, EntryPoint: entry}, Layouts: []*gpu.BindGroupLayout{layout}})
					if err != nil {
						t.Error(err)
					}
				}
				colors := [2][]byte{{255, 0, 0, 255}, {0, 255, 0, 255}}
				draw = func(f *gpu.Frame) {
					var reads []func()
					for _, subs := range [][2]gpu.TextureRegion{
						{{}, {MipLevel: 1}},
						{{}, {ArrayLayer: 1}},
						{{MipLevel: 1, ArrayLayer: 1}, {ArrayLayer: 1}},
					} {
						tex, err := dev.CreateTexture(nil, gpu.TextureDesc{Dimension: gpu.Dim2DArray, Width: 8, Height: 8, Layers: 2, MipLevels: 2, Format: gpu.FormatRGBA8Unorm, Usage: gpu.TextureStorageBinding | gpu.TextureCopySrc})
						if err != nil {
							t.Error(err)
							continue
						}
						for i, sub := range subs {
							group, err := dev.CreateBindGroup(nil, layout, []gpu.BindGroupEntry{{Texture: tex, MipLevel: sub.MipLevel, ArrayLayer: sub.ArrayLayer}})
							if !features.StorageSubresources && (sub.MipLevel != 0 || sub.ArrayLayer != 0) {
								if !errors.Is(err, gpu.ErrUnsupported) {
									t.Errorf("CreateBindGroup of level %d, layer %d = %v, want ErrUnsupported", sub.MipLevel, sub.ArrayLayer, err)
								}
								continue
							}
							if err != nil {
								t.Error(err)
								continue
							}
							p := f.BeginComputePass()
							p.SetPipeline(pipes[i])
							p.SetBindGroup(0, group)
							if err := p.Dispatch(2, 2, 1); err != nil {
								t.Error(err)
							}
							p.End()
							sub.Width, sub.Height = 1, 1
							reads = append(reads, func() {
								dev.ReadTexture(tex, sub, func(data []byte, err error) { results <- result{sub, colors[i], data, err} })
							})
						}
					}
					f.Submit()
					for _, read := range reads {
						read()
					}
					drawn <- len(reads)
				}
			},
			OnFrame: func(f *gpu.Frame) {
				if d := draw; d != nil {
					draw = nil
					d(f)
				}
			},
		})
	}, nsgotest.Size(300, 200), nsgotest.Measure())
	if !supported {
		t.Skip("gpu.View is not supported here")
	}
	app.WaitUntil(10*time.Second, func() bool { return len(drawn) == 1 })
	for range <-drawn {
		app.WaitUntil(10*time.Second, func() bool { return len(results) > 0 })
		if r := <-results; r.err != nil || !bytes.Equal(r.data, r.want) {
			t.Errorf("level %d, layer %d reads back %v, %v, want %v", r.sub.MipLevel, r.sub.ArrayLayer, r.data, r.err, r.want)
		}
	}
}

func near(a, b color.RGBA) bool {
	d := func(x, y uint8) bool { return max(x, y)-min(x, y) < 16 }
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B) && d(a.A, b.A)
}

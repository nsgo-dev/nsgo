package gpupixels_test

import (
	"encoding/binary"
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

func near(a, b color.RGBA) bool {
	d := func(x, y uint8) bool { return max(x, y)-min(x, y) < 16 }
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B) && d(a.A, b.A)
}

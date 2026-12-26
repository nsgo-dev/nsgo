package gpupixels_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

const stepRateWGSL = `
struct Out {
	@builtin(position) pos: vec4<f32>,
	@location(0) color: vec4<f32>,
}

@vertex
fn vs_main(@builtin(vertex_index) i: u32, @location(0) column: f32, @location(1) red: f32) -> Out {
	let x = column + f32((0x16u >> i) & 1u);
	let y = f32((0x34u >> i) & 1u);
	return Out(vec4<f32>(x / 4.0 - 1.0, y * 2.0 - 1.0, 0.5, 1.0), vec4<f32>(red / 255.0, 0.0, 0.0, 1.0));
}

@fragment
fn fs_main(@location(0) color: vec4<f32>) -> @location(0) vec4<f32> {
	return color;
}
`

// TestViewStepRate draws eight instances, a pixel each, in two draws from instances 0 and 5, with a vertex buffer whose elements two instances share, on the device of a view in the app. It is the only such check of Android's renderer. A device without InstanceStepRate has to refuse the pipeline.
func TestViewStepRate(t *testing.T) {
	mod := gpu.MustCompileWGSL(stepRateWGSL)
	want := []byte{10, 10, 11, 11, 12, 15, 15, 16}
	type result struct {
		data []byte
		err  error
	}
	results := make(chan result, 8)
	var supported bool
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		supported = cx.Env().SupportsGPU()
		var draw func(f *gpu.Frame)
		return gpu.View(cx, gpu.ViewProps{
			Style: core.Style{Width: core.Pt(50), Height: core.Pt(50)},
			OnReady: func(dev *gpu.Device) {
				layout := func(location, rate uint32) gpu.VertexBufferLayout {
					return gpu.VertexBufferLayout{Stride: 4, StepMode: gpu.StepInstance, StepRate: rate, Attributes: []gpu.VertexAttribute{{Format: gpu.VertexFloat32, Location: location}}}
				}
				pipe, err := dev.CreatePipeline(cx, gpu.PipelineDesc{
					Vertex:        gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
					Fragment:      gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
					VertexBuffers: []gpu.VertexBufferLayout{layout(0, 1), layout(1, 2)},
					Targets:       []gpu.ColorTargetState{{Format: gpu.FormatRGBA8Unorm}},
				})
				if err != nil {
					results <- result{nil, err}
					return
				}
				floats := func(first float32) *gpu.Buffer {
					var data []byte
					for i := range want {
						data = binary.LittleEndian.AppendUint32(data, math.Float32bits(first+float32(i)))
					}
					buf, err := dev.CreateBuffer(cx, gpu.BufferDesc{Usage: gpu.UsageVertex, Data: data})
					if err != nil {
						t.Error(err)
					}
					return buf
				}
				columns, reds := floats(0), floats(10)
				tex, err := dev.CreateTexture(cx, gpu.TextureDesc{Width: uint32(len(want)), Height: 1, Format: gpu.FormatRGBA8Unorm, Usage: gpu.TextureRenderAttachment | gpu.TextureCopySrc})
				if err != nil {
					results <- result{nil, err}
					return
				}
				draw = func(f *gpu.Frame) {
					p := f.BeginRenderPass(gpu.RenderPassDesc{ColorAttachments: []gpu.ColorAttachment{{Texture: tex, LoadOp: gpu.LoadClear, StoreOp: gpu.StoreStore}}})
					p.SetPipeline(pipe)
					p.SetVertexBuffer(0, columns, 0)
					p.SetVertexBuffer(1, reds, 0)
					p.DrawInstanced(6, 5, 0, 0)
					p.DrawInstanced(6, 3, 0, 5)
					p.End()
					f.Submit()
					dev.ReadTexture(tex, gpu.TextureRegion{Width: uint32(len(want)), Height: 1}, func(data []byte, err error) { results <- result{data, err} })
				}
				t.Logf("%+v, InstanceStepRate %t", dev.Adapter(), dev.Features().InstanceStepRate)
			},
			OnFrame: func(f *gpu.Frame) {
				if d := draw; d != nil {
					draw = nil
					d(f)
				}
			},
			OnError: func(err gpu.Error) { results <- result{nil, err} },
		})
	}, nsgotest.Size(300, 200), nsgotest.Measure())
	if !supported {
		t.Skip("no GPU device here")
	}
	app.WaitUntil(10*time.Second, func() bool { return len(results) > 0 })
	r := <-results
	if errors.Is(r.err, gpu.ErrUnsupported) && (nsgotest.Target() == "android" || nsgotest.Target() == "web") {
		t.Skipf("%v", r.err)
	}
	if r.err != nil || len(r.data) < 4*len(want) {
		t.Fatalf("%d bytes, %v", len(r.data), r.err)
	}
	got := make([]byte, len(want))
	for i := range got {
		got[i] = r.data[4*i]
	}
	if !bytes.Equal(got, want) {
		t.Errorf("reds %v, want %v", got, want)
	}
}

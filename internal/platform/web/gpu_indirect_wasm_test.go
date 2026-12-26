//go:build js && wasm

package web

import (
	"encoding/binary"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/webgl"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
)

const indirectInstanceWGSL = `
struct Out {
	@builtin(position) pos: vec4<f32>,
	@location(0) color: vec4<f32>,
}

@vertex
fn vs_main(@builtin(vertex_index) i: u32, @location(0) color: vec4<f32>) -> Out {
	return Out(vec4<f32>(f32(i & 1u) * 4.0 - 1.0, f32(i >> 1u) * 4.0 - 1.0, 0.5, 1.0), color);
}

@fragment
fn fs_main(@location(0) color: vec4<f32>) -> @location(0) vec4<f32> {
	return color;
}
`

// TestWebGPUIndirectFirstInstance draws indirectly from instances past the first, whose color a vertex buffer holds, on WebGPU, when the browser has it, and on WebGL 2. Without the indirect-first-instance feature WebGPU draws nothing.
func TestWebGPUIndirectFirstInstance(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	if !webGPUAvailable() {
		t.Skip("neither WebGPU nor WebGL 2 is available in this browser environment")
	}
	prog, err := wgsl.CompilePipeline(indirectInstanceWGSL)
	if err != nil {
		t.Fatal(err)
	}
	defer func(prev bool) { gpuForceWebGL2 = prev }(gpuForceWebGL2)
	for _, tc := range []struct {
		name   string
		webgl2 bool
	}{{"preferred", false}, {"webgl2", true}} {
		t.Run(tc.name, func(t *testing.T) {
			gpuForceWebGL2 = tc.webgl2
			s := &surface{doc: doc}
			s.env.PixelRatio = 1
			v := s.create(2, driver.KindGPU)
			v.size = driver.Size{Width: 4, Height: 4}
			doc.Get("body").Call("appendChild", v.el)
			defer func() {
				v.gpu.release()
				v.el.Call("remove")
			}()
			events := make(chan *driver.GPUEvent, 16)
			v.gpu.onEvent = func(ev *driver.GPUEvent) { events <- ev }
			s.configureGPU(v, driver.GPUViewConfig{ColorFormat: driver.GPUFormatRGBA8Unorm, SampleCount: 1})
			s.initPendingGPUs()
			for timeout := time.After(10 * time.Second); ; {
				select {
				case ev := <-events:
					switch ev.Kind {
					case driver.GPUEventDeviceReady:
						t.Logf("%v, IndirectFirstInstance %t", v.gpu.ctrl.Backend, ev.Features.IndirectFirstInstance)
						want := true
						if v.gpu.ctrl.Backend == webgl.BackendWebGPU {
							adapter, err := await(js.Global().Get("navigator").Get("gpu").Call("requestAdapter"))
							if err != nil {
								t.Fatal(err)
							}
							want = webgpuHasFeature(adapter, "indirect-first-instance")
						}
						if ev.Features.IndirectFirstInstance != want {
							t.Errorf("IndirectFirstInstance %t, want %t", ev.Features.IndirectFirstInstance, want)
						}
						if !want {
							t.Skip("this WebGPU adapter has no indirect-first-instance")
						}
						f := indirectInstanceFrame(ev.Generation, driver.GPUShaderStage{IR: prog.IR})
						f.ViewID = v.id
						s.SubmitGPU(f)
					case driver.GPUEventError:
						t.Fatalf("GPU error %d: %s", ev.ErrorCode, ev.Message)
					case driver.GPUEventReadback:
						if want := [8]byte{10, 20, 30, 255, 40, 50, 60, 255}; ev.Message != "" || len(ev.Pixels) < 8 || [8]byte(ev.Pixels[:8]) != want {
							t.Errorf("an indirect and an indexed indirect draw left %v (%s), want %v", ev.Pixels, ev.Message, want)
						}
						return
					}
				case <-timeout:
					t.Fatal("no readback")
				}
			}
		})
	}
}

// indirectInstanceFrame draws a pixel with an indirect draw of instance 1 and one with an indexed indirect draw of instance 2, and reads both back.
func indirectInstanceFrame(generation uint32, shader driver.GPUShaderStage) driver.GPUFrame {
	const (
		target driver.GPUID = iota + 1
		pipeline
		index
		colors
		args
	)
	const format = driver.GPUFormatRGBA8Unorm
	vertex, fragment := shader, shader
	vertex.EntryPoint, fragment.EntryPoint = "vs_main", "fs_main"
	buffer := func(id driver.GPUID, usage driver.GPUBufferUsage, words ...uint32) driver.GPUResourceOp {
		var data []byte
		for _, w := range words {
			data = binary.LittleEndian.AppendUint32(data, w)
		}
		return driver.GPUResourceOp{Kind: driver.GPUOpCreateBuffer, ID: id, Buffer: &driver.GPUBufferDesc{Size: uint64(len(data)), Usage: usage, Data: data}}
	}
	return driver.GPUFrame{
		Generation: generation,
		Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpCreateTexture, ID: target, Texture: &driver.GPUTextureDesc{
				Dimension: driver.GPUDim2D, Width: 2, Height: 1, Format: format,
				Usage: driver.GPUTextureRenderAttachment | driver.GPUTextureCopySrc,
			}},
			{Kind: driver.GPUOpCreatePipeline, ID: pipeline, Pipeline: &driver.GPUPipelineDesc{
				Vertex: vertex, Fragment: fragment,
				VertexBuffers: []driver.GPUVertexBufferLayout{{Stride: 4, StepMode: driver.GPUStepInstance, Attributes: []driver.GPUVertexAttribute{{Format: driver.GPUVertexUnorm8x4}}}},
				Targets:       []driver.GPUColorTargetState{{Format: format}},
			}},
			buffer(index, driver.GPUBufferIndex, 0, 1, 2),
			buffer(colors, driver.GPUBufferVertex, 0xff000000, 0xff1e140a, 0xff3c3228),
			buffer(args, driver.GPUBufferIndirect, 3, 1, 0, 1, 3, 1, 0, 0, 2),
			{Kind: driver.GPUOpReadTexture, ID: target, ReadbackID: 1, ReadbackRegion: driver.GPUTextureRegion{Width: 2, Height: 1}},
		},
		Passes: []driver.GPUPass{{
			ColorAttachments: []driver.GPUColorAttachment{{Texture: target, LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore}},
			Commands: []driver.GPUCommand{
				{Kind: driver.GPUCmdSetPipeline, ID: pipeline},
				{Kind: driver.GPUCmdSetVertexBuffer, ID: colors},
				{Kind: driver.GPUCmdSetIndexBuffer, ID: index, IndexFormat: driver.GPUIndexUint32},
				{Kind: driver.GPUCmdSetViewport, F2: 1, F3: 1, F5: 1},
				{Kind: driver.GPUCmdDrawIndirect, ID: args},
				{Kind: driver.GPUCmdSetViewport, F0: 1, F2: 1, F3: 1, F5: 1},
				{Kind: driver.GPUCmdDrawIndexedIndirect, ID: args, Offset: 16},
			},
		}},
	}
}

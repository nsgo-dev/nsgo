//go:build js && wasm

package web

import (
	"encoding/binary"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
)

const indexCopyWGSL = `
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

// TestWebGPUCopiesIndexBuffers fills an index buffer from a plain one and an indirect one, and a vertex and an indirect buffer from the index buffer, then draws with all of them, on WebGPU, when the browser has it, and on WebGL 2, which copies nothing between an index buffer and another kind itself.
func TestWebGPUCopiesIndexBuffers(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	if !webGPUAvailable() {
		t.Skip("neither WebGPU nor WebGL 2 is available in this browser environment")
	}
	prog, err := wgsl.CompilePipeline(indexCopyWGSL)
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
						t.Log(v.gpu.ctrl.Backend)
						f := indexCopyFrame(ev.Generation, driver.GPUShaderStage{IR: prog.IR})
						f.ViewID = v.id
						s.SubmitGPU(f)
					case driver.GPUEventError:
						t.Fatalf("GPU error %d: %s", ev.ErrorCode, ev.Message)
					case driver.GPUEventReadback:
						if want := [8]byte{10, 20, 30, 255, 10, 20, 30, 255}; ev.Message != "" || len(ev.Pixels) < 8 || [8]byte(ev.Pixels[:8]) != want {
							t.Errorf("a direct and an indirect draw left %v (%s), want %v", ev.Pixels, ev.Message, want)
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

// indexCopyFrame draws a pixel with an indexed draw and one with an indexed indirect one, whose indexes, color and arguments all went through an index buffer or came out of one in copies of the same frame, and reads both back.
func indexCopyFrame(generation uint32, shader driver.GPUShaderStage) driver.GPUFrame {
	const (
		target driver.GPUID = iota + 1
		pipeline
		staging
		stagingArgs
		index
		color
		args
	)
	const format = driver.GPUFormatRGBA8Unorm
	vertex, fragment := shader, shader
	vertex.EntryPoint, fragment.EntryPoint = "vs_main", "fs_main"
	// The index buffer gets three 32-bit indexes and the color from staging, then the arguments from stagingArgs, which the backend also mirrors on the CPU because it is an indirect buffer.
	words := func(v ...uint32) []byte {
		var data []byte
		for _, w := range v {
			data = binary.LittleEndian.AppendUint32(data, w)
		}
		return data
	}
	first, second := words(0xffffffff, 0, 1, 2, 0xff1e140a), words(3, 1, 0, 0, 0)
	buffer := func(id driver.GPUID, usage driver.GPUBufferUsage, size int, data []byte) driver.GPUResourceOp {
		return driver.GPUResourceOp{Kind: driver.GPUOpCreateBuffer, ID: id, Buffer: &driver.GPUBufferDesc{Size: uint64(size), Usage: usage, Data: data}}
	}
	copied := func(src driver.GPUID, srcOffset uint64, dst driver.GPUID, dstOffset, size uint64) driver.GPUCopyOp {
		return driver.GPUCopyOp{Kind: driver.GPUCopyBufferToBuffer, SrcID: src, SrcOffset: srcOffset, DstID: dst, DstOffset: dstOffset, Size: size}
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
			buffer(staging, driver.GPUBufferCopySrc, len(first), first),
			buffer(stagingArgs, driver.GPUBufferIndirect|driver.GPUBufferCopySrc, len(second), second),
			buffer(index, driver.GPUBufferIndex|driver.GPUBufferCopySrc|driver.GPUBufferCopyDst, 36, nil),
			buffer(color, driver.GPUBufferVertex|driver.GPUBufferCopyDst, 4, nil),
			buffer(args, driver.GPUBufferIndirect|driver.GPUBufferCopyDst, len(second), nil),
			{Kind: driver.GPUOpReadTexture, ID: target, ReadbackID: 1, ReadbackRegion: driver.GPUTextureRegion{Width: 2, Height: 1}},
		},
		Copies: []driver.GPUCopyOp{
			copied(staging, 4, index, 0, 16),
			copied(stagingArgs, 0, index, 16, 20),
			copied(index, 12, color, 0, 4),
			copied(index, 16, args, 0, 20),
		},
		Passes: []driver.GPUPass{{
			ColorAttachments: []driver.GPUColorAttachment{{Texture: target, LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore}},
			Commands: []driver.GPUCommand{
				{Kind: driver.GPUCmdSetPipeline, ID: pipeline},
				{Kind: driver.GPUCmdSetVertexBuffer, ID: color},
				{Kind: driver.GPUCmdSetIndexBuffer, ID: index, IndexFormat: driver.GPUIndexUint32},
				{Kind: driver.GPUCmdSetViewport, F2: 1, F3: 1, F5: 1},
				{Kind: driver.GPUCmdDrawIndexed, U0: 3},
				{Kind: driver.GPUCmdSetViewport, F0: 1, F2: 1, F3: 1, F5: 1},
				{Kind: driver.GPUCmdDrawIndexedIndirect, ID: args},
			},
		}},
	}
}

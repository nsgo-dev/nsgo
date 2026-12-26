package testhost

import (
	"encoding/binary"
	"fmt"
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// GPUStepRateWGSL is the shader StepRateFrame draws with. Each instance covers the pixel its first buffer names, in the red its second one holds.
const GPUStepRateWGSL = `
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

// stepRateWant is the red of each of StepRateFrame's pixels: 10 and up by element, two instances to one, from element 0 for the first five and from their first instance for the last three.
var stepRateWant = [8]byte{10, 10, 11, 11, 12, 15, 15, 16}

// StepRateFrame is a frame for a backend's own tests that draws eight instances, a pixel each, in two draws from instances 0 and 5, with one vertex buffer that steps by every instance and one by every second, and reads them back as readback 1. shader is GPUStepRateWGSL compiled.
func StepRateFrame(generation uint32, shader driver.GPUShaderStage) driver.GPUFrame {
	const (
		target driver.GPUID = iota + 1
		pipeline
		columns
		reds
	)
	const width = uint32(len(stepRateWant))
	vertex, fragment := shader, shader
	vertex.EntryPoint, fragment.EntryPoint = "vs_main", "fs_main"
	floats := func(id driver.GPUID, first float32) driver.GPUResourceOp {
		var data []byte
		for i := range width {
			data = binary.LittleEndian.AppendUint32(data, math.Float32bits(first+float32(i)))
		}
		return driver.GPUResourceOp{Kind: driver.GPUOpCreateBuffer, ID: id, Buffer: &driver.GPUBufferDesc{Size: uint64(len(data)), Usage: driver.GPUBufferVertex, Data: data}}
	}
	layout := func(location, rate uint32) driver.GPUVertexBufferLayout {
		return driver.GPUVertexBufferLayout{Stride: 4, StepMode: driver.GPUStepInstance, StepRate: rate, Attributes: []driver.GPUVertexAttribute{{Format: driver.GPUVertexFloat32, Location: location}}}
	}
	return driver.GPUFrame{
		Generation: generation,
		Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpCreateTexture, ID: target, Texture: &driver.GPUTextureDesc{
				Dimension: driver.GPUDim2D, Width: width, Height: 1, Format: driver.GPUFormatRGBA8Unorm,
				Usage: driver.GPUTextureRenderAttachment | driver.GPUTextureCopySrc,
			}},
			{Kind: driver.GPUOpCreatePipeline, ID: pipeline, Pipeline: &driver.GPUPipelineDesc{
				Vertex: vertex, Fragment: fragment,
				VertexBuffers: []driver.GPUVertexBufferLayout{layout(0, 1), layout(1, 2)},
				Targets:       []driver.GPUColorTargetState{{Format: driver.GPUFormatRGBA8Unorm}},
			}},
			floats(columns, 0),
			floats(reds, 10),
			{Kind: driver.GPUOpReadTexture, ID: target, ReadbackID: 1, ReadbackRegion: driver.GPUTextureRegion{Width: width, Height: 1}},
		},
		Passes: []driver.GPUPass{{
			ColorAttachments: []driver.GPUColorAttachment{{Texture: target, LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore}},
			Commands: []driver.GPUCommand{
				{Kind: driver.GPUCmdSetPipeline, ID: pipeline},
				{Kind: driver.GPUCmdSetVertexBuffer, ID: columns},
				{Kind: driver.GPUCmdSetVertexBuffer, Slot: 1, ID: reds},
				{Kind: driver.GPUCmdDrawInstanced, U0: 6, U1: 5},
				{Kind: driver.GPUCmdDrawInstanced, U0: 6, U1: 3, U3: 5},
			},
		}},
	}
}

// CheckStepRate reports whether events hold StepRateFrame's readback with the right reds and no error.
func CheckStepRate(events []*driver.GPUEvent) error {
	for _, ev := range events {
		switch {
		case ev.Kind == driver.GPUEventError:
			return fmt.Errorf("GPU error %d: %s", ev.ErrorCode, ev.Message)
		case ev.Kind != driver.GPUEventReadback || ev.ReadbackID != 1:
			continue
		case ev.Message != "" || len(ev.Pixels) < 4*len(stepRateWant):
			return fmt.Errorf("readback of %d bytes: %s", len(ev.Pixels), ev.Message)
		}
		var got [len(stepRateWant)]byte
		for i := range got {
			got[i] = ev.Pixels[4*i]
		}
		if got != stepRateWant {
			return fmt.Errorf("reds %v, want %v", got, stepRateWant)
		}
		return nil
	}
	return fmt.Errorf("no readback")
}

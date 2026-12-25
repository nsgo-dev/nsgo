package testhost

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// GPUDrawBasesWGSL is the shader DrawBasesFrame draws with. Three vertices from a multiple of 3 cover the viewport, in a color of that multiple, the instance and, from vs_stepped, what a vertex buffer that steps by instance holds.
const GPUDrawBasesWGSL = `
struct Out {
	@builtin(position) pos: vec4<f32>,
	@location(0) color: vec4<f32>,
}

fn draw(vertex: u32, instance: u32, stepped: f32) -> Out {
	let x = f32(vertex % 3u % 2u) * 4.0 - 1.0;
	let y = f32(vertex % 3u / 2u) * 4.0 - 1.0;
	return Out(vec4<f32>(x, y, 0.5, 1.0), vec4<f32>(f32(vertex / 3u) / 255.0, f32(instance) / 255.0, stepped, 1.0));
}

@vertex
fn vs_main(@builtin(vertex_index) vertex: u32, @builtin(instance_index) instance: u32) -> Out {
	return draw(vertex, instance, 0.0);
}

@vertex
fn vs_stepped(@builtin(vertex_index) vertex: u32, @builtin(instance_index) instance: u32, @location(0) stepped: f32) -> Out {
	return draw(vertex, instance, stepped / 255.0);
}

@fragment
fn fs_main(@location(0) color: vec4<f32>) -> @location(0) vec4<f32> {
	return color;
}
`

// drawBases are DrawBasesFrame's draws and the red, green and blue each leaves in its pixel, those of its last instance. The index buffer holds 0, 0, 0, 3, 4 and 5, and the indirect ones' arguments are in args.
var drawBases = []struct {
	name    string
	stepped bool
	draw    driver.GPUCommand
	args    []uint32
	want    [3]byte
}{
	{name: "Draw", draw: driver.GPUCommand{Kind: driver.GPUCmdDraw, U0: 3, U1: 6}, want: [3]byte{2, 0}},
	{name: "Draw from 0", draw: driver.GPUCommand{Kind: driver.GPUCmdDraw, U0: 3}},
	{name: "DrawIndexed", draw: driver.GPUCommand{Kind: driver.GPUCmdDrawIndexed, U0: 3, U1: 3, I0: 6}, want: [3]byte{3, 0}},
	{name: "DrawIndexed with a negative base vertex", draw: driver.GPUCommand{Kind: driver.GPUCmdDrawIndexed, U0: 3, U1: 3, I0: -3}},
	{name: "DrawInstanced", draw: driver.GPUCommand{Kind: driver.GPUCmdDrawInstanced, U0: 3, U1: 2, U2: 9, U3: 5}, want: [3]byte{3, 6}},
	{name: "DrawIndexedInstanced", draw: driver.GPUCommand{Kind: driver.GPUCmdDrawIndexedInstanced, U0: 3, U1: 2, U2: 3, I0: 12, U3: 7}, want: [3]byte{5, 8}},
	{name: "DrawIndirect", draw: driver.GPUCommand{Kind: driver.GPUCmdDrawIndirect}, args: []uint32{3, 2, 15, 9}, want: [3]byte{5, 10}},
	{name: "DrawIndexedIndirect", draw: driver.GPUCommand{Kind: driver.GPUCmdDrawIndexedIndirect}, args: []uint32{3, 2, 3, 18, 11}, want: [3]byte{7, 12}},
	{name: "DrawInstanced after an indirect draw", draw: driver.GPUCommand{Kind: driver.GPUCmdDrawInstanced, U0: 3, U1: 1, U2: 9, U3: 5}, want: [3]byte{3, 5}},
	{name: "stepped DrawInstanced", stepped: true, draw: driver.GPUCommand{Kind: driver.GPUCmdDrawInstanced, U0: 3, U1: 2, U2: 3, U3: 4}, want: [3]byte{1, 5, 105}},
	{name: "stepped DrawIndexedInstanced", stepped: true, draw: driver.GPUCommand{Kind: driver.GPUCmdDrawIndexedInstanced, U0: 3, U1: 2, U2: 3, I0: 3, U3: 6}, want: [3]byte{2, 7, 107}},
	{name: "stepped DrawIndirect", stepped: true, draw: driver.GPUCommand{Kind: driver.GPUCmdDrawIndirect}, args: []uint32{3, 2, 6, 8}, want: [3]byte{2, 9, 109}},
	{name: "stepped DrawIndexedIndirect", stepped: true, draw: driver.GPUCommand{Kind: driver.GPUCmdDrawIndexedIndirect}, args: []uint32{3, 2, 3, 9, 10}, want: [3]byte{4, 11, 111}},
}

// DrawBasesFrame is a frame for a backend's own tests that draws one pixel of a texture with each kind of draw, from vertices and instances past the first, and reads it back as readback 1. shader compiles GPUDrawBasesWGSL's vertex entry point of that name with fs_main.
func DrawBasesFrame(generation uint32, shader func(vertex string) (driver.GPUShaderStage, error)) (driver.GPUFrame, error) {
	const (
		target driver.GPUID = iota + 1
		plain
		stepped
		indexes
		steps
		staging
		args
	)
	const format = driver.GPUFormatRGBA8Unorm
	var stages [2]driver.GPUShaderStage
	for i, vertex := range []string{"vs_main", "vs_stepped"} {
		var err error
		if stages[i], err = shader(vertex); err != nil {
			return driver.GPUFrame{}, err
		}
	}
	entry := func(stage driver.GPUShaderStage, name string) driver.GPUShaderStage {
		stage.EntryPoint = name
		return stage
	}
	width := uint32(len(drawBases))
	pass := driver.GPUPass{
		ColorAttachments: []driver.GPUColorAttachment{{Texture: target, LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore, ClearColor: driver.RGB(0xffffff)}},
		Commands: []driver.GPUCommand{
			{Kind: driver.GPUCmdSetPipeline, ID: plain},
			{Kind: driver.GPUCmdSetIndexBuffer, ID: indexes, IndexFormat: driver.GPUIndexUint16},
		},
	}
	var argData []byte
	isStepped := false
	for i, d := range drawBases {
		if d.stepped != isStepped {
			isStepped = d.stepped
			pass.Commands = append(pass.Commands,
				driver.GPUCommand{Kind: driver.GPUCmdSetPipeline, ID: stepped},
				driver.GPUCommand{Kind: driver.GPUCmdSetVertexBuffer, ID: steps})
		}
		c := d.draw
		if d.args != nil {
			c.ID, c.Offset = args, uint64(len(argData))
			for _, a := range d.args {
				argData = binary.LittleEndian.AppendUint32(argData, a)
			}
		}
		pass.Commands = append(pass.Commands, driver.GPUCommand{Kind: driver.GPUCmdSetViewport, F0: float32(i), F2: 1, F3: 1, F5: 1}, c)
	}
	var indexData, stepData []byte
	for _, i := range []uint16{0, 0, 0, 3, 4, 5} {
		indexData = binary.LittleEndian.AppendUint16(indexData, i)
	}
	for i := range uint32(12) {
		stepData = binary.LittleEndian.AppendUint32(stepData, math.Float32bits(float32(100+i)))
	}
	buffer := func(id driver.GPUID, usage driver.GPUBufferUsage, data []byte) driver.GPUResourceOp {
		return driver.GPUResourceOp{Kind: driver.GPUOpCreateBuffer, ID: id, Buffer: &driver.GPUBufferDesc{Size: uint64(len(data)), Usage: usage, Data: data}}
	}
	targets := []driver.GPUColorTargetState{{Format: format}}
	return driver.GPUFrame{
		Generation: generation,
		Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpCreateTexture, ID: target, Texture: &driver.GPUTextureDesc{
				Dimension: driver.GPUDim2D, Width: width, Height: 1, Format: format,
				Usage: driver.GPUTextureRenderAttachment | driver.GPUTextureCopySrc,
			}},
			{Kind: driver.GPUOpCreatePipeline, ID: plain, Pipeline: &driver.GPUPipelineDesc{
				Vertex: entry(stages[0], "vs_main"), Fragment: entry(stages[0], "fs_main"), Targets: targets,
			}},
			{Kind: driver.GPUOpCreatePipeline, ID: stepped, Pipeline: &driver.GPUPipelineDesc{
				Vertex: entry(stages[1], "vs_stepped"), Fragment: entry(stages[1], "fs_main"), Targets: targets,
				VertexBuffers: []driver.GPUVertexBufferLayout{{Stride: 4, StepMode: driver.GPUStepInstance, Attributes: []driver.GPUVertexAttribute{{Format: driver.GPUVertexFloat32}}}},
			}},
			buffer(indexes, driver.GPUBufferIndex, indexData),
			buffer(steps, driver.GPUBufferVertex, stepData),
			buffer(staging, driver.GPUBufferCopySrc, argData),
			buffer(args, driver.GPUBufferIndirect|driver.GPUBufferCopyDst, make([]byte, len(argData))),
			{Kind: driver.GPUOpReadTexture, ID: target, ReadbackID: 1, ReadbackRegion: driver.GPUTextureRegion{Width: width, Height: 1}},
		},
		// The arguments arrive in the draws' own frame, as a compute pass or a copy leaves them.
		Copies: []driver.GPUCopyOp{{Kind: driver.GPUCopyBufferToBuffer, SrcID: staging, DstID: args, Size: uint64(len(argData))}},
		Passes: []driver.GPUPass{pass},
	}, nil
}

// CheckDrawBases reports what is wrong in the colors of DrawBasesFrame's readback in events, one line for each draw, or any GPU error.
func CheckDrawBases(events []*driver.GPUEvent) error {
	for _, ev := range events {
		switch {
		case ev.Kind == driver.GPUEventError:
			return fmt.Errorf("GPU error %d: %s", ev.ErrorCode, ev.Message)
		case ev.Kind != driver.GPUEventReadback || ev.ReadbackID != 1:
			continue
		case ev.Message != "" || len(ev.Pixels) < 4*len(drawBases):
			return fmt.Errorf("readback of %d bytes: %s", len(ev.Pixels), ev.Message)
		}
		var errs []error
		for i, d := range drawBases {
			if got := [3]byte(ev.Pixels[4*i:]); got != d.want {
				errs = append(errs, fmt.Errorf("%s: vertex, instance and step %v, want %v", d.name, got, d.want))
			}
		}
		return errors.Join(errs...)
	}
	return errors.New("no readback")
}

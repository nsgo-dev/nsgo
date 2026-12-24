package testhost

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// GPUColorTargetsWGSL is the shader ColorTargetsFrame draws with. Its fragment stage writes 0.2 gray to three targets.
const GPUColorTargetsWGSL = `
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

// colorTargetsWant is the color ColorTargetsFrame leaves in each target: replaced, loaded and added to, and cleared with every write masked.
var colorTargetsWant = [3][4]byte{{51, 51, 51, 255}, {151, 51, 51, 255}, {10, 20, 30, 255}}

// ColorTargetsFrame is a frame for a backend's own tests that draws one triangle to three targets whose load op, clear color, blend state and write mask all differ, and reads them back as readbacks 1 to 3. shader is GPUColorTargetsWGSL compiled.
func ColorTargetsFrame(generation uint32, shader driver.GPUShaderStage) driver.GPUFrame {
	vertex, fragment := shader, shader
	vertex.EntryPoint, fragment.EntryPoint = "vs_main", "fs_main"
	add := driver.GPUBlendComponent{SrcFactor: driver.GPUBlendOne, DstFactor: driver.GPUBlendOne, Operation: driver.GPUBlendAdd}
	const format = driver.GPUFormatRGBA8Unorm
	f := driver.GPUFrame{Generation: generation}
	for id := range driver.GPUID(3) {
		f.Ops = append(f.Ops, driver.GPUResourceOp{Kind: driver.GPUOpCreateTexture, ID: id + 1, Texture: &driver.GPUTextureDesc{
			Dimension: driver.GPUDim2D, Width: 4, Height: 4, Format: format,
			Usage: driver.GPUTextureRenderAttachment | driver.GPUTextureCopySrc,
		}})
	}
	f.Ops = append(f.Ops, driver.GPUResourceOp{Kind: driver.GPUOpCreatePipeline, ID: 4, Pipeline: &driver.GPUPipelineDesc{
		Vertex: vertex, Fragment: fragment,
		Targets: []driver.GPUColorTargetState{
			{Format: format},
			{Format: format, Blend: &driver.GPUBlendState{Color: add, Alpha: add}},
			{Format: format, WriteMask: driver.GPUColorWriteNone},
		},
	}})
	for id := range driver.GPUID(3) {
		f.Ops = append(f.Ops, driver.GPUResourceOp{Kind: driver.GPUOpReadTexture, ID: id + 1, ReadbackID: uint64(id + 1), ReadbackRegion: driver.GPUTextureRegion{Width: 4, Height: 4}})
	}
	clearTo := func(id driver.GPUID, c driver.Color) driver.GPUColorAttachment {
		return driver.GPUColorAttachment{Texture: id, LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore, ClearColor: c}
	}
	f.Passes = []driver.GPUPass{
		{ColorAttachments: []driver.GPUColorAttachment{clearTo(2, driver.RGBA(0x640000, 0))}},
		{
			ColorAttachments: []driver.GPUColorAttachment{
				clearTo(1, driver.RGB(0xc8c8c8)),
				{Texture: 2, LoadOp: driver.GPULoadLoad, StoreOp: driver.GPUStoreStore},
				clearTo(3, driver.RGB(0x0a141e)),
			},
			Commands: []driver.GPUCommand{
				{Kind: driver.GPUCmdSetPipeline, ID: 4},
				{Kind: driver.GPUCmdDraw, U0: 3},
			},
		},
	}
	return f
}

// CheckColorTargets reports whether events hold ColorTargetsFrame's three readbacks with the right colors and no error.
func CheckColorTargets(events []*driver.GPUEvent) error {
	seen := 0
	for _, ev := range events {
		switch ev.Kind {
		case driver.GPUEventError:
			return fmt.Errorf("GPU error %d: %s", ev.ErrorCode, ev.Message)
		case driver.GPUEventReadback:
			if ev.ReadbackID < 1 || ev.ReadbackID > 3 {
				continue
			}
			seen++
			want := colorTargetsWant[ev.ReadbackID-1]
			if ev.Message != "" || len(ev.Pixels) < 4 {
				return fmt.Errorf("target %d: readback of %d bytes: %s", ev.ReadbackID-1, len(ev.Pixels), ev.Message)
			}
			if got := [4]byte(ev.Pixels[:4]); got != want {
				return fmt.Errorf("target %d = %v, want %v", ev.ReadbackID-1, got, want)
			}
		}
	}
	if seen != 3 {
		return fmt.Errorf("%d of 3 readbacks", seen)
	}
	return nil
}

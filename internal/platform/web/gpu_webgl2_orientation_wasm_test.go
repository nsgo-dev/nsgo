//go:build js && wasm

package web

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestWebGL2RenderTargetsSampleRightSideUp renders a texture whose top row is red and bottom row blue into a render target, then samples that target into a second target and the drawing buffer, all with WebGPU's texture coordinates (v = 0 at the top). Each must keep red on top, as WebGPU, Metal and the software device do: before #5355 a sampled render target came out upside down. It also checks a viewport, a scissor and back-face culling in a pass into a texture, which the fix draws upside down in GL.
func TestWebGL2RenderTargetsSampleRightSideUp(t *testing.T) {
	s, v, events := mountWebGL2View(t, 4, 16, 16)
	// A counter-clockwise fullscreen quad in WebGPU's clip space, its texture coordinates top-left at (0, 0).
	quad := packF32(
		-1, -1, 0, 0, 1,
		1, -1, 0, 1, 1,
		1, 1, 0, 1, 0,
		-1, -1, 0, 0, 1,
		1, 1, 0, 1, 0,
		-1, 1, 0, 0, 0,
	)
	identityMat4 := packF32(
		1, 0, 0, 0,
		0, 1, 0, 0,
		0, 0, 1, 0,
		0, 0, 0, 1,
	)
	redOverBlue := []byte{
		0xff, 0, 0, 0xff, 0xff, 0, 0, 0xff,
		0, 0, 0xff, 0xff, 0, 0, 0xff, 0xff,
	}
	target := func(id driver.GPUID) driver.GPUResourceOp {
		return driver.GPUResourceOp{Kind: driver.GPUOpCreateTexture, ID: id, Texture: &driver.GPUTextureDesc{
			Dimension: driver.GPUDim2D, Width: 16, Height: 16,
			Format: driver.GPUFormatRGBA8Unorm,
			Usage:  driver.GPUTextureRenderAttachment | driver.GPUTextureSampled | driver.GPUTextureCopySrc,
		}}
	}
	bindGroup := func(id, tex driver.GPUID) driver.GPUResourceOp {
		return driver.GPUResourceOp{Kind: driver.GPUOpCreateBindGroup, ID: id, BindGroup: &driver.GPUBindGroupDesc{Layout: 7, Entries: []driver.GPUBindGroupEntry{
			{Binding: 0, Buffer: 5, Size: uint64(len(identityMat4))},
			{Binding: 1, Texture: tex},
			{Binding: 2, Sampler: 3},
		}}}
	}
	draw := func(group driver.GPUID, extra ...driver.GPUCommand) []driver.GPUCommand {
		cmds := append([]driver.GPUCommand{}, extra...)
		return append(cmds,
			driver.GPUCommand{Kind: driver.GPUCmdSetPipeline, ID: 4},
			driver.GPUCommand{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: group},
			driver.GPUCommand{Kind: driver.GPUCmdSetVertexBuffer, Slot: 0, ID: 1},
			driver.GPUCommand{Kind: driver.GPUCmdDraw, U0: 6},
		)
	}
	into := func(tex driver.GPUID, cmds []driver.GPUCommand) driver.GPUPass {
		return driver.GPUPass{
			ColorAttachments: []driver.GPUColorAttachment{{
				Texture: tex, LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore, ClearColor: driver.RGBA(0x000000, 1),
			}},
			Commands: cmds,
		}
	}
	s.SubmitGPU(driver.GPUFrame{
		ViewID:     v.id,
		Generation: v.gpu.ctrl.Generation,
		Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpCreateBuffer, ID: 1, Buffer: &driver.GPUBufferDesc{Size: uint64(len(quad)), Usage: driver.GPUBufferVertex, Data: quad}},
			{Kind: driver.GPUOpCreateBuffer, ID: 5, Buffer: &driver.GPUBufferDesc{Size: uint64(len(identityMat4)), Usage: driver.GPUBufferUniform, Data: identityMat4}},
			{Kind: driver.GPUOpCreateTexture, ID: 2, Texture: &driver.GPUTextureDesc{
				Dimension: driver.GPUDim2D, Width: 2, Height: 2,
				Format: driver.GPUFormatRGBA8Unorm,
				Usage:  driver.GPUTextureSampled | driver.GPUTextureCopyDst,
			}},
			{Kind: driver.GPUOpWriteTexture, ID: 2, Data: redOverBlue, DataLayout: driver.GPUDataLayout{BytesPerRow: 8, RowsPerImage: 2}},
			target(20), target(21), target(22), target(23),
			{Kind: driver.GPUOpCreateSampler, ID: 3, Sampler: &driver.GPUSamplerDesc{MinFilter: driver.GPUFilterNearest, MagFilter: driver.GPUFilterNearest}},
			{Kind: driver.GPUOpCreateBindGroupLayout, ID: 7, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{Entries: []driver.GPUBindGroupLayoutEntry{
				{Binding: 0, Visibility: driver.GPUStageVertex, Type: driver.GPUBindingUniform},
				{Binding: 1, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingTexture},
				{Binding: 2, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingSampler},
			}}},
			bindGroup(8, 2),
			bindGroup(10, 20),
			{Kind: driver.GPUOpCreatePipeline, ID: 4, Pipeline: &driver.GPUPipelineDesc{
				Vertex:   driver.GPUShaderStage{IR: samplePipelineIR(), EntryPoint: "vs_main"},
				Fragment: driver.GPUShaderStage{IR: samplePipelineIR(), EntryPoint: "fs_main"},
				Layouts:  []driver.GPUID{7},
				VertexBuffers: []driver.GPUVertexBufferLayout{{
					Stride: 5 * 4,
					Attributes: []driver.GPUVertexAttribute{
						{Location: 0, Offset: 0, Format: driver.GPUVertexFloat32x3},
						{Location: 1, Offset: 3 * 4, Format: driver.GPUVertexFloat32x2},
					},
				}},
				Primitive: driver.GPUPrimitiveState{FrontFace: driver.GPUFrontCCW, CullMode: driver.GPUCullBack},
				Targets:   []driver.GPUColorTargetState{{Format: driver.GPUFormatRGBA8Unorm}},
			}},
			{Kind: driver.GPUOpReadTexture, ID: 20, ReadbackID: 120},
			{Kind: driver.GPUOpReadTexture, ID: 21, ReadbackID: 121},
			{Kind: driver.GPUOpReadTexture, ID: 22, ReadbackID: 122},
			{Kind: driver.GPUOpReadTexture, ID: 23, ReadbackID: 123},
			{Kind: driver.GPUOpReadTexture, ReadbackID: 199, ReadbackSurface: true},
		},
		Passes: []driver.GPUPass{
			into(20, draw(8)),
			into(21, draw(10)),
			into(22, draw(8, driver.GPUCommand{Kind: driver.GPUCmdSetViewport, F0: 0, F1: 0, F2: 16, F3: 8, F4: 0, F5: 1})),
			into(23, draw(8, driver.GPUCommand{Kind: driver.GPUCmdSetScissor, I0: 0, I1: 8, I2: 16, I3: 8})),
			{
				ColorAttachments: []driver.GPUColorAttachment{{LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore, ClearColor: driver.RGBA(0x000000, 1)}},
				Commands:         draw(10),
			},
		},
		Present: true,
	})

	red := [4]byte{0xff, 0, 0, 0xff}
	blue := [4]byte{0, 0, 0xff, 0xff}
	black := [4]byte{0, 0, 0, 0xff}
	got := webGL2Readbacks(t, *events)
	for _, tc := range []struct {
		name string
		id   uint64
		rows map[int][4]byte
	}{
		{"texture drawn into a render target", 120, map[int][4]byte{2: red, 13: blue}},
		{"render target sampled into a render target", 121, map[int][4]byte{2: red, 13: blue}},
		{"render target sampled into the drawing buffer", 199, map[int][4]byte{2: red, 13: blue}},
		{"top-half viewport in a render target", 122, map[int][4]byte{1: red, 6: blue, 13: black}},
		{"bottom-half scissor in a render target", 123, map[int][4]byte{2: black, 13: blue}},
	} {
		pix := got[tc.id]
		if len(pix) != 16*16*4 {
			t.Errorf("%s: readback len = %d, want %d", tc.name, len(pix), 16*16*4)
			continue
		}
		for row, want := range tc.rows {
			off := (row*16 + 8) * 4
			if p := [4]byte(pix[off : off+4]); p != want {
				t.Errorf("%s: row %d = %v, want %v", tc.name, row, p, want)
			}
		}
	}
}

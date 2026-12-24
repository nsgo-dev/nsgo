//go:build js && wasm

package web

import (
	"encoding/binary"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestWebGL2WritesHalfFloatTexture uploads RGBA16Float texels with WriteTexture, samples them into an RGBA8 render target and reads them back: WebGL 2 refuses HALF_FLOAT data passed as a Uint8Array, which left the texture black (#5354).
func TestWebGL2WritesHalfFloatTexture(t *testing.T) {
	s, v, events := mountWebGL2View(t, 3, 16, 16)
	vbufData := packF32(
		-1, -1, 0, 0, 0,
		3, -1, 0, 2, 0,
		-1, 3, 0, 0, 2,
	)
	identityMat4 := packF32(
		1, 0, 0, 0,
		0, 1, 0, 0,
		0, 0, 1, 0,
		0, 0, 0, 1,
	)
	// Every texel is (1.0, 0.5, 0.25, 1.0) as IEEE 754 half floats.
	halfTex := make([]byte, 2*2*8)
	for i := 0; i < len(halfTex); i += 8 {
		binary.LittleEndian.PutUint16(halfTex[i:], 0x3C00)
		binary.LittleEndian.PutUint16(halfTex[i+2:], 0x3800)
		binary.LittleEndian.PutUint16(halfTex[i+4:], 0x3400)
		binary.LittleEndian.PutUint16(halfTex[i+6:], 0x3C00)
	}
	s.SubmitGPU(driver.GPUFrame{
		ViewID:     v.id,
		Generation: v.gpu.ctrl.Generation,
		Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpCreateBuffer, ID: 1, Buffer: &driver.GPUBufferDesc{Size: uint64(len(vbufData)), Usage: driver.GPUBufferVertex, Data: vbufData}},
			{Kind: driver.GPUOpCreateBuffer, ID: 5, Buffer: &driver.GPUBufferDesc{Size: uint64(len(identityMat4)), Usage: driver.GPUBufferUniform, Data: identityMat4}},
			{Kind: driver.GPUOpCreateTexture, ID: 2, Texture: &driver.GPUTextureDesc{
				Dimension: driver.GPUDim2D, Width: 2, Height: 2,
				Format: driver.GPUFormatRGBA16Float,
				Usage:  driver.GPUTextureSampled | driver.GPUTextureCopyDst,
			}},
			{Kind: driver.GPUOpWriteTexture, ID: 2, Data: halfTex, DataLayout: driver.GPUDataLayout{BytesPerRow: 16, RowsPerImage: 2}},
			{Kind: driver.GPUOpCreateTexture, ID: 6, Texture: &driver.GPUTextureDesc{
				Dimension: driver.GPUDim2D, Width: 16, Height: 16,
				Format: driver.GPUFormatRGBA8Unorm,
				Usage:  driver.GPUTextureRenderAttachment | driver.GPUTextureCopySrc,
			}},
			{Kind: driver.GPUOpCreateSampler, ID: 3, Sampler: &driver.GPUSamplerDesc{MinFilter: driver.GPUFilterNearest, MagFilter: driver.GPUFilterNearest}},
			{Kind: driver.GPUOpCreateBindGroupLayout, ID: 7, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{Entries: []driver.GPUBindGroupLayoutEntry{
				{Binding: 0, Visibility: driver.GPUStageVertex, Type: driver.GPUBindingUniform},
				{Binding: 1, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingTexture},
				{Binding: 2, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingSampler},
			}}},
			{Kind: driver.GPUOpCreateBindGroup, ID: 8, BindGroup: &driver.GPUBindGroupDesc{Layout: 7, Entries: []driver.GPUBindGroupEntry{
				{Binding: 0, Buffer: 5, Size: uint64(len(identityMat4))},
				{Binding: 1, Texture: 2},
				{Binding: 2, Sampler: 3},
			}}},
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
				Targets: []driver.GPUColorTargetState{{Format: driver.GPUFormatRGBA8Unorm}},
			}},
			{Kind: driver.GPUOpReadTexture, ID: 6, ReadbackID: 102},
		},
		Passes: []driver.GPUPass{{
			ColorAttachments: []driver.GPUColorAttachment{{
				Texture: 6, LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore, ClearColor: driver.RGBA(0x000000, 1),
			}},
			Commands: []driver.GPUCommand{
				{Kind: driver.GPUCmdSetPipeline, ID: 4},
				{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: 8},
				{Kind: driver.GPUCmdSetVertexBuffer, Slot: 0, ID: 1},
				{Kind: driver.GPUCmdDraw, U0: 3},
			},
		}},
	})

	pix := webGL2Readbacks(t, *events)[102]
	if len(pix) != 16*16*4 {
		t.Fatalf("render target readback len = %d, want %d", len(pix), 16*16*4)
	}
	got := pix[(8*16+8)*4 : (8*16+8)*4+4]
	want := []int{255, 128, 64, 255}
	for i, w := range want {
		if d := int(got[i]) - w; d < -1 || d > 1 {
			t.Fatalf("half-float texel sampled as %v, want %v (±1)", got, want)
		}
	}
}

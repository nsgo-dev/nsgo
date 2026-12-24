package glgpu

import (
	"fmt"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// mockIndexedGL is a context with blend state per draw buffer when indexed is set.
type mockIndexedGL struct {
	*mockGL
	indexed                  bool
	drawBuffers, attachments int32
	calls                    []string
}

func (m *mockIndexedGL) GetIntegerv(pname uint32) int32 {
	switch pname {
	case gpuGLMaxDrawBuffers:
		return m.drawBuffers
	case gpuGLMaxColorAttachments:
		return m.attachments
	}
	return m.mockGL.GetIntegerv(pname)
}
func (m *mockIndexedGL) SupportsIndexedBlend() bool { return m.indexed }
func (m *mockIndexedGL) log(format string, args ...any) {
	m.calls = append(m.calls, fmt.Sprintf(format, args...))
}
func (m *mockIndexedGL) Enablei(_, index uint32)  { m.log("enable %d", index) }
func (m *mockIndexedGL) Disablei(_, index uint32) { m.log("disable %d", index) }
func (m *mockIndexedGL) ColorMaski(index uint32, r, g, b, a bool) {
	m.log("mask %d %t %t %t %t", index, r, g, b, a)
}
func (m *mockIndexedGL) BlendFuncSeparatei(index, srcRGB, dstRGB, srcAlpha, dstAlpha uint32) {
	m.log("func %d %#x %#x %#x %#x", index, srcRGB, dstRGB, srcAlpha, dstAlpha)
}
func (m *mockIndexedGL) BlendEquationSeparatei(index, modeRGB, modeAlpha uint32) {
	m.log("equation %d %#x %#x", index, modeRGB, modeAlpha)
}

func TestGLMaxColorAttachments(t *testing.T) {
	for _, tc := range []struct {
		name string
		gl   glAPI
		want uint32
	}{
		{"no indexed calls", newMockGL(), 1},
		{"old context", &mockIndexedGL{mockGL: newMockGL(), drawBuffers: 8, attachments: 8}, 1},
		{"capped", &mockIndexedGL{mockGL: newMockGL(), indexed: true, drawBuffers: 16, attachments: 32}, 8},
		{"fewer draw buffers", &mockIndexedGL{mockGL: newMockGL(), indexed: true, drawBuffers: 4, attachments: 8}, 4},
		{"unreported", &mockIndexedGL{mockGL: newMockGL(), indexed: true}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := newGLGPUContext(tc.gl, false, 1, driver.DefaultGPULimits(), driver.GPUFeatures{})
			if got := ctx.Limits().MaxColorAttachments; got != tc.want {
				t.Errorf("MaxColorAttachments = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestGLColorTargetsKeepTheirOwnState(t *testing.T) {
	gl := &mockIndexedGL{mockGL: newMockGL(), indexed: true, drawBuffers: 8, attachments: 8}
	ctx := newGLGPUContext(gl, false, 1, driver.DefaultGPULimits(), driver.GPUFeatures{})
	add := driver.GPUBlendComponent{SrcFactor: driver.GPUBlendOne, DstFactor: driver.GPUBlendOne, Operation: driver.GPUBlendAdd}
	ctx.applyColorTargets([]driver.GPUColorTargetState{
		{},
		{Blend: &driver.GPUBlendState{Color: add, Alpha: add}, WriteMask: driver.GPUColorWriteGreen},
		{WriteMask: driver.GPUColorWriteNone},
	})
	want := []string{
		"mask 0 true true true true", "disable 0",
		"mask 1 false true false false", "enable 1", "func 1 0x1 0x1 0x1 0x1", "equation 1 0x8006 0x8006",
		"mask 2 false false false false", "disable 2",
	}
	if !slices.Equal(gl.calls, want) {
		t.Errorf("calls = %q, want %q", gl.calls, want)
	}
}

func TestGLPassClearsEachAttachmentWithItsOwnColor(t *testing.T) {
	gl := &mockIndexedGL{mockGL: newMockGL(), indexed: true, drawBuffers: 8, attachments: 8}
	ctx := newGLGPUContext(gl, false, 1, driver.DefaultGPULimits(), driver.GPUFeatures{})
	tex := func(id driver.GPUID) driver.GPUResourceOp {
		return driver.GPUResourceOp{Kind: driver.GPUOpCreateTexture, ID: id, Texture: &driver.GPUTextureDesc{Width: 2, Height: 2, Format: driver.GPUFormatRGBA8Unorm, Usage: driver.GPUTextureRenderAttachment}}
	}
	_, errs := ctx.executeFrame(driver.GPUFrame{
		Generation: 1,
		Ops:        []driver.GPUResourceOp{tex(1), tex(2), tex(3)},
		Passes: []driver.GPUPass{{ColorAttachments: []driver.GPUColorAttachment{
			{Texture: 1, LoadOp: driver.GPULoadClear, ClearColor: driver.RGB(0xff0000)},
			{Texture: 2, LoadOp: driver.GPULoadLoad, ClearColor: driver.RGB(0x00ff00)},
			{Texture: 3, LoadOp: driver.GPULoadClear, ClearColor: driver.RGB(0x0000ff)},
		}}},
	}, 0, 2, 2)
	if len(errs) != 0 {
		t.Fatalf("executeFrame: %+v", errs)
	}
	var clears []string
	for _, c := range gl.execLog {
		if len(c) >= 5 && c[:5] == "clear" {
			clears = append(clears, c)
		}
	}
	if want := []string{"clearBuffer 0 [1 0 0 1]", "clearBuffer 2 [0 0 1 1]"}; !slices.Equal(clears, want) {
		t.Errorf("clears = %q, want %q", clears, want)
	}
}

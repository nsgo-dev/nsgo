package glgpu

import "github.com/nsgo-dev/nsgo/internal/driver"

// maxGLColorAttachments is the most color attachments reported, the same as the other backends.
const maxGLColorAttachments = 8

// glIndexedBlendAPI is optionally implemented by glAPI providers that can set blending and the color write mask of each draw buffer: OpenGL 4.0, OpenGL ES 3.2, or an extension to an older version.
type glIndexedBlendAPI interface {
	SupportsIndexedBlend() bool
	Enablei(cap, index uint32)
	Disablei(cap, index uint32)
	ColorMaski(index uint32, r, g, b, a bool)
	BlendFuncSeparatei(index, srcRGB, dstRGB, srcAlpha, dstAlpha uint32)
	BlendEquationSeparatei(index, modeRGB, modeAlpha uint32)
}

// probeGLColorAttachments returns how many color attachments a pass may have, and the calls that set each one's state. A context that shares one blend state between draw buffers reports 1, because it cannot draw a pipeline whose targets differ.
func probeGLColorAttachments(gl glAPI) (uint32, glIndexedBlendAPI) {
	api, ok := gl.(glIndexedBlendAPI)
	if !ok || !api.SupportsIndexedBlend() {
		return 1, nil
	}
	n := min(gl.GetIntegerv(gpuGLMaxDrawBuffers), gl.GetIntegerv(gpuGLMaxColorAttachments), maxGLColorAttachments)
	if n <= 1 {
		return 1, nil
	}
	return uint32(n), api
}

// clearColorAttachments clears each attachment whose load op asks for it with its own color. glClear would give every draw buffer the same color, and clear those that are loaded. A surface attachment is only attached (as an internal color target) when surfaceAttached is set; other surface entries are not in the draw buffer list.
func (c *glGPUContext) clearColorAttachments(atts []driver.GPUColorAttachment, surfaceAttached bool) {
	var drawBuffer int32
	for _, ca := range atts {
		if ca.Texture == 0 && !surfaceAttached {
			continue // Not in the draw buffer list.
		}
		if ca.LoadOp == driver.GPULoadClear {
			r, g, b, a := ca.ClearColor.Components()
			c.gl.ClearBufferfv(gpuGLColor, drawBuffer, &[4]float32{float32(r), float32(g), float32(b), float32(a)})
		}
		drawBuffer++
	}
}

// applyColorTargets sets the write mask and blend state of each draw buffer from its own target.
func (c *glGPUContext) applyColorTargets(targets []driver.GPUColorTargetState) {
	for i, t := range targets {
		buf := uint32(i)
		mask := t.WriteMask
		if mask == 0 {
			mask = driver.GPUColorWriteAll
		}
		c.indexed.ColorMaski(buf,
			mask&driver.GPUColorWriteRed != 0,
			mask&driver.GPUColorWriteGreen != 0,
			mask&driver.GPUColorWriteBlue != 0,
			mask&driver.GPUColorWriteAlpha != 0,
		)
		if t.Blend == nil {
			c.indexed.Disablei(gpuGLBlend, buf)
			continue
		}
		c.indexed.Enablei(gpuGLBlend, buf)
		c.indexed.BlendFuncSeparatei(buf,
			glBlendFactor(t.Blend.Color.SrcFactor),
			glBlendFactor(t.Blend.Color.DstFactor),
			glBlendFactor(t.Blend.Alpha.SrcFactor),
			glBlendFactor(t.Blend.Alpha.DstFactor),
		)
		c.indexed.BlendEquationSeparatei(buf,
			glBlendOperation(t.Blend.Color.Operation),
			glBlendOperation(t.Blend.Alpha.Operation),
		)
	}
}

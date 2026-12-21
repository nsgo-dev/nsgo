//go:build linux && !android

package linux

import (
	"context"
	"fmt"
	"math"
	"runtime"
	"slices"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/glgpu"
	"github.com/nsgo-dev/nsgo/internal/platform/imagedecode"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

// glGPUView hosts a GtkGLArea for a driver.KindGPU view and executes off-commit driver.GPUFrame batches on its OpenGL 3.3 Core or OpenGL ES 3.0 context through libepoxy (c0 bindings, zero cgo).
type glGPUView struct {
	hosted
	area              uintptr
	cfg               driver.GPUViewConfig
	ctx               *glgpu.Context
	generation        uint32
	realized          bool
	hasRendered       bool
	width             int
	height            int
	surfaceFormat     driver.GPUTextureFormat
	surfaceColorSpace driver.GPUColorSpace
	colorCleanup      func()
	resetStatus       func() uint32
	hdrFBO            uint32
	hdrTex            uint32
	hdrW, hdrH        int
	msaa              glgpu.SwapchainMSAA
	frames            []driver.GPUFrame
}

// Additional OpenGL 3.3 Core / OpenGL ES 3.0 and GtkGLArea functions bound lazily through libepoxy and GTK 4.
var (
	gpuGLOnce sync.Once
	gpuGLOK   bool
)

// loadGPU binds the OpenGL 3.3 Core / ES 3.0 and GtkGLArea functions once and reports whether Linux GPU views are supported on this machine.
func loadGPU() bool {
	gpuGLOnce.Do(func() {
		if !loadGL() || !loadGPUFuncs() {
			return
		}
		bindSym(&ffi.Sym.GtkGlAreaSetHasDepthBuffer, gtkLib, "gtk_gl_area_set_has_depth_buffer")
		bindSym(&ffi.Sym.GtkGlAreaSetHasStencilBuffer, gtkLib, "gtk_gl_area_set_has_stencil_buffer")
		bindSym(&ffi.Sym.GtkGlAreaSetAutoRender, gtkLib, "gtk_gl_area_set_auto_render")
		bindSym(&ffi.Sym.GtkGlAreaGetContext, gtkLib, "gtk_gl_area_get_context")
		gpuGLOK = true
	})
	return gpuGLOK
}

// loadGPUFuncs binds the OpenGL 3.3 Core / ES 3.0 functions GPU devices draw with, once, from any goroutine, without GTK: a headless GPU device needs them alone.
var (
	loadGPUFuncsOnce sync.Once
	loadGPUFuncsVal  bool
)

func loadGPUFuncs() bool {
	loadGPUFuncsOnce.Do(func() {
		loadGPUFuncsVal = func() bool {
			if !loadGLFuncs() {
				return false
			}
			epoxy, err := purego.Dlopen("libepoxy.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
			if err != nil {
				logging.Errorf("nsgo: gpu: %v", err)
				return false
			}
			ok := true
			fn := func(out *uintptr, name string) {
				addr, err := purego.Dlsym(epoxy, "epoxy_"+name)
				if err != nil {
					ok = false
					return
				}
				ptr := *(*uintptr)(cPointer(addr))
				if ptr == 0 {
					ok = false
					return
				}
				*out = ptr
			}
			opt := func(out *uintptr, name string) {
				addr, err := purego.Dlsym(epoxy, "epoxy_"+name)
				if err != nil {
					return
				}
				ptr := *(*uintptr)(cPointer(addr))
				if ptr == 0 {
					return
				}
				*out = ptr
			}

			fn(&ffi.Sym.GLBindBufferRange, "glBindBufferRange")
			fn(&ffi.Sym.GLCopyBufferSubData, "glCopyBufferSubData")
			fn(&ffi.Sym.GLEnableVertexAttribArray, "glEnableVertexAttribArray")
			fn(&ffi.Sym.GLDisableVertexAttribArray, "glDisableVertexAttribArray")
			fn(&ffi.Sym.GLVertexAttribPointer, "glVertexAttribPointer")
			fn(&ffi.Sym.GLVertexAttribIPointer, "glVertexAttribIPointer")
			fn(&ffi.Sym.GLVertexAttribDivisor, "glVertexAttribDivisor")
			fn(&ffi.Sym.GLPixelStorei, "glPixelStorei")
			fn(&ffi.Sym.GLTexSubImage2D, "glTexSubImage2D")
			fn(&ffi.Sym.GLTexImage3D, "glTexImage3D")
			fn(&ffi.Sym.GLTexSubImage3D, "glTexSubImage3D")
			fn(&ffi.Sym.GLTexSubImage3D, "glTexSubImage3D")
			opt(&ffi.Sym.GLCompressedTexImage2D, "glCompressedTexImage2D")
			opt(&ffi.Sym.GLCompressedTexSubImage2D, "glCompressedTexSubImage2D")
			opt(&ffi.Sym.GLCompressedTexImage3D, "glCompressedTexImage3D")
			opt(&ffi.Sym.GLCompressedTexSubImage3D, "glCompressedTexSubImage3D")
			opt(&ffi.Sym.GLGetStringi, "glGetStringi")
			fn(&ffi.Sym.GLGenSamplers, "glGenSamplers")
			fn(&ffi.Sym.GLDeleteSamplers, "glDeleteSamplers")
			fn(&ffi.Sym.GLBindSampler, "glBindSampler")
			fn(&ffi.Sym.GLSamplerParameteri, "glSamplerParameteri")
			fn(&ffi.Sym.GLSamplerParameterf, "glSamplerParameterf")
			fn(&ffi.Sym.GLGenFramebuffers, "glGenFramebuffers")
			fn(&ffi.Sym.GLDeleteFramebuffers, "glDeleteFramebuffers")
			fn(&ffi.Sym.GLBindFramebuffer, "glBindFramebuffer")
			fn(&ffi.Sym.GLFramebufferTexture2D, "glFramebufferTexture2D")
			fn(&ffi.Sym.GLFramebufferTextureLayer, "glFramebufferTextureLayer")
			opt(&ffi.Sym.GLGenRenderbuffers, "glGenRenderbuffers")
			opt(&ffi.Sym.GLDeleteRenderbuffers, "glDeleteRenderbuffers")
			opt(&ffi.Sym.GLBindRenderbuffer, "glBindRenderbuffer")
			opt(&ffi.Sym.GLRenderbufferStorageMultisample, "glRenderbufferStorageMultisample")
			opt(&ffi.Sym.GLFramebufferRenderbuffer, "glFramebufferRenderbuffer")
			fn(&ffi.Sym.GLDrawBuffers, "glDrawBuffers")
			fn(&ffi.Sym.GLCheckFramebufferStatus, "glCheckFramebufferStatus")
			fn(&ffi.Sym.GLBlitFramebuffer, "glBlitFramebuffer")
			fn(&ffi.Sym.GLReadBuffer, "glReadBuffer")
			fn(&ffi.Sym.GLReadPixels, "glReadPixels")
			fn(&ffi.Sym.GLEnable, "glEnable")
			fn(&ffi.Sym.GLDisable, "glDisable")
			fn(&ffi.Sym.GLScissor, "glScissor")
			fn(&ffi.Sym.GLCullFace, "glCullFace")
			fn(&ffi.Sym.GLFrontFace, "glFrontFace")
			fn(&ffi.Sym.GLDepthMask, "glDepthMask")
			fn(&ffi.Sym.GLDepthFunc, "glDepthFunc")
			fn(&ffi.Sym.GLPolygonOffset, "glPolygonOffset")
			fn(&ffi.Sym.GLColorMask, "glColorMask")
			fn(&ffi.Sym.GLBlendFuncSeparate, "glBlendFuncSeparate")
			fn(&ffi.Sym.GLBlendEquationSeparate, "glBlendEquationSeparate")
			fn(&ffi.Sym.GLBlendColor, "glBlendColor")
			fn(&ffi.Sym.GLClearStencil, "glClearStencil")
			fn(&ffi.Sym.GLDrawArraysInstanced, "glDrawArraysInstanced")
			fn(&ffi.Sym.GLDrawElements, "glDrawElements")
			fn(&ffi.Sym.GLDrawElementsInstanced, "glDrawElementsInstanced")
			fn(&ffi.Sym.GLGetIntegerv, "glGetIntegerv")
			fn(&ffi.Sym.GLGetString, "glGetString")
			fn(&ffi.Sym.GLGetError, "glGetError")

			// API-specific depth range / base-vertex entry points.
			opt(&ffi.Sym.GLClearDepth, "glClearDepth")
			opt(&ffi.Sym.GLClearDepthf, "glClearDepthf")
			opt(&ffi.Sym.GLDepthRange, "glDepthRange")
			opt(&ffi.Sym.GLDepthRangef, "glDepthRangef")
			opt(&ffi.Sym.GLDrawElementsBaseVertex, "glDrawElementsBaseVertex")
			opt(&ffi.Sym.GLDrawElementsInstancedBaseVertex, "glDrawElementsInstancedBaseVertex")
			opt(&ffi.Sym.GLDrawArraysIndirect, "glDrawArraysIndirect")
			opt(&ffi.Sym.GLDrawElementsIndirect, "glDrawElementsIndirect")
			opt(&ffi.Sym.GLGenQueries, "glGenQueries")
			opt(&ffi.Sym.GLDeleteQueries, "glDeleteQueries")
			opt(&ffi.Sym.GLBeginQuery, "glBeginQuery")
			opt(&ffi.Sym.GLEndQuery, "glEndQuery")
			opt(&ffi.Sym.GLGetQueryiv, "glGetQueryiv")
			opt(&ffi.Sym.GLGetQueryObjectuiv, "glGetQueryObjectuiv")
			opt(&ffi.Sym.GLGetQueryObjectui64v, "glGetQueryObjectui64v")
			opt(&ffi.Sym.GLGetQueryObjectui64vEXT, "glGetQueryObjectui64vEXT")
			opt(&ffi.Sym.GLProgramParameteri, "glProgramParameteri")
			opt(&ffi.Sym.GLGetProgramBinary, "glGetProgramBinary")
			opt(&ffi.Sym.GLProgramBinary, "glProgramBinary")
			opt(&ffi.Sym.GLDispatchCompute, "glDispatchCompute")
			opt(&ffi.Sym.GLDispatchComputeIndirect, "glDispatchComputeIndirect")
			opt(&ffi.Sym.GLMemoryBarrier, "glMemoryBarrier")
			opt(&ffi.Sym.GLBindImageTexture, "glBindImageTexture")
			opt(&ffi.Sym.GLTexStorage2D, "glTexStorage2D")
			opt(&ffi.Sym.GLMapBufferRange, "glMapBufferRange")
			opt(&ffi.Sym.GLUnmapBuffer, "glUnmapBuffer")
			opt(&ffi.Sym.GlGetIntegeriV, "glGetIntegeri_v")
			opt(&ffi.Sym.GLGetInteger64v, "glGetInteger64v")
			opt(&ffi.Sym.GLGetGraphicsResetStatus, "glGetGraphicsResetStatus")
			opt(&ffi.Sym.GLGetGraphicsResetStatusARB, "glGetGraphicsResetStatusARB")
			opt(&ffi.Sym.GLGetGraphicsResetStatusEXT, "glGetGraphicsResetStatusEXT")
			opt(&ffi.Sym.GLGetGraphicsResetStatusKHR, "glGetGraphicsResetStatusKHR")

			if !ok {
				logging.Errorf("nsgo: gpu: libepoxy lacks required OpenGL 3.3 / ES 3.0 functions")
				return false
			}
			return true
		}()
	})
	return loadGPUFuncsVal
}

func slicePtr(b []byte) unsafe.Pointer {
	if len(b) == 0 {
		return nil
	}
	return unsafe.Pointer(&b[0])
}

func boolU8(b bool) uint8 {
	if b {
		return 1
	}
	return 0
}

// epoxyGL adapts libepoxy's c0-bound OpenGL functions to glAPI.
type epoxyGL struct {
	es bool
}

func (e epoxyGL) CreateShader(kind uint32) uint32 { return ffi.GLCreateShader(kind) }
func (e epoxyGL) ShaderSource(shader uint32, src string) {
	cs := cstr(src)
	ffi.GLShaderSource(shader, 1, &cs, nil)
	runtime.KeepAlive(cs)
}
func (e epoxyGL) CompileShader(shader uint32) { ffi.GLCompileShader(shader) }
func (e epoxyGL) GetShaderiv(shader, pname uint32) int32 {
	var v int32
	ffi.GLGetShaderiv(shader, pname, &v)
	return v
}
func (e epoxyGL) GetShaderInfoLog(shader uint32) string {
	buf := make([]byte, 4096)
	var n int32
	ffi.GLGetShaderInfoLog(shader, int32(len(buf)), &n, &buf[0])
	return string(buf[:max(n, 0)])
}
func (e epoxyGL) DeleteShader(shader uint32)       { ffi.GLDeleteShader(shader) }
func (e epoxyGL) CreateProgram() uint32            { return ffi.GLCreateProgram() }
func (e epoxyGL) AttachShader(prog, shader uint32) { ffi.GLAttachShader(prog, shader) }
func (e epoxyGL) LinkProgram(prog uint32)          { ffi.GLLinkProgram(prog) }
func (e epoxyGL) GetProgramiv(prog, pname uint32) int32 {
	var v int32
	ffi.GLGetProgramiv(prog, pname, &v)
	return v
}
func (e epoxyGL) GetProgramInfoLog(prog uint32) string {
	buf := make([]byte, 4096)
	var n int32
	ffi.GLGetProgramInfoLog(prog, int32(len(buf)), &n, &buf[0])
	return string(buf[:max(n, 0)])
}
func (e epoxyGL) DeleteProgram(prog uint32) { ffi.GLDeleteProgram(prog) }
func (e epoxyGL) UseProgram(prog uint32)    { ffi.GLUseProgram(prog) }
func (e epoxyGL) GetUniformLocation(prog uint32, name string) int32 {
	cs := cstr(name)
	loc := ffi.GLGetUniformLocation(prog, cs)
	runtime.KeepAlive(cs)
	return loc
}
func (e epoxyGL) Uniform1i(loc, v int32) { ffi.GLUniform1i(loc, v) }
func (e epoxyGL) GetUniformBlockIndex(prog uint32, name string) uint32 {
	cs := cstr(name)
	idx := ffi.GLGetUniformBlockIndex(prog, cs)
	runtime.KeepAlive(cs)
	return idx
}
func (e epoxyGL) UniformBlockBinding(prog, index, binding uint32) {
	ffi.GLUniformBlockBinding(prog, index, binding)
}

func (e epoxyGL) GenBuffer() uint32 {
	var id uint32
	ffi.GLGenBuffers(1, &id)
	return id
}
func (e epoxyGL) DeleteBuffer(id uint32)       { ffi.GLDeleteBuffers(1, &id) }
func (e epoxyGL) BindBuffer(target, id uint32) { ffi.GLBindBuffer(target, id) }
func (e epoxyGL) BufferData(target uint32, size int, data []byte, usage uint32) {
	ffi.GLBufferData(target, size, slicePtr(data), usage)
	runtime.KeepAlive(data)
}
func (e epoxyGL) BufferSubData(target uint32, offset int, data []byte) {
	if len(data) == 0 {
		return
	}
	ffi.GLBufferSubData(target, offset, len(data), slicePtr(data))
	runtime.KeepAlive(data)
}
func (e epoxyGL) BindBufferBase(target, index, id uint32) { ffi.GLBindBufferBase(target, index, id) }
func (e epoxyGL) BindBufferRange(target, index, id uint32, offset, size int) {
	ffi.GLBindBufferRange(target, index, id, offset, size)
}
func (e epoxyGL) CopyBufferSubData(readTarget, writeTarget uint32, readOffset, writeOffset, size int) {
	ffi.GLCopyBufferSubData(readTarget, writeTarget, readOffset, writeOffset, size)
}

func (e epoxyGL) GenVertexArray() uint32 {
	var id uint32
	ffi.GLGenVertexArrays(1, &id)
	return id
}
func (e epoxyGL) DeleteVertexArray(id uint32)       { ffi.GLDeleteVertexArrays(1, &id) }
func (e epoxyGL) BindVertexArray(id uint32)         { ffi.GLBindVertexArray(id) }
func (e epoxyGL) EnableVertexAttribArray(i uint32)  { ffi.GLEnableVertexAttribArray(i) }
func (e epoxyGL) DisableVertexAttribArray(i uint32) { ffi.GLDisableVertexAttribArray(i) }
func (e epoxyGL) VertexAttribPointer(index uint32, size int32, typ uint32, normalized bool, stride int32, offset uintptr) {
	ffi.GLVertexAttribPointer(index, size, typ, boolU8(normalized), stride, offset)
}
func (e epoxyGL) VertexAttribIPointer(index uint32, size int32, typ uint32, stride int32, offset uintptr) {
	ffi.GLVertexAttribIPointer(index, size, typ, stride, offset)
}
func (e epoxyGL) VertexAttribDivisor(index, divisor uint32) {
	ffi.GLVertexAttribDivisor(index, divisor)
}

func (e epoxyGL) GenTexture() uint32 {
	var id uint32
	ffi.GLGenTextures(1, &id)
	return id
}
func (e epoxyGL) DeleteTexture(id uint32)           { ffi.GLDeleteTextures(1, &id) }
func (e epoxyGL) ActiveTexture(unit uint32)         { ffi.GLActiveTexture(unit) }
func (e epoxyGL) BindTexture(target, id uint32)     { ffi.GLBindTexture(target, id) }
func (e epoxyGL) PixelStorei(pname uint32, p int32) { ffi.GLPixelStorei(pname, p) }
func (e epoxyGL) TexImage2D(target uint32, level, internalFormat, width, height, border int32, format, typ uint32, data []byte) {
	ffi.GLTexImage2D(target, level, internalFormat, width, height, border, format, typ, slicePtr(data))
	runtime.KeepAlive(data)
}
func (e epoxyGL) TexSubImage2D(target uint32, level, x, y, width, height int32, format, typ uint32, data []byte) {
	ffi.GLTexSubImage2D(target, level, x, y, width, height, format, typ, slicePtr(data))
	runtime.KeepAlive(data)
}
func (e epoxyGL) TexSubImage2DOffset(target uint32, level, x, y, width, height int32, format, typ uint32, offset uintptr) {
	ffi.GLTexSubImage2DOffset(target, level, x, y, width, height, format, typ, offset)
}
func (e epoxyGL) TexImage3D(target uint32, level, internalFormat, width, height, depth, border int32, format, typ uint32, data []byte) {
	ffi.GLTexImage3D(target, level, internalFormat, width, height, depth, border, format, typ, slicePtr(data))
	runtime.KeepAlive(data)
}
func (e epoxyGL) TexSubImage3D(target uint32, level, x, y, z, width, height, depth int32, format, typ uint32, data []byte) {
	ffi.GLTexSubImage3D(target, level, x, y, z, width, height, depth, format, typ, slicePtr(data))
	runtime.KeepAlive(data)
}
func (e epoxyGL) TexSubImage3DOffset(target uint32, level, x, y, z, width, height, depth int32, format, typ uint32, offset uintptr) {
	ffi.GLTexSubImage3DOffset(target, level, x, y, z, width, height, depth, format, typ, offset)
}
func (e epoxyGL) CompressedTexImage2D(target uint32, level int32, internalFormat uint32, width, height, border, imageSize int32, data []byte) {
	if ffi.Sym.GLCompressedTexImage2D != 0 {
		ffi.GLCompressedTexImage2D(target, level, internalFormat, width, height, border, imageSize, slicePtr(data))
		runtime.KeepAlive(data)
	}
}
func (e epoxyGL) CompressedTexSubImage2D(target uint32, level, x, y, width, height int32, format uint32, imageSize int32, data []byte) {
	if ffi.Sym.GLCompressedTexSubImage2D != 0 {
		ffi.GLCompressedTexSubImage2D(target, level, x, y, width, height, format, imageSize, slicePtr(data))
		runtime.KeepAlive(data)
	}
}
func (e epoxyGL) CompressedTexImage3D(target uint32, level int32, internalFormat uint32, width, height, depth, border, imageSize int32, data []byte) {
	if ffi.Sym.GLCompressedTexImage3D != 0 {
		ffi.GLCompressedTexImage3D(target, level, internalFormat, width, height, depth, border, imageSize, slicePtr(data))
		runtime.KeepAlive(data)
	}
}
func (e epoxyGL) CompressedTexSubImage3D(target uint32, level, x, y, z, width, height, depth int32, format uint32, imageSize int32, data []byte) {
	if ffi.Sym.GLCompressedTexSubImage3D != 0 {
		ffi.GLCompressedTexSubImage3D(target, level, x, y, z, width, height, depth, format, imageSize, slicePtr(data))
		runtime.KeepAlive(data)
	}
}

// probeGLCompressionFeatures queries the active OpenGL / GLES context for BC, ETC2 and ASTC texture compression support.
func probeGLCompressionFeatures(api epoxyGL, es bool) (bc, etc2, astc bool, formats []driver.GPUTextureFormat) {
	if ffi.Sym.GLCompressedTexImage2D == 0 || ffi.Sym.GLCompressedTexSubImage2D == 0 {
		return false, false, false, nil
	}
	exts := map[string]bool{}
	if ffi.Sym.GLGetStringi != 0 {
		n := api.GetIntegerv(glgpu.GLNumExtensions)
		for i := range n {
			if p := ffi.GLGetStringi(glgpu.GLExtensions, uint32(i)); p != 0 {
				exts[goString(p)] = true
			}
		}
	}
	major := api.GetIntegerv(glgpu.GLMajorVersion)
	minor := api.GetIntegerv(glgpu.GLMinorVersion)
	return glgpu.ProbeCompressionFeatures(exts, major, minor, es)
}
func (e epoxyGL) TexParameteri(target, pname uint32, param int32) {
	ffi.GLTexParameteri(target, pname, param)
}

func (e epoxyGL) GenSampler() uint32 {
	var id uint32
	ffi.GLGenSamplers(1, &id)
	return id
}
func (e epoxyGL) DeleteSampler(id uint32)                    { ffi.GLDeleteSamplers(1, &id) }
func (e epoxyGL) BindSampler(unit, sampler uint32)           { ffi.GLBindSampler(unit, sampler) }
func (e epoxyGL) SamplerParameteri(s, pname uint32, p int32) { ffi.GLSamplerParameteri(s, pname, p) }
func (e epoxyGL) SamplerParameterf(s, pname uint32, p float32) {
	ffi.GLSamplerParameterf(s, pname, p)
}

func (e epoxyGL) GenFramebuffer() uint32 {
	var id uint32
	ffi.GLGenFramebuffers(1, &id)
	return id
}
func (e epoxyGL) DeleteFramebuffer(id uint32)       { ffi.GLDeleteFramebuffers(1, &id) }
func (e epoxyGL) BindFramebuffer(target, id uint32) { ffi.GLBindFramebuffer(target, id) }
func (e epoxyGL) FramebufferTexture2D(target, attachment, texTarget, texture uint32, level int32) {
	ffi.GLFramebufferTexture2D(target, attachment, texTarget, texture, level)
}
func hasGLRenderbufferFuncs() bool {
	return ffi.Sym.GLGenRenderbuffers != 0 && ffi.Sym.GLDeleteRenderbuffers != 0 &&
		ffi.Sym.GLBindRenderbuffer != 0 && ffi.Sym.GLRenderbufferStorageMultisample != 0 &&
		ffi.Sym.GLFramebufferRenderbuffer != 0 && ffi.Sym.GLBlitFramebuffer != 0
}

func (e epoxyGL) FramebufferTextureLayer(target, attachment, texture uint32, level, layer int32) {
	ffi.GLFramebufferTextureLayer(target, attachment, texture, level, layer)
}
func (e epoxyGL) GenRenderbuffer() uint32 {
	if ffi.Sym.GLGenRenderbuffers == 0 {
		return 0
	}
	var id uint32
	ffi.GLGenRenderbuffers(1, &id)
	return id
}
func (e epoxyGL) DeleteRenderbuffer(id uint32) {
	if ffi.Sym.GLDeleteRenderbuffers != 0 {
		ffi.GLDeleteRenderbuffers(1, &id)
	}
}
func (e epoxyGL) BindRenderbuffer(target, id uint32) {
	if ffi.Sym.GLBindRenderbuffer != 0 {
		ffi.GLBindRenderbuffer(target, id)
	}
}
func (e epoxyGL) RenderbufferStorageMultisample(target uint32, samples int32, internalFormat uint32, width, height int32) {
	if ffi.Sym.GLRenderbufferStorageMultisample != 0 {
		ffi.GLRenderbufferStorageMultisample(target, samples, internalFormat, width, height)
	}
}
func (e epoxyGL) FramebufferRenderbuffer(target, attachment, renderbufferTarget, renderbuffer uint32) {
	if ffi.Sym.GLFramebufferRenderbuffer != 0 {
		ffi.GLFramebufferRenderbuffer(target, attachment, renderbufferTarget, renderbuffer)
	}
}
func (e epoxyGL) DrawBuffers(bufs []uint32) {
	if len(bufs) == 0 {
		return
	}
	ffi.GLDrawBuffers(int32(len(bufs)), &bufs[0])
	runtime.KeepAlive(bufs)
}
func (e epoxyGL) CheckFramebufferStatus(target uint32) uint32 {
	return ffi.GLCheckFramebufferStatus(target)
}
func (e epoxyGL) BlitFramebuffer(srcX0, srcY0, srcX1, srcY1, dstX0, dstY0, dstX1, dstY1 int32, mask, filter uint32) {
	ffi.GLBlitFramebuffer(srcX0, srcY0, srcX1, srcY1, dstX0, dstY0, dstX1, dstY1, mask, filter)
}
func (e epoxyGL) ReadBuffer(src uint32) { ffi.GLReadBuffer(src) }
func (e epoxyGL) ReadPixels(x, y, width, height int32, format, typ uint32, dst []byte) {
	if len(dst) == 0 {
		return
	}
	ffi.GLReadPixels(x, y, width, height, format, typ, slicePtr(dst))
	runtime.KeepAlive(dst)
}

func (e epoxyGL) Viewport(x, y, width, height int32) { ffi.GLViewport(x, y, width, height) }
func (e epoxyGL) DepthRangef(near, far float32) {
	if e.es && ffi.Sym.GLDepthRangef != 0 {
		ffi.GLDepthRangef(near, far)
	} else if ffi.Sym.GLDepthRange != 0 {
		ffi.GLDepthRange(float64(near), float64(far))
	} else if ffi.Sym.GLDepthRangef != 0 {
		ffi.GLDepthRangef(near, far)
	}
}
func (e epoxyGL) Enable(cap uint32)                   { ffi.GLEnable(cap) }
func (e epoxyGL) Disable(cap uint32)                  { ffi.GLDisable(cap) }
func (e epoxyGL) Scissor(x, y, width, height int32)   { ffi.GLScissor(x, y, width, height) }
func (e epoxyGL) CullFace(mode uint32)                { ffi.GLCullFace(mode) }
func (e epoxyGL) FrontFace(mode uint32)               { ffi.GLFrontFace(mode) }
func (e epoxyGL) DepthMask(flag bool)                 { ffi.GLDepthMask(boolU8(flag)) }
func (e epoxyGL) DepthFunc(fn uint32)                 { ffi.GLDepthFunc(fn) }
func (e epoxyGL) PolygonOffset(factor, units float32) { ffi.GLPolygonOffset(factor, units) }
func (e epoxyGL) ColorMask(r, g, b, a bool) {
	ffi.GLColorMask(boolU8(r), boolU8(g), boolU8(b), boolU8(a))
}
func (e epoxyGL) BlendFuncSeparate(srcRGB, dstRGB, srcAlpha, dstAlpha uint32) {
	ffi.GLBlendFuncSeparate(srcRGB, dstRGB, srcAlpha, dstAlpha)
}
func (e epoxyGL) BlendEquationSeparate(modeRGB, modeAlpha uint32) {
	ffi.GLBlendEquationSeparate(modeRGB, modeAlpha)
}
func (e epoxyGL) BlendColor(r, g, b, a float32) { ffi.GLBlendColor(r, g, b, a) }
func (e epoxyGL) ClearColor(r, g, b, a float32) { ffi.GLClearColor(r, g, b, a) }
func (e epoxyGL) ClearDepthf(d float32) {
	if e.es && ffi.Sym.GLClearDepthf != 0 {
		ffi.GLClearDepthf(d)
	} else if ffi.Sym.GLClearDepth != 0 {
		ffi.GLClearDepth(float64(d))
	} else if ffi.Sym.GLClearDepthf != 0 {
		ffi.GLClearDepthf(d)
	}
}
func (e epoxyGL) ClearStencil(s int32) { ffi.GLClearStencil(s) }
func (e epoxyGL) Clear(mask uint32)    { ffi.GLClear(mask) }

func (e epoxyGL) DrawArrays(mode uint32, first, count int32) { ffi.GLDrawArrays(mode, first, count) }
func (e epoxyGL) DrawArraysInstanced(mode uint32, first, count, instanceCount int32) {
	ffi.GLDrawArraysInstanced(mode, first, count, instanceCount)
}
func (e epoxyGL) DrawElements(mode uint32, count int32, typ uint32, offset uintptr) {
	ffi.GLDrawElements(mode, count, typ, offset)
}
func (e epoxyGL) DrawElementsInstanced(mode uint32, count int32, typ uint32, offset uintptr, instanceCount int32) {
	ffi.GLDrawElementsInstanced(mode, count, typ, offset, instanceCount)
}
func (e epoxyGL) DrawElementsBaseVertex(mode uint32, count int32, typ uint32, offset uintptr, baseVertex int32) {
	if !e.es && ffi.Sym.GLDrawElementsBaseVertex != 0 {
		ffi.GLDrawElementsBaseVertex(mode, count, typ, offset, baseVertex)
		return
	}
	ffi.GLDrawElements(mode, count, typ, offset)
}
func (e epoxyGL) DrawElementsInstancedBaseVertex(mode uint32, count int32, typ uint32, offset uintptr, instanceCount, baseVertex int32) {
	if !e.es && ffi.Sym.GLDrawElementsInstancedBaseVertex != 0 {
		ffi.GLDrawElementsInstancedBaseVertex(mode, count, typ, offset, instanceCount, baseVertex)
		return
	}
	ffi.GLDrawElementsInstanced(mode, count, typ, offset, instanceCount)
}
func (e epoxyGL) DrawArraysIndirect(mode uint32, offset uintptr) {
	if ffi.Sym.GLDrawArraysIndirect != 0 {
		ffi.GLDrawArraysIndirect(mode, offset)
	}
}
func (e epoxyGL) DrawElementsIndirect(mode uint32, typ uint32, offset uintptr) {
	if ffi.Sym.GLDrawElementsIndirect != 0 {
		ffi.GLDrawElementsIndirect(mode, typ, offset)
	}
}

func (e epoxyGL) GetIntegerv(pname uint32) int32 {
	var v int32
	ffi.GLGetIntegerv(pname, &v)
	return v
}
func (e epoxyGL) GetError() uint32 { return ffi.GLGetError() }

func (e epoxyGL) hasExtension(name string) bool {
	if ffi.Sym.GLGetStringi == 0 {
		return false
	}
	n := int(e.GetIntegerv(glgpu.GLNumExtensions))
	for i := range n {
		if goString(ffi.GLGetStringi(glgpu.GLExtensions, uint32(i))) == name {
			return true
		}
	}
	return false
}

func (e epoxyGL) SupportsTimerQueries() (supported, hasDisjoint bool) {
	if ffi.Sym.GLGenQueries == 0 || ffi.Sym.GLDeleteQueries == 0 || ffi.Sym.GLBeginQuery == 0 || ffi.Sym.GLEndQuery == 0 || ffi.Sym.GLGetQueryiv == 0 || ffi.Sym.GLGetQueryObjectuiv == 0 {
		return false, false
	}
	if e.es {
		if !e.hasExtension("GL_EXT_disjoint_timer_query") || (ffi.Sym.GLGetQueryObjectui64vEXT == 0 && ffi.Sym.GLGetQueryObjectui64v == 0) {
			return false, false
		}
		hasDisjoint = true
	} else {
		major := e.GetIntegerv(glgpu.GLMajorVersion)
		minor := e.GetIntegerv(glgpu.GLMinorVersion)
		if major < 3 || (major == 3 && minor < 3) || ffi.Sym.GLGetQueryObjectui64v == 0 {
			return false, false
		}
		hasDisjoint = e.hasExtension("GL_EXT_disjoint_timer_query")
	}
	var bits int32
	ffi.GLGetQueryiv(glgpu.GLTimeElapsed, glgpu.GLQueryCounterBits, &bits)
	return bits > 0, hasDisjoint
}

func (e epoxyGL) GenQuery() uint32 {
	var id uint32
	ffi.GLGenQueries(1, &id)
	return id
}

func (e epoxyGL) DeleteQuery(id uint32)        { ffi.GLDeleteQueries(1, &id) }
func (e epoxyGL) BeginQuery(target, id uint32) { ffi.GLBeginQuery(target, id) }
func (e epoxyGL) EndQuery(target uint32)       { ffi.GLEndQuery(target) }

func (e epoxyGL) QueryResultAvailable(id uint32) bool {
	var avail uint32
	ffi.GLGetQueryObjectuiv(id, glgpu.GLQueryResultAvailable, &avail)
	return avail != 0
}

func (e epoxyGL) QueryResultUI64(id uint32) uint64 {
	var ns uint64
	if e.es && ffi.Sym.GLGetQueryObjectui64vEXT != 0 {
		ffi.GLGetQueryObjectui64vEXT(id, glgpu.GLQueryResult, &ns)
	} else {
		ffi.GLGetQueryObjectui64v(id, glgpu.GLQueryResult, &ns)
	}
	return ns
}

func (e epoxyGL) SupportsProgramBinary() bool {
	if ffi.Sym.GLGetProgramBinary == 0 || ffi.Sym.GLProgramBinary == 0 {
		return false
	}
	if !e.es {
		major := e.GetIntegerv(glgpu.GLMajorVersion)
		minor := e.GetIntegerv(glgpu.GLMinorVersion)
		if (major < 4 || (major == 4 && minor < 1)) && !e.hasExtension("GL_ARB_get_program_binary") {
			return false
		}
	}
	return e.GetIntegerv(glgpu.GLNumProgramBinaryFormats) > 0
}

func (e epoxyGL) ProgramBinaryHint(prog uint32) {
	if ffi.Sym.GLProgramParameteri != 0 {
		ffi.GLProgramParameteri(prog, glgpu.GLProgramBinaryRetrievableHint, glgpu.GLTrue)
	}
}

func (e epoxyGL) ProgramBinary(prog uint32, binaryFormat uint32, data []byte) {
	if ffi.Sym.GLProgramBinary == 0 || len(data) == 0 {
		return
	}
	ffi.GLProgramBinary(prog, binaryFormat, unsafe.Pointer(&data[0]), int32(len(data)))
}

func (e epoxyGL) GetProgramBinary(prog uint32) (uint32, []byte, bool) {
	if ffi.Sym.GLGetProgramBinary == 0 {
		return 0, nil, false
	}
	n := e.GetProgramiv(prog, glgpu.GLProgramBinaryLength)
	if n <= 0 {
		return 0, nil, false
	}
	buf := make([]byte, n)
	var written int32
	var binFmt uint32
	ffi.GLGetProgramBinary(prog, n, &written, &binFmt, unsafe.Pointer(&buf[0]))
	if written <= 0 || int(written) > len(buf) {
		return 0, nil, false
	}
	return binFmt, buf[:written], true
}

func (e epoxyGL) SupportsCompute() bool {
	if ffi.Sym.GLDispatchCompute == 0 || ffi.Sym.GLDispatchComputeIndirect == 0 || ffi.Sym.GLMemoryBarrier == 0 ||
		ffi.Sym.GLBindImageTexture == 0 || ffi.Sym.GLTexStorage2D == 0 || ffi.Sym.GLMapBufferRange == 0 ||
		ffi.Sym.GLUnmapBuffer == 0 || ffi.Sym.GlGetIntegeriV == 0 || ffi.Sym.GLGetInteger64v == 0 {
		return false
	}
	major := e.GetIntegerv(glgpu.GLMajorVersion)
	minor := e.GetIntegerv(glgpu.GLMinorVersion)
	if e.es {
		if major < 3 || (major == 3 && minor < 1) {
			return false
		}
	} else {
		if major < 4 || (major == 4 && minor < 3) {
			return false
		}
	}
	return e.GetIntegerv(glgpu.GLMaxComputeShaderStorageBlocks) > 0
}

func (e epoxyGL) DispatchCompute(x, y, z uint32) { ffi.GLDispatchCompute(x, y, z) }
func (e epoxyGL) DispatchComputeIndirect(offset uintptr) {
	ffi.GLDispatchComputeIndirect(offset)
}
func (e epoxyGL) MemoryBarrier(barriers uint32) { ffi.GLMemoryBarrier(barriers) }
func (e epoxyGL) BindImageTexture(unit, texture uint32, level int32, layered bool, layer int32, access, format uint32) {
	ffi.GLBindImageTexture(unit, texture, level, boolU8(layered), layer, access, format)
}
func (e epoxyGL) TexStorage2D(target uint32, levels int32, internalFormat uint32, width, height int32) {
	ffi.GLTexStorage2D(target, levels, internalFormat, width, height)
}
func (e epoxyGL) MapBufferRangeRead(target uint32, offset, length int) ([]byte, bool) {
	if ffi.Sym.GLMapBufferRange == 0 || ffi.Sym.GLUnmapBuffer == 0 || length <= 0 {
		return nil, false
	}
	ptr := ffi.GLMapBufferRange(target, offset, length, glgpu.GLMapReadBit)
	if ptr == 0 {
		return nil, false
	}
	out := make([]byte, length)
	copy(out, unsafe.Slice((*byte)(cPointer(ptr)), length))
	ffi.GLUnmapBuffer(target)
	return out, true
}
func (e epoxyGL) GetIntegeri_v(target, index uint32) int32 {
	var v int32
	ffi.GlGetIntegeriV(target, index, &v)
	return v
}
func (e epoxyGL) GetInteger64v(pname uint32) int64 {
	var v int64
	ffi.GLGetInteger64v(pname, &v)
	return v
}

// setGPU configures v's GtkGLArea for 3D rendering, creating it on first mount.
func (w *window) setGPU(v *view, cfg driver.GPUViewConfig) {
	if v.gpu == nil {
		if !loadGPU() {
			w.dispatchGPUError(v.id, 0, driver.GPUErrorUnsupported, "OpenGL 3.3 / ES 3.0 unavailable via libepoxy")
			return
		}
		g := &glGPUView{
			area: ffi.GtkGlAreaNew(),
			cfg:  cfg,
		}
		v.gpu = g
		w.keyframeChanged(v)
		if ffi.Sym.GtkGlAreaSetAllowedApis != 0 {
			const both = 1 | 2 // GDK_GL_API_GL | GDK_GL_API_GLES
			ffi.GtkGlAreaSetAllowedApis(g.area, both)
		}
		ffi.GtkGlAreaSetHasDepthBuffer(g.area, boolInt(cfg.DepthFormat != driver.GPUFormatUndefined))
		ffi.GtkGlAreaSetHasStencilBuffer(g.area, boolInt(cfg.DepthFormat == driver.GPUFormatDepth24PlusStencil8))
		// Keep the last rendered framebuffer across HUD/window repaints; SubmitGPU calls gtk_gl_area_queue_render for each frame that presents to the swapchain.
		ffi.GtkGlAreaSetAutoRender(g.area, 0)
		// Connect signals before parenting g.area so a realize firing synchronously inside hostUnder on an already-realized view is never missed.
		w.connect(v, g.area, "realize", cbGPURealize)
		w.connect(v, g.area, "resize", cbGPUResize)
		w.connect(v, g.area, "render", cbGPURender)
		w.connect(v, g.area, "unrealize", cbGPUUnrealize)
		// Host underneath v's children so HUD overlays paint above the 3D surface and receive pointer events normally.
		w.hostUnder(v, &g.hosted, g.area, false)
		return
	}
	prevCfg := v.gpu.cfg
	v.gpu.cfg = cfg
	ffi.GtkGlAreaSetHasDepthBuffer(v.gpu.area, boolInt(cfg.DepthFormat != driver.GPUFormatUndefined))
	ffi.GtkGlAreaSetHasStencilBuffer(v.gpu.area, boolInt(cfg.DepthFormat == driver.GPUFormatDepth24PlusStencil8))
	if prevCfg.SampleCount != cfg.SampleCount || prevCfg.DepthFormat != cfg.DepthFormat || prevCfg.ColorFormat != cfg.ColorFormat {
		v.gpu.hasRendered = false
		ffi.GtkGlAreaQueueRender(v.gpu.area)
	}
}

type gpuSourceSlot struct {
	ctx    context.Context
	cancel context.CancelFunc
}

func (w *window) gpuSourceContext(id driver.NodeID) (context.Context, uint32, bool) {
	w.gpuMu.Lock()
	defer w.gpuMu.Unlock()
	if w.gpuClosed {
		return nil, 0, false
	}
	if w.gpuSources == nil {
		w.gpuSources = map[driver.NodeID]*gpuSourceSlot{}
	}
	slot := w.gpuSources[id]
	if slot == nil {
		ctx, cancel := context.WithCancel(context.Background())
		slot = &gpuSourceSlot{ctx: ctx, cancel: cancel}
		w.gpuSources[id] = slot
	}
	return slot.ctx, w.gpuMaxTex[id], true
}

// closeAllGPU marks GPU submission closed on w during window teardown, canceling pending texture decodes and releasing every queued GPUFrame fence.
func (w *window) closeAllGPU() {
	w.gpuMu.Lock()
	w.gpuClosed = true
	pending := w.gpuPending
	w.gpuPending = nil
	w.gpuPosted = false
	for id, slot := range w.gpuSources {
		slot.cancel()
		delete(w.gpuSources, id)
	}
	w.gpuMu.Unlock()
	for _, frames := range pending {
		completeGPUFrames(frames)
	}
}

// closeGPU destroys all OpenGL resources for v and unhosts its GtkGLArea.
func (w *window) closeGPU(v *view) {
	g := v.gpu
	if g == nil {
		return
	}
	w.gpuMu.Lock()
	if slot := w.gpuSources[v.id]; slot != nil {
		slot.cancel()
		delete(w.gpuSources, v.id)
	}
	delete(w.gpuMaxTex, v.id)
	pending := w.gpuPending[v.id]
	delete(w.gpuPending, v.id)
	w.gpuMu.Unlock()
	completeGPUFrames(pending)
	if g.ctx != nil && g.area != 0 {
		ffi.GtkGlAreaMakeCurrent(g.area)
		if ffi.GtkGlAreaGetError(g.area) == 0 {
			g.releaseHDRTarget()
			g.msaa.Release(g.ctx.GL())
			g.ctx.DestroyAll()
		}
		g.ctx = nil
	}
	if g.colorCleanup != nil {
		g.colorCleanup()
		g.colorCleanup = nil
	}
	completeGPUFrames(g.frames)
	g.frames = nil
	g.realized = false
	g.hasRendered = false
	w.unhost(v, &g.hosted)
	v.gpu = nil
	w.keyframeChanged(v)
}

// SubmitGPU implements engine.Platform: queues an off-commit GPUFrame from the engine goroutine and wakes the GTK main loop to schedule gtk_gl_area_queue_render without touching the UI view tree.
func (w *window) SubmitGPU(frame driver.GPUFrame) {
	frame, sources := imagedecode.SplitTextureSourceOps(frame)
	if len(sources) > 0 {
		if srcCtx, maxDim, ok := w.gpuSourceContext(frame.ViewID); ok {
			eng := w.engine
			for _, op := range sources {
				imagedecode.RunTextureSource(srcCtx, nil, frame.SurfaceID, frame.ViewID, frame.Generation, op, maxDim, func(ctx context.Context, src driver.ImageSource) ([]byte, error) {
					return imageload.Load(ctx, src, nil)
				}, w.SubmitGPU, func(ev *driver.GPUEvent) {
					if srcCtx.Err() == nil && eng != nil {
						eng.Dispatch(driver.Event{Kind: driver.EventGPU, ID: frame.ViewID, Data: ev})
					}
				})
			}
		}
	}
	if len(sources) > 0 && len(frame.Ops) == 0 && len(frame.Copies) == 0 && len(frame.Passes) == 0 && !frame.Present {
		completeGPUFrames([]driver.GPUFrame{frame})
		return
	}
	w.gpuMu.Lock()
	if w.gpuClosed {
		w.gpuMu.Unlock()
		completeGPUFrames([]driver.GPUFrame{frame})
		return
	}
	if w.gpuPending == nil {
		w.gpuPending = map[driver.NodeID][]driver.GPUFrame{}
	}
	w.gpuPending[frame.ViewID] = append(w.gpuPending[frame.ViewID], frame)
	wake := !w.gpuPosted
	w.gpuPosted = true
	w.gpuMu.Unlock()
	if wake {
		gIdleApply(cbGPUFlush, w.handle)
	}
}

func gpuFlushCallback(data uintptr) int32 {
	if w := windowOf(data); w != nil {
		if w.closing.Load() {
			w.closeAllGPU()
		} else {
			w.flushGPU()
		}
	}
	return 0
}

func (w *window) execGPUOffscreenFrames(v *view, g *glGPUView, frames []driver.GPUFrame) {
	ffi.GtkGlAreaMakeCurrent(g.area)
	if msg := glAreaErrorString(g.area); msg != "" {
		completeGPUFrames(frames)
		w.handleGPURenderError(v, g, msg)
		return
	}
	defer completeGPUFrames(frames)
	for _, fr := range frames {
		if fr.Generation != 0 && fr.Generation != g.generation {
			continue
		}
		readbacks, errs := g.ctx.ExecuteFrame(fr, 0, int32(g.width), int32(g.height))
		for _, e := range errs {
			w.dispatchGPUError(v.id, g.generation, e.Code, e.Message)
		}
		for _, rb := range readbacks {
			if w.engine != nil && !w.closing.Load() {
				w.engine.Dispatch(driver.Event{
					Kind: driver.EventGPU,
					ID:   v.id,
					Data: &driver.GPUEvent{
						Kind:       driver.GPUEventReadback,
						Generation: g.generation,
						ReadbackID: rb.ID,
						Pixels:     rb.Pixels,
						Message:    rb.ErrMsg,
					},
				})
			}
		}
	}
	for _, batch := range g.ctx.DrainTimings(false) {
		if w.engine != nil && !w.closing.Load() {
			w.engine.Dispatch(driver.Event{
				Kind: driver.EventGPU,
				ID:   v.id,
				Data: &driver.GPUEvent{
					Kind:        driver.GPUEventPassTimings,
					Generation:  g.generation,
					PassTimings: batch,
				},
			})
		}
	}
	w.checkGPUGraphicsReset(v, g)
}

func (w *window) flushGPU() {
	w.gpuMu.Lock()
	pending := w.gpuPending
	w.gpuPending = nil
	w.gpuPosted = false
	w.gpuMu.Unlock()
	for id, frames := range pending {
		v := w.view(id)
		if v == nil || v.deleted || v.gpu == nil || v.gpu.area == 0 {
			completeGPUFrames(frames)
			continue
		}
		g := v.gpu
		needsPresent := !g.realized || g.ctx == nil || len(g.frames) > 0 || slices.ContainsFunc(frames, glgpu.FrameNeedsSurfacePresent)
		if !needsPresent {
			w.execGPUOffscreenFrames(v, g, frames)
			continue
		}
		g.frames = append(g.frames, frames...)
		ffi.GtkGlAreaQueueRender(g.area)
	}
}

func glAreaErrorString(area uintptr) string {
	e := ffi.GtkGlAreaGetError(area)
	if e == 0 {
		return ""
	}
	return goString((*gError)(cPointer(e)).message)
}

// linuxDispatchGPUEvent sends a GPU event to w's engine; overridden in unit tests.
var linuxDispatchGPUEvent = func(w *window, id driver.NodeID, ev *driver.GPUEvent) {
	if w.engine != nil && !w.closing.Load() {
		w.engine.Dispatch(driver.Event{Kind: driver.EventGPU, ID: id, Data: ev})
	}
}

func (w *window) dispatchGPUError(id driver.NodeID, gen uint32, code driver.GPUErrorCode, msg string) {
	linuxDispatchGPUEvent(w, id, &driver.GPUEvent{
		Kind:       driver.GPUEventError,
		Generation: gen,
		ErrorCode:  code,
		Message:    msg,
	})
}

func gpuPhysicalSize(v *view, area uintptr) (int, int) {
	scale := float64(max(ffi.GtkWidgetGetScaleFactor(area), 1))
	pw := int(math.Round(float64(gtkWidgetGetWidth(area)) * scale))
	ph := int(math.Round(float64(gtkWidgetGetHeight(area)) * scale))
	if pw <= 0 || ph <= 0 {
		f := v.shownFrame().Size
		pw = int(math.Ceil(float64(f.Width) * scale))
		ph = int(math.Ceil(float64(f.Height) * scale))
	}
	return max(pw, 1), max(ph, 1)
}

func (w *window) initGPUContext(v *view, g *glGPUView, context uintptr) bool {
	if msg := glAreaErrorString(g.area); msg != "" {
		w.dispatchGPUError(v.id, g.generation, driver.GPUErrorUnsupported, msg)
		return false
	}
	if context == 0 {
		context = ffi.GtkGlAreaGetContext(g.area)
	}
	es := context != 0 && ffi.GdkGlContextGetUseEs(context) != 0
	api := epoxyGL{es: es}
	lim := glgpu.MergeLimits(
		api.GetIntegerv(glgpu.GLMaxTextureSize),
		api.GetIntegerv(glgpu.GLMaxUniformBlockSize),
		api.GetIntegerv(glgpu.GLUniformBufferOffsetAlign),
		api.GetIntegerv(glgpu.GLMaxVertexAttribs),
	)
	if max3D := api.GetIntegerv(glgpu.GLMax3DTextureSize); max3D > 0 {
		lim.MaxTextureDimension3D = uint32(max3D)
	}
	bc, etc2, astc, compFormats := probeGLCompressionFeatures(api, es)
	msaa4x := hasGLRenderbufferFuncs() && glgpu.SupportsMSAA4x(api)
	feat := driver.GPUFeatures{
		MSAA4x:                 msaa4x,
		Depth32Float:           true,
		Texture3D:              true,
		TextureCompressionBC:   bc,
		TextureCompressionETC2: etc2,
		TextureCompressionASTC: astc,
		CompressedFormats:      compFormats,
	}
	importer := newEGLImporter()
	feat.ImportDMABuf = importer != nil
	g.generation++
	g.ctx = glgpu.NewContext(api, es, g.generation, lim, feat)
	if ffi.Sym.GLGetString != 0 {
		if dc := glgpu.NewDefaultDiskProgramCache(goString(ffi.GLGetString(gpuGLVendor)), goString(ffi.GLGetString(gpuGLRenderer)), goString(ffi.GLGetString(glgpu.GLVersion))); dc != nil {
			g.ctx.SetDefaultBlobCache(dc)
		}
	}
	feat = g.ctx.Features()
	lim = g.ctx.Limits()
	if ffi.Sym.GLDrawArraysIndirect == 0 || ffi.Sym.GLDrawElementsIndirect == 0 {
		g.ctx.SetHasDrawIndirect(false)
	}
	if importer != nil {
		g.ctx.SetImporter(importer)
	}
	if g.colorCleanup != nil {
		g.colorCleanup()
		g.colorCleanup = nil
	}
	var gdkSurf uintptr
	if w.surface != 0 {
		if native := gtkWidgetGetNative(w.surface); native != 0 {
			gdkSurf = gtkNativeGetSurface(native)
		}
	}
	negotiatedCS, colorCleanup := setWaylandSurfaceColorSpace(gdkSurf, g.cfg.ColorSpace)
	surfFmt, surfCS := resolveLinuxGPUSurface(g.cfg, negotiatedCS)
	g.surfaceFormat = surfFmt
	g.surfaceColorSpace = surfCS
	g.colorCleanup = colorCleanup
	g.resetStatus = probeGLGraphicsResetStatus(api, es)

	g.realized = true
	g.hasRendered = false
	pw, ph := gpuPhysicalSize(v, g.area)
	g.width, g.height = pw, ph
	w.gpuMu.Lock()
	if w.gpuMaxTex == nil {
		w.gpuMaxTex = map[driver.NodeID]uint32{}
	}
	w.gpuMaxTex[v.id] = lim.MaxTextureDimension2D
	w.gpuMu.Unlock()
	if w.engine != nil && !w.closing.Load() {
		w.engine.Dispatch(driver.Event{
			Kind: driver.EventGPU,
			ID:   v.id,
			Data: &driver.GPUEvent{
				Kind:              driver.GPUEventDeviceReady,
				Generation:        g.generation,
				Width:             pw,
				Height:            ph,
				SurfaceFormat:     surfFmt,
				SurfaceColorSpace: surfCS,
				Limits:            lim,
				Features:          feat,
				Adapter:           glAdapterInfo(es),
			},
		})
	}
	if len(g.frames) > 0 {
		ffi.GtkGlAreaQueueRender(g.area)
	}
	return true
}

const (
	gpuGLVendor   = 0x1F00
	gpuGLRenderer = 0x1F01

	gpuGLGuiltyContextReset   = 0x8253
	gpuGLInnocentContextReset = 0x8254
	gpuGLUnknownContextReset  = 0x8255
)

// probeGLGraphicsResetStatus resolves the context-supported glGetGraphicsResetStatus
// entry point (OpenGL 4.5 / GLES 3.2 core, GL_KHR_robustness, GL_ARB_robustness, or
// GL_EXT_robustness), returning nil when robustness reset queries are unsupported.
func probeGLGraphicsResetStatus(api epoxyGL, es bool) func() uint32 {
	major := api.GetIntegerv(glgpu.GLMajorVersion)
	minor := api.GetIntegerv(glgpu.GLMinorVersion)
	if ffi.Sym.GLGetGraphicsResetStatus != 0 {
		if (!es && (major > 4 || (major == 4 && minor >= 5))) || (es && (major > 3 || (major == 3 && minor >= 2))) {
			return ffi.GLGetGraphicsResetStatus
		}
	}
	if api.hasExtension("GL_KHR_robustness") {
		if ffi.Sym.GLGetGraphicsResetStatusKHR != 0 {
			return ffi.GLGetGraphicsResetStatusKHR
		}
		if ffi.Sym.GLGetGraphicsResetStatus != 0 {
			return ffi.GLGetGraphicsResetStatus
		}
	}
	if !es && ffi.Sym.GLGetGraphicsResetStatusARB != 0 && api.hasExtension("GL_ARB_robustness") {
		return ffi.GLGetGraphicsResetStatusARB
	}
	if es && ffi.Sym.GLGetGraphicsResetStatusEXT != 0 && api.hasExtension("GL_EXT_robustness") {
		return ffi.GLGetGraphicsResetStatusEXT
	}
	return nil
}

func glResetStatusMessage(status uint32) string {
	switch status {
	case gpuGLGuiltyContextReset:
		return "GL graphics reset: guilty context reset (0x8253)"
	case gpuGLInnocentContextReset:
		return "GL graphics reset: innocent context reset (0x8254)"
	case gpuGLUnknownContextReset:
		return "GL graphics reset: unknown context reset (0x8255)"
	default:
		return fmt.Sprintf("GL graphics reset (0x%x)", status)
	}
}

// glAPIName is the graphics API of a context that runs OpenGL ES when es is set.
func glAPIName(es bool) string {
	if es {
		return driver.GPUAPIOpenGLES
	}
	return driver.GPUAPIOpenGL
}

// glAdapterInfo identifies the current context's adapter, which runs OpenGL ES when es is set.
func glAdapterInfo(es bool) driver.GPUAdapterInfo {
	api := glAPIName(es)
	if ffi.Sym.GLGetString == 0 {
		return driver.GPUAdapterInfo{API: api}
	}
	return driver.GPUAdapterInfo{
		API:         api,
		Vendor:      goString(ffi.GLGetString(gpuGLVendor)),
		Description: goString(ffi.GLGetString(gpuGLRenderer)),
	}
}

func (g *glGPUView) releaseHDRTarget() {
	if g.ctx == nil {
		g.hdrFBO, g.hdrTex, g.hdrW, g.hdrH = 0, 0, 0, 0
		return
	}
	if g.hdrFBO != 0 {
		g.ctx.GL().DeleteFramebuffer(g.hdrFBO)
		g.hdrFBO = 0
	}
	if g.hdrTex != 0 {
		g.ctx.GL().DeleteTexture(g.hdrTex)
		g.hdrTex = 0
	}
	g.hdrW, g.hdrH = 0, 0
}

func (g *glGPUView) ensureHDRTarget(pw, ph int) uint32 {
	if g.surfaceFormat == driver.GPUFormatRGBA8Unorm || g.ctx == nil {
		return 0
	}
	if g.hdrFBO != 0 && g.hdrW == pw && g.hdrH == ph {
		return g.hdrFBO
	}
	g.releaseHDRTarget()
	internalFmt, pixelFmt, pixelType, _, ok := glgpu.TextureFormatInfo(g.surfaceFormat)
	if !ok {
		return 0
	}
	gl := g.ctx.GL()
	tex := gl.GenTexture()
	gl.BindTexture(glgpu.GLTexture2D, tex)
	gl.TexImage2D(glgpu.GLTexture2D, 0, internalFmt, int32(pw), int32(ph), 0, pixelFmt, pixelType, nil)
	gl.TexParameteri(glgpu.GLTexture2D, glgpu.GLTextureMinFit, glgpu.GLNearest)
	gl.TexParameteri(glgpu.GLTexture2D, glgpu.GLTextureMagFit, glgpu.GLNearest)
	gl.BindTexture(glgpu.GLTexture2D, 0)

	fbo := gl.GenFramebuffer()
	gl.BindFramebuffer(glgpu.GLFramebuffer, fbo)
	gl.FramebufferTexture2D(glgpu.GLFramebuffer, glgpu.GLColorAttachment0, glgpu.GLTexture2D, tex, 0)
	if gl.CheckFramebufferStatus(glgpu.GLFramebuffer) != glgpu.GLFramebufferComplete {
		gl.BindFramebuffer(glgpu.GLFramebuffer, 0)
		gl.DeleteFramebuffer(fbo)
		gl.DeleteTexture(tex)
		return 0
	}
	g.hdrFBO = fbo
	g.hdrTex = tex
	g.hdrW, g.hdrH = pw, ph
	return fbo
}

func gpuRealizeCallback(area, data uintptr) {
	w, v := nativeOf(data, area)
	if v == nil || v.gpu == nil || v.gpu.area != area {
		return
	}
	ffi.GtkGlAreaMakeCurrent(area)
	if !v.gpu.realized {
		w.initGPUContext(v, v.gpu, 0)
	}
}

func gpuResizeCallback(area uintptr, width, height int32, data uintptr) {
	w, v := nativeOf(data, area)
	if v == nil || v.gpu == nil || v.gpu.area != area {
		return
	}
	g := v.gpu
	pw, ph := max(int(width), 1), max(int(height), 1)
	if !g.realized {
		g.width, g.height = pw, ph
		return
	}
	if pw == g.width && ph == g.height {
		return
	}
	g.width, g.height = pw, ph
	g.hasRendered = false
	if w.engine != nil && !w.closing.Load() {
		w.engine.Dispatch(driver.Event{
			Kind: driver.EventGPU,
			ID:   v.id,
			Data: &driver.GPUEvent{
				Kind:       driver.GPUEventResize,
				Generation: g.generation,
				Width:      pw,
				Height:     ph,
			},
		})
	}
}

// handleGPURenderError drains queued GPU frames, runs Wayland color-management
// cleanup, clears dead GL state, and emits GPUEventDeviceLost (when realized)
// or GPUEventError (before first realization).
func (w *window) handleGPURenderError(v *view, g *glGPUView, msg string) {
	frames := g.frames
	g.frames = nil
	completeGPUFrames(frames)
	if g.colorCleanup != nil {
		g.colorCleanup()
		g.colorCleanup = nil
	}
	g.hasRendered = false
	g.hdrFBO, g.hdrTex, g.hdrW, g.hdrH = 0, 0, 0, 0
	g.msaa.Reset()
	g.resetStatus = nil
	if g.realized {
		g.realized = false
		g.ctx = nil
		linuxDispatchGPUEvent(w, v.id, &driver.GPUEvent{
			Kind:       driver.GPUEventDeviceLost,
			Generation: g.generation,
			LostReason: driver.GPULostReset,
			Message:    msg,
		})
	} else {
		w.dispatchGPUError(v.id, g.generation, driver.GPUErrorUnsupported, msg)
	}
}

// checkGPUGraphicsReset polls glGetGraphicsResetStatus (when supported by the
// active context) and transitions the view to device-lost on a non-zero status.
func (w *window) checkGPUGraphicsReset(v *view, g *glGPUView) bool {
	if g.resetStatus == nil {
		return false
	}
	status := g.resetStatus()
	if status == 0 {
		return false
	}
	w.handleGPURenderError(v, g, glResetStatusMessage(status))
	return true
}

func gpuRenderCallback(area, context, data uintptr) uintptr {
	w, v := nativeOf(data, area)
	if v == nil || v.gpu == nil || v.gpu.area != area {
		return 0
	}
	g := v.gpu
	if msg := glAreaErrorString(area); msg != "" {
		w.handleGPURenderError(v, g, msg)
		return 0
	}
	if !g.realized || g.ctx == nil {
		if !w.initGPUContext(v, g, context) {
			frames := g.frames
			g.frames = nil
			completeGPUFrames(frames)
			return 0
		}
	}

	// GtkGLArea binds its own internal framebuffer before emitting "render".
	defaultFBO := uint32(g.ctx.GL().GetIntegerv(glgpu.GLFramebufferBinding))
	pw, ph := gpuPhysicalSize(v, area)
	if pw != g.width || ph != g.height {
		g.width, g.height = pw, ph
		g.hasRendered = false
		if w.engine != nil && !w.closing.Load() {
			w.engine.Dispatch(driver.Event{
				Kind: driver.EventGPU,
				ID:   v.id,
				Data: &driver.GPUEvent{
					Kind:       driver.GPUEventResize,
					Generation: g.generation,
					Width:      pw,
					Height:     ph,
				},
			})
		}
	}

	singleFBO := defaultFBO
	if hdrFBO := g.ensureHDRTarget(pw, ph); hdrFBO != 0 {
		singleFBO = hdrFBO
	}
	drawFBO := singleFBO
	if g.cfg.SampleCount == 4 && g.ctx.Features().MSAA4x {
		if msaaFBO := g.msaa.Ensure(g.ctx.GL(), int32(pw), int32(ph), 4, g.surfaceFormat, g.cfg.DepthFormat); msaaFBO != 0 {
			drawFBO = msaaFBO
		}
	} else if g.msaa.FBO() != 0 {
		g.msaa.Release(g.ctx.GL())
	}

	frames := g.frames
	g.frames = nil
	defer completeGPUFrames(frames)
	var wroteSwapchain, resolvedMSAA bool
	for _, fr := range frames {
		if fr.Generation != 0 && fr.Generation != g.generation {
			continue
		}
		if drawFBO != singleFBO && g.hasRendered && !wroteSwapchain && !resolvedMSAA && glgpu.FrameHasSurfaceReadback(fr) && !glgpu.FrameHasSwapchainPass(fr) {
			g.msaa.ResolveTo(g.ctx.GL(), singleFBO, int32(pw), int32(ph))
			resolvedMSAA = true
		}
		readbacks, errs := g.ctx.ExecuteFrameResolved(fr, drawFBO, singleFBO, int32(pw), int32(ph))
		if glgpu.FrameHasSwapchainPass(fr) {
			g.hasRendered = true
			wroteSwapchain = true
		}
		for _, e := range errs {
			w.dispatchGPUError(v.id, g.generation, e.Code, e.Message)
		}
		for _, rb := range readbacks {
			if w.engine != nil && !w.closing.Load() {
				w.engine.Dispatch(driver.Event{
					Kind: driver.EventGPU,
					ID:   v.id,
					Data: &driver.GPUEvent{
						Kind:       driver.GPUEventReadback,
						Generation: g.generation,
						ReadbackID: rb.ID,
						Pixels:     rb.Pixels,
						Message:    rb.ErrMsg,
					},
				})
			}
		}
	}
	for _, batch := range g.ctx.DrainTimings(false) {
		if w.engine != nil && !w.closing.Load() {
			w.engine.Dispatch(driver.Event{
				Kind: driver.EventGPU,
				ID:   v.id,
				Data: &driver.GPUEvent{
					Kind:        driver.GPUEventPassTimings,
					Generation:  g.generation,
					PassTimings: batch,
				},
			})
		}
	}
	if g.hasRendered {
		if drawFBO != singleFBO && !wroteSwapchain && !resolvedMSAA {
			g.msaa.ResolveTo(g.ctx.GL(), singleFBO, int32(pw), int32(ph))
		}
		if singleFBO != defaultFBO {
			g.ctx.GL().Disable(glgpu.GLScissorTest)
			g.ctx.GL().BindFramebuffer(glgpu.GLReadFramebuffer, singleFBO)
			g.ctx.GL().ReadBuffer(glgpu.GLColorAttachment0)
			g.ctx.GL().BindFramebuffer(glgpu.GLDrawFramebuffer, defaultFBO)
			g.ctx.GL().BlitFramebuffer(0, 0, int32(pw), int32(ph), 0, 0, int32(pw), int32(ph), glgpu.GLColorBufferBit, glgpu.GLNearest)
			g.ctx.GL().BindFramebuffer(glgpu.GLFramebuffer, defaultFBO)
		}
	}
	if !g.hasRendered {
		g.ctx.GL().BindFramebuffer(glgpu.GLFramebuffer, defaultFBO)
		g.ctx.GL().Disable(glgpu.GLScissorTest)
		g.ctx.GL().ColorMask(true, true, true, true)
		g.ctx.GL().Viewport(0, 0, int32(pw), int32(ph))
		g.ctx.GL().ClearColor(0, 0, 0, 0)
		g.ctx.GL().Clear(glgpu.GLColorBufferBit)
	}
	if w.checkGPUGraphicsReset(v, g) {
		return 0
	}
	return 1
}

func gpuUnrealizeCallback(area, data uintptr) {
	w, v := nativeOf(data, area)
	if v == nil || v.gpu == nil || v.gpu.area != area {
		return
	}
	g := v.gpu
	ffi.GtkGlAreaMakeCurrent(area)
	if ffi.GtkGlAreaGetError(area) == 0 && g.ctx != nil {
		g.releaseHDRTarget()
		g.msaa.Release(g.ctx.GL())
		g.ctx.DestroyAll()
	}
	if g.colorCleanup != nil {
		g.colorCleanup()
		g.colorCleanup = nil
	}
	g.ctx = nil
	g.resetStatus = nil
	wasRealized := g.realized
	g.realized = false
	g.hasRendered = false
	completeGPUFrames(g.frames)
	g.frames = nil
	if wasRealized && !v.deleted && !w.closing.Load() && w.engine != nil {
		w.engine.Dispatch(driver.Event{
			Kind: driver.EventGPU,
			ID:   v.id,
			Data: &driver.GPUEvent{
				Kind:       driver.GPUEventDeviceLost,
				Generation: g.generation,
				LostReason: driver.GPULostDestroyed,
				Message:    "GL context unrealized",
			},
		})
	}
}

// completeGPUFrames reports frames done, rendered or dropped, so the FrameFences gpu.Device waits on for their ring slots are released.
func completeGPUFrames(frames []driver.GPUFrame) {
	for _, f := range frames {
		if f.OnComplete != nil {
			f.OnComplete()
		}
	}
}

//go:build windows

package ffi

import (
	"math"
	"syscall"
	"unsafe"
)

func GLActiveTexture(fn uintptr, unit uintptr) {
	syscall.SyscallN(fn, unit)
}

func GLAttachShader(fn uintptr, prog uintptr, shader uintptr) {
	syscall.SyscallN(fn, prog, shader)
}

func GLBeginQuery(fn uintptr, target uintptr, id uintptr) {
	syscall.SyscallN(fn, target, id)
}

func GLBindBuffer(fn uintptr, target uintptr, id uintptr) {
	syscall.SyscallN(fn, target, id)
}

func GLBindBufferBase(fn uintptr, target uintptr, index uintptr, id uintptr) {
	syscall.SyscallN(fn, target, index, id)
}

func GLBindBufferRange(fn uintptr, target uintptr, index uintptr, id uintptr, offset uintptr, size uintptr) {
	syscall.SyscallN(fn, target, index, id, offset, size)
}

func GLBindFramebuffer(fn uintptr, target uintptr, id uintptr) {
	syscall.SyscallN(fn, target, id)
}

func GLBindImageTexture(fn uintptr, unit uintptr, texture uintptr, level uintptr, layered uintptr, layer uintptr, access uintptr, format uintptr) {
	syscall.SyscallN(fn, unit, texture, level, layered, layer, access, format)
}

func GLBindRenderbuffer(fn uintptr, target uintptr, id uintptr) {
	syscall.SyscallN(fn, target, id)
}

func GLBindSampler(fn uintptr, unit uintptr, sampler uintptr) {
	syscall.SyscallN(fn, unit, sampler)
}

func GLBindTexture(fn uintptr, target uintptr, id uintptr) {
	syscall.SyscallN(fn, target, id)
}

func GLBindVertexArray(fn uintptr, id uintptr) {
	syscall.SyscallN(fn, id)
}

func GLBlendColor(fn uintptr, r float32, gr float32, b float32, a float32) {
	syscall.SyscallN(fn, uintptr(math.Float32bits(r)), uintptr(math.Float32bits(gr)), uintptr(math.Float32bits(b)), uintptr(math.Float32bits(a)))
}

func GLBlendEquationSeparate(fn uintptr, modeRGB uintptr, modeAlpha uintptr) {
	syscall.SyscallN(fn, modeRGB, modeAlpha)
}

func GLBlendFuncSeparate(fn uintptr, srcRGB uintptr, dstRGB uintptr, srcAlpha uintptr, dstAlpha uintptr) {
	syscall.SyscallN(fn, srcRGB, dstRGB, srcAlpha, dstAlpha)
}

func GLBlitFramebuffer(fn uintptr, srcX0 uintptr, srcY0 uintptr, srcX1 uintptr, srcY1 uintptr, dstX0 uintptr, dstY0 uintptr, dstX1 uintptr, dstY1 uintptr, mask uintptr, filter uintptr) {
	syscall.SyscallN(fn, srcX0, srcY0, srcX1, srcY1, dstX0, dstY0, dstX1, dstY1, mask, filter)
}

func GLBufferData(fn uintptr, target uintptr, size uintptr, data uintptr, usage uintptr) {
	syscall.SyscallN(fn, target, size, data, usage)
}

func GLBufferSubData(fn uintptr, target uintptr, offset uintptr, size uintptr, data uintptr) {
	syscall.SyscallN(fn, target, offset, size, data)
}

func GLCheckFramebufferStatus(fn uintptr, target uintptr) uintptr {
	r, _, _ := syscall.SyscallN(fn, target)
	return r
}

func GLClear(fn uintptr, mask uintptr) {
	syscall.SyscallN(fn, mask)
}

func GLClearColor(fn uintptr, r float32, gr float32, b float32, a float32) {
	syscall.SyscallN(fn, uintptr(math.Float32bits(r)), uintptr(math.Float32bits(gr)), uintptr(math.Float32bits(b)), uintptr(math.Float32bits(a)))
}

func GLClearDepthf(fn uintptr, d float32) {
	syscall.SyscallN(fn, uintptr(math.Float32bits(d)))
}

func GLClearStencil(fn uintptr, s uintptr) {
	syscall.SyscallN(fn, s)
}

func GLColorMask(fn uintptr, red uintptr, green uintptr, blue uintptr, alpha uintptr) {
	syscall.SyscallN(fn, red, green, blue, alpha)
}

func GLCompileShader(fn uintptr, shader uintptr) {
	syscall.SyscallN(fn, shader)
}

func GLCompressedTexImage2D(fn uintptr, target uintptr, level uintptr, internalFormat uintptr, width uintptr, height uintptr, border uintptr, imageSize uintptr, data uintptr) {
	syscall.SyscallN(fn, target, level, internalFormat, width, height, border, imageSize, data)
}

func GLCompressedTexImage3D(fn uintptr, target uintptr, level uintptr, internalFormat uintptr, width uintptr, height uintptr, depth uintptr, border uintptr, imageSize uintptr, data uintptr) {
	syscall.SyscallN(fn, target, level, internalFormat, width, height, depth, border, imageSize, data)
}

func GLCompressedTexSubImage2D(fn uintptr, target uintptr, level uintptr, x uintptr, y uintptr, width uintptr, height uintptr, format uintptr, imageSize uintptr, data uintptr) {
	syscall.SyscallN(fn, target, level, x, y, width, height, format, imageSize, data)
}

func GLCompressedTexSubImage3D(fn uintptr, target uintptr, level uintptr, x uintptr, y uintptr, z uintptr, width uintptr, height uintptr, depth uintptr, format uintptr, imageSize uintptr, data uintptr) {
	syscall.SyscallN(fn, target, level, x, y, z, width, height, depth, format, imageSize, data)
}

func GLCopyBufferSubData(fn uintptr, readTarget uintptr, writeTarget uintptr, readOffset uintptr, writeOffset uintptr, size uintptr) {
	syscall.SyscallN(fn, readTarget, writeTarget, readOffset, writeOffset, size)
}

func GLCreateProgram(fn uintptr) uintptr {
	r, _, _ := syscall.SyscallN(fn)
	return r
}

func GLCreateShader(fn uintptr, kind uintptr) uintptr {
	r, _, _ := syscall.SyscallN(fn, kind)
	return r
}

func GLCullFace(fn uintptr, mode uintptr) {
	syscall.SyscallN(fn, mode)
}

func GLDeleteBuffers(fn uintptr, n uintptr, id *uint32) {
	syscall.SyscallN(fn, n, uintptr(unsafe.Pointer(id)))
}

func GLDeleteFramebuffers(fn uintptr, n uintptr, id *uint32) {
	syscall.SyscallN(fn, n, uintptr(unsafe.Pointer(id)))
}

func GLDeleteProgram(fn uintptr, prog uintptr) {
	syscall.SyscallN(fn, prog)
}

func GLDeleteQueries(fn uintptr, n uintptr, id *uint32) {
	syscall.SyscallN(fn, n, uintptr(unsafe.Pointer(id)))
}

func GLDeleteRenderbuffers(fn uintptr, n uintptr, id *uint32) {
	syscall.SyscallN(fn, n, uintptr(unsafe.Pointer(id)))
}

func GLDeleteSamplers(fn uintptr, n uintptr, id *uint32) {
	syscall.SyscallN(fn, n, uintptr(unsafe.Pointer(id)))
}

func GLDeleteShader(fn uintptr, shader uintptr) {
	syscall.SyscallN(fn, shader)
}

func GLDeleteTextures(fn uintptr, n uintptr, id *uint32) {
	syscall.SyscallN(fn, n, uintptr(unsafe.Pointer(id)))
}

func GLDeleteVertexArrays(fn uintptr, n uintptr, id *uint32) {
	syscall.SyscallN(fn, n, uintptr(unsafe.Pointer(id)))
}

func GLDepthFunc(fn uintptr, function uintptr) {
	syscall.SyscallN(fn, function)
}

func GLDepthMask(fn uintptr, flag uintptr) {
	syscall.SyscallN(fn, flag)
}

func GLDepthRangef(fn uintptr, near float32, far float32) {
	syscall.SyscallN(fn, uintptr(math.Float32bits(near)), uintptr(math.Float32bits(far)))
}

func GLDisable(fn uintptr, capability uintptr) {
	syscall.SyscallN(fn, capability)
}

func GLDisableVertexAttribArray(fn uintptr, index uintptr) {
	syscall.SyscallN(fn, index)
}

func GLDispatchCompute(fn uintptr, x uintptr, y uintptr, z uintptr) {
	syscall.SyscallN(fn, x, y, z)
}

func GLDispatchComputeIndirect(fn uintptr, offset uintptr) {
	syscall.SyscallN(fn, offset)
}

func GLDrawArrays(fn uintptr, mode uintptr, first uintptr, count uintptr) {
	syscall.SyscallN(fn, mode, first, count)
}

func GLDrawArraysIndirect(fn uintptr, mode uintptr, offset uintptr) {
	syscall.SyscallN(fn, mode, offset)
}

func GLDrawArraysInstanced(fn uintptr, mode uintptr, first uintptr, count uintptr, instanceCount uintptr) {
	syscall.SyscallN(fn, mode, first, count, instanceCount)
}

func GLDrawBuffers(fn uintptr, n uintptr, bufs *uint32) {
	syscall.SyscallN(fn, n, uintptr(unsafe.Pointer(bufs)))
}

func GLDrawElements(fn uintptr, mode uintptr, count uintptr, typ uintptr, offset uintptr) {
	syscall.SyscallN(fn, mode, count, typ, offset)
}

func GLDrawElementsBaseVertex(fn uintptr, mode uintptr, count uintptr, typ uintptr, offset uintptr, baseVertex uintptr) {
	syscall.SyscallN(fn, mode, count, typ, offset, baseVertex)
}

func GLDrawElementsIndirect(fn uintptr, mode uintptr, typ uintptr, offset uintptr) {
	syscall.SyscallN(fn, mode, typ, offset)
}

func GLDrawElementsInstanced(fn uintptr, mode uintptr, count uintptr, typ uintptr, offset uintptr, instanceCount uintptr) {
	syscall.SyscallN(fn, mode, count, typ, offset, instanceCount)
}

func GLDrawElementsInstancedBaseVert(fn uintptr, mode uintptr, count uintptr, typ uintptr, offset uintptr, instanceCount uintptr, baseVertex uintptr) {
	syscall.SyscallN(fn, mode, count, typ, offset, instanceCount, baseVertex)
}

func GLEnable(fn uintptr, capability uintptr) {
	syscall.SyscallN(fn, capability)
}

func GLEnableVertexAttribArray(fn uintptr, index uintptr) {
	syscall.SyscallN(fn, index)
}

func GLEndQuery(fn uintptr, target uintptr) {
	syscall.SyscallN(fn, target)
}

func GLFinish(fn uintptr) {
	syscall.SyscallN(fn)
}

func GLFramebufferRenderbuffer(fn uintptr, target uintptr, attachment uintptr, renderbufferTarget uintptr, renderbuffer uintptr) {
	syscall.SyscallN(fn, target, attachment, renderbufferTarget, renderbuffer)
}

func GLFramebufferTexture2D(fn uintptr, target uintptr, attachment uintptr, texTarget uintptr, texture uintptr, level uintptr) {
	syscall.SyscallN(fn, target, attachment, texTarget, texture, level)
}

func GLFramebufferTextureLayer(fn uintptr, target uintptr, attachment uintptr, texture uintptr, level uintptr, layer uintptr) {
	syscall.SyscallN(fn, target, attachment, texture, level, layer)
}

func GLFrontFace(fn uintptr, mode uintptr) {
	syscall.SyscallN(fn, mode)
}

func GLGenBuffers(fn uintptr, n uintptr, id *uint32) {
	syscall.SyscallN(fn, n, uintptr(unsafe.Pointer(id)))
}

func GLGenFramebuffers(fn uintptr, n uintptr, id *uint32) {
	syscall.SyscallN(fn, n, uintptr(unsafe.Pointer(id)))
}

func GLGenQueries(fn uintptr, n uintptr, id *uint32) {
	syscall.SyscallN(fn, n, uintptr(unsafe.Pointer(id)))
}

func GLGenRenderbuffers(fn uintptr, n uintptr, id *uint32) {
	syscall.SyscallN(fn, n, uintptr(unsafe.Pointer(id)))
}

func GLGenSamplers(fn uintptr, n uintptr, id *uint32) {
	syscall.SyscallN(fn, n, uintptr(unsafe.Pointer(id)))
}

func GLGenTextures(fn uintptr, n uintptr, id *uint32) {
	syscall.SyscallN(fn, n, uintptr(unsafe.Pointer(id)))
}

func GLGenVertexArrays(fn uintptr, n uintptr, id *uint32) {
	syscall.SyscallN(fn, n, uintptr(unsafe.Pointer(id)))
}

func GLGetError(fn uintptr) uintptr {
	r, _, _ := syscall.SyscallN(fn)
	return r
}

func GLGetInteger64v(fn uintptr, pname uintptr, v *int64) {
	syscall.SyscallN(fn, pname, uintptr(unsafe.Pointer(v)))
}

func GLGetIntegeri_v(fn uintptr, target uintptr, index uintptr, v *int32) {
	syscall.SyscallN(fn, target, index, uintptr(unsafe.Pointer(v)))
}

func GLGetIntegerv(fn uintptr, pname uintptr, v *int32) {
	syscall.SyscallN(fn, pname, uintptr(unsafe.Pointer(v)))
}

func GLGetProgramBinary(fn uintptr, prog uintptr, n uintptr, written *int32, binFmt *uint32, buf *byte) {
	syscall.SyscallN(fn, prog, n, uintptr(unsafe.Pointer(written)), uintptr(unsafe.Pointer(binFmt)), uintptr(unsafe.Pointer(buf)))
}

func GLGetProgramInfoLog(fn uintptr, prog uintptr, n uintptr, written *int32, buf *byte) {
	syscall.SyscallN(fn, prog, n, uintptr(unsafe.Pointer(written)), uintptr(unsafe.Pointer(buf)))
}

func GLGetProgramiv(fn uintptr, prog uintptr, pname uintptr, v *int32) {
	syscall.SyscallN(fn, prog, pname, uintptr(unsafe.Pointer(v)))
}

func GLGetQueryObjectui64v(fn uintptr, id uintptr, gLQueryResult uintptr, ns *uint64) {
	syscall.SyscallN(fn, id, gLQueryResult, uintptr(unsafe.Pointer(ns)))
}

func GLGetQueryObjectuiv(fn uintptr, id uintptr, gLQueryResultAvailable uintptr, avail *uint32) {
	syscall.SyscallN(fn, id, gLQueryResultAvailable, uintptr(unsafe.Pointer(avail)))
}

func GLGetQueryiv(fn uintptr, gLTimeElapsed uintptr, gLQueryCounterBits uintptr, bits *int32) {
	syscall.SyscallN(fn, gLTimeElapsed, gLQueryCounterBits, uintptr(unsafe.Pointer(bits)))
}

func GLGetShaderInfoLog(fn uintptr, shader uintptr, n uintptr, written *int32, buf *byte) {
	syscall.SyscallN(fn, shader, n, uintptr(unsafe.Pointer(written)), uintptr(unsafe.Pointer(buf)))
}

func GLGetShaderiv(fn uintptr, shader uintptr, pname uintptr, v *int32) {
	syscall.SyscallN(fn, shader, pname, uintptr(unsafe.Pointer(v)))
}

func GLGetString(fn uintptr, name uintptr) uintptr {
	r, _, _ := syscall.SyscallN(fn, name)
	return r
}

func GLGetStringi(fn uintptr, gLExtensions uintptr, i uintptr) uintptr {
	r, _, _ := syscall.SyscallN(fn, gLExtensions, i)
	return r
}

func GLGetUniformBlockIndex(fn uintptr, prog uintptr, b *byte) uintptr {
	r, _, _ := syscall.SyscallN(fn, prog, uintptr(unsafe.Pointer(b)))
	return r
}

func GLGetUniformLocation(fn uintptr, prog uintptr, b *byte) uintptr {
	r, _, _ := syscall.SyscallN(fn, prog, uintptr(unsafe.Pointer(b)))
	return r
}

func GLLinkProgram(fn uintptr, prog uintptr) {
	syscall.SyscallN(fn, prog)
}

func GLMapBufferRange(fn uintptr, target uintptr, offset uintptr, length uintptr, gLMapReadBit uintptr) uintptr {
	r, _, _ := syscall.SyscallN(fn, target, offset, length, gLMapReadBit)
	return r
}

func GLMemoryBarrier(fn uintptr, barriers uintptr) {
	syscall.SyscallN(fn, barriers)
}

func GLPixelStorei(fn uintptr, pname uintptr, p uintptr) {
	syscall.SyscallN(fn, pname, p)
}

func GLPolygonOffset(fn uintptr, factor float32, units float32) {
	syscall.SyscallN(fn, uintptr(math.Float32bits(factor)), uintptr(math.Float32bits(units)))
}

func GLProgramBinary(fn uintptr, prog uintptr, binaryFormat uintptr, data *byte, length uintptr) {
	syscall.SyscallN(fn, prog, binaryFormat, uintptr(unsafe.Pointer(data)), length)
}

func GLProgramParameteri(fn uintptr, prog uintptr, gLProgramBinaryRetrievableHint uintptr, gLTrue uintptr) {
	syscall.SyscallN(fn, prog, gLProgramBinaryRetrievableHint, gLTrue)
}

func GLReadBuffer(fn uintptr, src uintptr) {
	syscall.SyscallN(fn, src)
}

func GLReadPixels(fn uintptr, x uintptr, y uintptr, width uintptr, height uintptr, format uintptr, typ uintptr, dst *byte) {
	syscall.SyscallN(fn, x, y, width, height, format, typ, uintptr(unsafe.Pointer(dst)))
}

func GLRenderbufferStorageMultisample(fn uintptr, target uintptr, samples uintptr, internalFormat uintptr, width uintptr, height uintptr) {
	syscall.SyscallN(fn, target, samples, internalFormat, width, height)
}

func GLSamplerParameterf(fn uintptr, sampler uintptr, pname uintptr, param float32) {
	syscall.SyscallN(fn, sampler, pname, uintptr(math.Float32bits(param)))
}

func GLSamplerParameteri(fn uintptr, sampler uintptr, pname uintptr, param uintptr) {
	syscall.SyscallN(fn, sampler, pname, param)
}

func GLScissor(fn uintptr, x uintptr, y uintptr, width uintptr, height uintptr) {
	syscall.SyscallN(fn, x, y, width, height)
}

func GLShaderSource(fn uintptr, shader uintptr, count uintptr, ptr unsafe.Pointer, n *int32) {
	syscall.SyscallN(fn, shader, count, uintptr(ptr), uintptr(unsafe.Pointer(n)))
}

func GLTexImage2D(fn uintptr, target uintptr, level uintptr, internalFormat uintptr, width uintptr, height uintptr, border uintptr, format uintptr, typ uintptr, pixels uintptr) {
	syscall.SyscallN(fn, target, level, internalFormat, width, height, border, format, typ, pixels)
}

func GLTexImage3D(fn uintptr, target uintptr, level uintptr, internalFormat uintptr, width uintptr, height uintptr, depth uintptr, border uintptr, format uintptr, typ uintptr, pixels uintptr) {
	syscall.SyscallN(fn, target, level, internalFormat, width, height, depth, border, format, typ, pixels)
}

func GLTexParameteri(fn uintptr, target uintptr, pname uintptr, param uintptr) {
	syscall.SyscallN(fn, target, pname, param)
}

func GLTexStorage2D(fn uintptr, target uintptr, levels uintptr, internalFormat uintptr, width uintptr, height uintptr) {
	syscall.SyscallN(fn, target, levels, internalFormat, width, height)
}

func GLTexSubImage2D(fn uintptr, target uintptr, level uintptr, x uintptr, y uintptr, width uintptr, height uintptr, format uintptr, typ uintptr, offset uintptr) {
	syscall.SyscallN(fn, target, level, x, y, width, height, format, typ, offset)
}

func GLTexSubImage3D(fn uintptr, target uintptr, level uintptr, x uintptr, y uintptr, z uintptr, width uintptr, height uintptr, depth uintptr, format uintptr, typ uintptr, offset uintptr) {
	syscall.SyscallN(fn, target, level, x, y, z, width, height, depth, format, typ, offset)
}

func GLUniform1i(fn uintptr, loc uintptr, v uintptr) {
	syscall.SyscallN(fn, loc, v)
}

func GLUniformBlockBinding(fn uintptr, prog uintptr, index uintptr, binding uintptr) {
	syscall.SyscallN(fn, prog, index, binding)
}

func GLUnmapBuffer(fn uintptr, target uintptr) {
	syscall.SyscallN(fn, target)
}

func GLUseProgram(fn uintptr, prog uintptr) {
	syscall.SyscallN(fn, prog)
}

func GLVertexAttribDivisor(fn uintptr, index uintptr, divisor uintptr) {
	syscall.SyscallN(fn, index, divisor)
}

func GLVertexAttribIPointer(fn uintptr, index uintptr, size uintptr, typ uintptr, stride uintptr, offset uintptr) {
	syscall.SyscallN(fn, index, size, typ, stride, offset)
}

func GLVertexAttribPointer(fn uintptr, index uintptr, size uintptr, typ uintptr, normalized uintptr, stride uintptr, offset uintptr) {
	syscall.SyscallN(fn, index, size, typ, normalized, stride, offset)
}

func GLViewport(fn uintptr, x uintptr, y uintptr, width uintptr, height uintptr) {
	syscall.SyscallN(fn, x, y, width, height)
}

func WGLCreateContextAttribsARB(fn uintptr, hdc uintptr, share uintptr, attribs *int32) uintptr {
	r, _, _ := syscall.SyscallN(fn, hdc, share, uintptr(unsafe.Pointer(attribs)))
	return r
}

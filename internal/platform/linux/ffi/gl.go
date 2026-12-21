//go:build linux && !android

package ffi

import "unsafe"

// glSymbols holds the addresses of OpenGL, EGL and GBM's functions.
type glSymbols struct {
	EGLBindAPI                        uintptr // eglBindAPI
	EGLChooseConfig                   uintptr // eglChooseConfig
	EGLCreateContext                  uintptr // eglCreateContext
	EGLCreateImageKHR                 uintptr // eglCreateImageKHR
	EGLCreatePbufferSurface           uintptr // eglCreatePbufferSurface
	EGLDestroyContext                 uintptr // eglDestroyContext
	EGLDestroyImageKHR                uintptr // eglDestroyImageKHR
	EGLDestroySurface                 uintptr // eglDestroySurface
	EGLGetCurrentDisplay              uintptr // eglGetCurrentDisplay
	EGLGetDisplay                     uintptr // eglGetDisplay
	EGLGetError                       uintptr // eglGetError
	EGLGetPlatformDisplayEXT          uintptr // eglGetPlatformDisplayEXT
	EGLInitialize                     uintptr // eglInitialize
	EGLMakeCurrent                    uintptr // eglMakeCurrent
	EpoxyHasEglExtension              uintptr // epoxy_has_egl_extension
	EpoxyHasGlExtension               uintptr // epoxy_has_gl_extension
	GbmBoCreate                       uintptr // gbm_bo_create
	GbmBoDestroy                      uintptr // gbm_bo_destroy
	GbmBoGetFd                        uintptr // gbm_bo_get_fd
	GbmBoGetOffset                    uintptr // gbm_bo_get_offset
	GbmBoGetStride                    uintptr // gbm_bo_get_stride
	GbmBoMap                          uintptr // gbm_bo_map
	GbmBoUnmap                        uintptr // gbm_bo_unmap
	GbmCreateDevice                   uintptr // gbm_create_device
	GbmDeviceDestroy                  uintptr // gbm_device_destroy
	GLActiveTexture                   uintptr // glActiveTexture
	GLAttachShader                    uintptr // glAttachShader
	GLBeginQuery                      uintptr // glBeginQuery
	GLBindBuffer                      uintptr // glBindBuffer
	GLBindBufferBase                  uintptr // glBindBufferBase
	GLBindBufferRange                 uintptr // glBindBufferRange
	GLBindFramebuffer                 uintptr // glBindFramebuffer
	GLBindImageTexture                uintptr // glBindImageTexture
	GLBindRenderbuffer                uintptr // glBindRenderbuffer
	GLBindSampler                     uintptr // glBindSampler
	GLBindTexture                     uintptr // glBindTexture
	GLBindVertexArray                 uintptr // glBindVertexArray
	GLBlendColor                      uintptr // glBlendColor
	GLBlendEquationSeparate           uintptr // glBlendEquationSeparate
	GLBlendFuncSeparate               uintptr // glBlendFuncSeparate
	GLBlitFramebuffer                 uintptr // glBlitFramebuffer
	GLBufferData                      uintptr // glBufferData
	GLBufferSubData                   uintptr // glBufferSubData
	GLCheckFramebufferStatus          uintptr // glCheckFramebufferStatus
	GLClear                           uintptr // glClear
	GLClearColor                      uintptr // glClearColor
	GLClearDepth                      uintptr // glClearDepth
	GLClearDepthf                     uintptr // glClearDepthf
	GLClearStencil                    uintptr // glClearStencil
	GLColorMask                       uintptr // glColorMask
	GLCompileShader                   uintptr // glCompileShader
	GLCompressedTexImage2D            uintptr // glCompressedTexImage2D
	GLCompressedTexImage3D            uintptr // glCompressedTexImage3D
	GLCompressedTexSubImage2D         uintptr // glCompressedTexSubImage2D
	GLCompressedTexSubImage3D         uintptr // glCompressedTexSubImage3D
	GLCopyBufferSubData               uintptr // glCopyBufferSubData
	GLCreateProgram                   uintptr // glCreateProgram
	GLCreateShader                    uintptr // glCreateShader
	GLCullFace                        uintptr // glCullFace
	GLDeleteBuffers                   uintptr // glDeleteBuffers
	GLDeleteFramebuffers              uintptr // glDeleteFramebuffers
	GLDeleteProgram                   uintptr // glDeleteProgram
	GLDeleteQueries                   uintptr // glDeleteQueries
	GLDeleteRenderbuffers             uintptr // glDeleteRenderbuffers
	GLDeleteSamplers                  uintptr // glDeleteSamplers
	GLDeleteShader                    uintptr // glDeleteShader
	GLDeleteTextures                  uintptr // glDeleteTextures
	GLDeleteVertexArrays              uintptr // glDeleteVertexArrays
	GLDepthFunc                       uintptr // glDepthFunc
	GLDepthMask                       uintptr // glDepthMask
	GLDepthRange                      uintptr // glDepthRange
	GLDepthRangef                     uintptr // glDepthRangef
	GLDisable                         uintptr // glDisable
	GLDisableVertexAttribArray        uintptr // glDisableVertexAttribArray
	GLDispatchCompute                 uintptr // glDispatchCompute
	GLDispatchComputeIndirect         uintptr // glDispatchComputeIndirect
	GLDrawArrays                      uintptr // glDrawArrays
	GLDrawArraysIndirect              uintptr // glDrawArraysIndirect
	GLDrawArraysInstanced             uintptr // glDrawArraysInstanced
	GLDrawBuffers                     uintptr // glDrawBuffers
	GLDrawElements                    uintptr // glDrawElements
	GLDrawElementsBaseVertex          uintptr // glDrawElementsBaseVertex
	GLDrawElementsIndirect            uintptr // glDrawElementsIndirect
	GLDrawElementsInstanced           uintptr // glDrawElementsInstanced
	GLDrawElementsInstancedBaseVertex uintptr // glDrawElementsInstancedBaseVertex
	GLEGLImageTargetTexture2DOES      uintptr // glEGLImageTargetTexture2DOES
	GLEnable                          uintptr // glEnable
	GLEnableVertexAttribArray         uintptr // glEnableVertexAttribArray
	GLEndQuery                        uintptr // glEndQuery
	GLFinish                          uintptr // glFinish
	GLFramebufferRenderbuffer         uintptr // glFramebufferRenderbuffer
	GLFramebufferTexture2D            uintptr // glFramebufferTexture2D
	GLFramebufferTextureLayer         uintptr // glFramebufferTextureLayer
	GLFrontFace                       uintptr // glFrontFace
	GLGenBuffers                      uintptr // glGenBuffers
	GLGenFramebuffers                 uintptr // glGenFramebuffers
	GLGenQueries                      uintptr // glGenQueries
	GLGenRenderbuffers                uintptr // glGenRenderbuffers
	GLGenSamplers                     uintptr // glGenSamplers
	GLGenTextures                     uintptr // glGenTextures
	GLGenVertexArrays                 uintptr // glGenVertexArrays
	GLGetError                        uintptr // glGetError
	GLGetGraphicsResetStatus          uintptr // glGetGraphicsResetStatus
	GLGetGraphicsResetStatusARB       uintptr // glGetGraphicsResetStatusARB
	GLGetGraphicsResetStatusEXT       uintptr // glGetGraphicsResetStatusEXT
	GLGetGraphicsResetStatusKHR       uintptr // glGetGraphicsResetStatusKHR
	GLGetInteger64v                   uintptr // glGetInteger64v
	GlGetIntegeriV                    uintptr // glGetIntegeri_v
	GLGetIntegerv                     uintptr // glGetIntegerv
	GLGetProgramBinary                uintptr // glGetProgramBinary
	GLGetProgramInfoLog               uintptr // glGetProgramInfoLog
	GLGetProgramiv                    uintptr // glGetProgramiv
	GLGetQueryObjectui64v             uintptr // glGetQueryObjectui64v
	GLGetQueryObjectui64vEXT          uintptr // glGetQueryObjectui64vEXT
	GLGetQueryObjectuiv               uintptr // glGetQueryObjectuiv
	GLGetQueryiv                      uintptr // glGetQueryiv
	GLGetShaderInfoLog                uintptr // glGetShaderInfoLog
	GLGetShaderiv                     uintptr // glGetShaderiv
	GLGetString                       uintptr // glGetString
	GLGetStringi                      uintptr // glGetStringi
	GLGetUniformBlockIndex            uintptr // glGetUniformBlockIndex
	GLGetUniformLocation              uintptr // glGetUniformLocation
	GLLinkProgram                     uintptr // glLinkProgram
	GLMapBufferRange                  uintptr // glMapBufferRange
	GLMemoryBarrier                   uintptr // glMemoryBarrier
	GLPixelStorei                     uintptr // glPixelStorei
	GLPolygonOffset                   uintptr // glPolygonOffset
	GLProgramBinary                   uintptr // glProgramBinary
	GLProgramParameteri               uintptr // glProgramParameteri
	GLReadBuffer                      uintptr // glReadBuffer
	GLReadPixels                      uintptr // glReadPixels
	GLRenderbufferStorageMultisample  uintptr // glRenderbufferStorageMultisample
	GLSamplerParameterf               uintptr // glSamplerParameterf
	GLSamplerParameteri               uintptr // glSamplerParameteri
	GLScissor                         uintptr // glScissor
	GLShaderSource                    uintptr // glShaderSource
	GLTexImage2D                      uintptr // glTexImage2D
	GLTexImage3D                      uintptr // glTexImage3D
	GLTexParameteri                   uintptr // glTexParameteri
	GLTexStorage2D                    uintptr // glTexStorage2D
	GLTexSubImage2D                   uintptr // glTexSubImage2D
	GLTexSubImage3D                   uintptr // glTexSubImage3D
	GLUniform1f                       uintptr // glUniform1f
	GLUniform1i                       uintptr // glUniform1i
	GLUniformBlockBinding             uintptr // glUniformBlockBinding
	GLUnmapBuffer                     uintptr // glUnmapBuffer
	GLUseProgram                      uintptr // glUseProgram
	GLVertexAttribDivisor             uintptr // glVertexAttribDivisor
	GLVertexAttribIPointer            uintptr // glVertexAttribIPointer
	GLVertexAttribPointer             uintptr // glVertexAttribPointer
	GLViewport                        uintptr // glViewport
}

// glLeaves are leaves: NSGo installs no debug or other callback with OpenGL, EGL or GBM.
//
//c0:c noreenter
type glLeaves interface {
	//c0:fn Sym.EGLBindAPI
	EGLBindAPI(api uint32) uint32
	//c0:fn Sym.EGLChooseConfig
	EGLChooseConfig(dpy uintptr, attribList *int32, configs *uintptr, configSize int32, numConfig *int32) uint32
	//c0:fn Sym.EGLCreateContext
	EGLCreateContext(dpy uintptr, config uintptr, shareContext uintptr, attribList *int32) uintptr
	//c0:fn Sym.EGLCreateImageKHR
	EGLCreateImageKHR(dpy uintptr, ctx uintptr, target uint32, buffer uintptr, attribList *int32) uintptr
	//c0:fn Sym.EGLCreatePbufferSurface
	EGLCreatePbufferSurface(dpy uintptr, config uintptr, attribList *int32) uintptr
	//c0:fn Sym.EGLDestroyContext
	EGLDestroyContext(dpy uintptr, ctx uintptr) uint32
	//c0:fn Sym.EGLDestroyImageKHR
	EGLDestroyImageKHR(dpy uintptr, image uintptr) uint32
	//c0:fn Sym.EGLDestroySurface
	EGLDestroySurface(dpy uintptr, surface uintptr) uint32
	//c0:fn Sym.EGLGetCurrentDisplay
	EGLGetCurrentDisplay() uintptr
	//c0:fn Sym.EGLGetDisplay
	EGLGetDisplay(displayId uintptr) uintptr
	//c0:fn Sym.EGLGetError
	EGLGetError() int32
	//c0:fn Sym.EGLGetPlatformDisplayEXT
	EGLGetPlatformDisplayEXT(platform uint32, nativeDisplay uintptr, attribList *int32) uintptr
	//c0:fn Sym.EGLInitialize
	EGLInitialize(dpy uintptr, major *int32, minor *int32) uint32
	//c0:fn Sym.EGLMakeCurrent
	EGLMakeCurrent(dpy uintptr, draw uintptr, read uintptr, ctx uintptr) uint32
	//c0:fn Sym.EpoxyHasEglExtension
	EpoxyHasEglExtension(dpy uintptr, name *byte) int32
	//c0:fn Sym.EpoxyHasGlExtension
	EpoxyHasGlExtension(name *byte) int32
	//c0:fn Sym.GbmBoCreate
	GbmBoCreate(dev uintptr, w uint32, h uint32, format uint32, flags uint32) uintptr
	//c0:fn Sym.GbmBoDestroy
	GbmBoDestroy(bo uintptr)
	//c0:fn Sym.GbmBoGetFd
	GbmBoGetFd(bo uintptr) int32
	//c0:fn Sym.GbmBoGetOffset
	GbmBoGetOffset(bo uintptr, plane int32) uint32
	//c0:fn Sym.GbmBoGetStride
	GbmBoGetStride(bo uintptr) uint32
	//c0:fn Sym.GbmBoMap
	GbmBoMap(bo uintptr, x uint32, y uint32, w uint32, h uint32, flags uint32, stride *uint32, data *uintptr) uintptr
	//c0:fn Sym.GbmBoUnmap
	GbmBoUnmap(bo uintptr, data uintptr)
	//c0:fn Sym.GbmCreateDevice
	GbmCreateDevice(fd int32) uintptr
	//c0:fn Sym.GbmDeviceDestroy
	GbmDeviceDestroy(dev uintptr)
	//c0:fn Sym.GLActiveTexture
	GLActiveTexture(texture uint32)
	//c0:fn Sym.GLAttachShader
	GLAttachShader(program uint32, shader uint32)
	//c0:fn Sym.GLBeginQuery
	GLBeginQuery(target uint32, id uint32)
	//c0:fn Sym.GLBindBuffer
	GLBindBuffer(target uint32, buffer uint32)
	//c0:fn Sym.GLBindBufferBase
	GLBindBufferBase(target uint32, index uint32, buffer uint32)
	//c0:fn Sym.GLBindBufferRange
	GLBindBufferRange(target uint32, index uint32, buffer uint32, offset int, size int)
	//c0:fn Sym.GLBindFramebuffer
	GLBindFramebuffer(target uint32, framebuffer uint32)
	//c0:fn Sym.GLBindImageTexture
	GLBindImageTexture(unit uint32, texture uint32, level int32, layered uint8, layer int32, access uint32, format uint32)
	//c0:fn Sym.GLBindRenderbuffer
	GLBindRenderbuffer(target uint32, renderbuffer uint32)
	//c0:fn Sym.GLBindSampler
	GLBindSampler(unit uint32, sampler uint32)
	//c0:fn Sym.GLBindTexture
	GLBindTexture(target uint32, texture uint32)
	//c0:fn Sym.GLBindVertexArray
	GLBindVertexArray(array uint32)
	//c0:fn Sym.GLBlendColor
	GLBlendColor(red float32, green float32, blue float32, alpha float32)
	//c0:fn Sym.GLBlendEquationSeparate
	GLBlendEquationSeparate(modeRGB uint32, modeAlpha uint32)
	//c0:fn Sym.GLBlendFuncSeparate
	GLBlendFuncSeparate(sfactorRGB uint32, dfactorRGB uint32, sfactorAlpha uint32, dfactorAlpha uint32)
	//c0:fn Sym.GLBlitFramebuffer
	GLBlitFramebuffer(srcX0 int32, srcY0 int32, srcX1 int32, srcY1 int32, dstX0 int32, dstY0 int32, dstX1 int32, dstY1 int32, mask uint32, filter uint32)
	//c0:fn Sym.GLBufferData
	GLBufferData(target uint32, size int, data unsafe.Pointer, usage uint32)
	//c0:fn Sym.GLBufferSubData
	GLBufferSubData(target uint32, offset int, size int, data unsafe.Pointer)
	//c0:fn Sym.GLCheckFramebufferStatus
	GLCheckFramebufferStatus(target uint32) uint32
	//c0:fn Sym.GLClear
	GLClear(mask uint32)
	//c0:fn Sym.GLClearColor
	GLClearColor(red float32, green float32, blue float32, alpha float32)
	//c0:fn Sym.GLClearDepth
	GLClearDepth(depth float64)
	//c0:fn Sym.GLClearDepthf
	GLClearDepthf(d float32)
	//c0:fn Sym.GLClearStencil
	GLClearStencil(s int32)
	//c0:fn Sym.GLColorMask
	GLColorMask(red uint8, green uint8, blue uint8, alpha uint8)
	//c0:fn Sym.GLCompileShader
	GLCompileShader(shader uint32)
	//c0:fn Sym.GLCompressedTexImage2D
	GLCompressedTexImage2D(target uint32, level int32, internalformat uint32, width int32, height int32, border int32, imageSize int32, data unsafe.Pointer)
	//c0:fn Sym.GLCompressedTexImage3D
	GLCompressedTexImage3D(target uint32, level int32, internalformat uint32, width int32, height int32, depth int32, border int32, imageSize int32, data unsafe.Pointer)
	//c0:fn Sym.GLCompressedTexSubImage2D
	GLCompressedTexSubImage2D(target uint32, level int32, xoffset int32, yoffset int32, width int32, height int32, format uint32, imageSize int32, data unsafe.Pointer)
	//c0:fn Sym.GLCompressedTexSubImage3D
	GLCompressedTexSubImage3D(target uint32, level int32, xoffset int32, yoffset int32, zoffset int32, width int32, height int32, depth int32, format uint32, imageSize int32, data unsafe.Pointer)
	//c0:fn Sym.GLCopyBufferSubData
	GLCopyBufferSubData(readTarget uint32, writeTarget uint32, readOffset int, writeOffset int, size int)
	//c0:fn Sym.GLCreateProgram
	GLCreateProgram() uint32
	//c0:fn Sym.GLCreateShader
	GLCreateShader(typ uint32) uint32
	//c0:fn Sym.GLCullFace
	GLCullFace(mode uint32)
	//c0:fn Sym.GLDeleteBuffers
	GLDeleteBuffers(n int32, buffers *uint32)
	//c0:fn Sym.GLDeleteFramebuffers
	GLDeleteFramebuffers(n int32, framebuffers *uint32)
	//c0:fn Sym.GLDeleteProgram
	GLDeleteProgram(program uint32)
	//c0:fn Sym.GLDeleteQueries
	GLDeleteQueries(n int32, ids *uint32)
	//c0:fn Sym.GLDeleteRenderbuffers
	GLDeleteRenderbuffers(n int32, renderbuffers *uint32)
	//c0:fn Sym.GLDeleteSamplers
	GLDeleteSamplers(count int32, samplers *uint32)
	//c0:fn Sym.GLDeleteShader
	GLDeleteShader(shader uint32)
	//c0:fn Sym.GLDeleteTextures
	GLDeleteTextures(n int32, textures *uint32)
	//c0:fn Sym.GLDeleteVertexArrays
	GLDeleteVertexArrays(n int32, arrays *uint32)
	//c0:fn Sym.GLDepthFunc
	GLDepthFunc(fn uint32)
	//c0:fn Sym.GLDepthMask
	GLDepthMask(flag uint8)
	//c0:fn Sym.GLDepthRange
	GLDepthRange(nearVal float64, farVal float64)
	//c0:fn Sym.GLDepthRangef
	GLDepthRangef(n float32, f float32)
	//c0:fn Sym.GLDisable
	GLDisable(capArg uint32)
	//c0:fn Sym.GLDisableVertexAttribArray
	GLDisableVertexAttribArray(index uint32)
	//c0:fn Sym.GLDispatchCompute
	GLDispatchCompute(numGroupsX uint32, numGroupsY uint32, numGroupsZ uint32)
	//c0:fn Sym.GLDispatchComputeIndirect
	GLDispatchComputeIndirect(indirect uintptr)
	//c0:fn Sym.GLDrawArrays
	GLDrawArrays(mode uint32, first int32, count int32)
	//c0:fn Sym.GLDrawArraysIndirect
	GLDrawArraysIndirect(mode uint32, indirect uintptr)
	//c0:fn Sym.GLDrawArraysInstanced
	GLDrawArraysInstanced(mode uint32, first int32, count int32, instancecount int32)
	//c0:fn Sym.GLDrawBuffers
	GLDrawBuffers(n int32, bufs *uint32)
	//c0:fn Sym.GLDrawElements
	GLDrawElements(mode uint32, count int32, typ uint32, indices uintptr)
	//c0:fn Sym.GLDrawElementsBaseVertex
	GLDrawElementsBaseVertex(mode uint32, count int32, typ uint32, indices uintptr, basevertex int32)
	//c0:fn Sym.GLDrawElementsIndirect
	GLDrawElementsIndirect(mode uint32, typ uint32, indirect uintptr)
	//c0:fn Sym.GLDrawElementsInstanced
	GLDrawElementsInstanced(mode uint32, count int32, typ uint32, indices uintptr, instancecount int32)
	//c0:fn Sym.GLDrawElementsInstancedBaseVertex
	GLDrawElementsInstancedBaseVertex(mode uint32, count int32, typ uint32, indices uintptr, instancecount int32, basevertex int32)
	//c0:fn Sym.GLEGLImageTargetTexture2DOES
	GLEGLImageTargetTexture2DOES(target uint32, image uintptr)
	//c0:fn Sym.GLEnable
	GLEnable(capArg uint32)
	//c0:fn Sym.GLEnableVertexAttribArray
	GLEnableVertexAttribArray(index uint32)
	//c0:fn Sym.GLEndQuery
	GLEndQuery(target uint32)
	//c0:fn Sym.GLFinish
	GLFinish()
	//c0:fn Sym.GLFramebufferRenderbuffer
	GLFramebufferRenderbuffer(target uint32, attachment uint32, renderbuffertarget uint32, renderbuffer uint32)
	//c0:fn Sym.GLFramebufferTexture2D
	GLFramebufferTexture2D(target uint32, attachment uint32, textarget uint32, texture uint32, level int32)
	//c0:fn Sym.GLFramebufferTextureLayer
	GLFramebufferTextureLayer(target uint32, attachment uint32, texture uint32, level int32, layer int32)
	//c0:fn Sym.GLFrontFace
	GLFrontFace(mode uint32)
	//c0:fn Sym.GLGenBuffers
	GLGenBuffers(n int32, buffers *uint32)
	//c0:fn Sym.GLGenFramebuffers
	GLGenFramebuffers(n int32, framebuffers *uint32)
	//c0:fn Sym.GLGenQueries
	GLGenQueries(n int32, ids *uint32)
	//c0:fn Sym.GLGenRenderbuffers
	GLGenRenderbuffers(n int32, renderbuffers *uint32)
	//c0:fn Sym.GLGenSamplers
	GLGenSamplers(count int32, samplers *uint32)
	//c0:fn Sym.GLGenTextures
	GLGenTextures(n int32, textures *uint32)
	//c0:fn Sym.GLGenVertexArrays
	GLGenVertexArrays(n int32, arrays *uint32)
	//c0:fn Sym.GLGetError
	GLGetError() uint32
	//c0:fn Sym.GLGetGraphicsResetStatus
	GLGetGraphicsResetStatus() uint32
	//c0:fn Sym.GLGetGraphicsResetStatusARB
	GLGetGraphicsResetStatusARB() uint32
	//c0:fn Sym.GLGetGraphicsResetStatusEXT
	GLGetGraphicsResetStatusEXT() uint32
	//c0:fn Sym.GLGetGraphicsResetStatusKHR
	GLGetGraphicsResetStatusKHR() uint32
	//c0:fn Sym.GLGetInteger64v
	GLGetInteger64v(pname uint32, data *int64)
	//c0:fn Sym.GlGetIntegeriV
	GlGetIntegeriV(target uint32, index uint32, data *int32)
	//c0:fn Sym.GLGetIntegerv
	GLGetIntegerv(pname uint32, params *int32)
	//c0:fn Sym.GLGetProgramBinary
	GLGetProgramBinary(program uint32, bufSize int32, length *int32, binaryFormat *uint32, binary unsafe.Pointer)
	//c0:fn Sym.GLGetProgramInfoLog
	GLGetProgramInfoLog(program uint32, bufSize int32, length *int32, infoLog *byte)
	//c0:fn Sym.GLGetProgramiv
	GLGetProgramiv(program uint32, pname uint32, params *int32)
	//c0:fn Sym.GLGetQueryObjectui64v
	GLGetQueryObjectui64v(id uint32, pname uint32, params *uint64)
	//c0:fn Sym.GLGetQueryObjectui64vEXT
	GLGetQueryObjectui64vEXT(id uint32, pname uint32, params *uint64)
	//c0:fn Sym.GLGetQueryObjectuiv
	GLGetQueryObjectuiv(id uint32, pname uint32, params *uint32)
	//c0:fn Sym.GLGetQueryiv
	GLGetQueryiv(target uint32, pname uint32, params *int32)
	//c0:fn Sym.GLGetShaderInfoLog
	GLGetShaderInfoLog(shader uint32, bufSize int32, length *int32, infoLog *byte)
	//c0:fn Sym.GLGetShaderiv
	GLGetShaderiv(shader uint32, pname uint32, params *int32)
	//c0:fn Sym.GLGetString
	GLGetString(name uint32) uintptr
	//c0:fn Sym.GLGetStringi
	GLGetStringi(name uint32, index uint32) uintptr
	//c0:fn Sym.GLGetUniformBlockIndex
	GLGetUniformBlockIndex(program uint32, uniformBlockName *byte) uint32
	//c0:fn Sym.GLGetUniformLocation
	GLGetUniformLocation(program uint32, name *byte) int32
	//c0:fn Sym.GLLinkProgram
	GLLinkProgram(program uint32)
	//c0:fn Sym.GLMapBufferRange
	GLMapBufferRange(target uint32, offset int, length int, access uint32) uintptr
	//c0:fn Sym.GLMemoryBarrier
	GLMemoryBarrier(barriers uint32)
	//c0:fn Sym.GLPixelStorei
	GLPixelStorei(pname uint32, param int32)
	//c0:fn Sym.GLPolygonOffset
	GLPolygonOffset(factor float32, units float32)
	//c0:fn Sym.GLProgramBinary
	GLProgramBinary(program uint32, binaryFormat uint32, binary unsafe.Pointer, length int32)
	//c0:fn Sym.GLProgramParameteri
	GLProgramParameteri(program uint32, pname uint32, value int32)
	//c0:fn Sym.GLReadBuffer
	GLReadBuffer(mode uint32)
	//c0:fn Sym.GLReadPixels
	GLReadPixels(x int32, y int32, width int32, height int32, format uint32, typ uint32, pixels unsafe.Pointer)
	//c0:fn Sym.GLRenderbufferStorageMultisample
	GLRenderbufferStorageMultisample(target uint32, samples int32, internalformat uint32, width int32, height int32)
	//c0:fn Sym.GLSamplerParameterf
	GLSamplerParameterf(sampler uint32, pname uint32, param float32)
	//c0:fn Sym.GLSamplerParameteri
	GLSamplerParameteri(sampler uint32, pname uint32, param int32)
	//c0:fn Sym.GLScissor
	GLScissor(x int32, y int32, width int32, height int32)
	//c0:fn Sym.GLShaderSource
	GLShaderSource(shader uint32, count int32, stringArg **byte, length *int32)
	//c0:fn Sym.GLTexImage2D
	GLTexImage2D(target uint32, level int32, internalFormat int32, width int32, height int32, border int32, format uint32, typ uint32, pixels unsafe.Pointer)
	//c0:fn Sym.GLTexImage3D
	GLTexImage3D(target uint32, level int32, internalformat int32, width int32, height int32, depth int32, border int32, format uint32, typ uint32, pixels unsafe.Pointer)
	//c0:fn Sym.GLTexParameteri
	GLTexParameteri(target uint32, pname uint32, param int32)
	//c0:fn Sym.GLTexStorage2D
	GLTexStorage2D(target uint32, levels int32, internalformat uint32, width int32, height int32)
	//c0:fn Sym.GLTexSubImage2D
	GLTexSubImage2D(target uint32, level int32, xoffset int32, yoffset int32, width int32, height int32, format uint32, typ uint32, pixels unsafe.Pointer)
	//c0:fn Sym.GLTexSubImage2D
	GLTexSubImage2DOffset(target uint32, level int32, xoffset int32, yoffset int32, width int32, height int32, format uint32, typ uint32, pixels uintptr)
	//c0:fn Sym.GLTexSubImage3D
	GLTexSubImage3D(target uint32, level int32, xoffset int32, yoffset int32, zoffset int32, width int32, height int32, depth int32, format uint32, typ uint32, pixels unsafe.Pointer)
	//c0:fn Sym.GLTexSubImage3D
	GLTexSubImage3DOffset(target uint32, level int32, xoffset int32, yoffset int32, zoffset int32, width int32, height int32, depth int32, format uint32, typ uint32, pixels uintptr)
	//c0:fn Sym.GLUniform1f
	GLUniform1f(location int32, v0 float32)
	//c0:fn Sym.GLUniform1i
	GLUniform1i(location int32, v0 int32)
	//c0:fn Sym.GLUniformBlockBinding
	GLUniformBlockBinding(program uint32, uniformBlockIndex uint32, uniformBlockBinding uint32)
	//c0:fn Sym.GLUnmapBuffer
	GLUnmapBuffer(target uint32) uint8
	//c0:fn Sym.GLUseProgram
	GLUseProgram(program uint32)
	//c0:fn Sym.GLVertexAttribDivisor
	GLVertexAttribDivisor(index uint32, divisor uint32)
	//c0:fn Sym.GLVertexAttribIPointer
	GLVertexAttribIPointer(index uint32, size int32, typ uint32, stride int32, pointer uintptr)
	//c0:fn Sym.GLVertexAttribPointer
	GLVertexAttribPointer(index uint32, size int32, typ uint32, normalized uint8, stride int32, pointer uintptr)
	//c0:fn Sym.GLViewport
	GLViewport(x int32, y int32, width int32, height int32)
}

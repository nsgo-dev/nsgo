//go:build linux && !android

package linux

import (
	"fmt"
	"runtime"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/glgpu"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// EGL entry points for importing DMA-BUFs (gpu_gl_external.go), bound once through libepoxy.

// loadEGLImport binds them once, from any goroutine: GTK's main thread or a headless device's render goroutine.
var (
	loadEGLImportOnce sync.Once
	loadEGLImportVal  bool
)

func loadEGLImport() bool {
	loadEGLImportOnce.Do(func() {
		loadEGLImportVal = func() bool {
			// GTK may run its context on GLX with no libEGL installed, where eglGetCurrentDisplay through libepoxy would abort.
			if !eglLibraryLoads(purego.Dlopen) {
				return false
			}
			epoxy, err := purego.Dlopen("libepoxy.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
			if err != nil {
				return false
			}
			ok := true
			// libepoxy's GL and EGL functions are pointer variables it resolves on the first call; its own are functions.
			pointer := func(out *uintptr, name string) {
				addr, err := purego.Dlsym(epoxy, "epoxy_"+name)
				if err != nil || *(*uintptr)(cPointer(addr)) == 0 {
					ok = false
					return
				}
				*out = *(*uintptr)(cPointer(addr))
			}
			function := func(lib uintptr, out *uintptr, name string) {
				addr, err := purego.Dlsym(lib, name)
				if err != nil {
					ok = false
					return
				}
				*out = addr
			}
			pointer(&ffi.Sym.EGLCreateImageKHR, "eglCreateImageKHR")
			pointer(&ffi.Sym.EGLDestroyImageKHR, "eglDestroyImageKHR")
			pointer(&ffi.Sym.EGLGetError, "eglGetError")
			pointer(&ffi.Sym.EGLGetCurrentDisplay, "eglGetCurrentDisplay")
			pointer(&ffi.Sym.GLEGLImageTargetTexture2DOES, "glEGLImageTargetTexture2DOES")
			function(epoxy, &ffi.Sym.EpoxyHasEglExtension, "epoxy_has_egl_extension")
			function(epoxy, &ffi.Sym.EpoxyHasGlExtension, "epoxy_has_gl_extension")
			return ok
		}()
	})
	return loadEGLImportVal
}

// eglImporter makes EGLImages of DMA-BUFs on the EGL display GTK's GL contexts run on.
type eglImporter struct {
	dpy       uintptr
	modifiers bool
}

// newEGLImporter returns the importer for the current GL context, or nil if GTK's context is not EGL, as with GLX, or lacks EGL_EXT_image_dma_buf_import or GL_OES_EGL_image.
func newEGLImporter() *eglImporter {
	if !loadEGLImport() {
		return nil
	}
	// EGL_NO_DISPLAY unless the current context is an EGL one.
	dpy := ffi.EGLGetCurrentDisplay()
	if dpy == 0 {
		return nil
	}
	has := func(name string) bool {
		cs := cstr(name)
		defer runtime.KeepAlive(cs)
		return epoxyHasEGLExtension(dpy, cs)
	}
	gl := cstr("GL_OES_EGL_image")
	defer runtime.KeepAlive(gl)
	if !has("EGL_EXT_image_dma_buf_import") || !epoxyHasGLExtension(gl) {
		return nil
	}
	return &eglImporter{dpy: dpy, modifiers: has("EGL_EXT_image_dma_buf_import_modifiers")}
}

func (e *eglImporter) Modifiers() bool { return e.modifiers }

func (e *eglImporter) CreateDMABufImage(attribs []int32) (uintptr, error) {
	img := ffi.EGLCreateImageKHR(e.dpy, 0, glgpu.EGLLinuxDMABufTarget, 0, &attribs[0])
	runtime.KeepAlive(attribs)
	if img == 0 {
		return 0, fmt.Errorf("eglCreateImageKHR of a DMA-BUF failed with EGL error %#x", ffi.EGLGetError())
	}
	return img, nil
}

func (e *eglImporter) DestroyImage(image uintptr) {
	ffi.EGLDestroyImageKHR(e.dpy, image)
}

func (e epoxyGL) EGLImageTargetTexture2D(target uint32, image uintptr) {
	if ffi.Sym.GLEGLImageTargetTexture2DOES != 0 {
		ffi.GLEGLImageTargetTexture2DOES(target, image)
	}
}

func epoxyHasEGLExtension(dpy uintptr, name *byte) bool {
	return ffi.EpoxyHasEglExtension(dpy, name) != 0
}

func epoxyHasGLExtension(name *byte) bool { return ffi.EpoxyHasGlExtension(name) != 0 }

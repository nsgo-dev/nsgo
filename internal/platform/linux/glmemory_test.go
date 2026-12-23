//go:build linux && !android

package linux

import (
	"errors"
	"image"
	"image/color"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
	"github.com/nsgo-dev/nsgo/internal/shader"
)

// scarceGL is the real OpenGL with allocations that can be made to fail.
type scarceGL struct {
	buffers, textures, reads bool // whether each fails now
	draws                    int
	noStorage                map[uint32]bool // the textures whose allocation failed
	attached                 bool            // whether one of those was attached to a framebuffer
}

// swapGL replaces a GL function for the test.
func swapGL[T any](t *testing.T, fn *T, with T) (real T) {
	real = *fn
	*fn = with
	t.Cleanup(func() { *fn = real })
	return real
}

func makeGLScarce(t *testing.T) *scarceGL {
	s := &scarceGL{noStorage: map[uint32]bool{}}
	var flag, bound uint32
	bufferData := glBufferData
	swapGL(t, &glBufferData, func(target uint32, size int, data unsafe.Pointer, usage uint32) {
		if s.buffers {
			flag = glOutOfMemory
			return
		}
		bufferData(target, size, data, usage)
	})
	bindTexture := glBindTexture
	swapGL(t, &glBindTexture, func(target, id uint32) { bound = id; bindTexture(target, id) })
	texImage := glTexImage2D
	swapGL(t, &glTexImage2D, func(target uint32, level, internal, w, h, border int32, format, typ uint32, data unsafe.Pointer) {
		s.noStorage[bound] = s.textures
		if s.textures {
			flag = glOutOfMemory
			return
		}
		texImage(target, level, internal, w, h, border, format, typ, data)
	})
	attach := glFramebufferTexture2D
	swapGL(t, &glFramebufferTexture2D, func(target, attachment, texTarget, id uint32, level int32) {
		s.attached = s.attached || s.noStorage[id]
		attach(target, attachment, texTarget, id, level)
	})
	readPixels := glReadPixels
	swapGL(t, &glReadPixels, func(x, y, w, h int32, format, typ uint32, data unsafe.Pointer) {
		if s.reads {
			flag = glOutOfMemory
			return
		}
		readPixels(x, y, w, h, format, typ, data)
	})
	draw := glDrawArrays
	swapGL(t, &glDrawArrays, func(mode uint32, first, count int32) { s.draws++; draw(mode, first, count) })
	getError := glGetError
	swapGL(t, &glGetError, func() uint32 {
		if e := flag; e != 0 {
			flag = 0
			return e
		}
		return getError()
	})
	return s
}

func compileShader(t *testing.T, src string) *driver.ShaderProgram {
	t.Helper()
	ir, err := shader.CompileFragment([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return &driver.ShaderProgram{IR: ir}
}

// TestCanvasShaderRunsOutOfMemory checks that a windowless render whose
// canvas shader finds no GPU memory fails, draws nothing with what it lacks,
// which crashes NVIDIA's driver, and works again once there is some (#5489).
func TestCanvasShaderRunsOutOfMemory(t *testing.T) {
	EnableCanvasShaders()
	if err := openCanvasLibs(); err != nil {
		t.Skip(err)
	}
	if startHeadlessCanvasGL() == nil {
		t.Skip("no headless OpenGL")
	}
	gl := makeGLScarce(t)
	solid := compileShader(t, canvastest.SolidShader)
	size := driver.Points(40)
	render := func() (*image.RGBA, error) {
		// A larger picture each time, so that every one allocates its framebuffer.
		size += 8
		d := driver.NewDrawing(nil)
		d.DrawShader(driver.NewShaderPaint(&driver.Shader{Program: solid, Lanes: []float64{0, 1, 0, 1}}), 0, 0, float32(size), float32(size))
		return RenderDrawing(d, driver.Size{Width: size, Height: size}, 1)
	}
	works := func() {
		t.Helper()
		img, err := render()
		if err != nil {
			t.Fatalf("with memory: %v", err)
		}
		if c := img.RGBAAt(20, 20); c != (color.RGBA{G: 255, A: 255}) {
			t.Errorf("with memory drew %v, want green", c)
		}
	}
	works()
	for _, c := range []struct {
		name  string
		fails *bool
		draws int
	}{{"buffers", &gl.buffers, 0}, {"framebuffer", &gl.textures, 0}, {"drawing", &gl.reads, 1}} {
		*c.fails, gl.draws = true, 0
		if img, err := render(); !errors.Is(err, errGLOutOfMemory) || img != nil {
			t.Errorf("without memory for %s: image %v, error %v, want %v", c.name, img != nil, err, errGLOutOfMemory)
		}
		if gl.draws != c.draws || gl.attached {
			t.Errorf("without memory for %s: %d draws, want %d; attached a texture without storage: %v", c.name, gl.draws, c.draws, gl.attached)
		}
		*c.fails = false
		works()
	}
}

// TestShaderViewRunsOutOfMemory checks that a shader view draws nothing with
// what found no GPU memory, but clears its area, and draws again once there
// is some (#5489).
func TestShaderViewRunsOutOfMemory(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if !loadEGLHeadless() {
		t.Skip("no headless OpenGL")
	}
	dpy, ctx, pbuffer, es := openHeadlessCanvasEGL()
	if ctx == 0 {
		t.Skip("no headless OpenGL")
	}
	defer func() {
		eglMakeCurrent(dpy, 0, 0, 0)
		if pbuffer != 0 {
			eglDestroySurface(dpy, pbuffer)
		}
		eglDestroyContext(dpy, ctx)
	}()
	const size = 16
	swapGL(t, &gtkGLAreaGetError, func(uintptr) uintptr { return 0 })
	swapGL(t, &gdkGLContextGetUseES, func(uintptr) int32 {
		if es {
			return 1
		}
		return 0
	})
	swapGL(t, &gtkWidgetGetScaleFactor, func(uintptr) int32 { return 1 })
	swapGL(t, &gtkWidgetGetWidth, func(uintptr) int32 { return size })
	swapGL(t, &gtkWidgetGetHeight, func(uintptr) int32 { return size })
	// What GtkGLArea draws into.
	var area smallTarget
	if ok, _ := area.bind(size, size); !ok {
		t.Fatal("no framebuffer")
	}
	gl := makeGLScarce(t)
	at := func() color.RGBA {
		var c [4]byte
		glReadPixels(size/2, size/2, 1, 1, glRGBA, glUnsignedByte, unsafe.Pointer(&c[0]))
		return color.RGBA{c[0], c[1], c[2], c[3]}
	}
	red := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for i := range red.Pix {
		red.Pix[i] = [4]byte{255, 0, 0, 255}[i%4]
	}
	prog := compileShader(t, `package main

func Fragment(dst vec4, pos vec2) vec4 {
	return image0At(vec2(1.5, 1.5))
}
`)
	for _, c := range []struct {
		name  string
		scale float64
		pics  bool
		fails *bool
	}{
		{"uniforms", 0, false, &gl.buffers},
		{"image", 0, false, &gl.textures},
		{"captured picture", 0, true, &gl.textures},
		{"render scale", 0.5, false, &gl.textures},
	} {
		w := &window{animator: driver.NewAnimator(nil)}
		sh := &driver.Shader{Program: prog, RenderScale: c.scale}
		g := &glShaderView{shader: sh}
		if c.pics {
			sh.Role, sh.Pictures = driver.ShaderEffect, driver.PictureContent
			g.pictures[0] = &glPicture{pix: red.Pix, w: 4, h: 4, fresh: true}
		} else {
			sh.Images = []driver.ImageSource{{Pixels: red}}
		}
		glClearColor(0, 0, 1, 1)
		glClear(glColorBuffer)
		gl.draws = 0
		*c.fails = true
		w.drawGL(g, 0, 0)
		if gl.draws != 0 || gl.attached || !g.starved {
			t.Errorf("%s without memory: %d draws, attached a texture without storage %v, starved %v", c.name, gl.draws, gl.attached, g.starved)
		}
		if got := at(); got != (color.RGBA{}) {
			t.Errorf("%s without memory: the area shows %v, want it clear", c.name, got)
		}
		*c.fails = false
		w.drawGL(g, 0, 0)
		if got := at(); gl.draws != 1 || g.starved || got != (color.RGBA{R: 255, A: 255}) {
			t.Errorf("%s with memory: %d draws, starved %v, %v, want red", c.name, gl.draws, g.starved, got)
		}
		g.deleteGL()
	}
	area.delete()
}

// TestShaderViewReportsOutOfMemory checks that the app hears of it.
func TestShaderViewReportsOutOfMemory(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if !loadGPUFuncs() {
		t.Skip("no OpenGL")
	}
	makeGLScarce(t).buffers = true
	prog := core.MustCompileShader(canvastest.UVShader)
	failed := make(chan error, 8)
	title := "nsgo-native-" + t.Name()
	startTestWindow(t, func(cx *core.Scope) core.Node {
		cx.SetTitle(title)
		return core.Shader{Program: prog, Style: core.Style{Width: driver.Pt(100), Height: driver.Pt(100)}, OnError: func(err error) { failed <- err }}
	}, Options{Title: title, Width: 100, Height: 100})
	select {
	case err := <-failed:
		if core.ErrorCode(err) != core.CodeUnavailable || !strings.Contains(err.Error(), errGLOutOfMemory.Error()) {
			t.Errorf("OnError got %v, want %v", err, errGLOutOfMemory)
		}
	case <-time.After(10 * time.Second):
		t.Error("OnError was not called")
	}
}

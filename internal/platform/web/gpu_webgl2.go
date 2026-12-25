//go:build js && wasm

package web

import (
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/webgl"
)

// webgl2Backend is the view's WebGL 2 fallback: package webgl's backend on its own <canvas>'s context, with the canvas's context loss listeners.
type webgl2Backend struct {
	*webgl.Backend
	canvasListeners listeners

	// gl is the canvas's context, where whenDone places fence syncs.
	gl js.Value
	// fences are the fence syncs placed after frames the GPU has yet to finish, oldest first; poll checks them on a timer while any remain.
	fences  []webglFence
	poll    js.Func
	pollID  js.Value
	polling bool
}

// webglFence is a fence sync placed after a frame and what to run once it signals.
type webglFence struct {
	sync js.Value
	done func()
}

// WebGL 2 fence sync enums.
const (
	glSyncGPUCommandsComplete = 0x9117
	glSyncStatus              = 0x9114
	glUnsignaled              = 0x9118
)

func (b *webgl2Backend) resize(width, height int)     { b.Resize(width, height) }
func (b *webgl2Backend) submit(frame driver.GPUFrame) { b.Submit(frame) }
func (b *webgl2Backend) prepareCapture()              { b.PrepareCapture() }

// whenDone places a fence sync after the work submitted so far and runs fn once it signals, which WebGL reports only from a later task; a lost context runs fn at once.
func (b *webgl2Backend) whenDone(fn func()) {
	if !b.gl.Truthy() || b.gl.Call("isContextLost").Bool() {
		fn()
		return
	}
	sync := b.gl.Call("fenceSync", glSyncGPUCommandsComplete, 0)
	if !sync.Truthy() {
		fn()
		return
	}
	// Without a flush the fence might never reach the GPU, and never signal.
	b.gl.Call("flush")
	b.fences = append(b.fences, webglFence{sync, fn})
	b.schedulePoll()
}

func (b *webgl2Backend) schedulePoll() {
	if b.polling {
		return
	}
	if b.poll.IsUndefined() {
		b.poll = js.FuncOf(func(js.Value, []js.Value) any {
			b.polling = false
			b.pollFences()
			return nil
		})
	}
	b.polling = true
	b.pollID = js.Global().Call("setTimeout", b.poll, 1)
}

// pollFences runs, in order, what waits on the fences that have signaled, and polls again while any remain. A lost context signals no fence, so it finishes them all.
func (b *webgl2Backend) pollFences() {
	lost := !b.gl.Truthy() || b.gl.Call("isContextLost").Bool()
	for len(b.fences) > 0 {
		f := b.fences[0]
		if !lost {
			if status := b.gl.Call("getSyncParameter", f.sync, glSyncStatus); status.Type() == js.TypeNumber && status.Int() == glUnsignaled {
				break
			}
			b.gl.Call("deleteSync", f.sync)
		}
		b.fences = b.fences[1:]
		f.done()
	}
	if len(b.fences) > 0 {
		b.schedulePoll()
	}
}

func (b *webgl2Backend) destroy() {
	b.canvasListeners.release()
	if b.polling {
		js.Global().Call("clearTimeout", b.pollID)
		b.polling = false
	}
	if !b.poll.IsUndefined() {
		b.poll.Release()
		b.poll = js.Func{}
	}
	// The view finishes the frames waiting on these (gpuView.release).
	b.fences = nil
	b.Destroy()
}

func (g *gpuView) initWebGL2() {
	if g.ctrl.State == webgl.StateDestroyed {
		return
	}
	gl := g.canvas.Call("getContext", "webgl2", webgl.ContextAttributes(g.ctrl.Config))
	if !gl.Truthy() {
		g.emitEvent(g.ctrl.MakeError(driver.GPUErrorUnsupported, "neither WebGPU nor WebGL 2 is available"))
		return
	}
	b := &webgl2Backend{Backend: webgl.New(gl, g.ctrl, g.emitEvent, webgl.Options{ResolveAssetURL: resourceURL}), gl: gl}

	// Wire WebGL 2 context loss and automatic restoration.
	b.canvasListeners.on(g.canvas, "webglcontextlost", func(e js.Value) {
		if g.ctrl.State == webgl.StateDestroyed {
			return
		}
		// preventDefault() is required by the WebGL spec so the browser fires webglcontextrestored.
		e.Call("preventDefault")
		// A lost context signals no fence: finish the frames waiting on them.
		b.pollFences()
		g.finishAllFrames()
		if ev := b.ContextLost(); ev != nil {
			g.emitEvent(ev)
		}
	})
	b.canvasListeners.on(g.canvas, "webglcontextrestored", func(js.Value) {
		if g.ctrl.State == webgl.StateDestroyed {
			return
		}
		if ev := b.ContextRestored(); ev != nil {
			g.emitEvent(ev)
		}
	})

	g.backend = b
	if ev := b.MarkReady(); ev != nil {
		g.emitEvent(ev)
	}
}

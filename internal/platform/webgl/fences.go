//go:build js && wasm

package webgl

import "syscall/js"

// FrameFences completes submitted frames (gpu.FrameFence) once the GPU has finished them: each frame gets a WebGL 2 fence sync after its commands, polled from the event loop. The zero value is ready to use.
type FrameFences struct {
	// waiting are the frames the GPU has yet to finish, oldest first.
	waiting []frameFence
	poll    js.Func
	timer   js.Value
	polling bool
}

// frameFence is the fence sync placed after a frame in gl and what completes the frame.
type frameFence struct {
	gl, sync js.Value
	complete func()
}

// WebGL 2 sync enums.
const (
	glSyncGPUCommandsComplete = 0x9117
	glTimeoutExpired          = 0x911B
)

// Add places a fence after the commands gl has taken so far and runs complete once the GPU has passed it, from a later turn of the event loop. It runs complete at once where gl gives no fence, as with WebGL 1 or a lost context.
func (f *FrameFences) Add(gl js.Value, complete func()) {
	var sync js.Value
	if gl.Get("fenceSync").Type() == js.TypeFunction {
		sync = gl.Call("fenceSync", glSyncGPUCommandsComplete, 0)
	}
	if !sync.Truthy() {
		complete()
		return
	}
	// Without a flush the fence might never reach the GPU, and never signal.
	gl.Call("flush")
	f.waiting = append(f.waiting, frameFence{gl, sync, complete})
	f.schedule()
}

// Finish completes every waiting frame now, for a view that goes or an event loop that will not turn until the frames complete.
func (f *FrameFences) Finish() {
	if f.polling {
		js.Global().Call("clearTimeout", f.timer)
		f.polling = false
	}
	if !f.poll.IsUndefined() {
		f.poll.Release()
		f.poll = js.Func{}
	}
	waiting := f.waiting
	f.waiting = nil
	for _, w := range waiting {
		w.finish()
	}
}

func (f *FrameFences) schedule() {
	if f.polling || len(f.waiting) == 0 {
		return
	}
	if f.poll.IsUndefined() {
		f.poll = js.FuncOf(func(js.Value, []js.Value) any {
			f.polling = false
			f.check()
			return nil
		})
	}
	f.polling = true
	f.timer = js.Global().Call("setTimeout", f.poll, 1)
}

// check completes, in order, the frames whose fences have signaled, and polls again while any remain. A lost context signals no fence, so it completes them all.
func (f *FrameFences) check() {
	for len(f.waiting) > 0 {
		w := f.waiting[0]
		if !w.gl.Call("isContextLost").Bool() && w.gl.Call("clientWaitSync", w.sync, 0, 0).Int() == glTimeoutExpired {
			break
		}
		f.waiting = f.waiting[1:]
		w.finish()
	}
	f.schedule()
}

func (w frameFence) finish() {
	w.gl.Call("deleteSync", w.sync)
	w.complete()
}

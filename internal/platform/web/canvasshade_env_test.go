//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestCanvasShadersFollowTheWebGL2Context checks that the environment leaves whether canvases shade to its first read, holding no WebGL context until then, and that it reports false where the browser gives canvases no WebGL 2 context, as the shading then draws images plain (#5373).
func TestCanvasShadersFollowTheWebGL2Context(t *testing.T) {
	g := js.Global()
	if !g.Get("document").Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	browserHasWebGL2 := probeWebGL2(g)
	for _, refuse := range []bool{false, true} {
		s := &surface{}
		var env driver.Environment
		s.canvasShaders(&env)
		if env.Lazy&driver.EnvLazyCanvasShaders == 0 || s.canvasGL != nil {
			t.Fatalf("refuse=%v: before the first read Lazy=%b canvasGL=%v, want the group deferred and no context", refuse, env.Lazy, s.canvasGL != nil)
		}
		if refuse {
			refuseWebGL2(t)
		}
		webEnvProbe{s: s}.ProbeEnv(0, driver.EnvLazyCanvasShaders, &env)
		want := browserHasWebGL2 && !refuse
		if env.CanvasShaders != want {
			t.Errorf("refuse=%v: probed CanvasShaders = %v, want %v", refuse, env.CanvasShaders, want)
		}
		// Once the context exists, later snapshots report it eagerly.
		var later driver.Environment
		s.canvasShaders(&later)
		if later.Lazy&driver.EnvLazyCanvasShaders != 0 || later.CanvasShaders != want {
			t.Errorf("refuse=%v: later snapshot Lazy=%b CanvasShaders=%v, want eager %v", refuse, later.Lazy, later.CanvasShaders, want)
		}
		s.canvasGL.release()
	}
	if !browserHasWebGL2 {
		t.Log("this browser has no WebGL 2: only the false answer was checked")
	}
}

// refuseWebGL2 has canvases answer null for a WebGL 2 context until the test ends, as a browser with WebGL 2 turned off does.
func refuseWebGL2(t *testing.T) {
	proto := js.Global().Get("HTMLCanvasElement").Get("prototype")
	orig := proto.Get("getContext")
	stub := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) > 0 && args[0].String() == "webgl2" {
			return js.Null()
		}
		list := make([]any, len(args))
		for i, a := range args {
			list[i] = a
		}
		return orig.Call("apply", this, js.Global().Get("Array").Call("of", list...))
	})
	proto.Set("getContext", stub)
	t.Cleanup(func() {
		proto.Set("getContext", orig)
		stub.Release()
	})
}

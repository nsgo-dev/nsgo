//go:build js && wasm

package webgl

import (
	"fmt"
	"reflect"
	"slices"
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
)

type mockJSBufferBind struct {
	target int
	slot   int
	bufID  int
	offset int
	size   int
	ranged bool
}

type mockJSBlit struct {
	readNull, drawNull bool
	readID, drawID     int
	srcX0, srcY0       int
	srcX1, srcY1       int
	dstX0, dstY0       int
	dstX1, dstY1       int
	readSamples        int
	drawSamples        int
}

type mockJSWebGL2 struct {
	val               js.Value
	funcs             []js.Func
	rows              int
	copyTexCalls      int
	drawArraysFBONull []bool
	drawBuffersLog    [][]int
	blits             []mockJSBlit
	bufSizes          map[int]int
	uboBinds          []mockJSBufferBind
	invalidOps        []string
}

func newMockJSWebGL2(t *testing.T) *mockJSWebGL2 {
	t.Helper()
	m := &mockJSWebGL2{
		val:      js.Global().Get("Object").New(),
		bufSizes: map[int]int{},
	}
	t.Cleanup(func() {
		for _, fn := range m.funcs {
			fn.Release()
		}
	})

	nextID := 1
	newHandle := func(kind string, samples int) js.Value {
		o := js.Global().Get("Object").New()
		o.Set("_id", nextID)
		o.Set("_kind", kind)
		o.Set("_samples", samples)
		nextID++
		return o
	}

	var (
		boundFBO     = js.Null()
		boundReadFBO = js.Null()
		boundDrawFBO = js.Null()
		boundRB      = js.Null()
		boundTex2D   = js.Null()
		boundBufs    = map[int]js.Value{}
		fboSamples   = map[int]int{}
		fboAtts      = map[[2]int]int{}
	)

	samplesOfFBO := func(fbo js.Value) int {
		if fbo.IsNull() || fbo.IsUndefined() {
			return 1
		}
		return max(fboSamples[fbo.Get("_id").Int()], 1)
	}

	setFn := func(name string, fn func(args []js.Value) any) {
		jf := js.FuncOf(func(_ js.Value, args []js.Value) any {
			return fn(args)
		})
		m.funcs = append(m.funcs, jf)
		m.val.Set(name, jf)
	}

	setFn("getExtension", func([]js.Value) any { return js.Null() })
	setFn("getError", func([]js.Value) any { return 0 })
	setFn("checkFramebufferStatus", func([]js.Value) any { return int(glFramebufferComplete) })
	setFn("isContextLost", func([]js.Value) any { return false })
	setFn("getParameter", func(args []js.Value) any {
		switch uint32(args[0].Int()) {
		case glMaxTextureSize:
			return 4096
		case glMax3DTextureSize:
			return 256
		case glMaxUniformBlockSize:
			return 16384
		case glMaxVertexAttribs:
			return 16
		case glUniformBufOffsetAlign:
			return 256
		}
		return 0
	})
	setFn("createFramebuffer", func([]js.Value) any { return newHandle("fbo", 1) })
	setFn("deleteFramebuffer", func([]js.Value) any { return nil })
	setFn("bindFramebuffer", func(args []js.Value) any {
		target := uint32(args[0].Int())
		fbo := args[1]
		switch target {
		case glReadFramebuffer:
			boundReadFBO = fbo
		case glDrawFramebuffer:
			boundDrawFBO = fbo
		default:
			boundFBO = fbo
			boundReadFBO = fbo
			boundDrawFBO = fbo
		}
		return nil
	})
	updateFBOSamples := func(fbo js.Value, att int, samples int) {
		if fbo.IsNull() || fbo.IsUndefined() {
			return
		}
		fid := fbo.Get("_id").Int()
		if att == int(glDepthStencilAttach) && samples == 0 {
			delete(fboAtts, [2]int{fid, int(glDepthAttachment)})
			delete(fboAtts, [2]int{fid, int(glDepthStencilAttach)})
		} else if samples == 0 {
			delete(fboAtts, [2]int{fid, att})
		} else {
			fboAtts[[2]int{fid, att}] = samples
		}
		cur := 1
		first := 0
		for k, s := range fboAtts {
			if k[0] != fid {
				continue
			}
			if first == 0 {
				first = s
				cur = s
			} else if s != first {
				m.invalidOps = append(m.invalidOps, fmt.Sprintf("FBO %d sample mismatch: %d vs %d", fid, first, s))
			}
		}
		fboSamples[fid] = cur
	}
	setFn("createTexture", func([]js.Value) any { return newHandle("tex", 1) })
	setFn("deleteTexture", func([]js.Value) any { return nil })
	setFn("activeTexture", func([]js.Value) any { return nil })
	setFn("bindTexture", func(args []js.Value) any {
		if uint32(args[0].Int()) == glTexture2D {
			boundTex2D = args[1]
		}
		return nil
	})
	setFn("texStorage2D", func([]js.Value) any { return nil })
	setFn("texStorage3D", func([]js.Value) any { return nil })
	setFn("texParameteri", func([]js.Value) any { return nil })
	setFn("copyTexSubImage2D", func([]js.Value) any {
		if !boundTex2D.IsNull() && !boundTex2D.IsUndefined() {
			m.copyTexCalls++
		}
		return nil
	})
	setFn("createRenderbuffer", func([]js.Value) any { return newHandle("rb", 1) })
	setFn("deleteRenderbuffer", func([]js.Value) any { return nil })
	setFn("bindRenderbuffer", func(args []js.Value) any { boundRB = args[1]; return nil })
	setFn("renderbufferStorage", func([]js.Value) any {
		if !boundRB.IsNull() && !boundRB.IsUndefined() {
			boundRB.Set("_samples", 1)
		}
		return nil
	})
	setFn("renderbufferStorageMultisample", func(args []js.Value) any {
		if !boundRB.IsNull() && !boundRB.IsUndefined() {
			boundRB.Set("_samples", max(args[1].Int(), 1))
		}
		return nil
	})
	targetFBO := func(target uint32) js.Value {
		switch target {
		case glReadFramebuffer:
			return boundReadFBO
		case glDrawFramebuffer:
			return boundDrawFBO
		default:
			return boundFBO
		}
	}
	setFn("framebufferTexture2D", func(args []js.Value) any {
		fbo := targetFBO(uint32(args[0].Int()))
		att := args[1].Int()
		tex := args[3]
		if tex.IsNull() || tex.IsUndefined() {
			updateFBOSamples(fbo, att, 0)
		} else {
			updateFBOSamples(fbo, att, 1)
		}
		return nil
	})
	setFn("framebufferTextureLayer", func(args []js.Value) any {
		fbo := targetFBO(uint32(args[0].Int()))
		att := args[1].Int()
		tex := args[2]
		if tex.IsNull() || tex.IsUndefined() {
			updateFBOSamples(fbo, att, 0)
		} else {
			updateFBOSamples(fbo, att, 1)
		}
		return nil
	})
	setFn("framebufferRenderbuffer", func(args []js.Value) any {
		fbo := targetFBO(uint32(args[0].Int()))
		att := args[1].Int()
		rb := args[3]
		if rb.IsNull() || rb.IsUndefined() {
			updateFBOSamples(fbo, att, 0)
		} else {
			updateFBOSamples(fbo, att, max(rb.Get("_samples").Int(), 1))
		}
		return nil
	})
	setFn("drawBuffers", func(args []js.Value) any {
		arr := args[0]
		n := arr.Length()
		bufs := make([]int, n)
		for i := range n {
			b := arr.Index(i).Int()
			bufs[i] = b
			if !boundDrawFBO.IsNull() && !boundDrawFBO.IsUndefined() {
				if b != int(glNone) && b != int(glColorAttachment0)+i {
					m.invalidOps = append(m.invalidOps, fmt.Sprintf("invalid WebGL2 drawBuffers[%d] = %#x", i, b))
				}
			}
		}
		m.drawBuffersLog = append(m.drawBuffersLog, bufs)
		return nil
	})
	setFn("readBuffer", func([]js.Value) any { return nil })
	setFn("blitFramebuffer", func(args []js.Value) any {
		rs := samplesOfFBO(boundReadFBO)
		ds := samplesOfFBO(boundDrawFBO)
		sx0, sy0, sx1, sy1 := args[0].Int(), args[1].Int(), args[2].Int(), args[3].Int()
		dx0, dy0, dx1, dy1 := args[4].Int(), args[5].Int(), args[6].Int(), args[7].Int()
		if ds > 1 {
			m.invalidOps = append(m.invalidOps, fmt.Sprintf("blitFramebuffer into multisampled DRAW_FRAMEBUFFER (%d samples)", ds))
		}
		if rs > 1 && (sx0 != dx0 || sy0 != dy0 || sx1 != dx1 || sy1 != dy1) {
			m.invalidOps = append(m.invalidOps, fmt.Sprintf("flipped/scaled blitFramebuffer from multisampled READ_FRAMEBUFFER (%d samples): (%d,%d,%d,%d)->(%d,%d,%d,%d)", rs, sx0, sy0, sx1, sy1, dx0, dy0, dx1, dy1))
		}
		var rid, did int
		rNull := boundReadFBO.IsNull() || boundReadFBO.IsUndefined()
		dNull := boundDrawFBO.IsNull() || boundDrawFBO.IsUndefined()
		if !rNull {
			rid = boundReadFBO.Get("_id").Int()
		}
		if !dNull {
			did = boundDrawFBO.Get("_id").Int()
		}
		m.blits = append(m.blits, mockJSBlit{
			readNull: rNull, drawNull: dNull, readID: rid, drawID: did,
			srcX0: sx0, srcY0: sy0, srcX1: sx1, srcY1: sy1,
			dstX0: dx0, dstY0: dy0, dstX1: dx1, dstY1: dy1,
			readSamples: rs, drawSamples: ds,
		})
		return nil
	})
	setFn("createShader", func([]js.Value) any { return newHandle("shader", 0) })
	setFn("shaderSource", func([]js.Value) any { return nil })
	setFn("compileShader", func([]js.Value) any { return nil })
	setFn("getShaderParameter", func([]js.Value) any { return true })
	setFn("getShaderInfoLog", func([]js.Value) any { return "" })
	setFn("deleteShader", func([]js.Value) any { return nil })
	setFn("createProgram", func([]js.Value) any { return newHandle("prog", 0) })
	setFn("attachShader", func([]js.Value) any { return nil })
	setFn("linkProgram", func([]js.Value) any { return nil })
	setFn("getProgramParameter", func([]js.Value) any { return true })
	setFn("getProgramInfoLog", func([]js.Value) any { return "" })
	setFn("deleteProgram", func([]js.Value) any { return nil })
	setFn("useProgram", func([]js.Value) any { return nil })
	setFn("getUniformBlockIndex", func([]js.Value) any { return 0 })
	setFn("uniformBlockBinding", func([]js.Value) any { return nil })
	setFn("getUniformLocation", func(args []js.Value) any {
		loc := newHandle("loc", 0)
		loc.Set("_name", args[1].String())
		return loc
	})
	setFn("uniform1i", func(args []js.Value) any {
		if !args[0].IsNull() && !args[0].IsUndefined() && args[0].Get("_name").String() == "nsgo_rows" {
			m.rows = args[1].Int()
		}
		return nil
	})
	setFn("createBuffer", func([]js.Value) any { return newHandle("buf", 0) })
	setFn("deleteBuffer", func([]js.Value) any { return nil })
	setFn("bindBuffer", func(args []js.Value) any {
		boundBufs[args[0].Int()] = args[1]
		return nil
	})
	setFn("bufferData", func(args []js.Value) any {
		target := args[0].Int()
		buf := boundBufs[target]
		if !buf.IsNull() && !buf.IsUndefined() {
			sz := 0
			if args[1].Type() == js.TypeNumber {
				sz = args[1].Int()
			} else if bl := args[1].Get("byteLength"); bl.Type() == js.TypeNumber {
				sz = bl.Int()
			}
			m.bufSizes[buf.Get("_id").Int()] = sz
		}
		return nil
	})
	setFn("bufferSubData", func([]js.Value) any { return nil })
	setFn("bindBufferBase", func(args []js.Value) any {
		if args[0].Int() == int(glUniformBuffer) {
			id := args[2].Get("_id").Int()
			m.uboBinds = append(m.uboBinds, mockJSBufferBind{
				target: args[0].Int(),
				slot:   args[1].Int(),
				bufID:  id,
				size:   m.bufSizes[id],
			})
		}
		return nil
	})
	setFn("bindBufferRange", func(args []js.Value) any {
		if args[0].Int() == int(glUniformBuffer) {
			id := args[2].Get("_id").Int()
			off := args[3].Int()
			sz := args[4].Int()
			if off+sz > m.bufSizes[id] {
				m.invalidOps = append(m.invalidOps, fmt.Sprintf("bindBufferRange(%d, %d) exceeds buffer size %d", off, sz, m.bufSizes[id]))
			}
			m.uboBinds = append(m.uboBinds, mockJSBufferBind{
				target: args[0].Int(),
				slot:   args[1].Int(),
				bufID:  id,
				offset: off,
				size:   sz,
				ranged: true,
			})
		}
		return nil
	})
	setFn("createVertexArray", func([]js.Value) any { return newHandle("vao", 0) })
	setFn("deleteVertexArray", func([]js.Value) any { return nil })
	setFn("bindVertexArray", func([]js.Value) any { return nil })
	setFn("bindSampler", func([]js.Value) any { return nil })
	setFn("viewport", func([]js.Value) any { return nil })
	setFn("depthRange", func([]js.Value) any { return nil })
	setFn("enable", func([]js.Value) any { return nil })
	setFn("disable", func([]js.Value) any { return nil })
	setFn("scissor", func([]js.Value) any { return nil })
	setFn("frontFace", func([]js.Value) any { return nil })
	setFn("cullFace", func([]js.Value) any { return nil })
	setFn("depthFunc", func([]js.Value) any { return nil })
	setFn("depthMask", func([]js.Value) any { return nil })
	setFn("polygonOffset", func([]js.Value) any { return nil })
	setFn("colorMask", func([]js.Value) any { return nil })
	setFn("blendFuncSeparate", func([]js.Value) any { return nil })
	setFn("blendEquationSeparate", func([]js.Value) any { return nil })
	setFn("blendColor", func([]js.Value) any { return nil })
	setFn("clearColor", func([]js.Value) any { return nil })
	setFn("clearDepth", func([]js.Value) any { return nil })
	setFn("clearStencil", func([]js.Value) any { return nil })
	setFn("clear", func([]js.Value) any { return nil })
	setFn("clearBufferfv", func([]js.Value) any { return nil })
	setFn("drawArrays", func([]js.Value) any {
		m.drawArraysFBONull = append(m.drawArraysFBONull, boundDrawFBO.IsNull() || boundDrawFBO.IsUndefined())
		return nil
	})

	return m
}

func TestWebGL2BackendSurfaceScratchYFlipAndMSAA(t *testing.T) {
	ir := samplePipelineIR()

	t.Run("single_sampled_load_store_flips_y_with_rows_down", func(t *testing.T) {
		m := newMockJSWebGL2(t)
		ctrl := NewController(1)
		ctrl.Width, ctrl.Height = 16, 12
		b := New(m.val, ctrl, func(*driver.GPUEvent) {}, Options{Shared: true})
		defer b.Destroy()
		b.MarkReady()

		b.Submit(driver.GPUFrame{
			Ops: []driver.GPUResourceOp{
				{Kind: driver.GPUOpCreateTexture, ID: 2, Texture: &driver.GPUTextureDesc{Width: 16, Height: 12, SampleCount: 1, Format: driver.GPUFormatDepth32Float, Usage: driver.GPUTextureRenderAttachment}},
				{Kind: driver.GPUOpCreatePipeline, ID: 1, Pipeline: &driver.GPUPipelineDesc{
					Vertex:       driver.GPUShaderStage{IR: ir, EntryPoint: "vs_main"},
					Fragment:     driver.GPUShaderStage{IR: ir, EntryPoint: "fs_main"},
					DepthStencil: &driver.GPUDepthStencilState{Format: driver.GPUFormatDepth32Float, DepthWrite: true, DepthCompare: driver.GPUCompareLess},
					Targets:      []driver.GPUColorTargetState{{Format: driver.GPUFormatRGBA8Unorm}},
				}},
			},
			Passes: []driver.GPUPass{{
				ColorAttachments: []driver.GPUColorAttachment{{Texture: 0, LoadOp: driver.GPULoadLoad, StoreOp: driver.GPUStoreStore}},
				DepthStencil:     &driver.GPUDepthStencilAttachment{Texture: 2, DepthLoadOp: driver.GPULoadClear, DepthStoreOp: driver.GPUStoreStore, ClearDepth: 1},
				Commands: []driver.GPUCommand{
					{Kind: driver.GPUCmdSetPipeline, ID: 1},
					{Kind: driver.GPUCmdDraw, U0: 3},
				},
			}},
		})

		if len(m.invalidOps) != 0 {
			t.Fatalf("WebGL2 invalid operations: %v", m.invalidOps)
		}
		if m.rows != glRowsDown {
			t.Errorf("nsgo_rows = %d, want %d (glRowsDown)", m.rows, glRowsDown)
		}
		if len(m.blits) != 2 {
			t.Fatalf("blits = %d, want 2 (%+v)", len(m.blits), m.blits)
		}
		loadBlit, storeBlit := m.blits[0], m.blits[1]
		if !loadBlit.readNull || loadBlit.drawNull || loadBlit.srcY0 != 12 || loadBlit.srcY1 != 0 || loadBlit.dstY0 != 0 || loadBlit.dstY1 != 12 {
			t.Errorf("load blit = %+v, want Y-flipped canvas(12..0) -> passFBO(0..12)", loadBlit)
		}
		if storeBlit.readNull || !storeBlit.drawNull || storeBlit.srcY0 != 12 || storeBlit.srcY1 != 0 || storeBlit.dstY0 != 0 || storeBlit.dstY1 != 12 {
			t.Errorf("store blit = %+v, want Y-flipped passFBO(12..0) -> canvas(0..12)", storeBlit)
		}
	})

	for _, depthSamples := range []int{1, 4} {
		t.Run(fmt.Sprintf("4x_view_with_%dx_depth", depthSamples), func(t *testing.T) {
			m := newMockJSWebGL2(t)
			ctrl := NewController(1)
			ctrl.Configure(driver.GPUViewConfig{SampleCount: 4})
			ctrl.Width, ctrl.Height = 16, 12
			b := New(m.val, ctrl, func(*driver.GPUEvent) {}, Options{})
			defer b.Destroy()
			b.MarkReady()

			b.Submit(driver.GPUFrame{
				Ops: []driver.GPUResourceOp{
					{Kind: driver.GPUOpCreateTexture, ID: 2, Texture: &driver.GPUTextureDesc{Width: 16, Height: 12, SampleCount: depthSamples, Format: driver.GPUFormatDepth32Float, Usage: driver.GPUTextureRenderAttachment}},
					{Kind: driver.GPUOpCreatePipeline, ID: 1, Pipeline: &driver.GPUPipelineDesc{
						Vertex:       driver.GPUShaderStage{IR: ir, EntryPoint: "vs_main"},
						Fragment:     driver.GPUShaderStage{IR: ir, EntryPoint: "fs_main"},
						DepthStencil: &driver.GPUDepthStencilState{Format: driver.GPUFormatDepth32Float, DepthWrite: true, DepthCompare: driver.GPUCompareLess},
						Targets:      []driver.GPUColorTargetState{{Format: driver.GPUFormatRGBA8Unorm}},
					}},
				},
				Passes: []driver.GPUPass{{
					ColorAttachments: []driver.GPUColorAttachment{{Texture: 0, LoadOp: driver.GPULoadLoad, StoreOp: driver.GPUStoreStore}},
					DepthStencil:     &driver.GPUDepthStencilAttachment{Texture: 2, DepthLoadOp: driver.GPULoadClear, DepthStoreOp: driver.GPUStoreStore, ClearDepth: 1},
					Commands: []driver.GPUCommand{
						{Kind: driver.GPUCmdSetPipeline, ID: 1},
						{Kind: driver.GPUCmdDraw, U0: 3},
					},
				}},
			})

			if len(m.invalidOps) != 0 {
				t.Fatalf("WebGL2 invalid operations: %v", m.invalidOps)
			}
			if m.rows != glRowsDown {
				t.Errorf("nsgo_rows = %d, want %d", m.rows, glRowsDown)
			}
			// A 1x depth texture has the pass draw into a texture of its own, which a second draw stores; a 4x one goes beside the view's samples, which nothing averages before the frame ends (#6723).
			draws, blits := []bool{false, false}, 4
			if depthSamples == 4 {
				draws, blits = []bool{false}, 2
			}
			if !slices.Equal(m.drawArraysFBONull, draws) {
				t.Errorf("drawArrays target null-FBO sequence = %v, want %v", m.drawArraysFBONull, draws)
			}
			if len(m.blits) != blits {
				t.Fatalf("%d blits, want %d (%+v)", len(m.blits), blits, m.blits)
			}
			resolve, show := m.blits[blits-2], m.blits[blits-1]
			if resolve.readSamples != 4 || resolve.drawNull || resolve.srcY0 != 0 || resolve.srcY1 != 12 {
				t.Errorf("resolve blit = %+v, want all 4 samples unflipped into a texture", resolve)
			}
			if show.readID != resolve.drawID || !show.drawNull || show.srcY0 != 12 || show.srcY1 != 0 || show.dstY0 != 0 || show.dstY1 != 12 {
				t.Errorf("last blit = %+v, want the texture %d flipped into the canvas", show, resolve.drawID)
			}
		})
	}

	t.Run("mrt_surface_at_slot_1_uses_ordered_draw_buffers", func(t *testing.T) {
		m := newMockJSWebGL2(t)
		ctrl := NewController(1)
		ctrl.Width, ctrl.Height = 8, 8
		b := New(m.val, ctrl, func(*driver.GPUEvent) {}, Options{Shared: true})
		defer b.Destroy()
		b.MarkReady()

		b.Submit(driver.GPUFrame{
			Ops: []driver.GPUResourceOp{
				{Kind: driver.GPUOpCreateTexture, ID: 3, Texture: &driver.GPUTextureDesc{Width: 8, Height: 8, SampleCount: 1, Format: driver.GPUFormatRGBA8Unorm, Usage: driver.GPUTextureRenderAttachment}},
			},
			Passes: []driver.GPUPass{{
				ColorAttachments: []driver.GPUColorAttachment{
					{Texture: 3, LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore},
					{Texture: 0, LoadOp: driver.GPULoadLoad, StoreOp: driver.GPUStoreStore},
				},
			}},
		})

		if len(m.invalidOps) != 0 {
			t.Fatalf("WebGL2 invalid operations: %v", m.invalidOps)
		}
		foundSlot1Load := false
		for _, db := range m.drawBuffersLog {
			if slices.Equal(db, []int{int(glNone), int(glColorAttachment0 + 1)}) {
				foundSlot1Load = true
			}
		}
		if !foundSlot1Load {
			t.Errorf("drawBuffersLog = %v, expected [GL_NONE, GL_COLOR_ATTACHMENT1] during slot 1 LoadOp Load", m.drawBuffersLog)
		}
	})
}

// What a context without extensions tells the backend reaches the ready event as the baseline that nsgotest.NoGPUCompute has.
func TestReadyWithoutExtensionsReportsTheTestedBaseline(t *testing.T) {
	m := newMockJSWebGL2(t)
	ctrl := NewController(1)
	ctrl.Width, ctrl.Height = 16, 12
	b := New(m.val, ctrl, func(*driver.GPUEvent) {}, Options{Shared: true})
	defer b.Destroy()
	ev := b.MarkReady()

	want := driver.BaselineGLES3GPUFeatures()
	want.IndirectFirstInstance = true
	if !reflect.DeepEqual(ev.Features, want) {
		t.Errorf("features = %+v\nwant %+v", ev.Features, want)
	}
	if got := ev.Limits.MaxColorAttachments; got != driver.BaselineGLES3GPULimits().MaxColorAttachments {
		t.Errorf("MaxColorAttachments = %d", got)
	}
}

func TestWebGL2ExactSizeUniformBufferPaddingAndBindRange(t *testing.T) {
	prog, err := wgsl.CompilePipeline(`
struct Tiny { x: f32, y: f32 }
@group(0) @binding(0) var<uniform> u0: Tiny;
@group(0) @binding(1) var<uniform> u1: mat3x2<f32>;
@group(0) @binding(2) var<uniform> u2: Tiny;

@vertex fn vs_main(@builtin(vertex_index) i: u32) -> @builtin(position) vec4<f32> {
	return vec4<f32>(f32(i), 0.0, 0.0, 1.0);
}
@fragment fn fs_main() -> @location(0) vec4<f32> {
	let v = u1 * vec3<f32>(u0.x, u0.y, u2.x);
	return vec4<f32>(v, u2.y, 1.0);
}
`)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}

	m := newMockJSWebGL2(t)
	ctrl := NewController(1)
	ctrl.Width, ctrl.Height = 8, 8
	b := New(m.val, ctrl, func(*driver.GPUEvent) {}, Options{Shared: true})
	defer b.Destroy()
	b.MarkReady()

	b.Submit(driver.GPUFrame{
		Ops: []driver.GPUResourceOp{
			{Kind: driver.GPUOpCreateBuffer, ID: 1, Buffer: &driver.GPUBufferDesc{Size: 8, Usage: driver.GPUBufferUniform, Data: make([]byte, 8)}},
			{Kind: driver.GPUOpCreateBuffer, ID: 2, Buffer: &driver.GPUBufferDesc{Size: 24, Usage: driver.GPUBufferUniform, Data: make([]byte, 24)}},
			{Kind: driver.GPUOpCreateBuffer, ID: 3, Buffer: &driver.GPUBufferDesc{Size: 264, Usage: driver.GPUBufferUniform, Data: make([]byte, 264)}},
			{Kind: driver.GPUOpCreateBindGroupLayout, ID: 4, BindGroupLayout: &driver.GPUBindGroupLayoutDesc{
				Entries: []driver.GPUBindGroupLayoutEntry{
					{Binding: 0, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingUniform},
					{Binding: 1, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingUniform},
					{Binding: 2, Visibility: driver.GPUStageFragment, Type: driver.GPUBindingUniform, HasDynamicOffset: true},
				},
			}},
			{Kind: driver.GPUOpCreateBindGroup, ID: 5, BindGroup: &driver.GPUBindGroupDesc{
				Layout: 4,
				Entries: []driver.GPUBindGroupEntry{
					{Binding: 0, Buffer: 1},
					{Binding: 1, Buffer: 2},
					{Binding: 2, Buffer: 3, Offset: 0, Size: 8},
				},
			}},
			{Kind: driver.GPUOpCreatePipeline, ID: 6, Pipeline: &driver.GPUPipelineDesc{
				Vertex:   driver.GPUShaderStage{IR: prog.IR, EntryPoint: "vs_main"},
				Fragment: driver.GPUShaderStage{IR: prog.IR, EntryPoint: "fs_main"},
				Layouts:  []driver.GPUID{4},
				Targets:  []driver.GPUColorTargetState{{Format: driver.GPUFormatRGBA8Unorm}},
			}},
		},
		Passes: []driver.GPUPass{{
			ColorAttachments: []driver.GPUColorAttachment{{LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore}},
			Commands: []driver.GPUCommand{
				{Kind: driver.GPUCmdSetPipeline, ID: 6},
				{Kind: driver.GPUCmdSetBindGroup, Slot: 0, ID: 5, DynamicOffsets: []uint32{256}},
				{Kind: driver.GPUCmdDraw, U0: 3},
			},
		}},
	})

	if len(m.invalidOps) != 0 {
		t.Fatalf("WebGL2 invalid operations: %v", m.invalidOps)
	}
	if len(m.uboBinds) < 3 {
		t.Fatalf("uboBinds = %+v, want at least 3", m.uboBinds)
	}
	// Slot 0: 8-byte Tiny padded to 16; Slot 1: 24-byte mat3x2 padded to 32; Slot 2: 8-byte dynamic slice at 256 padded to 16 in 272-byte backing buffer.
	if m.uboBinds[0].ranged || m.uboBinds[0].size != 16 {
		t.Errorf("uboBinds[0] = %+v, want base size 16", m.uboBinds[0])
	}
	if m.uboBinds[1].ranged || m.uboBinds[1].size != 32 {
		t.Errorf("uboBinds[1] = %+v, want base size 32", m.uboBinds[1])
	}
	if !m.uboBinds[2].ranged || m.uboBinds[2].offset != 256 || m.uboBinds[2].size != 16 {
		t.Errorf("uboBinds[2] = %+v, want ranged offset 256 padded size 16", m.uboBinds[2])
	}
}

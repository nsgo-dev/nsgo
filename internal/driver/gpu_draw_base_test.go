package driver

import (
	"encoding/binary"
	"reflect"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// drawBaseBackend runs the buffer operations, copies and draws of lowered frames as an OpenGL backend does, and notes what each draw's vertex shader reads from its uniform block.
type drawBaseBackend struct {
	t       *testing.T
	buffers map[GPUID][]byte
	bases   [][2]uint32 // the base vertex and first instance each draw read
	args    [][]uint32  // the arguments of each indirect draw
	writes  int         // how often the buffer of bases was written or made
}

func (b *drawBaseBackend) run(f GPUFrame) {
	for _, op := range f.Ops {
		switch op.Kind {
		case GPUOpCreateBuffer:
			if b.buffers[op.ID] != nil {
				b.t.Errorf("buffer %#x is made twice", op.ID)
			}
			b.buffers[op.ID] = append(slices.Clone(op.Buffer.Data), make([]byte, int(op.Buffer.Size)-len(op.Buffer.Data))...)
		case GPUOpDestroyBuffer:
			delete(b.buffers, op.ID)
		case GPUOpWriteBuffer:
			copy(b.buffers[op.ID][op.Offset:], op.Data)
		default:
			continue
		}
		if op.ID == gpuDrawBaseBuffer {
			b.writes++
		}
	}
	copies := f.Copies
	for i, pass := range f.Passes {
		for ; len(copies) > 0 && copies[0].PassIndex <= i; copies = copies[1:] {
			c := copies[0]
			copy(b.buffers[c.DstID][c.DstOffset:c.DstOffset+c.Size], b.buffers[c.SrcID][c.SrcOffset:])
		}
		if pass.IsCompute {
			continue
		}
		var base []byte
		for _, c := range pass.Commands {
			words := 0
			switch c.Kind {
			case GPUCmdSetBindGroup:
				if c.Slot == shaderir.DrawBaseGroup {
					base = b.buffers[gpuDrawBaseBuffer][c.DynamicOffsets[0]:]
				}
				continue
			case GPUCmdDrawIndirect:
				words = 4
			case GPUCmdDrawIndexedIndirect:
				words = 5
			case GPUCmdDraw, GPUCmdDrawIndexed, GPUCmdDrawInstanced, GPUCmdDrawIndexedInstanced:
			default:
				continue
			}
			got := [2]uint32{^uint32(0), ^uint32(0)}
			if base != nil {
				got = [2]uint32{binary.LittleEndian.Uint32(base), binary.LittleEndian.Uint32(base[4:])}
			}
			b.bases = append(b.bases, got)
			if words > 0 {
				var args []uint32
				for w := range words {
					args = append(args, binary.LittleEndian.Uint32(b.buffers[c.ID][int(c.Offset)+4*w:]))
				}
				b.args = append(b.args, args)
			}
		}
	}
}

func drawBasePipeline(id GPUID, step GPUVertexStepMode, reads ...shaderir.StageBuiltin) GPUResourceOp {
	p := &shaderir.Program{}
	p.VertexFunc.Block = &shaderir.Block{}
	for _, b := range reads {
		p.VertexFunc.Block.Stmts = append(p.VertexFunc.Block.Stmts, shaderir.Stmt{Type: shaderir.ExprStmt, Exprs: []shaderir.Expr{{Type: shaderir.BuiltinInput, Index: int(b)}}})
	}
	return GPUResourceOp{Kind: GPUOpCreatePipeline, ID: id, Pipeline: &GPUPipelineDesc{Vertex: GPUShaderStage{IR: p}, VertexBuffers: []GPUVertexBufferLayout{{Stride: 4, StepMode: step}}}}
}

func TestGPUDrawBasesReachEveryDraw(t *testing.T) {
	const pipe, args, staging GPUID = 1, 2, 3
	var argData []byte
	for _, a := range []uint32{3, 2, 15, 9, 3, 2, 3, 18, 11} {
		argData = binary.LittleEndian.AppendUint32(argData, a)
	}
	draws := []GPUCommand{
		{Kind: GPUCmdSetPipeline, ID: pipe},
		{Kind: GPUCmdDraw, U0: 3, U1: 6},
		{Kind: GPUCmdDrawIndexed, U0: 3, U1: 3, I0: -3},
		{Kind: GPUCmdDrawInstanced, U0: 3, U1: 2, U2: 9, U3: 5},
		{Kind: GPUCmdDrawIndexedInstanced, U0: 3, U1: 2, U2: 3, I0: 12, U3: 7},
		{Kind: GPUCmdDrawIndirect, ID: args},
		{Kind: GPUCmdDrawIndexedIndirect, ID: args, Offset: 16},
	}
	const minus3 = ^uint32(2)
	for _, tc := range []struct {
		name  string
		d     GPUDrawBases
		step  GPUVertexStepMode
		bases [][2]uint32
		first [2]uint32 // the first instances the indirect draws' own arguments keep
	}{
		{"OpenGL 4.2", GPUDrawBases{}, GPUStepVertex, [][2]uint32{{}, {}, {0, 5}, {0, 7}, {0, 9}, {0, 11}}, [2]uint32{9, 11}},
		{"OpenGL 4.0", GPUDrawBases{NoIndirectFirstInstance: true}, GPUStepVertex, [][2]uint32{{}, {}, {0, 5}, {0, 7}, {0, 9}, {0, 11}}, [2]uint32{}},
		{"OpenGL ES", GPUDrawBases{ES: true, NoIndirectFirstInstance: true}, GPUStepVertex, [][2]uint32{{}, {minus3, 0}, {0, 5}, {12, 7}, {0, 9}, {0, 11}}, [2]uint32{}},
		{"OpenGL ES with base instances, instanced vertices", GPUDrawBases{ES: true}, GPUStepInstance, [][2]uint32{{}, {minus3, 0}, {0, 5}, {12, 7}, {0, 9}, {0, 11}}, [2]uint32{9, 11}},
		{"WebGL 2", GPUDrawBases{ES: true, DecodesIndirect: true}, GPUStepVertex, [][2]uint32{{}, {minus3, 0}, {0, 5}, {12, 7}, {0, 9}, {18, 11}}, [2]uint32{9, 11}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := &drawBaseBackend{t: t, buffers: map[GPUID][]byte{}}
			lower := func(f GPUFrame) GPUFrame {
				lowered, refused := tc.d.Lower(f)
				if refused {
					t.Error("draws were refused")
				}
				return lowered
			}
			check := func(what string) {
				t.Helper()
				if !slices.Equal(b.bases, tc.bases) {
					t.Errorf("%s: bases %d, want %d", what, b.bases, tc.bases)
				}
				want := [][]uint32{{3, 2, 15, tc.first[0]}, {3, 2, 3, 18, tc.first[1]}}
				if !reflect.DeepEqual(b.args, want) {
					t.Errorf("%s: indirect arguments %d, want %d", what, b.args, want)
				}
				b.bases, b.args = nil, nil
			}
			frame := GPUFrame{
				Ops: []GPUResourceOp{
					drawBasePipeline(pipe, tc.step, shaderir.BuiltinVertexIndex, shaderir.BuiltinInstanceIndex),
					{Kind: GPUOpCreateBuffer, ID: args, Buffer: &GPUBufferDesc{Size: uint64(len(argData)), Usage: GPUBufferIndirect | GPUBufferCopyDst}},
					{Kind: GPUOpCreateBuffer, ID: staging, Buffer: &GPUBufferDesc{Size: uint64(len(argData)), Usage: GPUBufferCopySrc, Data: argData}},
				},
				Copies: []GPUCopyOp{
					{Kind: GPUCopyBufferToBuffer, PassIndex: 1, SrcID: staging, DstID: args, Size: uint64(len(argData))},
					{Kind: GPUCopyBufferToBuffer, PassIndex: 2, SrcID: args, DstID: staging, Size: 4},
				},
				Passes: []GPUPass{{IsCompute: true, Commands: draws}, {Commands: draws}},
			}
			copies, passes := slices.Clone(frame.Copies), slices.Clone(frame.Passes)
			b.run(lower(frame))
			check("first frame")
			if !reflect.DeepEqual(frame.Copies, copies) || !reflect.DeepEqual(frame.Passes, passes) || !slices.EqualFunc(draws, passes[0].Commands, func(a, b GPUCommand) bool { return reflect.DeepEqual(a, b) }) {
				t.Error("Lower changed the frame it was given")
			}
			b.run(lower(GPUFrame{Passes: []GPUPass{{Commands: draws}}}))
			check("second frame")

			// More bases than the buffer has room for make it anew, once.
			var many []GPUCommand
			for i := range uint32(40) {
				many = append(many, GPUCommand{Kind: GPUCmdDrawInstanced, U0: 3, U1: 1, U3: i})
			}
			b.writes = 0
			for range 3 {
				b.run(lower(GPUFrame{Passes: []GPUPass{{Commands: append(draws[:1:1], many...)}}}))
				for i, base := range b.bases {
					if base != [2]uint32{0, uint32(i)} {
						t.Fatalf("draw %d of 40 reads %d", i, base)
					}
				}
				b.bases = nil
			}
			if b.writes != 2 { // one to destroy it, one to make it
				t.Errorf("three equal frames made or wrote the buffer %d times, want 2", b.writes)
			}

			// A backend that lost its objects gets the buffer again.
			delete(b.buffers, gpuDrawBaseBuffer)
			tc.d.Lost()
			b.run(lower(GPUFrame{Ops: []GPUResourceOp{{Kind: GPUOpDestroyPipeline, ID: pipe}}, Passes: []GPUPass{{Commands: draws}}}))
			check("frame after a loss")
			if !tc.d.Idle() {
				t.Error("not idle with its pipeline destroyed")
			}
		})
	}
}

// TestGPUDrawBasesLeaveOtherFramesAlone checks that a frame of pipelines that need no base comes back as it is.
func TestGPUDrawBasesLeaveOtherFramesAlone(t *testing.T) {
	for _, tc := range []struct {
		name string
		d    GPUDrawBases
		op   GPUResourceOp
	}{
		{"no index", GPUDrawBases{ES: true}, drawBasePipeline(1, GPUStepInstance)},
		{"vertex_index on desktop OpenGL", GPUDrawBases{}, drawBasePipeline(1, GPUStepVertex, shaderir.BuiltinVertexIndex)},
		{"no draw", GPUDrawBases{}, drawBasePipeline(2, GPUStepVertex, shaderir.BuiltinInstanceIndex)},
	} {
		f := GPUFrame{Ops: []GPUResourceOp{tc.op}, Passes: []GPUPass{{Commands: []GPUCommand{{Kind: GPUCmdSetPipeline, ID: 1}, {Kind: GPUCmdDrawIndexedInstanced, U0: 3, U1: 1, I0: 4, U3: 5}, {Kind: GPUCmdDrawIndirect, ID: 9}}}}}
		got, refused := tc.d.Lower(f)
		if refused || len(got.Ops) != 1 || len(got.Copies) != 0 || &got.Passes[0] != &f.Passes[0] {
			t.Errorf("%s: %d operations, %d copies", tc.name, len(got.Ops), len(got.Copies))
		}
	}
}

// TestGPUDrawBasesRefuseWhatOpenGLCannotDraw checks that an indirect draw is left out, and said to be, when its first instance would reach either the shader's index or the vertex buffers but not both.
func TestGPUDrawBasesRefuseWhatOpenGLCannotDraw(t *testing.T) {
	d := GPUDrawBases{ES: true, NoIndirectFirstInstance: true}
	f := GPUFrame{
		Ops: []GPUResourceOp{drawBasePipeline(1, GPUStepInstance, shaderir.BuiltinInstanceIndex), drawBasePipeline(2, GPUStepInstance, shaderir.BuiltinVertexIndex)},
		Passes: []GPUPass{{Commands: []GPUCommand{
			{Kind: GPUCmdSetPipeline, ID: 1}, {Kind: GPUCmdDrawIndirect, ID: 9},
			{Kind: GPUCmdSetPipeline, ID: 2}, {Kind: GPUCmdDrawIndexedIndirect, ID: 9},
		}}},
	}
	got, refused := d.Lower(f)
	var kinds []GPUCommandKind
	for _, c := range got.Passes[0].Commands {
		kinds = append(kinds, c.Kind)
	}
	if want := []GPUCommandKind{GPUCmdSetPipeline, GPUCmdSetPipeline, GPUCmdSetBindGroup, GPUCmdDrawIndexedIndirect}; !refused || !slices.Equal(kinds, want) || len(got.Copies) != 0 {
		t.Errorf("refused %t, commands %v, %d copies, want true, %v and none", refused, kinds, len(got.Copies), want)
	}
}

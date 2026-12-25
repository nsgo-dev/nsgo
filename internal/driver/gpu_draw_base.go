package driver

import (
	"bytes"
	"encoding/binary"
	"slices"

	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// GPUDrawBases hands OpenGL's vertex shaders the base vertex and first instance of each draw, which gl_VertexID and gl_InstanceID leave out, through the uniform block of shaderir.DrawBaseGroup. It rewrites a device's frames into ones that bind a buffer of its own there with ordinary commands, so a backend, and an Android runtime older than it, needs nothing more to draw them. Only draws of pipelines that read such an index change.
//
// The zero value is for a desktop OpenGL that takes a first instance in an indirect draw's arguments (4.2).
type GPUDrawBases struct {
	// ES is OpenGL ES or WebGL 2, whose backends add a direct draw's base vertex to its vertex buffers' offsets, where gl_VertexID misses it.
	ES bool
	// NoIndirectFirstInstance is an OpenGL whose indirect draws need a zero where others read the first instance: what a draw does with another is undefined, and gl_InstanceID may count from it.
	NoIndirectFirstInstance bool
	// DecodesIndirect is a backend that reads an indirect draw's arguments itself and draws them as a direct draw's (WebGL 2).
	DecodesIndirect bool

	pipelines map[GPUID]gpuIndexReads
	slots     int    // how many the buffer has, 0 before it is made
	written   []byte // what the buffer holds, nil when only the GPU knows
}

// gpuIndexReads is which indexes a pipeline's vertex stage reads that need a draw's base, and whether it has vertex buffers that step by instance.
type gpuIndexReads struct{ vertex, instance, stepsInstances bool }

const (
	// These IDs are past any a device counts up to.
	gpuDrawBaseBuffer GPUID = 1<<63 + iota
	gpuDrawBaseLayout
	gpuDrawBaseBindGroup

	// A slot is one offset of the bind group: the block's base vertex and first instance, then room for the arguments of an indirect draw, which end at gpuDrawBaseArgsEnd with the first instance.
	gpuDrawBaseSlot    = 256
	gpuDrawBaseSize    = 16
	gpuDrawBaseArgsEnd = 36
)

// GPUDrawBaseRefused is the GPUErrorUnsupported message of a frame Lower took draws out of.
const GPUDrawBaseRefused = "a pipeline that reads instance_index and has vertex buffers that step by instance cannot draw indirectly on this OpenGL, which has no first instance for indirect draws: draw it directly, or read what steps by instance from a buffer at instance_index"

// Lower returns frame with what its draws need, sharing everything it does not change, and whether it left out draws whose first instance this OpenGL cannot give both the shader and the vertex buffers. Frames must come in the order the backend runs them.
func (d *GPUDrawBases) Lower(frame GPUFrame) (lowered GPUFrame, refused bool) {
	var destroyed []GPUID
	for _, op := range frame.Ops {
		switch op.Kind {
		case GPUOpCreatePipeline:
			if op.Pipeline == nil || op.Pipeline.Vertex.IR == nil {
				continue
			}
			reads := gpuIndexReads{
				vertex:   d.ES && op.Pipeline.Vertex.IR.VertexReads(shaderir.BuiltinVertexIndex),
				instance: op.Pipeline.Vertex.IR.VertexReads(shaderir.BuiltinInstanceIndex),
			}
			if reads == (gpuIndexReads{}) {
				delete(d.pipelines, op.ID)
				continue
			}
			reads.stepsInstances = slices.ContainsFunc(op.Pipeline.VertexBuffers, func(b GPUVertexBufferLayout) bool { return b.StepMode == GPUStepInstance })
			if d.pipelines == nil {
				d.pipelines = map[GPUID]gpuIndexReads{}
			}
			d.pipelines[op.ID] = reads
		case GPUOpDestroyPipeline:
			destroyed = append(destroyed, op.ID)
		}
	}
	if len(d.pipelines) == 0 {
		return frame, false
	}
	l := gpuDrawBaseLowering{GPUDrawBases: d, direct: map[[2]uint32]int{}}
	passes := frame.Passes
	for i, pass := range frame.Passes {
		if pass.IsCompute {
			continue
		}
		if commands := l.commands(i, pass.Commands); commands != nil {
			if &passes[0] == &frame.Passes[0] {
				passes = slices.Clone(passes)
			}
			passes[i].Commands = commands
		}
	}
	for _, id := range destroyed {
		delete(d.pipelines, id)
	}
	frame.Passes = passes
	if len(l.data) == 0 {
		return frame, l.refused
	}
	if n := len(l.data) / gpuDrawBaseSlot; n > d.slots {
		slots := max(d.slots, 4)
		for slots < n {
			slots *= 2
		}
		var ops []GPUResourceOp
		if d.slots > 0 {
			ops = append(ops, GPUResourceOp{Kind: GPUOpDestroyBindGroup, ID: gpuDrawBaseBindGroup}, GPUResourceOp{Kind: GPUOpDestroyBindGroupLayout, ID: gpuDrawBaseLayout}, GPUResourceOp{Kind: GPUOpDestroyBuffer, ID: gpuDrawBaseBuffer})
		}
		d.slots = slots
		usage := GPUBufferUniform | GPUBufferCopyDst
		if d.NoIndirectFirstInstance {
			usage |= GPUBufferIndirect
		}
		l.data = append(l.data, make([]byte, slots*gpuDrawBaseSlot-len(l.data))...)
		frame.Ops = slices.Concat(ops, []GPUResourceOp{
			{Kind: GPUOpCreateBuffer, ID: gpuDrawBaseBuffer, Buffer: &GPUBufferDesc{Label: "nsgo draw bases", Size: uint64(len(l.data)), Usage: usage, Data: l.data}},
			{Kind: GPUOpCreateBindGroupLayout, ID: gpuDrawBaseLayout, BindGroupLayout: &GPUBindGroupLayoutDesc{Entries: []GPUBindGroupLayoutEntry{{Visibility: GPUStageVertex, Type: GPUBindingUniform, HasDynamicOffset: true}}}},
			{Kind: GPUOpCreateBindGroup, ID: gpuDrawBaseBindGroup, BindGroup: &GPUBindGroupDesc{Layout: gpuDrawBaseLayout, Entries: []GPUBindGroupEntry{{Buffer: gpuDrawBaseBuffer, Size: gpuDrawBaseSize}}}},
		}, frame.Ops)
	} else if !bytes.HasPrefix(d.written, l.data) {
		frame.Ops = slices.Concat(frame.Ops, []GPUResourceOp{{Kind: GPUOpWriteBuffer, ID: gpuDrawBaseBuffer, Data: l.data}})
	} else {
		l.data = d.written
	}
	d.written = l.data
	if len(l.copies) > 0 {
		d.written = nil
		// A pass's own copies come last, as one may write the arguments.
		frame.Copies = slices.Concat(frame.Copies, l.copies)
		slices.SortStableFunc(frame.Copies, func(a, b GPUCopyOp) int { return a.PassIndex - b.PassIndex })
	}
	return frame, l.refused
}

// Lost forgets the buffer, which is made again: the backend lost its objects, or never ran the last frame Lower returned.
func (d *GPUDrawBases) Lost() { d.slots, d.written = 0, nil }

// Idle reports whether no pipeline needs a base, so a new GPUDrawBases would do as well.
func (d *GPUDrawBases) Idle() bool { return len(d.pipelines) == 0 }

// gpuDrawBaseLowering is one frame's data for the buffer and the copies that complete it.
type gpuDrawBaseLowering struct {
	*GPUDrawBases
	data    []byte
	copies  []GPUCopyOp
	direct  map[[2]uint32]int // the slot of each base vertex and first instance
	refused bool
}

// commands returns the commands of pass with a bind group before each draw whose base differs from the last one's and without the draws it refuses, or nil when it changes nothing.
func (l *gpuDrawBaseLowering) commands(pass int, commands []GPUCommand) []GPUCommand {
	var out []GPUCommand
	var reads gpuIndexReads
	bound := -1
	for i, c := range commands {
		slot, refused := -1, false
		switch c.Kind {
		case GPUCmdSetPipeline:
			reads = l.pipelines[c.ID]
		case GPUCmdDraw, GPUCmdDrawIndexed, GPUCmdDrawInstanced, GPUCmdDrawIndexedInstanced:
			// Only indexed draws set I0, the base vertex, and only instanced ones U3, the first instance.
			if reads != (gpuIndexReads{}) {
				slot = l.directSlot(reads, c.I0, c.U3)
			}
		case GPUCmdDrawIndirect, GPUCmdDrawIndexedIndirect:
			if reads.instance && reads.stepsInstances && l.NoIndirectFirstInstance {
				refused = true
				l.refused = true
			} else if reads != (gpuIndexReads{}) {
				slot = l.indirectSlot(reads, pass, &c)
			}
		}
		if slot >= 0 || refused {
			if out == nil {
				out = append(make([]GPUCommand, 0, len(commands)+4), commands[:i]...)
			}
			if slot != bound && !refused {
				bound = slot
				out = append(out, GPUCommand{Kind: GPUCmdSetBindGroup, Slot: shaderir.DrawBaseGroup, ID: gpuDrawBaseBindGroup, DynamicOffsets: []uint32{uint32(slot * gpuDrawBaseSlot)}})
			}
		}
		if out != nil && !refused {
			out = append(out, c)
		}
	}
	return out
}

func (l *gpuDrawBaseLowering) newSlot() int {
	l.data = append(l.data, make([]byte, gpuDrawBaseSlot)...)
	return len(l.data)/gpuDrawBaseSlot - 1
}

func (l *gpuDrawBaseLowering) directSlot(reads gpuIndexReads, baseVertex int32, firstInstance uint32) int {
	var base [2]uint32
	if reads.vertex {
		base[0] = uint32(baseVertex)
	}
	if reads.instance {
		base[1] = firstInstance
	}
	slot, ok := l.direct[base]
	if !ok {
		slot = l.newSlot()
		l.direct[base] = slot
		at := l.data[slot*gpuDrawBaseSlot:]
		binary.LittleEndian.PutUint32(at, base[0])
		binary.LittleEndian.PutUint32(at[4:], base[1])
	}
	return slot
}

// indirectSlot fills a slot from the arguments of c on the GPU, before the pass, during which they cannot change.
func (l *gpuDrawBaseLowering) indirectSlot(reads gpuIndexReads, pass int, c *GPUCommand) int {
	size := uint64(16)
	indexed := c.Kind == GPUCmdDrawIndexedIndirect
	if indexed {
		size = 20
	}
	// OpenGL itself adds an indirect draw's base vertex to gl_VertexID.
	vertex := reads.vertex && indexed && l.DecodesIndirect
	if !reads.instance && !vertex {
		return l.directSlot(gpuIndexReads{}, 0, 0)
	}
	slot := l.newSlot()
	at := uint64(slot * gpuDrawBaseSlot)
	copyArgs := func(from, to, n uint64) {
		l.copies = append(l.copies, GPUCopyOp{Kind: GPUCopyBufferToBuffer, PassIndex: pass, SrcID: c.ID, SrcOffset: c.Offset + from, DstID: gpuDrawBaseBuffer, DstOffset: at + to, Size: n})
	}
	if vertex {
		copyArgs(size-8, 0, 4)
	}
	if reads.instance {
		copyArgs(size-4, 4, 4)
		if l.NoIndirectFirstInstance {
			// Draw from a copy that keeps the slot's zero for a first instance.
			copyArgs(0, gpuDrawBaseArgsEnd-size, size-4)
			c.ID, c.Offset = gpuDrawBaseBuffer, at+gpuDrawBaseArgsEnd-size
		}
	}
	return slot
}

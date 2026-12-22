package driver

import (
	"hash/maphash"
	"math"
	"slices"

	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// ShaderPaint is a compiled program with the values of its uniforms and
// the images it reads, which a drawing shades with (DrawShader,
// SetShader). core's ShaderProgram.Paint makes one; the zero ShaderPaint
// shades nothing.
type ShaderPaint struct{ s *Shader }

// NewShaderPaint returns the paint of s, which the drawing never changes.
func NewShaderPaint(s *Shader) ShaderPaint { return ShaderPaint{s} }

// PaintShader returns what p shades with, nil for the zero paint: a
// function rather than a method, so the public API reaches no Shader.
func PaintShader(p ShaderPaint) *Shader { return p.s }

// WriteHash writes what p shades with into h, for caches of what a
// drawing draws: its program, by the source it was compiled from, its role
// and pictures, its uniforms' lanes, the animated nodes that drive them,
// and its images as ImageSource.Key names them with their Size and Scales.
// Paints of the same program, uniforms and images write the same; the zero
// paint writes what no other does.
func (p ShaderPaint) WriteHash(h *maphash.Hash) {
	s := p.s
	if s == nil {
		maphash.WriteComparable(h, uint8(0))
		return
	}
	// A program compiled from source is named by it, so another paint of
	// the same source hashes the same and a program collected and another
	// allocated at its address does not.
	if s.Program != nil && s.Program.IR != nil && s.Program.IR.SourceID != (shaderir.SourceID{}) {
		maphash.WriteComparable(h, uint8(1))
		maphash.WriteComparable(h, s.Program.IR.SourceID)
		maphash.WriteComparable(h, s.Program.WGSL)
	} else {
		maphash.WriteComparable(h, uint8(2))
		maphash.WriteComparable(h, s.Program)
	}
	maphash.WriteComparable(h, s.Role)
	maphash.WriteComparable(h, s.Pictures)
	maphash.WriteComparable(h, math.Float64bits(s.Overflow))
	maphash.WriteComparable(h, s.Running)
	maphash.WriteComparable(h, s.Backwards)
	maphash.WriteComparable(h, len(s.Lanes))
	for _, v := range s.Lanes {
		maphash.WriteComparable(h, math.Float64bits(v))
	}
	maphash.WriteComparable(h, len(s.Nodes))
	for _, n := range s.Nodes {
		maphash.WriteComparable(h, n)
	}
	maphash.WriteComparable(h, len(s.Images))
	for _, img := range s.Images {
		key := img.Key()
		maphash.WriteComparable(h, len(key))
		h.WriteString(key)
		maphash.WriteComparable(h, img.Size)
		maphash.WriteComparable(h, img.Scales)
	}
}

// DrawShader runs paint's program for the pixels the rectangle x, y, w, h covers, under the transform, the clip, the alpha and the composite operator, in the drawing's order. The program reads pos in points from the rectangle's top left corner, dst the same point in pixels, rectSize the rectangle's size and pixelScale the pixels a point of it covers. Where canvases have no GPU path, which core.Env.SupportsCanvasShaders reports, it draws nothing.
func (d *Drawing) DrawShader(paint ShaderPaint, x, y, w, h float32) *Drawing {
	if paint.s == nil || w <= 0 || h <= 0 {
		return d
	}
	return d.op(DrawOp{Kind: DrawShader, Shader: paint, X: x, Y: y, W: w, H: h})
}

// SetShader shades the images later DrawImage, DrawImageIn, DrawImageFrom, DrawAtlas and DrawVertices calls draw with paint, until ClearShader: the image drawn is the program's image0, the paint's own images image1 on, pos is the point of image0 in its points, dst the same point in its pixels, rectSize image0's size in points and pixelScale its pixels a point. The program's color, premultiplied, takes each sprite's alpha, a vertex's color and a tint as the plain image would. Where canvases have no GPU path, which core.Env.SupportsCanvasShaders reports, the images draw unshaded. Save and Restore keep the setting.
func (d *Drawing) SetShader(paint ShaderPaint) *Drawing {
	d.shader = paint.s
	return d
}

// ClearShader draws later images unshaded.
func (d *Drawing) ClearShader() *Drawing {
	d.shader = nil
	return d
}

// bindLanes binds the lanes of the last op's shader that animated nodes
// drive.
func (d *Drawing) bindLanes(s *Shader) {
	d.shaded = true
	at := len(d.Ops) - 1
	for _, n := range s.Nodes {
		if n.Node != 0 && n.Lane >= 0 && n.Lane < len(s.Lanes) {
			d.Slots = append(d.Slots, DrawSlot{Op: at, Arg: ArgLane, lane: n.Lane, channel: n.Channel, Node: n.Node})
		}
	}
}

// Shaded reports whether an op of the drawing shades with a program.
func (d *Drawing) Shaded() bool { return d.shaded }

// EachShaderImage calls fn with each image the shaders of d's ops read,
// in copies of the shaders that d's ops then name: ops sharing a shader
// (SetShader) share its copy.
func EachShaderImage(d *Drawing, fn func(*ImageSource)) {
	var copies map[*Shader]*Shader
	for i := range d.Ops {
		op := &d.Ops[i]
		from := PaintShader(op.Shader)
		if from == nil || len(from.Images) == 0 {
			continue
		}
		c := copies[from]
		if c == nil {
			s := *from
			s.Images = slices.Clone(s.Images)
			for j := range s.Images {
				fn(&s.Images[j])
			}
			if copies == nil {
				copies = map[*Shader]*Shader{}
			}
			c = &s
			copies[from] = c
		}
		op.Shader = NewShaderPaint(c)
	}
}

// setLane returns op with its shader's lane set to v, the shader copied.
func setLane(op DrawOp, lane int, v float64) DrawOp {
	if op.Shader.s == nil || lane < 0 || lane >= len(op.Shader.s.Lanes) {
		return op
	}
	s := *op.Shader.s
	s.Lanes = slices.Clone(s.Lanes)
	s.Lanes[lane] = v
	op.Shader.s = &s
	return op
}

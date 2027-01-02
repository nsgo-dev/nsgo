package glsl

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// uniformRef is a typed byte address within a BindingUniformBuffer backed by
// a std140 uvec4 array (uvec4 B{binding}[N]). Tracking dynamic offsets and
// their guaranteed alignment separately lets constant and 16-byte-strided
// accesses fold directly into single uvec4 swizzles while still supporting
// arbitrary WGSL byte offsets (such as 8-byte mat2x2/mat3x2/mat4x2 columns
// and unaligned IR structures).
type uniformRef struct {
	binding int
	typ     shaderir.Type
	dynamic string
	offset  int
	align   int // guaranteed byte alignment of dynamic: 16, 8, or 4
}

type uniformHelperKey struct {
	binding int
	typ     string
	align   int
}

func alignOfOffset(off int) int {
	switch {
	case off%16 == 0:
		return 16
	case off%8 == 0:
		return 8
	default:
		return 4
	}
}

func (r uniformRef) writeAddress(out *strings.Builder) {
	if r.dynamic == "" {
		writeInt(out, r.offset)
		out.WriteByte('u')
		return
	}
	if r.offset == 0 {
		out.WriteString(r.dynamic)
		return
	}
	out.WriteByte('(')
	out.WriteString(r.dynamic)
	out.WriteString(" + ")
	writeInt(out, r.offset)
	out.WriteString("u)")
}

func (r uniformRef) writeVec4Index(out *strings.Builder, extraOff int) {
	off := r.offset + extraOff
	if r.dynamic == "" {
		writeInt(out, off/16)
		return
	}
	if off == 0 {
		out.WriteByte('(')
		out.WriteString(r.dynamic)
		out.WriteString(") >> 4u")
		return
	}
	out.WriteString("((")
	out.WriteString(r.dynamic)
	out.WriteString(") + ")
	writeInt(out, off)
	out.WriteString("u) >> 4u")
}

func (w *pipeWriter) uniformRef(e *shaderir.Expr, stage string) (uniformRef, bool) {
	switch e.Type {
	case shaderir.BindingVariable:
		if e.Index >= 0 && e.Index < len(w.p.Bindings) && w.p.Bindings[e.Index].Kind == shaderir.BindingUniformBuffer {
			return uniformRef{binding: e.Index, typ: w.p.Bindings[e.Index].Type, align: 16}, true
		}
	case shaderir.FieldSelector:
		if len(e.Exprs) >= 2 && e.Exprs[1].Type == shaderir.StructMember {
			if r, ok := w.uniformRef(&e.Exprs[0], stage); ok && r.typ.Main == shaderir.Struct {
				idx := e.Exprs[1].Index
				if idx >= 0 && idx < len(r.typ.Sub) {
					r.offset += r.typ.StorageStructFieldOffset(idx)
					r.typ = r.typ.Sub[idx]
					return r, true
				}
			}
		}
	case shaderir.Index:
		if len(e.Exprs) < 2 {
			return uniformRef{}, false
		}
		r, ok := w.uniformRef(&e.Exprs[0], stage)
		if !ok {
			return uniformRef{}, false
		}
		var stride int
		switch {
		case r.typ.Main == shaderir.Array && len(r.typ.Sub) > 0:
			r.typ = r.typ.Sub[0]
			stride = r.typ.StorageStride()
		case r.typ.IsMatrix():
			r.typ = shaderir.Type{Main: shaderir.VectorOf(shaderir.Float, r.typ.MatrixRows())}
			stride = r.typ.StorageStride()
		default:
			// Vector subscripts operate on the loaded GLSL vector.
			return uniformRef{}, false
		}
		idx := &e.Exprs[1]
		if idx.Type == shaderir.NumberExpr {
			if i, exact := idx.Const.Int64(); exact {
				r.offset += int(i) * stride
				return r, true
			}
		}
		r.align = min(r.align, alignOfOffset(stride))
		var termBuf strings.Builder
		termBuf.WriteString("uint(")
		w.writeExpr(&termBuf, idx, stage)
		termBuf.WriteString(") * ")
		writeInt(&termBuf, stride)
		termBuf.WriteByte('u')
		term := termBuf.String()
		if r.dynamic == "" {
			r.dynamic = term
		} else {
			r.dynamic += " + " + term
		}
		return r, true
	}
	return uniformRef{}, false
}

func (w *pipeWriter) markUniformWordHelper(binding int) {
	if w.uniformWordHelpers == nil {
		w.uniformWordHelpers = map[int]bool{}
	}
	w.uniformWordHelpers[binding] = true
}

func (w *pipeWriter) markUniformVec2Helper(binding int) {
	if w.uniformVec2Helpers == nil {
		w.uniformVec2Helpers = map[int]bool{}
	}
	w.uniformVec2Helpers[binding] = true
}

func (w *pipeWriter) writeUniformPrimHelpers(out *strings.Builder) {
	for i := range w.p.Bindings {
		if w.uniformWordHelpers[i] {
			out.WriteString("uint nsgo_uw")
			writeInt(out, i)
			out.WriteString("(uint off) {\n\tuvec4 v = B")
			writeInt(out, i)
			out.WriteString("[off >> 4u];\n\tuint l = (off >> 2u) & 3u;\n\treturn l == 0u ? v.x : (l == 1u ? v.y : (l == 2u ? v.z : v.w));\n}\n\n")
		}
		if w.uniformVec2Helpers[i] {
			out.WriteString("uvec2 nsgo_uw2_")
			writeInt(out, i)
			out.WriteString("(uint off) {\n\tuvec4 v = B")
			writeInt(out, i)
			out.WriteString("[off >> 4u];\n\treturn ((off >> 3u) & 1u) == 0u ? v.xy : v.zw;\n}\n\n")
		}
	}
}

func (w *pipeWriter) uniformWordExpr(out *strings.Builder, r uniformRef, extraOff int) {
	off := r.offset + extraOff
	if r.align == 16 {
		lane := [...]string{".x", ".y", ".z", ".w"}[(off%16)/4]
		out.WriteByte('B')
		writeInt(out, r.binding)
		out.WriteByte('[')
		r.writeVec4Index(out, extraOff)
		out.WriteByte(']')
		out.WriteString(lane)
		return
	}
	w.markUniformWordHelper(r.binding)
	out.WriteString("nsgo_uw")
	writeInt(out, r.binding)
	out.WriteByte('(')
	sub := uniformRef{binding: r.binding, dynamic: r.dynamic, offset: off, align: r.align}
	sub.writeAddress(out)
	out.WriteByte(')')
}

func (w *pipeWriter) uniformNeedsMultiEval(r uniformRef) bool {
	if r.dynamic == "" {
		return false
	}
	t := r.typ
	switch {
	case t.Main == shaderir.Struct || t.Main == shaderir.Array || t.IsMatrix():
		return true
	case t.VectorElementCount() == 2:
		if r.align == 16 {
			return r.offset%16 == 12
		}
		if r.align == 8 {
			return r.offset%8 != 0
		}
		return true
	case t.VectorElementCount() == 3:
		if r.align == 16 {
			return r.offset%16 != 0 && r.offset%16 != 4
		}
		return true
	case t.VectorElementCount() == 4:
		return r.align != 16 || r.offset%16 != 0
	default:
		return false
	}
}

func (w *pipeWriter) writeUniformLoad(out *strings.Builder, r uniformRef) {
	t := r.typ
	if t.Main == shaderir.Struct || t.Main == shaderir.Array || w.uniformNeedsMultiEval(r) {
		helper := w.uniformLoadHelper(r.binding, t, min(r.align, alignOfOffset(r.offset)))
		out.WriteString(helper)
		out.WriteByte('(')
		r.writeAddress(out)
		out.WriteByte(')')
		return
	}
	w.writeUniformLoadDirect(out, r)
}

func (w *pipeWriter) writeUniformLoadDirect(out *strings.Builder, r uniformRef) {
	t := r.typ
	if t.IsMatrix() {
		colType := shaderir.Type{Main: shaderir.VectorOf(shaderir.Float, t.MatrixRows())}
		colStride := colType.StorageStride()
		out.WriteString(basicTypeString(t.Main))
		out.WriteByte('(')
		for c := range t.MatrixCols() {
			if c > 0 {
				out.WriteString(", ")
			}
			colRef := uniformRef{
				binding: r.binding,
				typ:     colType,
				dynamic: r.dynamic,
				offset:  r.offset + c*colStride,
				align:   r.align,
			}
			w.writeUniformLoadDirect(out, colRef)
		}
		out.WriteByte(')')
		return
	}

	writeRaw := func() {
		switch n := max(t.VectorElementCount(), 1); n {
		case 1:
			w.uniformWordExpr(out, r, 0)
		case 2:
			if r.align == 16 {
				switch r.offset % 16 {
				case 0:
					out.WriteByte('B')
					writeInt(out, r.binding)
					out.WriteByte('[')
					r.writeVec4Index(out, 0)
					out.WriteString("].xy")
					return
				case 4:
					out.WriteByte('B')
					writeInt(out, r.binding)
					out.WriteByte('[')
					r.writeVec4Index(out, 0)
					out.WriteString("].yz")
					return
				case 8:
					out.WriteByte('B')
					writeInt(out, r.binding)
					out.WriteByte('[')
					r.writeVec4Index(out, 0)
					out.WriteString("].zw")
					return
				}
			} else if r.align == 8 && r.offset%8 == 0 {
				w.markUniformVec2Helper(r.binding)
				out.WriteString("nsgo_uw2_")
				writeInt(out, r.binding)
				out.WriteByte('(')
				r.writeAddress(out)
				out.WriteByte(')')
				return
			}
			out.WriteString("uvec2(")
			w.uniformWordExpr(out, r, 0)
			out.WriteString(", ")
			w.uniformWordExpr(out, r, 4)
			out.WriteByte(')')
		case 3:
			if r.align == 16 {
				switch r.offset % 16 {
				case 0:
					out.WriteByte('B')
					writeInt(out, r.binding)
					out.WriteByte('[')
					r.writeVec4Index(out, 0)
					out.WriteString("].xyz")
					return
				case 4:
					out.WriteByte('B')
					writeInt(out, r.binding)
					out.WriteByte('[')
					r.writeVec4Index(out, 0)
					out.WriteString("].yzw")
					return
				}
			}
			out.WriteString("uvec3(")
			w.uniformWordExpr(out, r, 0)
			out.WriteString(", ")
			w.uniformWordExpr(out, r, 4)
			out.WriteString(", ")
			w.uniformWordExpr(out, r, 8)
			out.WriteByte(')')
		case 4:
			if r.align == 16 && r.offset%16 == 0 {
				out.WriteByte('B')
				writeInt(out, r.binding)
				out.WriteByte('[')
				r.writeVec4Index(out, 0)
				out.WriteByte(']')
				return
			}
			out.WriteString("uvec4(")
			w.uniformWordExpr(out, r, 0)
			out.WriteString(", ")
			w.uniformWordExpr(out, r, 4)
			out.WriteString(", ")
			w.uniformWordExpr(out, r, 8)
			out.WriteString(", ")
			w.uniformWordExpr(out, r, 12)
			out.WriteByte(')')
		}
	}

	switch t.Scalar() {
	case shaderir.Float:
		out.WriteString("uintBitsToFloat(")
		writeRaw()
		out.WriteByte(')')
	case shaderir.Int:
		if n := t.VectorElementCount(); n > 1 {
			out.WriteString(basicTypeString(t.Main))
		} else {
			out.WriteString("int")
		}
		out.WriteByte('(')
		writeRaw()
		out.WriteByte(')')
	case shaderir.Uint:
		writeRaw()
	case shaderir.Bool:
		out.WriteByte('(')
		writeRaw()
		out.WriteString(" != 0u)")
	default:
		writeRaw()
	}
}

func (w *pipeWriter) uniformLoadHelper(binding int, t shaderir.Type, align int) string {
	key := uniformHelperKey{binding: binding, typ: t.String(), align: align}
	if name, ok := w.uniformLoadHelpers[key]; ok {
		return name
	}
	if w.uniformLoadHelpers == nil {
		w.uniformLoadHelpers = map[uniformHelperKey]string{}
	}
	name := "nsgo_uload_B" + strconv.Itoa(binding) + "_" + strconv.Itoa(len(w.uniformLoadHelpers))
	w.uniformLoadHelpers[key] = name

	var sb strings.Builder
	sb.Grow(128)
	if t.Main == shaderir.Array {
		base, dims := w.arrayBaseAndDims(t)
		sb.WriteString(base)
		sb.WriteString(dims)
	} else {
		sb.WriteString(w.typeStr(t))
	}
	sb.WriteByte(' ')
	sb.WriteString(name)
	sb.WriteString("(uint at) {\n")

	switch {
	case t.Main == shaderir.Struct:
		sb.WriteByte('\t')
		sb.WriteString(w.typeStr(t))
		sb.WriteString(" nsgo_uv;\n")
		for i, field := range t.Sub {
			r := uniformRef{
				binding: binding,
				typ:     field,
				dynamic: "at",
				offset:  t.StorageStructFieldOffset(i),
				align:   align,
			}
			sb.WriteString("\tnsgo_uv.M")
			writeInt(&sb, i)
			sb.WriteString(" = ")
			w.writeUniformLoad(&sb, r)
			sb.WriteString(";\n")
		}
		sb.WriteString("\treturn nsgo_uv;\n")
	case t.Main == shaderir.Array:
		elem := t.Sub[0]
		stride := elem.StorageStride()
		elemAlign := min(align, alignOfOffset(stride))
		sb.WriteByte('\t')
		sb.WriteString(w.declVar(t, "nsgo_uv"))
		sb.WriteString(";\n\tfor (uint nsgo_ui = 0u; nsgo_ui < ")
		writeInt(&sb, t.Length)
		sb.WriteString("u; nsgo_ui++) {\n\t\tnsgo_uv[nsgo_ui] = ")
		r := uniformRef{
			binding: binding,
			typ:     elem,
			dynamic: fmt.Sprintf("at + nsgo_ui * %du", stride),
			offset:  0,
			align:   elemAlign,
		}
		w.writeUniformLoad(&sb, r)
		sb.WriteString(";\n\t}\n\treturn nsgo_uv;\n")
	default:
		sb.WriteString("\treturn ")
		w.writeUniformLoadDirect(&sb, uniformRef{
			binding: binding,
			typ:     t,
			dynamic: "at",
			offset:  0,
			align:   align,
		})
		sb.WriteString(";\n")
	}

	sb.WriteString("}\n\n")
	w.uniformFuncsBuf.WriteString(sb.String())
	return name
}

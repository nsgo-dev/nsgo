package hlsl

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// typeHasUniformMatCx2 reports whether t is or contains mat2x2, mat3x2, or
// mat4x2, whose 8-byte WGSL column stride diverges from HLSL cbuffer's 16-byte
// matrix column packing.
func typeHasUniformMatCx2(t shaderir.Type) bool {
	switch t.Main {
	case shaderir.Mat2, shaderir.Mat3x2, shaderir.Mat4x2:
		return true
	case shaderir.Array:
		return len(t.Sub) > 0 && typeHasUniformMatCx2(t.Sub[0])
	case shaderir.Struct:
		return slices.ContainsFunc(t.Sub, typeHasUniformMatCx2)
	default:
		return false
	}
}

type packedUniformRef struct {
	binding int
	typ     shaderir.Type
	dynamic string
	offset  int
	align   int
}

type packedUniformHelperKey struct {
	binding int
	typ     string
	align   int
}

func alignOfByteOffset(off int) int {
	switch {
	case off%16 == 0:
		return 16
	case off%8 == 0:
		return 8
	default:
		return 4
	}
}

func (r packedUniformRef) writeAddress(out *strings.Builder) {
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

func (r packedUniformRef) writeVec4Index(out *strings.Builder, extraOff int) {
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

func (w *pipeWriter) packedUniformRef(e shaderir.Expr, env *blockEnv) (packedUniformRef, bool) {
	if !w.hasPackedUniforms {
		return packedUniformRef{}, false
	}
	switch e.Type {
	case shaderir.BindingVariable:
		if e.Index >= 0 && e.Index < len(w.packedUniforms) && w.packedUniforms[e.Index] {
			return packedUniformRef{binding: e.Index, typ: w.p.Bindings[e.Index].Type, align: 16}, true
		}
	case shaderir.FieldSelector:
		if len(e.Exprs) >= 2 && e.Exprs[1].Type == shaderir.StructMember {
			if r, ok := w.packedUniformRef(e.Exprs[0], env); ok && r.typ.Main == shaderir.Struct {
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
			return packedUniformRef{}, false
		}
		r, ok := w.packedUniformRef(e.Exprs[0], env)
		if !ok {
			return packedUniformRef{}, false
		}
		var stride int
		switch {
		case r.typ.Main == shaderir.Array && len(r.typ.Sub) > 0:
			r.typ = r.typ.Sub[0]
			stride = r.typ.StorageStride()
		case r.typ.IsMatrix():
			r.typ = storageMatrixColumn(r.typ)
			stride = r.typ.StorageStride()
		default:
			return packedUniformRef{}, false
		}
		idx := e.Exprs[1]
		if idx.Type == shaderir.NumberExpr {
			if i, exact := idx.Const.Int64(); exact {
				r.offset += int(i) * stride
				return r, true
			}
		}
		r.align = min(r.align, alignOfByteOffset(stride))
		var termBuf strings.Builder
		termBuf.WriteString("uint(")
		w.writeExpr(&termBuf, &idx, env)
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
	return packedUniformRef{}, false
}

func (w *pipeWriter) markPackedUniformWord(binding int) {
	if w.packedUniformWords == nil {
		w.packedUniformWords = map[int]bool{}
	}
	w.packedUniformWords[binding] = true
}

func (w *pipeWriter) markPackedUniformVec2(binding int) {
	if w.packedUniformVec2s == nil {
		w.packedUniformVec2s = map[int]bool{}
	}
	w.packedUniformVec2s[binding] = true
}

func (w *pipeWriter) writePackedUniformPrimHelpers(out *strings.Builder) {
	for i := range w.p.Bindings {
		if w.packedUniformWords[i] {
			out.WriteString("uint __uw")
			writeInt(out, i)
			out.WriteString("(uint off) {\n\tuint4 v = B")
			writeInt(out, i)
			out.WriteString("[off >> 4u];\n\tuint l = (off >> 2u) & 3u;\n\treturn l == 0u ? v.x : (l == 1u ? v.y : (l == 2u ? v.z : v.w));\n}\n\n")
		}
		if w.packedUniformVec2s[i] {
			out.WriteString("uint2 __uw2_")
			writeInt(out, i)
			out.WriteString("(uint off) {\n\tuint4 v = B")
			writeInt(out, i)
			out.WriteString("[off >> 4u];\n\treturn ((off >> 3u) & 1u) == 0u ? v.xy : v.zw;\n}\n\n")
		}
	}
}

func (w *pipeWriter) packedUniformWordExpr(out *strings.Builder, r packedUniformRef, extraOff int) {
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
	w.markPackedUniformWord(r.binding)
	out.WriteString("__uw")
	writeInt(out, r.binding)
	out.WriteByte('(')
	sub := packedUniformRef{binding: r.binding, dynamic: r.dynamic, offset: off, align: r.align}
	sub.writeAddress(out)
	out.WriteByte(')')
}

func (w *pipeWriter) packedUniformNeedsMultiEval(r packedUniformRef) bool {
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

func (w *pipeWriter) writePackedUniformLoad(out *strings.Builder, r packedUniformRef) {
	t := r.typ
	if t.Main == shaderir.Struct || t.Main == shaderir.Array || w.packedUniformNeedsMultiEval(r) {
		helper := w.packedUniformLoadHelper(r.binding, t, min(r.align, alignOfByteOffset(r.offset)))
		if t.Main == shaderir.Array {
			out.WriteByte('(')
			out.WriteString(helper)
			out.WriteByte('(')
			r.writeAddress(out)
			out.WriteString(")).v")
			return
		}
		out.WriteString(helper)
		out.WriteByte('(')
		r.writeAddress(out)
		out.WriteByte(')')
		return
	}
	w.writePackedUniformLoadDirect(out, r)
}

func (w *pipeWriter) writePackedUniformLoadDirect(out *strings.Builder, r packedUniformRef) {
	t := r.typ
	if t.IsMatrix() {
		col := storageMatrixColumn(t)
		colStride := col.StorageStride()
		out.WriteString("transpose(float")
		writeInt(out, t.MatrixCols())
		out.WriteByte('x')
		writeInt(out, t.MatrixRows())
		out.WriteByte('(')
		for c := range t.MatrixCols() {
			if c > 0 {
				out.WriteString(", ")
			}
			w.writePackedUniformLoadDirect(out, packedUniformRef{
				binding: r.binding,
				typ:     col,
				dynamic: r.dynamic,
				offset:  r.offset + c*colStride,
				align:   r.align,
			})
		}
		out.WriteString("))")
		return
	}

	writeRaw := func() {
		switch n := max(t.VectorElementCount(), 1); n {
		case 1:
			w.packedUniformWordExpr(out, r, 0)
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
				w.markPackedUniformVec2(r.binding)
				out.WriteString("__uw2_")
				writeInt(out, r.binding)
				out.WriteByte('(')
				r.writeAddress(out)
				out.WriteByte(')')
				return
			}
			out.WriteString("uint2(")
			w.packedUniformWordExpr(out, r, 0)
			out.WriteString(", ")
			w.packedUniformWordExpr(out, r, 4)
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
			out.WriteString("uint3(")
			w.packedUniformWordExpr(out, r, 0)
			out.WriteString(", ")
			w.packedUniformWordExpr(out, r, 4)
			out.WriteString(", ")
			w.packedUniformWordExpr(out, r, 8)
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
			out.WriteString("uint4(")
			w.packedUniformWordExpr(out, r, 0)
			out.WriteString(", ")
			w.packedUniformWordExpr(out, r, 4)
			out.WriteString(", ")
			w.packedUniformWordExpr(out, r, 8)
			out.WriteString(", ")
			w.packedUniformWordExpr(out, r, 12)
			out.WriteByte(')')
		}
	}

	switch t.Scalar() {
	case shaderir.Float:
		out.WriteString("asfloat(")
		writeRaw()
		out.WriteByte(')')
	case shaderir.Int:
		out.WriteString("asint(")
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

func (w *pipeWriter) packedUniformLoadHelper(binding int, t shaderir.Type, align int) string {
	key := packedUniformHelperKey{binding: binding, typ: t.String(), align: align}
	if name, ok := w.packedUniformHelpers[key]; ok {
		return name
	}
	if w.packedUniformHelpers == nil {
		w.packedUniformHelpers = map[packedUniformHelperKey]string{}
	}
	name := "__uload_B" + strconv.Itoa(binding) + "_" + strconv.Itoa(len(w.packedUniformHelpers))
	w.packedUniformHelpers[key] = name

	typ := w.typeStr(t)
	retTyp := typ
	if t.Main == shaderir.Array {
		retTyp = w.arrayReturnStruct(t)
	}
	var sb strings.Builder
	sb.Grow(128)
	sb.WriteString(retTyp)
	sb.WriteByte(' ')
	sb.WriteString(name)
	sb.WriteString("(uint at) {\n")

	switch {
	case t.Main == shaderir.Struct:
		sb.WriteByte('\t')
		sb.WriteString(typ)
		sb.WriteString(" value = (")
		sb.WriteString(typ)
		sb.WriteString(")0;\n")
		for i, field := range t.Sub {
			r := packedUniformRef{
				binding: binding,
				typ:     field,
				dynamic: "at",
				offset:  t.StorageStructFieldOffset(i),
				align:   align,
			}
			sb.WriteString("\tvalue.M")
			writeInt(&sb, i)
			sb.WriteString(" = ")
			w.writePackedUniformLoad(&sb, r)
			sb.WriteString(";\n")
		}
		sb.WriteString("\treturn value;\n")
	case t.Main == shaderir.Array:
		elem := t.Sub[0]
		stride := elem.StorageStride()
		elemAlign := min(align, alignOfByteOffset(stride))
		sb.WriteByte('\t')
		sb.WriteString(retTyp)
		sb.WriteString(" value = (")
		sb.WriteString(retTyp)
		sb.WriteString(")0;\n\tfor (uint i = 0u; i < ")
		writeInt(&sb, t.Length)
		sb.WriteString("u; ++i) {\n\t\tvalue.v[i] = ")
		r := packedUniformRef{
			binding: binding,
			typ:     elem,
			dynamic: fmt.Sprintf("at + i * %du", stride),
			offset:  0,
			align:   elemAlign,
		}
		w.writePackedUniformLoad(&sb, r)
		sb.WriteString(";\n\t}\n\treturn value;\n")
	default:
		sb.WriteString("\treturn ")
		w.writePackedUniformLoadDirect(&sb, packedUniformRef{
			binding: binding,
			typ:     t,
			dynamic: "at",
			offset:  0,
			align:   align,
		})
		sb.WriteString(";\n")
	}

	sb.WriteString("}\n\n")
	w.packedUniformFuncsBuf.WriteString(sb.String())
	return name
}

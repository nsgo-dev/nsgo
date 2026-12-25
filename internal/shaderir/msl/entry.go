package msl

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// resolveEntryNames returns valid, collision-free MSL function names for each
// active shader stage in p, renaming any WGSL entry point that is reserved by
// C++/MSL (including "main", keywords, address spaces, built-in types and
// functions, or identifiers emitted at file scope by this writer).
func resolveEntryNames(p *shaderir.Program) (vEntry, fEntry, cEntry string) {
	vRaw := p.VertexEntry
	if vRaw == "" && p.VertexFunc.Block != nil {
		vRaw = "vs_main"
	}
	fRaw := p.FragmentEntry
	if fRaw == "" && p.FragmentFunc.Block != nil {
		fRaw = "fs_main"
	}
	cRaw := p.ComputeEntry
	if cRaw == "" && p.ComputeFunc.Block != nil {
		cRaw = "cs_main"
	}

	// Reserve all safe raw entry names first so a renamed entry never collides
	// with another stage's literal entry name in the same MSL library.
	used := map[string]bool{}
	if p.VertexFunc.Block != nil && isValidMSLEntryName(vRaw) {
		used[vRaw] = true
	}
	if p.FragmentFunc.Block != nil && isValidMSLEntryName(fRaw) {
		used[fRaw] = true
	}
	if p.ComputeFunc.Block != nil && isValidMSLEntryName(cRaw) {
		used[cRaw] = true
	}

	assigned := map[string]bool{}
	assign := func(raw string, active bool) string {
		if !active {
			return raw
		}
		if isValidMSLEntryName(raw) && !assigned[raw] {
			assigned[raw] = true
			return raw
		}
		base := mslSanitizedEntryBase(raw)
		for i := 1; ; i++ {
			cand := base
			if i > 1 {
				cand = fmt.Sprintf("%s_%d", base, i)
			}
			if !used[cand] && !assigned[cand] {
				used[cand] = true
				assigned[cand] = true
				return cand
			}
		}
	}

	vEntry = assign(vRaw, p.VertexFunc.Block != nil)
	fEntry = assign(fRaw, p.FragmentFunc.Block != nil)
	cEntry = assign(cRaw, p.ComputeFunc.Block != nil)
	return vEntry, fEntry, cEntry
}

func isValidMSLEntryName(name string) bool {
	if !isSafeMSLAsciiIdent(name) {
		return false
	}
	if isMSLGeneratedTopLevel(name) || isMSLVectorOrMatrixType(name) {
		return false
	}
	_, reserved := mslReservedEntryNames[name]
	return !reserved
}

// isSafeMSLAsciiIdent reports whether name is a non-empty ASCII C++ identifier
// that does not begin with an underscore or contain double underscores (both
// reserved at global namespace scope in C++/MSL).
func isSafeMSLAsciiIdent(name string) bool {
	if len(name) == 0 {
		return false
	}
	c0 := name[0]
	if !((c0 >= 'a' && c0 <= 'z') || (c0 >= 'A' && c0 <= 'Z')) {
		return false
	}
	for i := 1; i < len(name); i++ {
		c := name[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_') {
			return false
		}
		if c == '_' && name[i-1] == '_' {
			return false
		}
	}
	return true
}

// isMSLGeneratedTopLevel matches the file-scope struct (S0, S1, ...) and helper
// function (F0, F1, ...) names emitted by pipeWriter.
func isMSLGeneratedTopLevel(name string) bool {
	if len(name) < 2 || (name[0] != 'S' && name[0] != 'F') {
		return false
	}
	for i := 1; i < len(name); i++ {
		if name[i] < '0' || name[i] > '9' {
			return false
		}
	}
	return true
}

func isMSLVectorOrMatrixType(name string) bool {
	s := name
	packed := false
	if strings.HasPrefix(s, "packed_") {
		s = s[len("packed_"):]
		packed = true
	}
	// Vector types: <scalar><2|3|4>
	if len(s) >= 2 {
		last := s[len(s)-1]
		if last >= '2' && last <= '4' {
			switch s[:len(s)-1] {
			case "char", "uchar", "short", "ushort", "int", "uint", "long", "ulong", "half", "bfloat", "float":
				return true
			case "bool":
				return !packed
			}
		}
	}
	if packed {
		return false
	}
	// Matrix types: <half|float><2|3|4>x<2|3|4>
	if len(s) >= 4 && s[len(s)-2] == 'x' {
		c1, c2 := s[len(s)-3], s[len(s)-1]
		if c1 >= '2' && c1 <= '4' && c2 >= '2' && c2 <= '4' {
			prefix := s[:len(s)-3]
			return prefix == "float" || prefix == "half"
		}
	}
	return false
}

func mslSanitizedEntryBase(name string) string {
	var suffix strings.Builder
	prevUnderscore := true
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9'):
			suffix.WriteByte(c)
			prevUnderscore = false
		case c == '_' && !prevUnderscore:
			suffix.WriteByte('_')
			prevUnderscore = true
		}
	}
	s := strings.Trim(suffix.String(), "_")
	if s == "" {
		return "nsgo_entry"
	}
	return "nsgo_entry_" + s
}

// mslReservedEntryNames lists identifiers that cannot safely name a vertex,
// fragment, or kernel function in the emitted MSL translation unit: Metal's
// forbidden "main", C++/MSL keywords, address spaces, stage qualifiers,
// standard types/namespaces imported by `using namespace metal;`, built-in
// functions called unqualified by this writer, and writer-emitted top-level
// declarations.
var mslReservedEntryNames = map[string]struct{}{
	// Forbidden by Metal for vertex, fragment, and kernel entry points.
	"main": {},

	// C++14/17/20 keywords and alternative tokens.
	"alignas": {}, "alignof": {}, "and": {}, "and_eq": {}, "asm": {}, "auto": {},
	"bitand": {}, "bitor": {}, "bool": {}, "break": {}, "case": {}, "catch": {},
	"char": {}, "char8_t": {}, "char16_t": {}, "char32_t": {}, "class": {}, "compl": {},
	"concept": {}, "const": {}, "consteval": {}, "constexpr": {}, "constinit": {}, "const_cast": {},
	"continue": {}, "co_await": {}, "co_return": {}, "co_yield": {}, "decltype": {}, "default": {},
	"delete": {}, "do": {}, "double": {}, "dynamic_cast": {}, "else": {}, "enum": {},
	"explicit": {}, "export": {}, "extern": {}, "false": {}, "final": {}, "float": {},
	"for": {}, "friend": {}, "goto": {}, "if": {}, "inline": {}, "int": {},
	"long": {}, "mutable": {}, "namespace": {}, "new": {}, "noexcept": {}, "not": {},
	"not_eq": {}, "nullptr": {}, "operator": {}, "or": {}, "or_eq": {}, "override": {},
	"private": {}, "protected": {}, "public": {}, "register": {}, "reinterpret_cast": {}, "requires": {},
	"restrict": {}, "return": {}, "short": {}, "signed": {}, "sizeof": {}, "static": {},
	"static_assert": {}, "static_cast": {}, "struct": {}, "switch": {}, "template": {}, "this": {},
	"thread_local": {}, "throw": {}, "true": {}, "try": {}, "typedef": {}, "typeid": {},
	"typename": {}, "union": {}, "unsigned": {}, "using": {}, "virtual": {}, "void": {},
	"volatile": {}, "wchar_t": {}, "while": {}, "xor": {}, "xor_eq": {},

	// MSL stage qualifiers, address spaces, namespaces, and standard types.
	"metal": {}, "vertex": {}, "fragment": {}, "kernel": {}, "mesh": {}, "object": {},
	"visible": {}, "stitchable": {}, "intersection": {}, "raytracing": {},
	"device": {}, "constant": {}, "thread": {}, "threadgroup": {},
	"threadgroup_imageblock": {}, "object_data": {}, "ray_data": {},
	"half": {}, "bfloat": {}, "uchar": {}, "ushort": {}, "uint": {}, "ulong": {},
	"llong": {}, "ullong": {}, "size_t": {}, "ptrdiff_t": {}, "intptr_t": {}, "uintptr_t": {}, "rsize_t": {},
	"int8_t": {}, "int16_t": {}, "int32_t": {}, "int64_t": {},
	"uint8_t": {}, "uint16_t": {}, "uint32_t": {}, "uint64_t": {},
	"vec": {}, "matrix": {}, "array": {}, "array_ref": {}, "sampler": {},
	"access": {}, "address": {}, "filter": {}, "mip_filter": {}, "compare_func": {},
	"coord": {}, "mem_flags": {}, "memory_order": {}, "memory_order_relaxed": {},
	"level": {}, "bias": {}, "gradient2d": {}, "gradient3d": {}, "gradientcube": {}, "min_lod_clamp": {},
	"atomic": {}, "atomic_bool": {}, "atomic_int": {}, "atomic_uint": {}, "atomic_float": {}, "atomic_ulong": {},
	"texture1d": {}, "texture1d_array": {}, "texture2d": {}, "texture2d_array": {},
	"texture2d_ms": {}, "texture2d_ms_array": {}, "texture3d": {}, "texturecube": {},
	"texturecube_array": {}, "texture_buffer": {},
	"depth2d": {}, "depth2d_array": {}, "depth2d_ms": {}, "depth2d_ms_array": {},
	"depthcube": {}, "depthcube_array": {},
	"imageblock": {}, "imageblock_slice": {}, "interpolant": {}, "mesh_grid_properties": {},
	"command_buffer": {}, "render_pipeline_state": {}, "compute_pipeline_state": {},
	"indirect_command_buffer": {}, "visible_function_table": {}, "intersection_function_table": {},
	"acceleration_structure": {}, "instance_acceleration_structure": {}, "primitive_acceleration_structure": {},
	"as_type": {},

	// Prelude & pipeWriter file-scope declarations.
	"VertexIn": {}, "StageOut": {}, "FragOut": {}, "Privates": {},
	"as_type_int": {}, "as_type_uint": {}, "as_type_float": {}, "mod": {},

	// MSL standard library functions called unqualified inside emitted entry bodies.
	"abs": {}, "acos": {}, "acosh": {}, "all": {}, "any": {}, "asin": {}, "asinh": {},
	"atan": {}, "atan2": {}, "atanh": {},
	"atomic_compare_exchange_weak_explicit": {}, "atomic_exchange_explicit": {},
	"atomic_fetch_add_explicit": {}, "atomic_fetch_and_explicit": {},
	"atomic_fetch_max_explicit": {}, "atomic_fetch_min_explicit": {},
	"atomic_fetch_or_explicit": {}, "atomic_fetch_sub_explicit": {},
	"atomic_fetch_xor_explicit": {}, "atomic_load_explicit": {}, "atomic_store_explicit": {},
	"ceil": {}, "clamp": {}, "clz": {}, "cos": {}, "cosh": {}, "cross": {}, "ctz": {},
	"determinant": {}, "dfdx": {}, "dfdy": {}, "discard_fragment": {}, "distance": {}, "dot": {},
	"exp": {}, "exp2": {}, "extract_bits": {}, "fabs": {}, "faceforward": {}, "floor": {}, "fma": {}, "fmod": {},
	"fract": {}, "fwidth": {}, "insert_bits": {}, "isinf": {}, "isnan": {}, "length": {},
	"log": {}, "log2": {}, "max": {}, "min": {}, "mix": {}, "normalize": {},
	"pack_float_to_snorm2x16": {}, "pack_float_to_snorm4x8": {},
	"pack_float_to_unorm2x16": {}, "pack_float_to_unorm4x8": {},
	"popcount": {}, "pow": {}, "powr": {}, "reflect": {}, "refract": {}, "reverse_bits": {},
	"rint": {}, "round": {}, "rsqrt": {}, "saturate": {}, "select": {}, "sign": {},
	"sin": {}, "sinh": {}, "smoothstep": {}, "sqrt": {}, "step": {}, "tan": {}, "tanh": {},
	"threadgroup_barrier": {}, "transpose": {}, "trunc": {},
	"unpack_snorm2x16_to_float": {}, "unpack_snorm4x8_to_float": {},
	"unpack_unorm2x16_to_float": {}, "unpack_unorm4x8_to_float": {},
}

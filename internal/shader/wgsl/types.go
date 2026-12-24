package wgsl

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// kind is a WGSL type's kind; a vector's or a matrix's scalar is a kind
// too.
type kind int

const (
	kNone kind = iota
	kBool
	kI32
	kU32
	kF32
	kAbsInt   // an abstract integer: a literal's or a const's, before it takes a type
	kAbsFloat // an abstract float
	kVec
	kMat
	kArray
	kStruct
	kTexture2D
	kTexture3D
	kTextureCube
	kTexture2DArray
	kTextureDepth2D
	kTextureMultisampled2D
	kTextureStorage2D
	kTextureStorage3D
	kSampler
	kSamplerComparison
	kAtomic
	kPtr
	kAccelerationStructure
	kRayQuery
)

type structField struct {
	name  string
	t     ty
	attrs []attr
	pos   int
}

type structType struct {
	name    string
	fields  []structField
	decl    *structDecl
	state   int // 0=unvisited, 1=resolving, 2=resolved
	builtin bool
}

// ty is a WGSL type. The IR has no boolean vectors, so a vec<bool> is a
// float vector of 0 and 1 there (see boolVector).
type ty struct {
	k             kind
	elem          kind        // a vector's or a matrix's scalar
	n             int         // a vector's components, a matrix's columns, an array's length (0 for runtime-sized)
	rows          int         // a matrix's rows
	arr           *ty         // an array's element
	st            *structType // a struct's definition
	storageFmt    shaderir.StorageTextureFormat
	storageAccess shaderir.StorageAccess
	ptrSpace      string // "storage", "workgroup", etc. for kPtr
}

var (
	tNone     = ty{}
	tBool     = ty{k: kBool}
	tI32      = ty{k: kI32}
	tU32      = ty{k: kU32}
	tF32      = ty{k: kF32}
	tAbsInt   = ty{k: kAbsInt}
	tAbsFloat = ty{k: kAbsFloat}
)

func vec(elem kind, n int) ty { return ty{k: kVec, elem: elem, n: n} }

func (t ty) isScalar() bool { return t.k >= kBool && t.k <= kAbsFloat }

// scalar is t's own kind for a scalar, else its components'.
func (t ty) scalar() kind {
	switch t.k {
	case kVec, kMat:
		return t.elem
	case kArray:
		return t.arr.scalar()
	}
	return t.k
}

func (t ty) abstract() bool {
	s := t.scalar()
	return (t.isScalar() || t.k == kVec) && (s == kAbsInt || s == kAbsFloat)
}

func isFloat(k kind) bool   { return k == kF32 || k == kAbsFloat }
func isInt(k kind) bool     { return k == kI32 || k == kU32 || k == kAbsInt }
func isNumeric(k kind) bool { return isFloat(k) || isInt(k) }

// withScalar is t with its scalar kind changed to s.
func (t ty) withScalar(s kind) ty {
	switch t.k {
	case kVec, kMat:
		t.elem = s
		return t
	}
	return ty{k: s}
}

// concrete is the type an abstract value takes where nothing gives it
// one: i32 for integers, f32 for floats.
func (t ty) concrete() ty {
	switch t.scalar() {
	case kAbsInt:
		return t.withScalar(kI32)
	case kAbsFloat:
		return t.withScalar(kF32)
	}
	return t
}

func (t ty) equal(u ty) bool {
	if t.k != u.k || t.elem != u.elem || t.n != u.n || t.rows != u.rows || t.st != u.st || t.ptrSpace != u.ptrSpace {
		return false
	}
	if t.k == kArray || t.k == kPtr {
		return t.arr.equal(*u.arr)
	}
	if t.k == kStruct {
		return t.st == u.st
	}
	return true
}

// isStorageTexture reports whether t is a texture_storage_2d or texture_storage_3d.
func isStorageTexture(t ty) bool { return t.k == kTextureStorage2D || t.k == kTextureStorage3D }

// storageTextureCoords is the number of integer coordinates textureLoad and textureStore take on the storage texture t.
func storageTextureCoords(t ty) int {
	if t.k == kTextureStorage3D {
		return 3
	}
	return 2
}

func isHandleType(t ty) bool {
	switch t.k {
	case kTexture2D, kTexture3D, kTextureCube, kTexture2DArray, kTextureDepth2D, kTextureMultisampled2D, kTextureStorage2D, kTextureStorage3D, kSampler, kSamplerComparison, kAccelerationStructure:
		return true
	}
	return false
}

// holdsRayTracing reports whether t is, or holds, an acceleration_structure
// or a ray_query, which no struct, array or copy may hold.
func holdsRayTracing(t ty) bool {
	switch t.k {
	case kAccelerationStructure, kRayQuery:
		return true
	case kArray:
		return t.arr != nil && holdsRayTracing(*t.arr)
	case kStruct:
		if t.st != nil {
			for _, f := range t.st.fields {
				if holdsRayTracing(f.t) {
					return true
				}
			}
		}
	}
	return false
}

func containsAtomic(t ty) bool {
	switch t.k {
	case kAtomic:
		return true
	case kArray:
		return t.arr != nil && containsAtomic(*t.arr)
	case kStruct:
		if t.st != nil {
			for _, f := range t.st.fields {
				if containsAtomic(f.t) {
					return true
				}
			}
		}
	}
	return false
}

func hasRuntimeSizedArray(t ty) bool {
	switch t.k {
	case kArray:
		if t.n == 0 {
			return true
		}
		return t.arr != nil && hasRuntimeSizedArray(*t.arr)
	case kStruct:
		if t.st != nil {
			for _, f := range t.st.fields {
				if hasRuntimeSizedArray(f.t) {
					return true
				}
			}
		}
	}
	return false
}

// isConstructible reports whether t is a WGSL constructible type (scalar,
// concrete vector, matrix, fixed-size array of constructible elements, or
// struct of constructible fields).
func isConstructible(t ty) bool {
	switch t.k {
	case kBool, kI32, kU32, kF32, kMat:
		return true
	case kVec:
		return t.elem == kBool || t.elem == kI32 || t.elem == kU32 || t.elem == kF32
	case kArray:
		return t.n > 0 && t.arr != nil && isConstructible(*t.arr)
	case kStruct:
		if t.st == nil {
			return false
		}
		for _, f := range t.st.fields {
			if !isConstructible(f.t) {
				return false
			}
		}
		return true
	}
	return false
}

func scalarName(k kind) string {
	switch k {
	case kBool:
		return "bool"
	case kI32:
		return "i32"
	case kU32:
		return "u32"
	case kF32:
		return "f32"
	case kAbsInt:
		return "abstract-int"
	case kAbsFloat:
		return "abstract-float"
	}
	return "void"
}

func (t ty) String() string {
	switch t.k {
	case kVec:
		return fmt.Sprintf("vec%d<%s>", t.n, scalarName(t.elem))
	case kMat:
		return fmt.Sprintf("mat%dx%d<%s>", t.n, t.rows, scalarName(t.elem))
	case kArray:
		if t.n == 0 {
			return fmt.Sprintf("array<%s>", t.arr)
		}
		return fmt.Sprintf("array<%s, %d>", t.arr, t.n)
	case kStruct:
		if t.st != nil {
			return t.st.name
		}
		return "struct"
	case kTexture2D:
		return "texture_2d<f32>"
	case kTexture3D:
		return "texture_3d<f32>"
	case kTextureCube:
		return "texture_cube<f32>"
	case kTexture2DArray:
		return "texture_2d_array<f32>"
	case kTextureDepth2D:
		return "texture_depth_2d"
	case kTextureMultisampled2D:
		return "texture_multisampled_2d<f32>"
	case kTextureStorage2D:
		return fmt.Sprintf("texture_storage_2d<%s, %s>", t.storageFmt.WGSLName(), t.storageAccess.WGSLName())
	case kTextureStorage3D:
		return fmt.Sprintf("texture_storage_3d<%s, %s>", t.storageFmt.WGSLName(), t.storageAccess.WGSLName())
	case kSampler:
		return "sampler"
	case kSamplerComparison:
		return "sampler_comparison"
	case kAtomic:
		return fmt.Sprintf("atomic<%s>", scalarName(t.elem))
	case kAccelerationStructure:
		return "acceleration_structure"
	case kRayQuery:
		return "ray_query"
	case kPtr:
		if t.ptrSpace != "" {
			return fmt.Sprintf("ptr<%s, %s>", t.ptrSpace, t.arr)
		}
		return fmt.Sprintf("ptr<%s>", t.arr)
	}
	return scalarName(t.k)
}

// ir is t in the IR: a concrete type, a vec<bool> a float vector.
func (t ty) ir() shaderir.Type {
	t = t.concrete()
	switch t.k {
	case kBool:
		return shaderir.Type{Main: shaderir.Bool}
	case kI32:
		return shaderir.Type{Main: shaderir.Int}
	case kU32:
		return shaderir.Type{Main: shaderir.Uint}
	case kF32:
		return shaderir.Type{Main: shaderir.Float}
	case kVec:
		s := shaderir.Float
		switch t.elem {
		case kI32:
			s = shaderir.Int
		case kU32:
			s = shaderir.Uint
		}
		return shaderir.Type{Main: shaderir.VectorOf(s, t.n)}
	case kMat:
		return shaderir.Type{Main: shaderir.MatrixOf(t.n, t.rows)}
	case kArray:
		return shaderir.Type{Main: shaderir.Array, Sub: []shaderir.Type{t.arr.ir()}, Length: t.n}
	case kStruct:
		sub := make([]shaderir.Type, len(t.st.fields))
		names := make([]string, len(t.st.fields))
		for i, f := range t.st.fields {
			sub[i] = f.t.ir()
			names[i] = f.name
		}
		return shaderir.Type{Main: shaderir.Struct, Sub: sub, FieldNames: names}
	case kTexture2D:
		return shaderir.Type{Main: shaderir.Texture2D}
	case kTexture3D:
		return shaderir.Type{Main: shaderir.Texture3D}
	case kTextureCube:
		return shaderir.Type{Main: shaderir.TextureCube}
	case kTexture2DArray:
		return shaderir.Type{Main: shaderir.Texture2DArray}
	case kTextureDepth2D:
		return shaderir.Type{Main: shaderir.TextureDepth2D}
	case kTextureMultisampled2D:
		return shaderir.Type{Main: shaderir.TextureMultisampled2D}
	case kTextureStorage2D:
		return shaderir.Type{Main: shaderir.TextureStorage2D}
	case kTextureStorage3D:
		return shaderir.Type{Main: shaderir.TextureStorage3D}
	case kSampler:
		return shaderir.Type{Main: shaderir.Sampler}
	case kSamplerComparison:
		return shaderir.Type{Main: shaderir.SamplerComparison}
	case kAccelerationStructure:
		return shaderir.Type{Main: shaderir.AccelerationStructure}
	case kRayQuery:
		return shaderir.Type{Main: shaderir.RayQuery}
	case kAtomic:
		if t.elem == kI32 {
			return shaderir.Type{Main: shaderir.AtomicInt}
		}
		return shaderir.Type{Main: shaderir.AtomicUint}
	case kPtr:
		if t.arr == nil {
			return shaderir.Type{}
		}
		if t.ptrSpace == "private" {
			return shaderir.Type{Main: shaderir.PtrPrivate, Sub: []shaderir.Type{t.arr.ir()}}
		}
		return shaderir.Type{Main: shaderir.PtrFunction, Sub: []shaderir.Type{t.arr.ir()}}
	}
	return shaderir.Type{}
}

// boolVector reports whether t is a vector of booleans, which the IR
// holds as floats of 0 and 1.
func (t ty) boolVector() bool { return t.k == kVec && t.elem == kBool }

// layout returns t's alignment and size in a uniform buffer, in bytes, as
// WGSL lays it out.
func (t ty) layout() (align, size int) {
	switch t.k {
	case kI32, kU32, kF32:
		return 4, 4
	case kVec:
		switch t.n {
		case 2:
			return 8, 8
		case 3:
			return 16, 12
		}
		return 16, 16
	case kArray:
		a, s := t.arr.layout()
		stride := (s + a - 1) / a * a
		stride = (stride + 15) / 16 * 16
		return max(a, 16), stride * t.n
	}
	return 4, 4
}

// lanes is how many lanes t's value takes among a program's uniforms.
func (t ty) lanes() int { return t.ir().DwordCount() }

// lookupBuiltinType returns the WGSL predeclared type named without a template,
// built as a switch rather than a package-level map so minimal apps that never
// compile a WGSL shader link zero symbols from internal/shader/wgsl.
func lookupBuiltinType(name string) (ty, bool) {
	switch name {
	case "bool":
		return tBool, true
	case "i32":
		return tI32, true
	case "u32":
		return tU32, true
	case "f32":
		return tF32, true
	case "vec2f":
		return vec(kF32, 2), true
	case "vec3f":
		return vec(kF32, 3), true
	case "vec4f":
		return vec(kF32, 4), true
	case "vec2i":
		return vec(kI32, 2), true
	case "vec3i":
		return vec(kI32, 3), true
	case "vec4i":
		return vec(kI32, 4), true
	case "vec2u":
		return vec(kU32, 2), true
	case "vec3u":
		return vec(kU32, 3), true
	case "vec4u":
		return vec(kU32, 4), true
	case "mat2x2f":
		return ty{k: kMat, elem: kF32, n: 2, rows: 2}, true
	case "mat2x3f":
		return ty{k: kMat, elem: kF32, n: 2, rows: 3}, true
	case "mat2x4f":
		return ty{k: kMat, elem: kF32, n: 2, rows: 4}, true
	case "mat3x2f":
		return ty{k: kMat, elem: kF32, n: 3, rows: 2}, true
	case "mat3x3f":
		return ty{k: kMat, elem: kF32, n: 3, rows: 3}, true
	case "mat3x4f":
		return ty{k: kMat, elem: kF32, n: 3, rows: 4}, true
	case "mat4x2f":
		return ty{k: kMat, elem: kF32, n: 4, rows: 2}, true
	case "mat4x3f":
		return ty{k: kMat, elem: kF32, n: 4, rows: 3}, true
	case "mat4x4f":
		return ty{k: kMat, elem: kF32, n: 4, rows: 4}, true
	}
	return ty{}, false
}

// matShapes are the matrix types by name, with their columns and rows.
var matShapes = map[string][2]int{
	"mat2x2": {2, 2}, "mat2x3": {2, 3}, "mat2x4": {2, 4}, "mat3x2": {3, 2}, "mat3x3": {3, 3}, "mat3x4": {3, 4},
	"mat4x2": {4, 2}, "mat4x3": {4, 3}, "mat4x4": {4, 4},
	"mat2x3f": {2, 3}, "mat2x4f": {2, 4}, "mat3x2f": {3, 2}, "mat3x4f": {3, 4}, "mat4x2f": {4, 2}, "mat4x3f": {4, 3},
}

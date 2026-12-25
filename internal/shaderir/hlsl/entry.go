package hlsl

import (
	"strings"

	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// resolveEntryNames returns valid HLSL function names for each active shader
// stage in p. HLSL allows "main" and compiles each stage into its own source
// unit, so only HLSL keywords, built-in types/intrinsics, and identifiers
// emitted at file scope by this writer are renamed.
func resolveEntryNames(p *shaderir.Program) (vEntry, pEntry, cEntry string) {
	vEntry = p.VertexEntry
	if p.VertexFunc.Block != nil {
		if vEntry == "" {
			vEntry = "vs_main"
		}
		vEntry = sanitizeHLSLEntryName(vEntry)
	}
	pEntry = p.FragmentEntry
	if p.FragmentFunc.Block != nil {
		if pEntry == "" {
			pEntry = "fs_main"
		}
		pEntry = sanitizeHLSLEntryName(pEntry)
	}
	cEntry = p.ComputeEntry
	if p.ComputeFunc.Block != nil {
		if cEntry == "" {
			cEntry = "cs_main"
		}
		cEntry = sanitizeHLSLEntryName(cEntry)
	}
	return vEntry, pEntry, cEntry
}

func sanitizeHLSLEntryName(name string) string {
	if isValidHLSLEntryName(name) {
		return name
	}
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

func isValidHLSLEntryName(name string) bool {
	if !isSafeHLSLAsciiIdent(name) {
		return false
	}
	if isHLSLGeneratedTopLevel(name) || isHLSLVectorOrMatrixType(name) {
		return false
	}
	_, reserved := hlslReservedEntryNames[name]
	return !reserved
}

func isSafeHLSLAsciiIdent(name string) bool {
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

// isHLSLGeneratedTopLevel matches the file-scope struct/typedef/buffer/helper/
// global identifiers emitted by pipeWriter (S#, A#, F#, B#, CB#, P#, P#_M#, W#).
func isHLSLGeneratedTopLevel(name string) bool {
	if len(name) >= 2 && name[0] == 'P' {
		i := 1
		for i < len(name) && name[i] >= '0' && name[i] <= '9' {
			i++
		}
		if i == 1 {
			return false
		}
		for i < len(name) {
			if i+2 >= len(name) || name[i] != '_' || name[i+1] != 'M' {
				return false
			}
			i += 2
			start := i
			for i < len(name) && name[i] >= '0' && name[i] <= '9' {
				i++
			}
			if i == start {
				return false
			}
		}
		return true
	}
	rest := ""
	switch {
	case strings.HasPrefix(name, "CB"):
		rest = name[2:]
	case len(name) >= 2 && (name[0] == 'S' || name[0] == 'A' || name[0] == 'F' || name[0] == 'B' || name[0] == 'W'):
		rest = name[1:]
	default:
		return false
	}
	if len(rest) == 0 {
		return false
	}
	for i := 0; i < len(rest); i++ {
		if rest[i] < '0' || rest[i] > '9' {
			return false
		}
	}
	return true
}

func isHLSLVectorOrMatrixType(name string) bool {
	if len(name) >= 2 {
		last := name[len(name)-1]
		if last >= '1' && last <= '4' {
			switch name[:len(name)-1] {
			case "bool", "int", "uint", "dword", "half", "float", "double", "min16float", "min10float", "min16int", "min12int", "min16uint":
				return true
			}
		}
	}
	if len(name) >= 4 && name[len(name)-2] == 'x' {
		c1, c2 := name[len(name)-3], name[len(name)-1]
		if c1 >= '1' && c1 <= '4' && c2 >= '1' && c2 <= '4' {
			switch name[:len(name)-3] {
			case "bool", "int", "uint", "dword", "half", "float", "double", "min16float", "min10float", "min16int", "min12int", "min16uint":
				return true
			}
		}
	}
	return false
}

// hlslReservedEntryNames lists HLSL keywords, built-in resource/shader types,
// intrinsics called unqualified by this writer, and writer-emitted file-scope
// declarations and macros.
var hlslReservedEntryNames = map[string]struct{}{
	// HLSL keywords and reserved words.
	"asm": {}, "asm_fragment": {}, "auto": {}, "bool": {}, "break": {}, "case": {},
	"catch": {}, "cbuffer": {}, "centroid": {}, "char": {}, "class": {}, "column_major": {},
	"compile": {}, "compile_fragment": {}, "const": {}, "const_cast": {}, "continue": {},
	"default": {}, "delete": {}, "discard": {}, "do": {}, "double": {}, "dword": {},
	"dynamic_cast": {}, "else": {}, "enum": {}, "explicit": {}, "export": {}, "extern": {},
	"false": {}, "float": {}, "for": {}, "friend": {}, "fxgroup": {}, "globallycoherent": {},
	"goto": {}, "groupshared": {}, "half": {}, "if": {}, "in": {}, "inline": {}, "inout": {},
	"int": {}, "interface": {}, "line": {}, "lineadj": {}, "linear": {}, "long": {},
	"matrix": {}, "min10float": {}, "min12int": {}, "min16float": {}, "min16int": {}, "min16uint": {},
	"mutable": {}, "namespace": {}, "new": {}, "nointerpolation": {}, "noperspective": {}, "NULL": {},
	"operator": {}, "out": {}, "packoffset": {}, "pass": {}, "pixelfragment": {}, "point": {},
	"precise": {}, "private": {}, "protected": {}, "public": {}, "register": {}, "reinterpret_cast": {},
	"return": {}, "row_major": {}, "sample": {}, "sampler": {}, "sampler1D": {}, "sampler2D": {},
	"sampler3D": {}, "samplerCUBE": {}, "sampler_state": {}, "shared": {}, "short": {}, "signed": {},
	"sizeof": {}, "snorm": {}, "stateblock": {}, "stateblock_state": {}, "static": {}, "static_cast": {},
	"string": {}, "struct": {}, "switch": {}, "tbuffer": {}, "technique": {}, "technique10": {},
	"technique11": {}, "template": {}, "texture": {}, "this": {}, "throw": {}, "triangle": {},
	"triangleadj": {}, "true": {}, "try": {}, "typedef": {}, "typename": {}, "uint": {},
	"uniform": {}, "union": {}, "unorm": {}, "unsigned": {}, "using": {}, "vector": {},
	"vertexfragment": {}, "virtual": {}, "void": {}, "volatile": {}, "while": {},

	// HLSL object and resource types.
	"AppendStructuredBuffer": {}, "BlendState": {}, "Buffer": {}, "ByteAddressBuffer": {},
	"ComputeShader": {}, "ConsumeStructuredBuffer": {}, "DepthStencilState": {}, "DepthStencilView": {},
	"DomainShader": {}, "GeometryShader": {}, "HullShader": {}, "InputPatch": {}, "LineStream": {},
	"OutputPatch": {}, "PixelShader": {}, "PointStream": {}, "RasterizerState": {}, "RenderTargetView": {},
	"RWBuffer": {}, "RWByteAddressBuffer": {}, "RWStructuredBuffer": {}, "RWTexture1D": {},
	"RWTexture1DArray": {}, "RWTexture2D": {}, "RWTexture2DArray": {}, "RWTexture3D": {},
	"SamplerComparisonState": {}, "SamplerState": {}, "StructuredBuffer": {}, "Texture": {},
	"Texture1D": {}, "Texture1DArray": {}, "Texture2D": {}, "Texture2DArray": {}, "Texture2DMS": {},
	"Texture2DMSArray": {}, "Texture3D": {}, "TextureCube": {}, "TextureCubeArray": {},
	"TriangleStream": {}, "VertexShader": {},

	// Writer-emitted macros, helper functions, and structs.
	"VertexIn": {}, "StageOut": {}, "FragOut": {},
	"mod": {}, "modInt": {}, "float2x2FromScalar": {}, "float3x3FromScalar": {}, "float4x4FromScalar": {},

	// HLSL intrinsics called unqualified inside emitted entry bodies.
	"abs": {}, "acos": {}, "all": {}, "any": {}, "asfloat": {}, "asin": {}, "asint": {}, "asuint": {},
	"atan": {}, "atan2": {}, "ceil": {}, "clamp": {}, "clip": {}, "cos": {}, "cosh": {}, "countbits": {},
	"cross": {}, "ddx": {}, "ddx_coarse": {}, "ddx_fine": {}, "ddy": {}, "ddy_coarse": {}, "ddy_fine": {},
	"determinant": {}, "DeviceMemoryBarrierWithGroupSync": {}, "distance": {}, "dot": {}, "exp": {}, "exp2": {}, "faceforward": {}, "firstbithigh": {},
	"firstbitlow": {}, "floor": {}, "fma": {}, "fmod": {}, "frac": {}, "fwidth": {},
	"GroupMemoryBarrierWithGroupSync": {}, "InterlockedAdd": {}, "InterlockedAnd": {},
	"InterlockedCompareExchange": {}, "InterlockedExchange": {}, "InterlockedMax": {},
	"InterlockedMin": {}, "InterlockedOr": {}, "InterlockedXor": {},
	"isinf": {}, "isnan": {}, "ldexp": {}, "length": {}, "lerp": {}, "log": {}, "log2": {},
	"mad": {}, "max": {}, "min": {}, "mul": {}, "normalize": {}, "pow": {}, "reflect": {},
	"refract": {}, "reversebits": {}, "round": {}, "rsqrt": {}, "saturate": {}, "sign": {},
	"sin": {}, "sinh": {}, "smoothstep": {}, "sqrt": {}, "step": {}, "tan": {}, "tanh": {},
	"transpose": {}, "trunc": {},
}

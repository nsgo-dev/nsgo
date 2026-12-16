package hlsl

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// Fragment returns p's fragment entry point as an HLSL (shader model 5)
// function named name, for a renderer's pixel shader to call, after the
// helpers, the uniforms (a cbuffer in register b<cbuffer>, laid out as
// UniformVariableOffsetsInDwords says), the textures (Texture2D T0, T1,
// ... in registers t<texture> on) and the functions it reaches:
//
//	float4 name(float4 position, ...varyings)
func Fragment(p *shaderir.Program, name string, cbuffer, texture int) string {
	lib, entry, funcs := p.FragmentLibrary()
	if entry == nil {
		return ""
	}
	c := &compileContext{library: true}
	offsets := UniformVariableOffsetsInDwords(lib)

	lines := append(strings.Split(utilFuncs, "\n"), "", "{{.Structs}}")
	if len(lib.Uniforms) > 0 {
		lines = append(lines, "", fmt.Sprintf("cbuffer Uniforms : register(b%d) {", cbuffer))
		for i, t := range lib.Uniforms {
			offset := fmt.Sprintf("c%d", offsets[i]/UniformVariableBoundaryInDwords)
			if k := offsets[i] % UniformVariableBoundaryInDwords; k > 0 {
				offset += "." + string("xyzw"[k])
			}
			lines = append(lines, fmt.Sprintf("\t%s : packoffset(%s);", c.varDecl(lib, &t, fmt.Sprintf("U%d", i)), offset))
		}
		lines = append(lines, "}")
	}
	lines = append(lines, "")
	for i := 0; i < lib.TextureCount; i++ {
		lines = append(lines, fmt.Sprintf("Texture2D T%d : register(t%d);", i, texture+i))
	}
	lines = append(lines, c.privateDecls(lib)...)
	lines = append(lines, "", "{{.FlatPrivHelpers}}", "")
	for _, f := range funcs {
		lines = append(lines, c.function(lib, f, true)...)
	}
	for _, f := range funcs {
		lines = append(lines, "")
		lines = append(lines, c.function(lib, f, false)...)
	}

	var params, args []string
	for i, t := range entry.InParams {
		n := "position"
		if i > 0 {
			n = fmt.Sprintf("v%d", i-1)
		}
		params, args = append(params, c.varDecl(lib, &t, n)), append(args, n)
	}
	lines = append(lines, "",
		fmt.Sprintf("float4 %s(%s) {", name, strings.Join(params, ", ")),
		fmt.Sprintf("\treturn F%d(%s);", entry.Index, strings.Join(args, ", ")),
		"}")

	ls := strings.Join(lines, "\n")
	ls = strings.ReplaceAll(ls, "{{.Structs}}", c.structDecls(lib))
	ls = strings.ReplaceAll(ls, "{{.FlatPrivHelpers}}", c.flatPrivHelperDecls())
	ls = regexp.MustCompile(`\n\n+`).ReplaceAllString(ls, "\n\n")
	return strings.TrimSpace(ls) + "\n"
}

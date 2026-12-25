package shaderir_test

import (
	"testing"

	wgslfront "github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// rayQueryBlock calls rayQueryProceed, so a program holding it anywhere uses ray queries.
func rayQueryBlock() *shaderir.Block {
	return &shaderir.Block{Stmts: []shaderir.Stmt{{
		Type: shaderir.ExprStmt,
		Exprs: []shaderir.Expr{{
			Type:  shaderir.Call,
			Exprs: []shaderir.Expr{{Type: shaderir.BuiltinFuncExpr, BuiltinFunc: shaderir.RayQueryProceed}},
		}},
	}}}
}

func TestUsesRayQueryLooksAtEntriesAndEveryFunction(t *testing.T) {
	for _, c := range []struct {
		name string
		p    shaderir.Program
		want bool
	}{
		{"none", shaderir.Program{VertexFunc: shaderir.VertexFunc{Block: &shaderir.Block{}}, Funcs: []shaderir.Func{{Block: &shaderir.Block{}}}}, false},
		{"entry", shaderir.Program{FragmentFunc: shaderir.FragmentFunc{Block: rayQueryBlock()}}, true},
		// Backends emit every function, so one no entry point calls still counts.
		{"unreached function", shaderir.Program{VertexFunc: shaderir.VertexFunc{Block: &shaderir.Block{}}, Funcs: []shaderir.Func{{Index: 3, Block: rayQueryBlock()}}}, true},
		{"function parameter", shaderir.Program{Funcs: []shaderir.Func{{InParams: []shaderir.Type{{Main: shaderir.RayQuery}}}}}, true},
		{"binding", shaderir.Program{Bindings: []shaderir.Binding{{Kind: shaderir.BindingAccelerationStructure}}}, true},
	} {
		if got := c.p.UsesRayQuery(); got != c.want {
			t.Errorf("%s: UsesRayQuery() = %t, want %t", c.name, got, c.want)
		}
		c.p.MemoizeRayQuery()
		if got := c.p.UsesRayQuery(); got != c.want {
			t.Errorf("%s: memoized UsesRayQuery() = %t, want %t", c.name, got, c.want)
		}
	}
}

// Programs the WGSL front end and the decoder build walk for UsesRayQuery once, when they are built (#6028). Each test program below then gains a ray query in place, which a built Program must never do: a memoized answer stays false, while a copy, which does not inherit it, walks and sees the change.
func TestUsesRayQueryWalksBuiltProgramsOnce(t *testing.T) {
	compiled, err := wgslfront.CompilePipeline(`
@vertex fn vs_main(@location(0) pos: vec2<f32>) -> @builtin(position) vec4<f32> {
	return vec4<f32>(pos, 0.0, 1.0);
}
@fragment fn fs_red() -> @location(0) vec4<f32> { return vec4<f32>(1.0, 0.0, 0.0, 1.0); }
@fragment fn fs_blue() -> @location(0) vec4<f32> { return vec4<f32>(0.0, 0.0, 1.0, 1.0); }
`)
	if err != nil {
		t.Fatalf("CompilePipeline: %v", err)
	}
	selected, err := compiled.SelectEntries("vs_main", "fs_blue", "")
	if err != nil {
		t.Fatalf("SelectEntries: %v", err)
	}
	encoded, err := shaderir.MarshalShader(&shaderir.CompiledShader{
		Kind:            shaderir.KindPipeline,
		Program:         compiled.IR,
		VertexEntries:   compiled.VertexEntries,
		FragmentEntries: compiled.FragmentEntries,
		Variants:        []shaderir.PipelineVariant{{Vertex: "vs_main", Fragment: "fs_blue", Program: selected}},
	})
	if err != nil {
		t.Fatalf("MarshalShader: %v", err)
	}
	decoded, err := shaderir.UnmarshalShader(encoded)
	if err != nil {
		t.Fatalf("UnmarshalShader: %v", err)
	}

	for _, c := range []struct {
		name string
		p    *shaderir.Program
	}{
		{"compiled", compiled.IR},
		{"selected entries", selected},
		{"decoded", decoded.Program},
		{"decoded variant", decoded.Variants[0].Program},
	} {
		if c.p.UsesRayQuery() {
			t.Fatalf("%s: UsesRayQuery() = true for a program without ray queries", c.name)
		}
		c.p.Funcs = append(c.p.Funcs, shaderir.Func{Index: 1 << 20, Block: rayQueryBlock()})
		if c.p.UsesRayQuery() {
			t.Errorf("%s: UsesRayQuery() walked the program again instead of returning the stored answer", c.name)
		}
		if n := testing.AllocsPerRun(10, func() { c.p.UsesRayQuery() }); n != 0 {
			t.Errorf("%s: UsesRayQuery() allocated %v times per call, want 0", c.name, n)
		}
		cp := *c.p
		if !cp.UsesRayQuery() {
			t.Errorf("%s: a copy of the program inherited its stored answer", c.name)
		}
	}
}

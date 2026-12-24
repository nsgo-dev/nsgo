package msl_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir/msl"
)

// mslLoop is a loop in written MSL.
type mslLoop struct {
	parent    *mslLoop
	continues bool
	line      int
}

// nestedContinues returns the lines of the loops in src that continue inside a loop that continues as well, the shape Metal's compiler for AMD GPUs gets wrong (#5650).
func nestedContinues(t *testing.T, src string) []int {
	t.Helper()
	type scope struct{ loop *mslLoop }
	var (
		stack []scope
		all   []*mslLoop
	)
	innermost := func() *mslLoop {
		for _, sc := range slices.Backward(stack) {
			if sc.loop != nil {
				return sc.loop
			}
		}
		return nil
	}
	for n, line := range strings.Split(src, "\n") {
		s := strings.TrimSpace(line)
		if strings.HasPrefix(s, "}") {
			if len(stack) == 0 {
				t.Fatalf("line %d closes nothing:\n%s", n+1, src)
			}
			stack = stack[:len(stack)-1]
		}
		if s == "continue;" {
			l := innermost()
			if l == nil {
				t.Fatalf("line %d continues outside a loop:\n%s", n+1, src)
			}
			l.continues = true
		}
		if strings.HasSuffix(s, "{") {
			var sc scope
			if strings.HasPrefix(s, "for (") || strings.HasPrefix(s, "while (") {
				sc.loop = &mslLoop{parent: innermost(), line: n + 1}
				all = append(all, sc.loop)
			}
			stack = append(stack, sc)
		}
	}
	var bad []int
	for _, l := range all {
		if !l.continues {
			continue
		}
		for p := l.parent; p != nil; p = p.parent {
			if p.continues {
				bad = append(bad, l.line)
				break
			}
		}
	}
	return bad
}

const nestedContinueBody = `
	var i = 0u;
	var n = 0u;
	loop {
		if (i >= 16u) { break; }
		if (i == k % 6u) { i = k % 6u + 2u; continue; }
		i = i + 1u;
		let stop = i + k % 4u;
		loop {
			if (i >= stop) { break; }
			i = i + 1u;
			if (k > 7u) { if (((i + k) & 3u) == 0u) { continue; } }
			n = n + 1u;
			for (var j = 0u; j < 3u; j++) {
				if (j == n % 3u) { continue; }
				n = n + j;
			}
		}
	}
`

// A loop that continues keeps its continue only where no loop around it continues too: the outer ones run their body in a loop of one pass, which their continue leaves (#5650).
func TestNestedLoopsContinueOnlyInnermost(t *testing.T) {
	t.Run("pipeline", func(t *testing.T) {
		prog, err := wgsl.CompilePipeline(`
@group(0) @binding(0) var<storage, read_write> out: array<u32>;

@compute @workgroup_size(1)
fn run(@builtin(global_invocation_id) id: vec3<u32>) {
	let k = id.x;` + nestedContinueBody + `
	out[k] = n * 256u + i;
}
`)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := msl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("msl.CompilePipeline: %v", err)
		}
		checkNestedContinues(t, out.Source)
	})
	t.Run("fragment", func(t *testing.T) {
		p, err := wgsl.Compile(`
fn shade(uv: vec2f) -> vec4f {
	let k = u32(uv.x * 255.0);` + nestedContinueBody + `
	return vec4f(f32(n), f32(i), 0.0, 1.0);
}
`)
		if err != nil {
			t.Fatalf("wgsl.Compile: %v", err)
		}
		checkNestedContinues(t, msl.Fragment(p.IR, "f"))
	})
}

func checkNestedContinues(t *testing.T, src string) {
	t.Helper()
	if !strings.Contains(src, "continue;") {
		t.Errorf("MSL keeps no continue for the innermost loops:\n%s", src)
	}
	if bad := nestedContinues(t, src); len(bad) > 0 {
		t.Errorf("MSL loops at lines %v continue inside a loop that continues:\n%s", bad, src)
	}
	if !strings.Contains(src, "__pass") || !strings.Contains(src, "__brk") {
		t.Errorf("MSL has no one-pass loop around an outer loop's body:\n%s", src)
	}
}

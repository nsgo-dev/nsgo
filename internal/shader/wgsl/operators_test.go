package wgsl_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
)

// operatorSource returns a compute shader whose line 3 is stmt, with numbers i, j and k and bools x, y and z.
func operatorSource(stmt string) string {
	return "@compute @workgroup_size(1) fn main(@builtin(workgroup_id) id: vec3<u32>) {\nlet i = id.x; let j = id.y; let k = id.z; let x = i == 1u; let y = j == 1u; let z = k == 1u;\n" + stmt + "\n}\nfn both(x: bool, y: bool) -> bool { return x == y; }\n"
}

// Two binary operators stand beside each other without parentheses only where WGSL's grammar lets them (#6799). allowed was compared with Chromium's compiler for every pair.
func TestOperatorPairsNeedParentheses(t *testing.T) {
	ops := strings.Fields("|| && | ^ & == != < <= > >= << >> + - * / %")
	arithmetic, relational := strings.Fields("+ - * / %"), strings.Fields("== != < <= > >=")
	allowed := map[string]bool{"|| ||": true, "&& &&": true, "| |": true, "^ ^": true, "& &": true}
	for _, a := range arithmetic {
		for _, b := range arithmetic {
			allowed[a+" "+b] = true
		}
		for _, b := range append([]string{"||", "&&"}, relational...) {
			allowed[a+" "+b], allowed[b+" "+a] = true, true
		}
	}
	for _, a := range append([]string{"||", "&&"}, "<<", ">>") {
		for _, b := range append(relational, "<<", ">>") {
			shiftA, shiftB := a == "<<" || a == ">>", b == "<<" || b == ">>"
			if !shiftA || !shiftB {
				allowed[a+" "+b], allowed[b+" "+a] = true, true
			}
		}
	}
	for _, a := range ops {
		for _, b := range ops {
			_, err := wgsl.CompilePipeline(operatorSource(fmt.Sprintf("_ = 1u %s j %s k;", a, b)))
			mixed := err != nil && strings.Contains(err.Error(), "without parentheses")
			if pair := a + " " + b; mixed == allowed[pair] {
				t.Errorf("1u %s j %s k: allowed = %v, want %v (%v)", a, b, !mixed, allowed[pair], err)
			} else if mixed && (!strings.Contains(err.Error(), a) || !strings.Contains(err.Error(), b)) {
				t.Errorf("1u %s j %s k: the error does not name both: %v", a, b, err)
			}
		}
	}
}

func TestOperatorErrorsSayWhereAndWhat(t *testing.T) {
	const list = "WGSL reads this < and the > after it as a template list"
	for stmt, want := range map[string]string{
		"_ = x && y || z;":                 "3:12: && and || cannot be mixed without parentheses: add them around the one to evaluate first",
		"_ = x || y && z;":                 "3:12: || and && cannot be mixed",
		"_ = i & 1u == 0u;":                "3:12: & and == cannot be mixed",
		"_ = i + 1u << 2u;":                "3:12: + and << cannot be mixed",
		"_ = i << 1u << 2u;":               "3:13: << cannot follow << without parentheses",
		"_ = i * j + k >> 1u;":             "3:15: + and >> cannot be mixed",
		"_ = both(x, (y && z) || x && y);": "3:27: || and && cannot be mixed",
		"if x && y || z { }":               "3:11: && and || cannot be mixed",
		"_ = i < j > k;":                   "3:11: < and > cannot be mixed",
		"_ = i < j >> k;":                  "3:7: " + list,
		"_ = both(i < j, k > i);":          "3:12: " + list,
		"_ = both(i < j, k >= i) || x;":    "3:12: " + list,
		"_ = both(id.x < j, (k) > i);":     "3:15: " + list,
	} {
		_, err := wgsl.CompilePipeline(operatorSource(stmt))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error = %v, want %q", stmt, err, want)
		}
	}
	for _, stmt := range []string{
		"_ = (x && y) || z;",
		"_ = x && (y || z);",
		"_ = !x && i + 1u < j * 2u && i == k;",
		"_ = (i & 1u) == 0u;",
		"_ = i & ~j & (1u << k);",
		"_ = (i + 1u) << (2u + k);",
		"_ = 1u < j >> k;",
		"_ = i < (j >> k);",
		"_ = i <= j >> k;",
		"_ = i < j && k > i;",
		"_ = i < j || k > i;",
		"_ = both((i < j), k > i);",
		"_ = both(i < j, (k > i));",
		"_ = both(k > i, i < j);",
		"_ = array<vec2<u32>, 2>(vec2<u32>(i, j), vec2<u32>())[i % 2u].x > j;",
		"for (var a = 0u; a < j; a++) { if a > k { break; } }",
		"var a = i; a <<= j + 1u; a = a >> 1u; a >>= 1u;",
		"var a = array<vec2<u32>, 2>(); a[i].x = 1u; let b: vec2<u32>= a[0]; _ = i > b.x;",
	} {
		if _, err := wgsl.CompilePipeline(operatorSource(stmt)); err != nil {
			t.Errorf("%s: %v", stmt, err)
		}
	}
}

func TestLoopStepPast64Bits(t *testing.T) {
	_, err := wgsl.Compile("fn shade(uv: vec2f) -> vec4f { var s = 0; for (var i = 0; i < 4; i += 99999999999999999999) { s += i; } return vec4f(f32(s)); }")
	if err == nil || !strings.Contains(err.Error(), "does not fit a i32") {
		t.Errorf("a loop stepping by 99999999999999999999: %v, want an error that an i32 does not hold it", err)
	}
}

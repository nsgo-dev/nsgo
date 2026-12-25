package moduletest

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/fullmatrix"
)

// fusedMultiplyAdd matches arm64's fused multiply-add and multiply-subtract instructions in go tool objdump's output.
var fusedMultiplyAdd = regexp.MustCompile(`\bFN?M(ADD|SUB)[SD]\b`)

// fmaFree lists, by package, functions whose results must match across architectures and that internal/driver's and base/plot's probes do not disassemble: core's color schemes, base's HSB and HSL conversions, the terminal's contrast adjustment and the macOS scroll indicator's grays (#6021).
var fmaFree = []struct {
	pkg, funcs string
	want       []string
}{
	{"core", `OKLCHScheme\.Map|HCTScheme\.Map|\(\*AnchorScheme\)\.(Map|solve)|labDistance|solveLinear`, []string{"core.OKLCHScheme.Map", "core.HCTScheme.Map", "core.(*AnchorScheme).Map", "core.labDistance", "core.solveLinear"}},
	{"base", `hueOf|rgbToHSB|hsbToRGB|rgbToHSL|hslToRGB`, []string{"base.hsbToRGB", "base.rgbToHSL", "base.hslToRGB"}},
	{"base/terminal", `compositeColor|minimumContrast`, []string{"terminal.compositeColor", "terminal.minimumContrast"}},
	{"internal/platform/macos", `gray`, []string{"macos.gray"}},
}

// TestColorMathEmitsNoFusedMultiplyAdd compiles each package of fmaFree for darwin/arm64, disassembles its functions and fails when one holds a fused multiply-add. The Go specification lets a compiler fuse x*y + z unless an explicit conversion rounds the product, and arm64's compiler does, so a fused color channel or lerp rounds differently from amd64 and can flip a rounded channel between architectures. Cross-compiling lets the check run on any machine that builds darwin/arm64, CI's link tests included.
func TestColorMathEmitsNoFusedMultiplyAdd(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("needs the go command")
	}
	if !fullmatrix.Builds("darwin", "arm64", "") {
		t.Skipf("this run does not build darwin/arm64; %s names what it builds", fullmatrix.Env)
	}
	t.Parallel()
	for _, c := range fmaFree {
		t.Run(c.pkg, func(t *testing.T) {
			archive := filepath.Join(t.TempDir(), "pkg.a")
			build := exec.Command("go", "build", "-buildvcs=false", "-o", archive, "./"+c.pkg)
			build.Dir = moduleRoot
			build.Env = append(os.Environ(), "GOOS=darwin", "GOARCH=arm64", "CGO_ENABLED=0")
			if out, err := build.CombinedOutput(); err != nil {
				t.Fatalf("go build ./%s: %v\n%s", c.pkg, err, out)
			}
			pattern := `^github\.com/nsgo-dev/nsgo/` + regexp.QuoteMeta(c.pkg) + `\.(` + c.funcs + `)(\.func\d+)*$`
			out, err := exec.Command("go", "tool", "objdump", "-s", pattern, archive).CombinedOutput()
			if err != nil {
				t.Fatalf("go tool objdump: %v\n%s", err, out)
			}
			seen := map[string]bool{}
			var current string
			for line := range strings.Lines(string(out)) {
				if name, ok := strings.CutPrefix(line, "TEXT "); ok {
					current, _, _ = strings.Cut(name, " ")
					current = strings.TrimSuffix(current[strings.LastIndex(current, "/")+1:], "(SB)")
					seen[current] = true
					continue
				}
				if fusedMultiplyAdd.MatchString(line) {
					t.Errorf("%s: fused multiply-add %s", current, strings.TrimSpace(line))
				}
			}
			for _, s := range c.want {
				if !seen[s] {
					t.Errorf("go tool objdump found no %s in ./%s; found %v", s, c.pkg, seen)
				}
			}
		})
	}
}

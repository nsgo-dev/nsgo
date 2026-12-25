package plot

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// fmaInstruction matches arm64's fused multiply-add and multiply-subtract instructions in go tool objdump's output.
var fmaInstruction = regexp.MustCompile(`\bFN?M(ADD|SUB)[SD]\b`)

// mixOKLabFunc keeps mixOKLab's own body in the package's test binary, beside the copies inlined into its callers.
var mixOKLabFunc = mixOKLab

// TestColorMathEmitsNoFusedMultiplyAdd builds the package's test binary with its symbols on arm64, as go test -c does and a test run does not, disassembles it and fails when the plot's color math or a pose's lerp holds a fused multiply-add. arm64's compiler fuses x*y + z unless an explicit conversion rounds the product, so a fused ramp or OKLab mix rounds differently from amd64 and a plot's colors differ between architectures (#5914), as do the positions a fused lerp draws a change stopped part way at (#6021).
func TestColorMathEmitsNoFusedMultiplyAdd(t *testing.T) {
	if runtime.GOARCH != "arm64" {
		t.Skip("fused multiply-adds are checked in arm64 code")
	}
	if runtime.GOOS == "android" || runtime.GOOS == "ios" {
		t.Skip("the go tool is not on the device")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("the go tool is not on PATH")
	}
	if mixOKLabFunc(0xff0000ff, 0x0000ffff, 0.5) == 0 {
		t.Fatal("mixOKLab mixed red and blue into nothing")
	}
	exe := filepath.Join(t.TempDir(), "plot.test")
	if out, err := exec.Command(goTool, "test", "-c", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("go test -c: %v\n%s", err, out)
	}
	out, err := exec.Command(goTool, "tool", "objdump", "-s", `/base/plot\.(mixOKLab|toOKLab|oklab\.color|ramp|isDark|ColorScale\.shade|((cell|tree|pie|sankey|dot|value|radial)Pose|radiusOf|sectorShape|arcPose|radialGridShape)\.lerp(\.func\d+)?|(cell|tree)Spot\.scaled(\.func\d+)?|sankeyPose\.nodeFrom|lerpDomain)$`, exe).CombinedOutput()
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
		if fmaInstruction.MatchString(line) {
			t.Errorf("%s: fused multiply-add %s", current, strings.TrimSpace(line))
		}
	}
	for _, s := range []string{"plot.mixOKLab", "plot.cellPose.lerp", "plot.treePose.lerp", "plot.treeSpot.scaled", "plot.piePose.lerp", "plot.dotPose.lerp"} {
		if !seen[s] {
			t.Errorf("go tool objdump found no %s in the package's test binary; found %v", s, seen)
		}
	}
}

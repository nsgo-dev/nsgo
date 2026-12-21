package fullmatrix

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestOn(t *testing.T) {
	t.Setenv("CI", "true")
	for env, want := range map[string]bool{"": false, "0": false, "false": false, "1": true, "true": true, "all": true, "js/wasm": true, "android,tags": true} {
		t.Setenv(Env, env)
		if got := On(); got != want {
			t.Errorf("%s=%q: On() = %t, want %t", Env, env, got, want)
		}
	}
}

func TestLocal(t *testing.T) {
	if !Local(runtime.GOOS, runtime.GOARCH, "") {
		t.Error("this machine's own build is not local")
	}
	if Local(runtime.GOOS, runtime.GOARCH, "nsgodev") {
		t.Error("a tagged build is local")
	}
	if Local("plan9", runtime.GOARCH, "") {
		t.Error("another system's build is local")
	}
}

func TestBuilds(t *testing.T) {
	other := "plan9"
	if runtime.GOOS == other {
		other = "js"
	}
	for _, tc := range []struct {
		env, only    string
		goos, goarch string
		tags         string
		want         bool
	}{
		{"", "", runtime.GOOS, runtime.GOARCH, "", true},
		{"", "", runtime.GOOS, runtime.GOARCH, "nsgodev", false},
		{"", "", other, "amd64", "", false},
		{"1", "", other, "amd64", "nsgo_noupdates", true},
		{other, "", other, "amd64", "", true},
		{other, "", other, "amd64", "nsgodev", true},
		{other, "", other, "amd64", "nsgo_noupdates", false},
		{other + ",tags", "", other, "amd64", "nsgo_noupdates", true},
		{other + "/arm64", "", other, "amd64", "", false},
		{other, "", runtime.GOOS, runtime.GOARCH, "nsgodev", true},
		{other, "", runtime.GOOS, runtime.GOARCH, "", true},
		// Under OnlyEnv the default run's builds are left to it, and only what OnlyEnv names is built.
		{other, "1", runtime.GOOS, runtime.GOARCH, "", false},
		{other, "1", other, "amd64", "", true},
		{"1", other, other, "amd64", "", true},
		{"1", "linux,windows", other, "amd64", "", other == "linux" || other == "windows"},
	} {
		t.Setenv(Env, tc.env)
		t.Setenv(OnlyEnv, tc.only)
		if got := Builds(tc.goos, tc.goarch, tc.tags); got != tc.want {
			t.Errorf("%s=%q %s=%q: Builds(%s, %s, %q) = %t, want %t", Env, tc.env, OnlyEnv, tc.only, tc.goos, tc.goarch, tc.tags, got, tc.want)
		}
	}
}

type recorder struct{ skipped bool }

func (*recorder) Helper()                {}
func (r *recorder) Skipf(string, ...any) { r.skipped = true }

func TestNeeds(t *testing.T) {
	host := runtime.GOOS + "/" + runtime.GOARCH
	for _, tc := range []struct {
		env, only string
		targets   []string
		run       bool
	}{
		{"", "", []string{host}, true},
		{"", "", []string{"js/wasm"}, false},
		{"", "", []string{Modules}, false},
		{"1", "", []string{"js/wasm", "windows/arm64"}, true},
		{"js", "", []string{"js/wasm"}, true},
		{"js", "", []string{"js/wasm", "windows/arm64"}, false},
		{"js,windows", "", []string{"js/wasm", "windows/arm64"}, true},
		{Modules, "", []string{Modules}, true},
		// Under OnlyEnv a test runs in the job its first target belongs to, and never where the default run covers it.
		{"1", "1", []string{host}, false},
		{"1", "1", []string{"js/wasm"}, true},
		{"1", "js", []string{"js/wasm", "windows/arm64"}, true},
		{"1", "windows", []string{"js/wasm", "windows/arm64"}, false},
		{"js", "js", []string{"js/wasm", "windows/arm64"}, false},
	} {
		t.Setenv(Env, tc.env)
		t.Setenv(OnlyEnv, tc.only)
		var r recorder
		if Needs(&r, tc.targets...); r.skipped == tc.run {
			t.Errorf("%s=%q %s=%q: Needs(%q) ran %t, want %t", Env, tc.env, OnlyEnv, tc.only, tc.targets, !r.skipped, tc.run)
		}
	}
}

func TestGatedTests(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a_test.go"), []byte(`package p

import "testing"

var built = sync.OnceValue(func() bool { fullmatrix.Needs(nil, "js/wasm"); return true })

func helper(t *testing.T) { fullmatrix.Needs(t, "js/wasm") }

func (f fixture) build(t *testing.T) { helper(t) }

func TestDirect(t *testing.T) { fullmatrix.Needs(t, "windows/amd64") }
func TestThroughHelpers(t *testing.T) { var f fixture; f.build(t) }
func TestThroughAVariable(t *testing.T) { built() }
func TestLinks(t *testing.T) { t.Run("x", func(t *testing.T) { _ = fullmatrix.Builds("js", "wasm", "") }) }
func TestPlain(t *testing.T) { helperless() }
func helperless() {}
func TestCallsAMethodNamedLikeAFunction(t *testing.T) { var f fixture; f.helper() }
`), 0o644)
	os.WriteFile(filepath.Join(dir, "b_test.go"), []byte("package p\n\nfunc TestElsewhere(t *testing.T) { helper(t) }\n"), 0o644)
	got := gatedTests(dir)
	want := []string{"TestDirect", "TestElsewhere", "TestLinks", "TestThroughAVariable", "TestThroughHelpers"}
	if !slices.Equal(got, want) {
		t.Fatalf("gatedTests = %q, want %q", got, want)
	}
}

// The package's own tests always run under the guard, whatever On says, so CI tests it too.
func TestMain(m *testing.M) { os.Exit(install()(m.Run())) }

func TestGuardScript(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows runs no shell scripts and goes unguarded")
	}
	dir := t.TempDir()
	real := filepath.Join(dir, "real go")
	os.WriteFile(real, []byte("#!/bin/sh\necho real \"$@\"\n"), 0o755)
	refused := filepath.Join(dir, "it's refused")
	script := filepath.Join(dir, "go")
	os.WriteFile(script, []byte(guardScript(real, refused, []string{"darwin/arm64", "android/*", "js/wasm"})), 0o755)
	for _, tc := range []struct {
		args       []string
		goos, arch string
		refuse     bool
	}{
		{[]string{"build", "."}, "", "", false},
		{[]string{"build", "."}, "darwin", "arm64", false},
		{[]string{"build", "."}, "js", "wasm", false},
		{[]string{"build", "."}, "android", "amd64", false},
		{[]string{"build", "."}, "plan9", "amd64", true},
		{[]string{"build", "."}, "js", "amd64", true},
		{[]string{"vet", "./..."}, "", "amd64", true},
		{[]string{"-C", "dir", "test", "."}, "linux", "", true},
		{[]string{"-C=dir", "run", "."}, "linux", "", true},
		{[]string{"install", "."}, "windows", "", true},
		{[]string{"list", "-deps", "."}, "linux", "", false},
		{[]string{"list", "-export", "."}, "linux", "", true},
		{[]string{"list", "-compiled=true", "."}, "linux", "", true},
		{[]string{"env", "GOROOT"}, "linux", "", false},
		{[]string{"version"}, "", "", false},
	} {
		os.Remove(refused)
		cmd := exec.Command(script, tc.args...)
		cmd.Env = append(os.Environ(), "GOOS="+tc.goos, "GOARCH="+tc.arch)
		out, err := cmd.CombinedOutput()
		record, _ := os.ReadFile(refused)
		if tc.refuse {
			if err == nil || !strings.Contains(string(out), "fullmatrix: refused go "+strings.Join(tc.args, " ")) || !strings.Contains(string(record), strings.Join(tc.args, " ")) {
				t.Errorf("%q with GOOS=%q GOARCH=%q went through: %v %q, record %q", tc.args, tc.goos, tc.arch, err, out, record)
			}
		} else if err != nil || string(out) != "real "+strings.Join(tc.args, " ")+"\n" || len(record) > 0 {
			t.Errorf("%q with GOOS=%q GOARCH=%q was refused: %v %q, record %q", tc.args, tc.goos, tc.arch, err, out, record)
		}
	}
}

func TestGuardRefusesOtherSystemsBuilds(t *testing.T) {
	dir := os.Getenv(guardEnv)
	if dir == "" {
		t.Skip("the guard is not installed: Windows, or no go on PATH")
	}
	other := "plan9"
	if runtime.GOOS == other {
		other = "js"
	}
	mod := t.TempDir()
	os.WriteFile(filepath.Join(mod, "go.mod"), []byte("module guarded\n\ngo 1.26\n"), 0o644)
	os.WriteFile(filepath.Join(mod, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644)
	// The real go answers what does not build.
	if out, err := exec.Command("go", "env", "GOROOT").Output(); err != nil || len(bytes.TrimSpace(out)) == 0 {
		t.Fatalf("go env GOROOT through the guard: %q, %v", out, err)
	}
	cmd := exec.Command("go", "build", "-o", os.DevNull, ".")
	cmd.Dir = mod
	cmd.Env = append(os.Environ(), "GOOS="+other, "GOARCH=amd64")
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "fullmatrix: refused go build") {
		t.Fatalf("a build for %s went through the guard: %v\n%s", other, err, out)
	}
	record := filepath.Join(dir, refusedFile)
	data, _ := os.ReadFile(record)
	if !strings.Contains(string(data), "for "+other+"/amd64") {
		t.Fatalf("the guard did not record the refused build: %q", data)
	}
	// This test refused on purpose: leave the run passing.
	os.Remove(record)
}

package fullmatrix

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestOn(t *testing.T) {
	for _, tc := range []struct {
		env, ci string
		want    bool
	}{
		{"", "", false},
		{"", "true", true},
		{"1", "", true},
		{"true", "", true},
		{"0", "true", false},
		{"false", "true", false},
		{"maybe", "", false},
		{"maybe", "true", true},
	} {
		t.Setenv(Env, tc.env)
		t.Setenv("CI", tc.ci)
		if got := On(); got != tc.want {
			t.Errorf("%s=%q CI=%q: On() = %t, want %t", Env, tc.env, tc.ci, got, tc.want)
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

type recorder struct{ skipped bool }

func (*recorder) Helper()                {}
func (r *recorder) Skipf(string, ...any) { r.skipped = true }

func TestSkip(t *testing.T) {
	t.Setenv("CI", "")
	t.Setenv(Env, "0")
	var r recorder
	if Skip(&r, "android"); !r.skipped {
		t.Error("Skip ran a build of the full matrix with it off")
	}
	t.Setenv(Env, "1")
	r = recorder{}
	if Skip(&r, "android"); r.skipped {
		t.Error("Skip skipped a build of the full matrix with it on")
	}
}

// GitHub Actions sets CI, so its jobs build the whole matrix; a workflow that turned it off would lose coverage.
func TestCIBuildsTheFullMatrix(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") == "true" && !On() {
		t.Fatalf("a GitHub Actions job runs without the full matrix: CI=%q %s=%q", os.Getenv("CI"), Env, os.Getenv(Env))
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
	os.WriteFile(script, []byte(guardScript(real, refused, "darwin", "arm64")), 0o755)
	for _, tc := range []struct {
		args       []string
		goos, arch string
		refuse     bool
	}{
		{[]string{"build", "."}, "", "", false},
		{[]string{"build", "."}, "darwin", "arm64", false},
		{[]string{"build", "."}, "js", "wasm", true},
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

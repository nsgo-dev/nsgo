package fullmatrix

import (
	"os"
	"runtime"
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

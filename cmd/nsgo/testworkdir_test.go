package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The work directory is the same for each run in a workspace, apart for runs at once, emptied as a run releases it, and under the GOTMPDIR the user chose or, without one, the user's cache directory.
func TestTestWorkDirIsFixedPerWorkspace(t *testing.T) {
	gotmpdir := t.TempDir()
	module := t.TempDir()
	writeFiles(t, module, map[string]string{"go.mod": "module fixed\n", "sub/a.go": "package sub\n"})
	first, release, err := testWorkDir(gotmpdir, module)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(first) != gotmpdir {
		t.Errorf("work directory %s is not under GOTMPDIR %s", first, gotmpdir)
	}
	if err := os.WriteFile(filepath.Join(first, "left"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	// A run at once in the same workspace, from a package below its root, takes another slot.
	second, releaseSecond, err := testWorkDir(gotmpdir, filepath.Join(module, "sub"))
	if err != nil {
		t.Fatal(err)
	}
	if second == first {
		t.Fatalf("two runs at once share %s", first)
	}
	releaseSecond()
	release()
	if entries, err := os.ReadDir(first); err != nil || len(entries) != 0 {
		t.Fatalf("released work directory holds %v (%v)", entries, err)
	}
	again, release, err := testWorkDir(gotmpdir, module)
	if err != nil {
		t.Fatal(err)
	}
	release()
	if again != first {
		t.Errorf("the next run works in %s, not %s", again, first)
	}
	other, release, err := testWorkDir(gotmpdir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	release()
	if other == first {
		t.Errorf("another workspace shares %s", first)
	}

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("LocalAppData", filepath.Join(home, "AppData"))
	cache, err := os.UserCacheDir()
	if err != nil {
		t.Skip(err)
	}
	dir, release, err := testWorkDir("", module)
	if err != nil {
		t.Fatal(err)
	}
	release()
	if !strings.HasPrefix(dir, cache+string(filepath.Separator)) {
		t.Errorf("without GOTMPDIR the work directory %s is not under the cache directory %s", dir, cache)
	}
}

// A second run of a package whose tests call t.TempDir comes from go test's cache, as nsgo test hands go test the same GOTMPDIR and environment each time.
func TestRunTestsCachesTempDirTests(t *testing.T) {
	if testing.Short() {
		t.Skip("runs go test")
	}
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod": "module tempdircache\n\ngo 1.26\n",
		// The test reads every variable it gets, and so makes each an input of its cached result: one nsgo test changed from run to run, such as a fresh GOTMPDIR, would run it again.
		"temp_test.go": `package tempdircache

import (
	"os"
	"strings"
	"testing"
)

func TestTemp(t *testing.T) {
	_ = t.TempDir()
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		_ = os.Getenv(name)
	}
}
`,
	})
	p, err := loadForTest(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	// The run's GOTMPDIR is this test's own, so the first run's cached result is from this test alone.
	t.Setenv("GOTMPDIR", t.TempDir())
	var outs []string
	for range 2 {
		out := captureStderr(t, func() { err = runTests(t.Context(), p, testOptions{env: []string{"GOWORK=off"}}) })
		if err != nil {
			t.Fatalf("runTests: %v\n%s", err, out)
		}
		outs = append(outs, out)
	}
	if strings.Contains(outs[0], "(cached)") {
		t.Fatalf("the first run came from the cache:\n%s", outs[0])
	}
	if !strings.Contains(outs[1], "1 passed, 0 failed, 0 skipped (cached)") {
		t.Fatalf("the second run did not come from the cache:\n%s", outs[1])
	}
}

// The tally says which packages' results came from go test's cache.
func TestTallyCountsCachedPackages(t *testing.T) {
	for _, tc := range []struct {
		stream, want string
	}{
		{`{"Action":"output","Package":"a","Output":"ok  \ta\t(cached)\n"}
{"Action":"pass","Package":"a"}
`, "0 passed, 0 failed, 0 skipped (cached)\n"},
		{`{"Action":"output","Package":"a","Output":"ok  \ta\t(cached)\n"}
{"Action":"pass","Package":"a"}
{"Action":"output","Package":"b","Output":"ok  \tb\t0.1s\n"}
{"Action":"pass","Package":"b"}
`, "0 passed, 0 failed, 0 skipped (1 of 2 packages cached)\n"},
		{`{"Action":"output","Package":"a","Output":"ok  \ta\t0.1s\n"}
{"Action":"pass","Package":"a"}
`, "0 passed, 0 failed, 0 skipped\n"},
	} {
		var out bytes.Buffer
		r := &testRun{running: map[string]*testResult{}, packages: map[string]*testResult{}, out: &out}
		r.read(strings.NewReader(tc.stream))
		if err := r.finish(testOptions{}, nil); err != nil {
			t.Fatal(err)
		}
		if got := out.String(); got != margin+tc.want {
			t.Errorf("tally %q, want %q", got, margin+tc.want)
		}
	}
}

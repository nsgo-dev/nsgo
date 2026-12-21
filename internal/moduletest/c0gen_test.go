package moduletest

import (
	"bufio"
	"bytes"
	"flag"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var updateC0 = flag.Bool("update", false, "rewrite the c0-generated files of every package that declares c0 bindings")

// c0Generate is the go:generate line of a package with c0 bindings
// (docs/architecture/pure-go-ffi.md, c0 bindings).
const c0Generate = "//go:generate go tool c0"

// TestC0GeneratedFilesAreCurrent runs c0 on a copy of each package that
// declares c0 bindings, with the arguments of its go:generate line, and
// fails when the files it would write differ from those committed; with
// -update it writes them. A package's bindings live in one small ffi
// package, so this takes seconds where c0 on a backend package would take
// minutes.
func TestC0GeneratedFilesAreCurrent(t *testing.T) {
	dirs := c0Packages(t)
	if len(dirs) == 0 {
		t.Fatal("found no package with " + c0Generate)
	}
	for dir, args := range dirs {
		rel, _ := filepath.Rel(moduleRoot, dir)
		t.Run(filepath.ToSlash(rel), func(t *testing.T) {
			t.Parallel()
			checkC0Package(t, dir, args)
		})
	}
}

// c0Packages returns, by directory, the c0 arguments of each package
// under the module with a go:generate line running c0.
func c0Packages(t *testing.T) map[string][]string {
	t.Helper()
	dirs := map[string][]string{}
	err := filepath.WalkDir(moduleRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if path != moduleRoot && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "testdata" || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil || !bytes.Contains(src, []byte(c0Generate)) {
			return err
		}
		sc := bufio.NewScanner(bytes.NewReader(src))
		for sc.Scan() {
			if args, ok := strings.CutPrefix(sc.Text(), c0Generate); ok {
				if prev, ok := dirs[filepath.Dir(path)]; ok {
					t.Errorf("%s runs c0 twice (%v and %v)", filepath.Dir(path), prev, strings.Fields(args))
				}
				dirs[filepath.Dir(path)] = strings.Fields(args)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return dirs
}

// checkC0Package generates dir's c0 files in a copy of its sources, in a
// directory inside dir that Go ignores (its name starts with _), so
// imports resolve in the module, and compares them with dir's.
func checkC0Package(t *testing.T, dir string, args []string) {
	prefix := "c0_gen"
	if i := slices.Index(args, "-prefix"); i >= 0 && i+1 < len(args) {
		prefix = args[i+1]
	}
	generated := func(name string) bool { return strings.HasPrefix(name, prefix+"_") }
	tmp, err := os.MkdirTemp(dir, "_c0check")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(tmp) })
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	committed := map[string][]byte{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || strings.HasSuffix(name, "_test.go") || !(strings.HasSuffix(name, ".go") || strings.HasSuffix(name, ".s")) {
			continue
		}
		src, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if generated(name) {
			committed[name] = src
			continue
		}
		if line, ok := c0VarDeclaration(src); ok {
			t.Errorf("%s:%d declares c0 bindings on a var; declare them on an interface, whose generated functions keep pointer arguments from escaping", name, line)
		}
		if err := os.WriteFile(filepath.Join(tmp, name), src, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("go", append([]string{"tool", "c0"}, args...)...)
	cmd.Dir = tmp
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go tool c0 %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	fresh := map[string][]byte{}
	entries, err = os.ReadDir(tmp)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if generated(e.Name()) {
			if fresh[e.Name()], err = os.ReadFile(filepath.Join(tmp, e.Name())); err != nil {
				t.Fatal(err)
			}
		}
	}
	var stale []string
	for name, src := range fresh {
		if !bytes.Equal(committed[name], src) {
			stale = append(stale, name)
		}
	}
	for name := range committed {
		if _, ok := fresh[name]; !ok {
			stale = append(stale, name)
		}
	}
	if len(stale) == 0 {
		return
	}
	slices.Sort(stale)
	if !*updateC0 {
		t.Errorf("c0's files are stale: %s; rewrite them with go tool nsgo test -run TestC0GeneratedFilesAreCurrent ./internal/moduletest -- -update", strings.Join(stale, ", "))
		return
	}
	for name := range committed {
		if _, ok := fresh[name]; !ok {
			if err := os.Remove(filepath.Join(dir, name)); err != nil {
				t.Fatal(err)
			}
		}
	}
	for name, src := range fresh {
		if err := os.WriteFile(filepath.Join(dir, name), src, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("rewrote %s", strings.Join(stale, ", "))
}

// c0VarDeclaration returns the line of a //c0:c, //c0:objc, //c0:com or
// //c0:fn directive of src that heads a var declaration.
func c0VarDeclaration(src []byte) (int, bool) {
	directive := 0
	for i, line := range strings.Split(string(src), "\n") {
		switch {
		case strings.HasPrefix(line, "//c0:c") && !strings.HasPrefix(line, "//c0:callback"),
			strings.HasPrefix(line, "//c0:objc"), strings.HasPrefix(line, "//c0:com"), strings.HasPrefix(line, "//c0:fn"):
			directive = i + 1
		case strings.HasPrefix(line, "//"):
		case directive != 0 && strings.HasPrefix(line, "var"):
			return directive, true
		default:
			directive = 0
		}
	}
	return 0, false
}

func TestC0VarDeclaration(t *testing.T) {
	for _, c := range []struct {
		src  string
		line int
	}{
		{"//c0:c noreenter\nvar (\n\t//c0:fn sym\n\tf func()\n)\n", 1},
		{"// Leaves.\n//\n//c0:objc msgSend=msgSend\n// More.\nvar (\n)\n", 3},
		{"//c0:fn sym\nvar f func()\n", 1},
		{"//c0:c noreenter\ntype leaves interface {\n\t//c0:fn sym\n\tf()\n}\n", 0},
		{"//c0:callback conv=c target=g\ntype cb func()\n\nvar hook func()\n", 0},
	} {
		line, ok := c0VarDeclaration([]byte(c.src))
		if ok != (c.line != 0) || line != c.line {
			t.Errorf("c0VarDeclaration(%q) = %d, %v; want %d", c.src, line, ok, c.line)
		}
	}
}

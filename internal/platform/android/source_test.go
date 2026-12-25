package android

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestSourceReadsRequireSource checks that every test of the package that reads the repository's files calls testhost.RequireSource first, so that it skips on a device, which holds no checkout, and still fails on a host when a file is missing (#6046).
func TestSourceReadsRequireSource(t *testing.T) {
	testhost.RequireSource(t)
	files, err := filepath.Glob("*_test.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("found %d test files: %v", len(files), err)
	}
	fset := token.NewFileSet()
	for _, name := range files {
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, pos := range unguardedSourceReads(file) {
			t.Errorf("%s reads the repository's files, which a device does not have: call testhost.RequireSource(t) before it", fset.Position(pos))
		}
	}
}

func TestUnguardedSourceReads(t *testing.T) {
	for _, c := range []struct {
		name, body string
		want       int
	}{
		{"no guard", `os.ReadFile("java/A.java")`, 1},
		{"joined path", `os.ReadFile(filepath.Join("java", name))`, 1},
		{"built path", `os.ReadFile("java/" + name)`, 1},
		{"directory walk", `filepath.WalkDir("testdata/box", nil)`, 1},
		{"guard after the read", `os.ReadFile("a"); testhost.RequireSource(t)`, 1},
		{"in a closure", `read := func() { os.ReadFile("a") }; read()`, 1},
		{"guarded", `testhost.RequireSource(t); os.ReadFile("a")`, 0},
		{"guarded by the JDK", `androidJDK(t); filepath.WalkDir("testdata/box", nil)`, 0},
		{"absolute path", `os.ReadFile("/proc/self/stat")`, 0},
		{"the test's own directory", `os.ReadFile(filepath.Join(t.TempDir(), "a"))`, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			file, err := parser.ParseFile(token.NewFileSet(), "a_test.go", "package android\nfunc TestA(t *testing.T) {\n"+c.body+"\n}\n", 0)
			if err != nil {
				t.Fatal(err)
			}
			if got := unguardedSourceReads(file); len(got) != c.want {
				t.Errorf("%d unguarded reads, want %d", len(got), c.want)
			}
		})
	}
}

// unguardedSourceReads returns the first call in each of file's functions that reads a path relative to the package's directory with no call before it that skips the test on a device.
func unguardedSourceReads(file *ast.File) []token.Pos {
	guards := []string{"testhost.RequireSource", "androidJDK", "runJava"}
	reads := []string{"os.ReadFile", "os.Open", "os.ReadDir", "os.Stat", "filepath.WalkDir", "filepath.Glob"}
	var found []token.Pos
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		settled := false
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if settled || !ok {
				return !settled
			}
			switch name := calleeName(call); {
			case slices.Contains(guards, name):
				settled = true
			case slices.Contains(reads, name) && len(call.Args) > 0 && isRepositoryPath(call.Args[0]):
				found = append(found, call.Pos())
				settled = true
			}
			return !settled
		})
	}
	return found
}

// calleeName is the name of the function call calls, with its package or receiver, or "" for any other expression.
func calleeName(call *ast.CallExpr) string {
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		return fun.Name
	case *ast.SelectorExpr:
		if x, ok := fun.X.(*ast.Ident); ok {
			return x.Name + "." + fun.Sel.Name
		}
	}
	return ""
}

// isRepositoryPath reports whether the path e builds starts with a relative string literal.
func isRepositoryPath(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.BasicLit:
		s, err := strconv.Unquote(e.Value)
		return err == nil && s != "" && !path.IsAbs(s)
	case *ast.BinaryExpr:
		return isRepositoryPath(e.X)
	case *ast.CallExpr:
		return strings.HasSuffix(calleeName(e), ".Join") && len(e.Args) > 0 && isRepositoryPath(e.Args[0])
	}
	return false
}

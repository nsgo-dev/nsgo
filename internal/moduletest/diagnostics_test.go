package moduletest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// standardLoggers are the library packages that may write through the standard log package: internal/logging, whose default output it is, and applelog, which falls back to it when the app's logger has a writer of its own.
var standardLoggers = []string{"internal/logging", "internal/platform/applelog"}

// TestLibraryDiagnosticsUseLogging fails when a library package outside standardLoggers calls the standard log package's Print, Printf or Println, which NSGO_LOG cannot filter and a platform's sink receives at no level (#4003). The nsgo tool, the repository's tools, the examples, tests and programs keep the standard logger.
func TestLibraryDiagnosticsUseLogging(t *testing.T) {
	fset := token.NewFileSet()
	err := filepath.WalkDir(moduleRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(moduleRoot, path)
		if err != nil {
			return err
		}
		pkg := filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == "." {
				return nil
			}
			if name := d.Name(); name[0] == '.' || name[0] == '_' || name == "testdata" || name == "vendor" || !library(pkg) || matchesAny(pkg, standardLoggers) {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		if file.Name.Name == "main" {
			return nil
		}
		names := map[string]bool{}
		for _, spec := range file.Imports {
			if p, _ := strconv.Unquote(spec.Path.Value); p == "log" {
				name := "log"
				if spec.Name != nil {
					name = spec.Name.Name
				}
				names[name] = true
			}
		}
		if len(names) == 0 {
			return nil
		}
		ast.Inspect(file, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			switch sel.Sel.Name {
			case "Print", "Printf", "Println":
				if x, ok := sel.X.(*ast.Ident); ok && names[x.Name] {
					t.Errorf("%s: log.%s; write NSGo's diagnostics with internal/logging at their level", fset.Position(sel.Pos()), sel.Sel.Name)
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

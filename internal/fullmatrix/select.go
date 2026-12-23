package fullmatrix

import (
	"flag"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// selectTests has the test binary of the package in dir run only its tests that reach Needs or Builds, through the package's own functions, unless the command line names tests itself.
func selectTests(dir string) {
	run := flag.Lookup("test.run")
	if run == nil || run.Value.String() != "" {
		return
	}
	names := gatedTests(dir)
	pattern := "^$"
	if len(names) > 0 {
		quoted := make([]string, len(names))
		for i, name := range names {
			quoted[i] = regexp.QuoteMeta(name)
		}
		pattern = "^(" + strings.Join(quoted, "|") + ")$"
	}
	run.Value.Set(pattern)
}

// gatedTests returns the names of the tests in dir's _test.go files that call fullmatrix.Needs or fullmatrix.Builds, or a function or method of those files that does, sorted.
func gatedTests(dir string) []string {
	files, _ := filepath.Glob(filepath.Join(dir, "*_test.go"))
	fset := token.NewFileSet()
	// Functions and package variables holding one go by name, methods by "." and name, as a call names them.
	bodies := map[string][]*ast.BlockStmt{}
	var tests []string
	for _, file := range files {
		f, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		for _, decl := range f.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				if decl.Body == nil {
					continue
				}
				key := decl.Name.Name
				if decl.Recv != nil {
					key = "." + key
				}
				bodies[key] = append(bodies[key], decl.Body)
				if decl.Recv == nil && strings.HasPrefix(decl.Name.Name, "Test") {
					tests = append(tests, decl.Name.Name)
				}
			case *ast.GenDecl:
				// A package variable holding a function, such as a sync.OnceValues, counts under its name.
				for _, spec := range decl.Specs {
					if vs, ok := spec.(*ast.ValueSpec); ok {
						for i, name := range vs.Names {
							if i < len(vs.Values) {
								ast.Inspect(vs.Values[i], func(n ast.Node) bool {
									if lit, ok := n.(*ast.FuncLit); ok {
										bodies[name.Name] = append(bodies[name.Name], lit.Body)
									}
									return true
								})
							}
						}
					}
				}
			}
		}
	}
	// gated grows to every function that reaches a gate, by name, until nothing changes.
	gated := map[string]bool{}
	for changed := true; changed; {
		changed = false
		for name, blocks := range bodies {
			if gated[name] {
				continue
			}
			for _, body := range blocks {
				if reachesGate(body, gated) {
					gated[name], changed = true, true
					break
				}
			}
		}
	}
	tests = slices.DeleteFunc(tests, func(name string) bool { return !gated[name] })
	slices.Sort(tests)
	return slices.Compact(tests)
}

// reachesGate reports whether body calls fullmatrix.Needs or fullmatrix.Builds, or a function or method gated names.
func reachesGate(body *ast.BlockStmt, gated map[string]bool) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || found {
			return !found
		}
		switch fun := call.Fun.(type) {
		case *ast.Ident:
			found = gated[fun.Name]
		case *ast.SelectorExpr:
			if pkg, ok := fun.X.(*ast.Ident); ok && pkg.Name == "fullmatrix" {
				found = fun.Sel.Name == "Needs" || fun.Sel.Name == "Builds"
			} else {
				found = gated["."+fun.Sel.Name]
			}
		}
		return !found
	})
	return found
}

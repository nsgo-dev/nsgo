package moduletest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const appleFFI = "internal/platform/apple/ffi"

// optionalSymbols returns the functions of apple/ffi that only some
// systems have: those with a Has function beside them (lib_*.go).
func optionalSymbols(t *testing.T) map[string]bool {
	t.Helper()
	fset := token.NewFileSet()
	dir := filepath.Join(moduleRoot, filepath.FromSlash(appleFFI))
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	funcs := map[string]bool{}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasPrefix(e.Name(), "c0_gen") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(dir, e.Name()), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range file.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil {
				funcs[fd.Name.Name] = true
			}
		}
	}
	optional := map[string]bool{}
	for name := range funcs {
		if fn, ok := strings.CutPrefix(name, "Has"); ok && funcs[fn] {
			optional[fn] = true
		}
	}
	return optional
}

// TestOptionalSymbolsAreChecked fails when code reaches a function of
// apple/ffi that only some systems have, such as one a newer macOS added
// or a private one, from a function that never asks its Has function,
// itself or through a function of its package it calls: on a system
// without it, the call would panic (ffi's need) rather than fall back.
func TestOptionalSymbolsAreChecked(t *testing.T) {
	optional := optionalSymbols(t)
	if len(optional) == 0 {
		t.Fatal("found no optional symbols in " + appleFFI)
	}
	packages := map[string][]string{}
	err := filepath.WalkDir(moduleRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			rel, _ := filepath.Rel(moduleRoot, path)
			if name := d.Name(); rel != "." && (name[0] == '.' || filepath.ToSlash(rel) == appleFFI) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(path, ".go") {
			packages[filepath.Dir(path)] = append(packages[filepath.Dir(path)], path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, files := range packages {
		checked += checkOptionalSymbols(t, files, optional)
	}
	if checked == 0 {
		t.Fatal("found no use of an optional symbol; the scan has gone wrong")
	}
}

// optionalUse is a function of a package: the Has functions it asks, the
// functions it calls by name, and the optional symbols it reaches.
type optionalUse struct {
	asks  map[string]bool
	calls []string
	uses  []*ast.SelectorExpr
}

// checkOptionalSymbols checks one directory's files, returning how many
// uses of optional symbols it found.
func checkOptionalSymbols(t *testing.T, files []string, optional map[string]bool) int {
	fset := token.NewFileSet()
	funcs := map[string][]*optionalUse{}
	var all []*optionalUse
	for _, path := range files {
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		name := ""
		for _, spec := range file.Imports {
			if p, _ := strconv.Unquote(spec.Path.Value); p == modulePath+"/"+appleFFI {
				name = "ffi"
				if spec.Name != nil {
					name = spec.Name.Name
				}
			}
		}
		for _, d := range file.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				u := &optionalUse{asks: map[string]bool{}}
				if d.Body != nil {
					inspectOptional(d.Body, name, optional, u)
				}
				funcs[d.Name.Name] = append(funcs[d.Name.Name], u)
				all = append(all, u)
			case *ast.GenDecl:
				u := &optionalUse{asks: map[string]bool{}}
				inspectOptional(d, name, optional, u)
				for _, sel := range u.uses {
					t.Errorf("%s: %s.%s outside a function, where no Has%s can come first", fset.Position(sel.Pos()), name, sel.Sel.Name, sel.Sel.Name)
				}
			}
		}
	}
	// A function asks what the functions it calls ask, to a fixed point.
	for changed := true; changed; {
		changed = false
		for _, u := range all {
			for _, callee := range u.calls {
				for _, c := range funcs[callee] {
					for has := range c.asks {
						if !u.asks[has] {
							u.asks[has] = true
							changed = true
						}
					}
				}
			}
		}
	}
	n := 0
	for _, u := range all {
		for _, sel := range u.uses {
			n++
			if !u.asks[sel.Sel.Name] {
				t.Errorf("%s: %s.%s without asking Has%s first: only some systems have it", fset.Position(sel.Pos()), "ffi", sel.Sel.Name, sel.Sel.Name)
			}
		}
	}
	return n
}

func inspectOptional(n ast.Node, ffiName string, optional map[string]bool, u *optionalUse) {
	ast.Inspect(n, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			switch fun := n.Fun.(type) {
			case *ast.Ident:
				u.calls = append(u.calls, fun.Name)
			case *ast.SelectorExpr:
				if x, ok := fun.X.(*ast.Ident); !ok || x.Name != ffiName {
					u.calls = append(u.calls, fun.Sel.Name)
				}
			}
		case *ast.SelectorExpr:
			x, ok := n.X.(*ast.Ident)
			if !ok || ffiName == "" || x.Name != ffiName {
				return true
			}
			if fn, ok := strings.CutPrefix(n.Sel.Name, "Has"); ok && optional[fn] {
				u.asks[fn] = true
			} else if optional[n.Sel.Name] && !slices.Contains(u.uses, n) {
				u.uses = append(u.uses, n)
			}
		}
		return true
	})
}

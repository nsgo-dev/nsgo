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

const (
	puregoObjc   = "github.com/ebitengine/purego/objc"
	internalPath = "internal/platform/apple"
)

// adapterFiles hold the type switches that run Go functions as
// Objective-C methods and blocks without reflection, by package.
var adapterFiles = map[string]string{
	blockBridge:  "adapters.go",
	internalPath: "methods.go",
}

// goPackage is a directory's parsed files and what its names mean.
type goPackage struct {
	path  string // import path
	files []*ast.File
	funcs map[string]*ast.FuncType // top-level functions, by name
	vars  map[string]ast.Expr      // top-level variables' types or values, by name
}

// typeNamer spells a type expression of one file as a canonical string:
// named types by import path, aliases resolved.
type typeNamer struct {
	pkg     string
	imports map[string]string
	aliases map[string]typeRef
}

// typeRef is an alias's target, with the file it is spelled in.
type typeRef struct {
	expr  ast.Expr
	namer *typeNamer
}

var builtinTypes = map[string]string{"bool": "bool", "int": "int", "int8": "int8", "int16": "int16", "int32": "int32", "int64": "int64",
	"uint": "uint", "uint8": "uint8", "byte": "uint8", "uint16": "uint16", "uint32": "uint32", "uint64": "uint64", "uintptr": "uintptr",
	"float32": "float32", "float64": "float64", "string": "string", "rune": "int32", "any": "any", "error": "error"}

func (n *typeNamer) named(qualified string) string {
	if ref, ok := n.aliases[qualified]; ok {
		return ref.namer.spell(ref.expr)
	}
	return qualified
}

func (n *typeNamer) spell(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		if b, ok := builtinTypes[e.Name]; ok {
			return b
		}
		return n.named(n.pkg + "." + e.Name)
	case *ast.SelectorExpr:
		if x, ok := e.X.(*ast.Ident); ok {
			if path, ok := n.imports[x.Name]; ok {
				return n.named(path + "." + e.Sel.Name)
			}
		}
	case *ast.StarExpr:
		return "*" + n.spell(e.X)
	case *ast.ParenExpr:
		return n.spell(e.X)
	case *ast.ArrayType:
		if e.Len == nil {
			return "[]" + n.spell(e.Elt)
		}
	case *ast.InterfaceType:
		if e.Methods == nil || len(e.Methods.List) == 0 {
			return "any"
		}
	case *ast.FuncType:
		var params []string
		for _, f := range e.Params.List {
			for range max(1, len(f.Names)) {
				params = append(params, n.spell(f.Type))
			}
		}
		s := "func(" + strings.Join(params, ", ") + ")"
		if e.Results != nil {
			var results []string
			for _, f := range e.Results.List {
				for range max(1, len(f.Names)) {
					results = append(results, n.spell(f.Type))
				}
			}
			s += " " + strings.Join(results, ", ")
		}
		return s
	}
	return "?"
}

// TestObjectiveCFunctionsHaveAdapters fails when a Go function NSGo runs
// as an Objective-C method or block has a signature no adapter takes:
// objcblock no longer falls back to reflection, so such a function would
// panic when its class is registered or its block is made.
func TestObjectiveCFunctionsHaveAdapters(t *testing.T) {
	packages := loadGoPackages(t)
	aliases := map[string]typeRef{}
	namers := map[*ast.File]*typeNamer{}
	for _, p := range packages {
		for _, f := range p.files {
			n := &typeNamer{pkg: p.path, imports: fileImports(f), aliases: aliases}
			namers[f] = n
			for _, d := range f.Decls {
				if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.TYPE {
					for _, s := range g.Specs {
						if ts := s.(*ast.TypeSpec); ts.Assign.IsValid() {
							aliases[p.path+"."+ts.Name.Name] = typeRef{ts.Type, n}
						}
					}
				}
			}
		}
	}
	have := map[string]bool{}
	for dir, name := range adapterFiles {
		p := packages[modulePath+"/"+dir]
		if p == nil {
			t.Fatalf("no package %s", dir)
		}
		found := 0
		for _, f := range p.files {
			if filepath.Base(fileName(f)) != name {
				continue
			}
			ast.Inspect(f, func(n ast.Node) bool {
				if c, ok := n.(*ast.CaseClause); ok {
					for _, e := range c.List {
						if ft, ok := e.(*ast.FuncType); ok {
							have[namers[f].spell(ft)] = true
							found++
						}
					}
				}
				return true
			})
		}
		if found == 0 {
			t.Fatalf("found no adapters in %s/%s", dir, name)
		}
	}
	checked := 0
	for _, p := range packages {
		checked += checkAdapters(t, p, packages, namers, have)
	}
	if checked < 100 {
		t.Fatalf("checked %d functions; the scan has gone wrong", checked)
	}
}

// fileName is the name of the file f was parsed from.
var fileNames = map[*ast.File]string{}

func fileName(f *ast.File) string { return fileNames[f] }

func fileImports(f *ast.File) map[string]string {
	m := map[string]string{}
	for _, spec := range f.Imports {
		path, _ := strconv.Unquote(spec.Path.Value)
		name := path[strings.LastIndex(path, "/")+1:]
		if spec.Name != nil {
			name = spec.Name.Name
		}
		m[name] = path
	}
	return m
}

func loadGoPackages(t *testing.T) map[string]*goPackage {
	t.Helper()
	fset := token.NewFileSet()
	packages := map[string]*goPackage{}
	err := filepath.WalkDir(moduleRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(moduleRoot, path)
		if d.IsDir() {
			if name := d.Name(); rel != "." && name[0] == '.' {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(fset, path, src, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		fileNames[f] = path
		importPath := modulePath
		if dir := filepath.ToSlash(filepath.Dir(rel)); dir != "." {
			importPath += "/" + dir
		}
		p := packages[importPath]
		if p == nil {
			p = &goPackage{path: importPath, funcs: map[string]*ast.FuncType{}, vars: map[string]ast.Expr{}}
			packages[importPath] = p
		}
		p.files = append(p.files, f)
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil {
					p.funcs[d.Name.Name] = d.Type
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					if vs, ok := spec.(*ast.ValueSpec); ok {
						for i, name := range vs.Names {
							switch {
							case vs.Type != nil:
								p.vars[name.Name] = vs.Type
							case i < len(vs.Values):
								p.vars[name.Name] = vs.Values[i]
							}
						}
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return packages
}

// funcTypeOf returns the type of the function e is: a literal, a
// function or a variable of the package, or what a function of the
// package returns, as a factory of methods does; nil when it cannot tell.
func (p *goPackage) funcTypeOf(e ast.Expr, depth int, local func(string) ast.Expr) *ast.FuncType {
	if depth > 6 {
		return nil
	}
	switch e := e.(type) {
	case *ast.FuncType:
		return e
	case *ast.FuncLit:
		return e.Type
	case *ast.ParenExpr:
		return p.funcTypeOf(e.X, depth+1, local)
	case *ast.Ident:
		if v := local(e.Name); v != nil {
			return p.funcTypeOf(v, depth+1, local)
		}
		if ft, ok := p.funcs[e.Name]; ok {
			return ft
		}
		if v, ok := p.vars[e.Name]; ok {
			return p.funcTypeOf(v, depth+1, local)
		}
	case *ast.CallExpr:
		if ft := p.funcTypeOf(e.Fun, depth+1, local); ft != nil && ft.Results != nil && len(ft.Results.List) == 1 {
			return p.funcTypeOf(ft.Results.List[0].Type, depth+1, local)
		}
	}
	return nil
}

// localsAt returns what a name means inside the function of f around
// pos: the value it was last given there, by := or =, or its var's type
// or value; nil for a name the function does not set.
func localsAt(f *ast.File, pos token.Pos) func(string) ast.Expr {
	// The outermost function around pos, whose locals its closures see.
	var body *ast.BlockStmt
	ast.Inspect(f, func(n ast.Node) bool {
		if body != nil || n == nil || n.Pos() > pos || n.End() < pos {
			return false
		}
		switch n := n.(type) {
		case *ast.FuncDecl:
			body = n.Body
		case *ast.FuncLit:
			body = n.Body
		}
		return body == nil
	})
	return func(name string) ast.Expr {
		if body == nil {
			return nil
		}
		var found ast.Expr
		ast.Inspect(body, func(n ast.Node) bool {
			if n == nil || n.Pos() >= pos {
				return n != nil && n.Pos() < pos
			}
			switch n := n.(type) {
			case *ast.AssignStmt:
				for i, lhs := range n.Lhs {
					if id, ok := lhs.(*ast.Ident); ok && id.Name == name && i < len(n.Rhs) && len(n.Lhs) == len(n.Rhs) {
						found = n.Rhs[i]
					}
				}
			case *ast.RangeStmt:
				if id, ok := n.Value.(*ast.Ident); ok && id.Name == name {
					found = n.X
				}
			case *ast.ValueSpec:
				for i, id := range n.Names {
					if id.Name == name {
						if n.Type != nil {
							found = n.Type
						} else if i < len(n.Values) {
							found = n.Values[i]
						}
					}
				}
			}
			return true
		})
		return found
	}
}

// entry is a function that hands its argument at index arg to an adapter.
type entry struct {
	pkg, name string
	arg       int
}

// checkAdapters checks the functions one package hands to adapters,
// returning how many it checked.
func checkAdapters(t *testing.T, p *goPackage, packages map[string]*goPackage, namers map[*ast.File]*typeNamer, have map[string]bool) int {
	bridge, internal := modulePath+"/"+blockBridge, modulePath+"/"+internalPath
	entries := []entry{{bridge, "New", 0}, {bridge, "NewWithCleanup", 0}, {bridge, "NewIMP", 1}, {internal, "NewIMP", 2}}
	// entryOf returns the entry call calls, and the file's namer.
	entryOf := func(call *ast.CallExpr, n *typeNamer) (entry, bool) {
		pkg, name := p.path, ""
		switch fun := call.Fun.(type) {
		case *ast.Ident:
			name = fun.Name
		case *ast.SelectorExpr:
			x, ok := fun.X.(*ast.Ident)
			if !ok || n.imports[x.Name] == "" {
				return entry{}, false
			}
			pkg, name = n.imports[x.Name], fun.Sel.Name
		}
		for _, e := range entries {
			if e.pkg == pkg && e.name == name && e.arg < len(call.Args) {
				return e, true
			}
		}
		return entry{}, false
	}
	// Helpers that pass a parameter of theirs of type any to an entry
	// are entries too, such as tests' testIMP.
	for changed := true; changed; {
		changed = false
		for _, f := range p.files {
			n := namers[f]
			walkFuncs(f, func(name string, ft *ast.FuncType, body *ast.BlockStmt) {
				ast.Inspect(body, func(node ast.Node) bool {
					call, ok := node.(*ast.CallExpr)
					if !ok {
						return true
					}
					e, ok := entryOf(call, n)
					if !ok {
						return true
					}
					arg, ok := call.Args[e.arg].(*ast.Ident)
					if !ok {
						return true
					}
					i := 0
					for _, field := range ft.Params.List {
						for _, pn := range field.Names {
							if pn.Name == arg.Name && n.spell(field.Type) == "any" && name != "" {
								h := entry{p.path, name, i}
								if !slices.Contains(entries, h) {
									entries = append(entries, h)
									changed = true
								}
							}
							i++
						}
					}
					return true
				})
			})
		}
	}
	checked := 0
	check := func(fset string, n *typeNamer, fn ast.Expr, where token.Pos, f *ast.File) {
		if call, ok := fn.(*ast.CallExpr); ok {
			name := ""
			switch fun := call.Fun.(type) {
			case *ast.SelectorExpr:
				name = fun.Sel.Name
			case *ast.Ident:
				name = fun.Name
			}
			if name == "Native" || name == "Answer" {
				return
			}
		}
		switch e := fn.(type) {
		case *ast.Ident:
			if e.Name == "nil" || strings.HasPrefix(e.Name, "Answer") {
				return
			}
		case *ast.SelectorExpr:
			// An Answer, or a MethodDef's Fn forwarded (checked where it is written).
			if strings.HasPrefix(e.Sel.Name, "Answer") || e.Sel.Name == "Fn" {
				return
			}
		}
		locals := localsAt(f, where)
		if id, ok := fn.(*ast.Ident); ok && strings.HasSuffix(fileName(f), "_test.go") {
			// A test's function it types as any, or ranges over a []any
			// of, to hand objcblock one no adapter takes on purpose.
			switch v := locals(id.Name).(type) {
			case *ast.CompositeLit:
				if n.spell(v.Type) == "[]any" {
					return
				}
			case ast.Expr:
				if n.spell(v) == "any" {
					return
				}
			}
		}
		ft := p.funcTypeOf(fn, 0, locals)
		if ft == nil {
			t.Errorf("%s: cannot see the signature of the function given here; pass a function literal or a function's name", position(f, where))
			return
		}
		checked++
		if sig := n.spell(ft); !have[sig] {
			t.Errorf("%s: no adapter takes %s; add a case to %s/adapters.go", position(f, where), sig, blockBridge)
		}
	}
	for _, f := range p.files {
		n := namers[f]
		purego := false
		ast.Inspect(f, func(node ast.Node) bool {
			if sel, ok := node.(*ast.SelectorExpr); ok && sel.Sel.Name == "RegisterClass" {
				if x, ok := sel.X.(*ast.Ident); ok && n.imports[x.Name] == puregoObjc {
					purego = true
				}
			}
			return true
		})
		ast.Inspect(f, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.CallExpr:
				if sel, ok := node.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "NewReflected" {
					if x, ok := sel.X.(*ast.Ident); ok && n.imports[x.Name] == bridge && p.path != modulePath+"/apple" {
						t.Errorf("%s: %s.NewReflected is for apps' blocks through apple.NewBlock; give NSGo's own a signature adapters.go takes", position(f, node.Pos()), blockBridge)
					}
				}
				if e, ok := entryOf(node, n); ok {
					if id, ok := node.Args[e.arg].(*ast.Ident); !ok || !isAnyParam(f, id) {
						check("", n, node.Args[e.arg], node.Pos(), f)
					}
				}
			case *ast.CompositeLit:
				if purego || !isMethodDefs(node, n) {
					return true
				}
				lits := []*ast.CompositeLit{node}
				if _, ok := node.Type.(*ast.ArrayType); ok {
					lits = nil
					for _, e := range node.Elts {
						if c, ok := e.(*ast.CompositeLit); ok {
							lits = append(lits, c)
						}
					}
				}
				for _, c := range lits {
					for _, e := range c.Elts {
						if kv, ok := e.(*ast.KeyValueExpr); ok {
							if k, ok := kv.Key.(*ast.Ident); ok && k.Name == "Fn" {
								check("", n, kv.Value, kv.Pos(), f)
							}
						}
					}
				}
			}
			return true
		})
	}
	return checked
}

// isMethodDefs reports whether c is an objc.MethodDef or a slice of them.
func isMethodDefs(c *ast.CompositeLit, n *typeNamer) bool {
	t := c.Type
	if a, ok := t.(*ast.ArrayType); ok {
		t = a.Elt
	}
	return t != nil && n.spell(t) == puregoObjc+".MethodDef"
}

// isAnyParam reports whether id names a parameter of type any, which a
// helper forwards (the helper's callers are checked instead).
func isAnyParam(f *ast.File, id *ast.Ident) bool {
	found := false
	ast.Inspect(f, func(node ast.Node) bool {
		var ft *ast.FuncType
		var body *ast.BlockStmt
		switch node := node.(type) {
		case *ast.FuncDecl:
			ft, body = node.Type, node.Body
		case *ast.FuncLit:
			ft, body = node.Type, node.Body
		default:
			return true
		}
		if body == nil || id.Pos() < body.Pos() || id.Pos() > body.End() {
			return true
		}
		for _, field := range ft.Params.List {
			for _, pn := range field.Names {
				if pn.Name == id.Name {
					if i, ok := field.Type.(*ast.Ident); ok && i.Name == "any" {
						found = true
					} else if it, ok := field.Type.(*ast.InterfaceType); ok && len(it.Methods.List) == 0 {
						found = true
					}
				}
			}
		}
		return true
	})
	return found
}

// walkFuncs calls fn for each function of f with a name: top-level
// functions and function literals assigned to a variable.
func walkFuncs(f *ast.File, fn func(name string, ft *ast.FuncType, body *ast.BlockStmt)) {
	ast.Inspect(f, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncDecl:
			if node.Body != nil && node.Recv == nil {
				fn(node.Name.Name, node.Type, node.Body)
			}
		case *ast.AssignStmt:
			for i, rhs := range node.Rhs {
				if lit, ok := rhs.(*ast.FuncLit); ok && i < len(node.Lhs) {
					if id, ok := node.Lhs[i].(*ast.Ident); ok {
						fn(id.Name, lit.Type, lit.Body)
					}
				}
			}
		}
		return true
	})
}

func position(f *ast.File, pos token.Pos) string {
	rel, _ := filepath.Rel(moduleRoot, fileName(f))
	return rel + ":" + strconv.Itoa(lineOf(f, pos))
}

var lineFiles = map[*ast.File][]int{}

// lineOf returns pos's line in f, counting newlines in its source.
func lineOf(f *ast.File, pos token.Pos) int {
	starts, ok := lineFiles[f]
	if !ok {
		src, _ := os.ReadFile(fileName(f))
		starts = []int{0}
		for i, b := range src {
			if b == '\n' {
				starts = append(starts, i+1)
			}
		}
		lineFiles[f] = starts
	}
	off := int(pos - f.FileStart)
	line, _ := slices.BinarySearch(starts, off+1)
	return line
}

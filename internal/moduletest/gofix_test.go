package moduletest

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestGoFixInlineForwarders checks the forwarding declarations that keep a renamed or moved public API for one minor release: each exported //go:fix inline declaration in a public package carries a Deprecated: paragraph and has a shape go fix inlines (docs/architecture/api-stability.md#renames-and-moves).
func TestGoFixInlineForwarders(t *testing.T) {
	snap, err := loadModuleSnapshot()
	if err != nil {
		t.Fatalf("load module snapshot: %v", err)
	}
	fset := token.NewFileSet()
	for _, d := range snap.dirs {
		rel, ok := inModule(d.importPath)
		if !ok || !publicPackage(rel) {
			continue
		}
		for _, info := range snap.entries[d.dir] {
			if strings.HasSuffix(info.Name(), "_test.go") {
				continue
			}
			path := filepath.Join(d.dir, info.Name())
			src := snap.files[path]
			if fileIsBuildIgnored(src) || !strings.Contains(string(src), "//go:fix inline") {
				continue
			}
			f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
			if err != nil {
				t.Fatalf("parse %s: %v", path, err)
			}
			for _, p := range goFixInlineProblems(fset, f) {
				t.Error(p)
			}
		}
	}
}

func TestGoFixInlineProblems(t *testing.T) {
	cases := []struct {
		name, src string
		want      int
	}{
		{"function", "// Deprecated: Use Frame.\n//\n//go:fix inline\nfunc Bounds() int { return Frame() }", 0},
		{"statement call", "// Deprecated: Use Close.\n//\n//go:fix inline\nfunc Stop(x int) { Close(x) }", 0},
		{"method", "// Deprecated: Use Send.\n//\n//go:fix inline\nfunc (t *T) Write(b []byte) bool { return t.Send(b) }", 0},
		{"moved function", "// Deprecated: Use updater.SetChannel.\n//\n//go:fix inline\nfunc SetChannel(s string) { updater.SetChannel(s) }", 0},
		{"constant", "// Deprecated: Use ButtonDanger.\n//\n//go:fix inline\nconst Danger = ButtonDanger", 0},
		{"constant group", "// Deprecated: Use the Button names.\n//\n//go:fix inline\nconst (\n\tDanger = ButtonDanger\n\tPrimary = ui.ButtonPrimary\n)", 0},
		{"alias", "// Deprecated: Use Composition.\n//\n//go:fix inline\ntype Preedit = Composition", 0},
		{"alias in group", "type (\n\t// Deprecated: Use Composition.\n\t//\n\t//go:fix inline\n\tPreedit = Composition\n)", 0},
		{"no directive", "func Frame() int { return 1 }", 0},
		{"unexported", "//go:fix inline\nfunc ptr[T any](v T) *T { return new(v) }", 0},
		{"not deprecated", "//go:fix inline\nfunc Bounds() int { return Frame() }", 1},
		{"two statements", "// Deprecated: Use ParsePublic.\n//\n//go:fix inline\nfunc DecodePublic(s string) (K, error) {\n\tk, err := ParsePublic(s)\n\treturn k.Raw(), err\n}", 1},
		{"no call", "// Deprecated: Use 1.\n//\n//go:fix inline\nfunc One() int { return 1 }", 1},
		{"literal constant", "// Deprecated: Use Two.\n//\n//go:fix inline\nconst Two = 2", 1},
		{"defined type", "// Deprecated: Use Composition.\n//\n//go:fix inline\ntype Preedit Composition", 1},
		{"variable", "// Deprecated: Use Default.\n//\n//go:fix inline\nvar Std = Default", 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "x.go", "package x\n\n"+c.src+"\n", parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			if got := goFixInlineProblems(fset, f); len(got) != c.want {
				t.Errorf("problems = %q, want %d", got, c.want)
			}
		})
	}
}

// goFixInlineProblems lists the exported //go:fix inline declarations in f that lack a Deprecated: paragraph or that go fix would not inline: it inlines a function only when the call reduces to its body without a function literal, which a body of one call always does, a constant only when it names another, and a type only when it is an alias.
func goFixInlineProblems(fset *token.FileSet, f *ast.File) []string {
	var problems []string
	report := func(pos token.Pos, format string, args ...any) {
		problems = append(problems, fmt.Sprintf("%s: "+format, append([]any{fset.Position(pos)}, args...)...))
	}
	for _, decl := range f.Decls {
		switch decl := decl.(type) {
		case *ast.FuncDecl:
			if !hasGoFixInline(decl.Doc) || !decl.Name.IsExported() {
				continue
			}
			if !hasDeprecated(decl.Doc) {
				report(decl.Pos(), "//go:fix inline func %s has no Deprecated: paragraph naming its replacement", decl.Name.Name)
			}
			if !forwardsOneCall(decl.Body) {
				report(decl.Pos(), "//go:fix inline func %s must be one call of its replacement, which go fix inlines; a longer body breaks directly", decl.Name.Name)
			}
		case *ast.GenDecl:
			group := hasGoFixInline(decl.Doc)
			for _, spec := range decl.Specs {
				switch spec := spec.(type) {
				case *ast.ValueSpec:
					if !group && !hasGoFixInline(spec.Doc) || !spec.Names[0].IsExported() {
						continue
					}
					name := spec.Names[0].Name
					if !hasDeprecated(decl.Doc) && !hasDeprecated(spec.Doc) {
						report(spec.Pos(), "//go:fix inline %s %s has no Deprecated: paragraph naming its replacement", decl.Tok, name)
					}
					if decl.Tok != token.CONST {
						report(spec.Pos(), "//go:fix inline var %s: go fix inlines only functions, constants and type aliases", name)
						continue
					}
					if len(spec.Values) != len(spec.Names) || slices.ContainsFunc(spec.Values, func(v ast.Expr) bool { return !isName(v) }) {
						report(spec.Pos(), "//go:fix inline const %s must name another constant", name)
					}
				case *ast.TypeSpec:
					if !group && !hasGoFixInline(spec.Doc) || !spec.Name.IsExported() {
						continue
					}
					if !hasDeprecated(decl.Doc) && !hasDeprecated(spec.Doc) {
						report(spec.Pos(), "//go:fix inline type %s has no Deprecated: paragraph naming its replacement", spec.Name.Name)
					}
					if !spec.Assign.IsValid() {
						report(spec.Pos(), "//go:fix inline type %s must be an alias (type %s = ...)", spec.Name.Name, spec.Name.Name)
					}
				}
			}
		}
	}
	return problems
}

func hasGoFixInline(doc *ast.CommentGroup) bool {
	return doc != nil && slices.ContainsFunc(doc.List, func(c *ast.Comment) bool { return strings.TrimSpace(c.Text) == "//go:fix inline" })
}

func hasDeprecated(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	for line := range strings.SplitSeq(doc.Text(), "\n") {
		if strings.HasPrefix(line, "Deprecated: ") {
			return true
		}
	}
	return false
}

func forwardsOneCall(body *ast.BlockStmt) bool {
	if body == nil || len(body.List) != 1 {
		return false
	}
	switch s := body.List[0].(type) {
	case *ast.ExprStmt:
		_, ok := s.X.(*ast.CallExpr)
		return ok
	case *ast.ReturnStmt:
		if len(s.Results) != 1 {
			return false
		}
		_, ok := s.Results[0].(*ast.CallExpr)
		return ok
	}
	return false
}

func isName(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.Ident:
		return true
	case *ast.SelectorExpr:
		_, ok := e.X.(*ast.Ident)
		return ok
	}
	return false
}

package moduletest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// galleryPullRequestSubset lists the gallery tests a pull request runs on macOS, which test.yml passes to -run.
const galleryPullRequestSubset = "examples/gallery/testdata/pr-macos.txt"

// TestGalleryPullRequestSubsetNamesTests holds every name the pull request subset lists to a test of the gallery package, as go test -run passes over a name that matches nothing: a renamed or removed test would otherwise leave pull requests without anyone noticing.
func TestGalleryPullRequestSubsetNamesTests(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(moduleRoot, galleryPullRequestSubset))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for line := range strings.SplitSeq(string(data), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			names = append(names, line)
		}
	}
	if len(names) == 0 {
		t.Fatalf("%s lists no tests", galleryPullRequestSubset)
	}
	tests := map[string]bool{}
	files, err := filepath.Glob(filepath.Join(moduleRoot, "examples", "gallery", "*_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, path := range files {
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Test") {
				tests[fn.Name.Name] = true
			}
		}
	}
	for i, name := range names {
		if !tests[name] {
			t.Errorf("%s names %s, which is not a test of examples/gallery", galleryPullRequestSubset, name)
		}
		if slices.Contains(names[:i], name) {
			t.Errorf("%s names %s twice", galleryPullRequestSubset, name)
		}
	}
}

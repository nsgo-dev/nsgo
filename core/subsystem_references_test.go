//go:build (darwin && !ios) || (linux && !android) || windows

package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	gotoken "go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Use go list for both file selection and imports. A host's GOFLAGS (in
// particular the tags nsgo test sets) must not change the reference graph.
func loadCoreSources(t *testing.T, fset *gotoken.FileSet) ([]*ast.File, types.Importer) {
	t.Helper()
	cmd := exec.Command("go", "list", "-tags=nsgocheck", "-deps", "-export", "-json=ImportPath,Export,GoFiles,DepOnly", ".")
	cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=0", "GOFLAGS=")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list core: %v\n%s", err, stderr.Bytes())
	}
	exports := map[string]string{}
	var files []*ast.File
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p struct {
			ImportPath, Export string
			GoFiles            []string
			DepOnly            bool
		}
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		if p.DepOnly {
			exports[p.ImportPath] = p.Export
			continue
		}
		for _, name := range p.GoFiles {
			if coreFileSubsystem[name] == "" {
				t.Fatalf("core/%s is not assigned to a subsystem in coreFileSubsystem", name)
			}
			file, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, file)
		}
	}
	return files, importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		return os.Open(exports[path])
	})
}

type subsystemRef struct {
	from, to      coreSubsystem
	owner, target string
}

type referenceSite struct {
	use, decl gotoken.Position
}

type coreDeclaration struct {
	name string
	node ast.Node
}

// Qualify members at the declaration, not at the use: a promoted field or
// instantiated method still points back to its original declaration.
func coreDeclarations(files []*ast.File, info *types.Info) ([]coreDeclaration, map[gotoken.Pos]string) {
	var decls []coreDeclaration
	members := map[gotoken.Pos]string{}
	for _, file := range files {
		for _, d := range file.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				name := d.Name.Name
				if d.Recv != nil {
					// The first identifier in *T[A, B] is T.
					for node := range ast.Preorder(d.Recv.List[0].Type) {
						if id, ok := node.(*ast.Ident); ok {
							name = id.Name + "." + name
							break
						}
					}
					members[d.Name.Pos()] = name
				}
				decls = append(decls, coreDeclaration{name, d})
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.ValueSpec:
						decls = append(decls, coreDeclaration{s.Names[0].Name, s})
					case *ast.TypeSpec:
						decls = append(decls, coreDeclaration{s.Name.Name, s})
						for node := range ast.Preorder(s.Type) {
							if id, ok := node.(*ast.Ident); ok && info.Defs[id] != nil {
								members[id.Pos()] = s.Name.Name + "." + id.Name
							}
						}
					}
				}
			}
		}
	}
	return decls, members
}

func coreReferences(t *testing.T, fset *gotoken.FileSet, files []*ast.File, imp types.Importer) map[subsystemRef][]referenceSite {
	t.Helper()
	info := types.Info{Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}}
	cfg := types.Config{Importer: imp, Sizes: types.SizesFor("gc", "amd64")}
	pkg, err := cfg.Check("github.com/nsgo-dev/nsgo/core", fset, files, &info)
	if err != nil {
		t.Fatal(err)
	}
	decls, members := coreDeclarations(files, &info)
	refs := map[subsystemRef][]referenceSite{}
	for _, d := range decls {
		from := coreFileSubsystem[fset.File(d.node.Pos()).Name()]
		for node := range ast.Preorder(d.node) {
			id, ok := node.(*ast.Ident)
			if !ok {
				continue
			}
			obj := info.Uses[id]
			if obj == nil || obj.Pkg() != pkg {
				continue
			}
			to := coreFileSubsystem[fset.File(obj.Pos()).Name()]
			if from == to {
				continue
			}
			target := members[obj.Pos()]
			if target == "" {
				target = obj.Name()
			}
			key := subsystemRef{from, to, d.name, target}
			refs[key] = append(refs[key], referenceSite{fset.PositionFor(id.Pos(), false), fset.PositionFor(obj.Pos(), false)})
		}
	}
	return refs
}

// Receiver adapters and read-only accessors, not frame delivery, cleanup,
// scheduling or any other implementation on the same receiver.
const coreFacadeRefs = `
scheduler -> reactive
Scope.Now Scope Scope.rt runtime.clock
Scope.WallTime Scope Scope.rt:2 runtime.clock:2
Scope.BeginWork Scope Scope.rt
Scope.RunFrame Scope
FrameState Scope:2 Scope.rt:4 runtime.frameSeq runtime.inFrame runtime.root

scheduler -> reconciler
Tree.FramePending Tree
Tree.PreferredFrameRate Tree
`

func referenceBaseline(t *testing.T, text string) map[subsystemRef]int {
	t.Helper()
	counts := map[subsystemRef]int{}
	var from, to coreSubsystem
	for line := range strings.SplitSeq(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) == 3 && fields[1] == "->" {
			from, to = coreSubsystem(fields[0]), coreSubsystem(fields[2])
			continue
		}
		if from == "" || len(fields) < 2 {
			t.Fatalf("invalid subsystem reference: %s", line)
		}
		for _, field := range fields[1:] {
			name, n, repeated := strings.Cut(field, ":")
			count := 1
			if repeated {
				var err error
				count, err = strconv.Atoi(n)
				if err != nil || count < 2 {
					t.Fatalf("invalid reference count: %s", line)
				}
			}
			key := subsystemRef{from, to, fields[0], name}
			if counts[key] != 0 {
				t.Fatalf("duplicate reference: %s", line)
			}
			counts[key] = count
		}
	}
	return counts
}

type subsystemEdge struct{ from, to coreSubsystem }

func subsystemPaths(graph map[coreSubsystem][]coreSubsystem) map[subsystemEdge]bool {
	seen := map[subsystemEdge]bool{}
	var visit func(coreSubsystem, coreSubsystem)
	visit = func(from, s coreSubsystem) {
		for _, next := range graph[s] {
			e := subsystemEdge{from, next}
			if !seen[e] {
				seen[e] = true
				visit(from, next)
			}
		}
	}
	for _, from := range allCoreSubsystems {
		visit(from, from)
	}
	return seen
}

func checkCoreReferences(t *testing.T, refs map[subsystemRef][]referenceSite, facade, debt map[subsystemRef]int) []string {
	t.Helper()
	allowed := subsystemPaths(coreSubsystemDeps)
	total, glue := map[subsystemEdge]int{}, map[subsystemEdge]int{}
	var problems []string
	for ref, sites := range refs {
		e := subsystemEdge{ref.from, ref.to}
		total[e] += len(sites)
		if allowed[e] {
			continue
		}
		want := debt[ref]
		if facade[ref] != 0 {
			glue[e] += len(sites)
			want = facade[ref]
		}
		if len(sites) != want {
			// Counts deliberately survive line moves. Show every possible
			// new site when a declaration uses the same object more often.
			for _, site := range sites {
				problems = append(problems, fmt.Sprintf("%s: %s -> %s: %s uses %s declared at %s (count %d, baseline %d)", site.use, ref.from, ref.to, ref.owner, ref.target, site.decl, len(sites), want))
			}
		}
	}
	for _, baseline := range []map[subsystemRef]int{facade, debt} {
		for ref := range baseline {
			if len(refs[ref]) == 0 || allowed[subsystemEdge{ref.from, ref.to}] {
				problems = append(problems, fmt.Sprintf("remove stale %s -> %s reference: %s to %s", ref.from, ref.to, ref.owner, ref.target))
			}
		}
	}

	// A reverse reference closes an implementation cycle only if there
	// is a path back without the facade, not merely a declared path.
	implementation := map[coreSubsystem][]coreSubsystem{}
	for e, n := range total {
		if n > glue[e] {
			implementation[e.from] = append(implementation[e.from], e.to)
		}
	}
	paths := subsystemPaths(implementation)
	for _, from := range allCoreSubsystems {
		for _, to := range allCoreSubsystems {
			e := subsystemEdge{from, to}
			if total[e] == 0 {
				continue
			}
			direction := "reverse"
			switch {
			case slices.Contains(coreSubsystemDeps[from], to):
				direction = "direct"
			case allowed[e]:
				direction = "transitive"
			case total[e] > glue[e] && paths[subsystemEdge{to, from}]:
				direction = "reverse, implementation cycle"
			}
			t.Logf("%s -> %s (%s): %d implementation, %d facade", from, to, direction, total[e]-glue[e], glue[e])
		}
	}
	slices.Sort(problems)
	return problems
}

func TestCoreSubsystemReferences(t *testing.T) {
	fset := gotoken.NewFileSet()
	files, imp := loadCoreSources(t, fset)
	refs := coreReferences(t, fset, files, imp)
	t.Logf("linux/amd64, CGO_ENABLED=0, tags=nsgocheck: %d core files", len(files))
	data, err := os.ReadFile("testdata/subsystem_refs.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, problem := range checkCoreReferences(t, refs, referenceBaseline(t, coreFacadeRefs), referenceBaseline(t, string(data))) {
		t.Error(problem)
	}
}

func TestCoreSubsystemReferencesFixture(t *testing.T) {
	fset := gotoken.NewFileSet()
	var files []*ast.File
	for name, source := range map[string]string{
		"reactive.go": `package core
type runtime struct {
	audio *audioState[int]
	store *Store
}
func (r *runtime) tick() {
	r.audio.play()
	r.audio.play()
}
type Scope struct { rt *runtime }`,
		"audio.go": `package core
type audioState[T any] struct{}
func (*audioState[T]) play() {}
type Store struct{}`,
		"clock.go": `package core
type Clock interface{}
func (cx *Scope) Now() { _ = cx.rt }`,
		"style.go": "package core\nvar clock Clock", // layout -> reactive -> scheduler
	} {
		file, err := parser.ParseFile(fset, name, source, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	refs := coreReferences(t, fset, files, nil)
	facade := referenceBaseline(t, "scheduler -> reactive\nScope.Now Scope")
	debt := referenceBaseline(t, "reactive -> services\nruntime audioState\nruntime.tick audioState.play")
	got := checkCoreReferences(t, refs, facade, debt)
	// No imports changed. An adapter now reads a field, the runtime names
	// another service, and one existing method reference grew to two.
	want := []string{
		"clock.go:3:33: scheduler -> reactive: Scope.Now uses Scope.rt declared at reactive.go:10:21 (count 1, baseline 0)",
		"reactive.go:4:9: reactive -> services: runtime uses Store declared at audio.go:4:6 (count 1, baseline 0)",
		"reactive.go:7:10: reactive -> services: runtime.tick uses audioState.play declared at audio.go:3:23 (count 2, baseline 1)",
		"reactive.go:8:10: reactive -> services: runtime.tick uses audioState.play declared at audio.go:3:23 (count 2, baseline 1)",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("reverse references:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

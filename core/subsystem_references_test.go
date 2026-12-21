//go:build (darwin && !ios) || (linux && !android) || windows

package core

import (
	"bytes"
	"cmp"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	gotoken "go/token"
	"go/types"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/fullmatrix"
)

var updateSubsystemRefs = flag.Bool("update", false, "rewrite testdata/subsystem_refs.txt from the current core sources")

func findGoBinary(t *testing.T) string {
	t.Helper()
	if gobin, err := exec.LookPath("go"); err == nil {
		return gobin
	}
	if root := goruntime.GOROOT(); root != "" {
		return filepath.Join(root, "bin", "go")
	}
	t.Fatal("go command not found on PATH and runtime.GOROOT() is empty")
	return ""
}

// Use go list for both file selection and imports, with the tags of its own:
// the -tags the command line names replaces those of the host's GOFLAGS, whose
// other flags, such as -trimpath, keep the build cache shared. Core is portable,
// so the graph is the same on every target: a local run lists it for this
// machine, whose packages its tests have just compiled, and the full matrix
// for linux/amd64 (fullmatrix).
func loadCoreSources(t *testing.T, fset *gotoken.FileSet) ([]*ast.File, types.Importer) {
	t.Helper()
	goos, goarch := goruntime.GOOS, goruntime.GOARCH
	if fullmatrix.On() {
		goos, goarch = "linux", "amd64"
	}
	cmd := exec.Command(findGoBinary(t), "list", "-tags=nsgocheck", "-deps", "-export", "-json=ImportPath,Export,GoFiles,DepOnly", ".")
	cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED=0")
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

// A declaration is the nodes whose uses count toward one name.
type coreDeclaration struct {
	name  string
	pos   gotoken.Pos
	nodes []ast.Node
}

// Name init functions and blank declarations by their file, as a package may have several of each.
func declarationName(fset *gotoken.FileSet, id *ast.Ident) string {
	if id.Name == "init" || id.Name == "_" {
		return id.Name + "(" + fset.File(id.Pos()).Name() + ")"
	}
	return id.Name
}

// Qualify members at the declaration, not at the use: a promoted field or
// instantiated method still points back to its original declaration.
func coreDeclarations(fset *gotoken.FileSet, files []*ast.File, info *types.Info) ([]coreDeclaration, map[gotoken.Pos]string) {
	var decls []coreDeclaration
	members := map[gotoken.Pos]string{}
	for _, file := range files {
		for _, d := range file.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				name := declarationName(fset, d.Name)
				if d.Recv != nil {
					// The first identifier in *T[A, B] is T.
					for node := range ast.Preorder(d.Recv.List[0].Type) {
						if id, ok := node.(*ast.Ident); ok {
							name = id.Name + "." + d.Name.Name
							break
						}
					}
					members[d.Name.Pos()] = name
				}
				decls = append(decls, coreDeclaration{name, d.Pos(), []ast.Node{d}})
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.ValueSpec:
						// Each name owns the type and its own value; a single call assigning several names belongs to each of them.
						for i, id := range s.Names {
							var nodes []ast.Node
							if s.Type != nil {
								nodes = append(nodes, s.Type)
							}
							if len(s.Values) == len(s.Names) {
								nodes = append(nodes, s.Values[i])
							} else {
								for _, v := range s.Values {
									nodes = append(nodes, v)
								}
							}
							decls = append(decls, coreDeclaration{declarationName(fset, id), id.Pos(), nodes})
						}
					case *ast.TypeSpec:
						decls = append(decls, coreDeclaration{s.Name.Name, s.Pos(), []ast.Node{s}})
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
	decls, members := coreDeclarations(fset, files, &info)
	refs := map[subsystemRef][]referenceSite{}
	for _, d := range decls {
		from := coreFileSubsystem[fset.File(d.pos).Name()]
		for _, root := range d.nodes {
			for node := range ast.Preorder(root) {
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
	}
	return refs
}

// Receiver adapters and read-only accessors, not frame delivery, cleanup,
// scheduling or any other implementation on the same receiver.
const coreFacadeRefs = `
scheduler -> reactive
FrameState Scope
FrameState Scope.rt
FrameState runtime.frameSeq
FrameState runtime.inFrame
FrameState runtime.root
Scope.BeginWork Scope
Scope.BeginWork Scope.rt
Scope.Now Scope
Scope.Now Scope.rt
Scope.Now runtime.clock
Scope.RunFrame Scope
Scope.WallTime Scope
Scope.WallTime Scope.rt
Scope.WallTime runtime.clock

scheduler -> reconciler
Tree.FramePending Tree
Tree.PreferredFrameRate Tree
`

// A baseline is a set of declaration pairs: a "from -> to" line opens a section, and each line in it names the using declaration and the declaration it uses.
func referenceBaseline(t *testing.T, text string) map[subsystemRef]bool {
	t.Helper()
	refs := map[subsystemRef]bool{}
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
		if from == "" || len(fields) != 2 {
			t.Fatalf("invalid subsystem reference: %s", line)
		}
		key := subsystemRef{from, to, fields[0], fields[1]}
		if refs[key] {
			t.Fatalf("duplicate reference: %s", line)
		}
		refs[key] = true
	}
	return refs
}

func formatReferenceBaseline(refs map[subsystemRef]bool) string {
	sorted := slices.SortedFunc(maps.Keys(refs), func(a, b subsystemRef) int {
		return cmp.Or(
			slices.Index(allCoreSubsystems, a.from)-slices.Index(allCoreSubsystems, b.from),
			slices.Index(allCoreSubsystems, a.to)-slices.Index(allCoreSubsystems, b.to),
			strings.Compare(a.owner, b.owner),
			strings.Compare(a.target, b.target),
		)
	})
	var b strings.Builder
	for i, ref := range sorted {
		if i == 0 || ref.from != sorted[i-1].from || ref.to != sorted[i-1].to {
			if i > 0 {
				b.WriteString("\n")
			}
			fmt.Fprintf(&b, "%s -> %s\n", ref.from, ref.to)
		}
		fmt.Fprintf(&b, "%s %s\n", ref.owner, ref.target)
	}
	return b.String()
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

// reverseReferences returns the reverse pairs that are not facade exceptions: the debt a baseline records.
func reverseReferences(refs map[subsystemRef][]referenceSite, facade map[subsystemRef]bool) map[subsystemRef]bool {
	allowed := subsystemPaths(coreSubsystemDeps)
	debt := map[subsystemRef]bool{}
	for ref := range refs {
		if !allowed[subsystemEdge{ref.from, ref.to}] && !facade[ref] {
			debt[ref] = true
		}
	}
	return debt
}

func checkCoreReferences(t *testing.T, refs map[subsystemRef][]referenceSite, facade, debt map[subsystemRef]bool) []string {
	t.Helper()
	allowed := subsystemPaths(coreSubsystemDeps)
	total, glue := map[subsystemEdge]int{}, map[subsystemEdge]int{}
	var problems []string
	for ref, sites := range refs {
		e := subsystemEdge{ref.from, ref.to}
		total[e] += len(sites)
		switch {
		case allowed[e]:
		case facade[ref]:
			glue[e] += len(sites)
		case !debt[ref]:
			// The number of sites within a recorded pair is free to change; a pair the baseline lacks is not.
			for _, site := range sites {
				problems = append(problems, fmt.Sprintf("%s: %s -> %s: %s uses %s declared at %s (not in baseline)", site.use, ref.from, ref.to, ref.owner, ref.target, site.decl))
			}
		}
	}
	for _, baseline := range []map[subsystemRef]bool{facade, debt} {
		for ref := range baseline {
			if len(refs[ref]) == 0 || allowed[subsystemEdge{ref.from, ref.to}] {
				problems = append(problems, fmt.Sprintf("remove stale %s -> %s reference: %s to %s", ref.from, ref.to, ref.owner, ref.target))
			}
		}
	}
	for ref := range facade {
		if debt[ref] {
			problems = append(problems, fmt.Sprintf("remove %s -> %s reference %s to %s from the baseline: it is a facade exception", ref.from, ref.to, ref.owner, ref.target))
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
	const baselinePath = "testdata/subsystem_refs.txt"
	fset := gotoken.NewFileSet()
	files, imp := loadCoreSources(t, fset)
	refs := coreReferences(t, fset, files, imp)
	t.Logf("linux/amd64, CGO_ENABLED=0, tags=nsgocheck: %d core files", len(files))
	facade := referenceBaseline(t, coreFacadeRefs)
	if *updateSubsystemRefs {
		if err := os.WriteFile(baselinePath, []byte(formatReferenceBaseline(reverseReferences(refs, facade))), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(baselinePath)
	if err != nil {
		t.Fatal(err)
	}
	problems := checkCoreReferences(t, refs, facade, referenceBaseline(t, string(data)))
	for _, problem := range problems {
		t.Error(problem)
	}
	if len(problems) > 0 {
		t.Errorf("keep new dependencies downward; once reverse references are intended or removed, rewrite %s with go tool nsgo test -run '^TestCoreSubsystemReferences$' ./core -- -update", baselinePath)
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
type Scope struct { rt *runtime }
var volume, fallback = 1, Store{}
func init() { var _ audioState[int] }`,
		"async.go": `package core
func init() { _ = Store{} }`,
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
	debt := referenceBaseline(t, `
scheduler -> reactive
Scope.Now Scope

reactive -> services
fallback Store
init(reactive.go) audioState
runtime audioState
runtime.tick Store
runtime.tick audioState.play
`)
	got := checkCoreReferences(t, refs, facade, debt)
	// No imports changed. An adapter now reads a field, the runtime names another service, a second init uses one, a recorded pair moved into the facade and another went away. Two calls to audioState.play stay one pair, and volume, beside fallback, uses nothing.
	want := []string{
		"async.go:2:19: reactive -> services: init(async.go) uses Store declared at audio.go:4:6 (not in baseline)",
		"clock.go:3:33: scheduler -> reactive: Scope.Now uses Scope.rt declared at reactive.go:10:21 (not in baseline)",
		"reactive.go:4:9: reactive -> services: runtime uses Store declared at audio.go:4:6 (not in baseline)",
		"remove scheduler -> reactive reference Scope.Now to Scope from the baseline: it is a facade exception",
		"remove stale reactive -> services reference: runtime.tick to Store",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("reverse references:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if got := formatReferenceBaseline(reverseReferences(refs, facade)); got != `scheduler -> reactive
Scope.Now Scope.rt

reactive -> services
fallback Store
init(async.go) Store
init(reactive.go) audioState
runtime Store
runtime audioState
runtime.tick audioState.play
` {
		t.Fatalf("regenerated baseline:\n%s", got)
	}
}

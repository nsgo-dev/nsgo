package moduletest

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// c0CallExceptions are the files and directories, relative to the module
// root, that may still call the system through purego's or Windows'
// reflected calls and callbacks, each for the reason pure-go-ffi.md (c0
// bindings, What stays outside c0) gives. A directory ends in "/". Files
// named *_386.go or *_386_test.go, c0's generated files and files only
// Android builds are exempt by name, and syscall.Syscall of a kernel call
// (its first argument a SYS_ constant) wherever it is.
var c0CallExceptions = []string{
	// What apps write: the native code docs show purego and syscall.
	"examples/",
	// Standalone programs the tool builds from the standard library alone.
	// The console helper windows_command.go writes is a string constant of
	// the tool, which this scan does not read.
	"cmd/nsgo/windowsinstaller/",
	// Android arm64's purego, until c0 runs under CGO_ENABLED=0 there.
	"internal/purego/",
	// Checks c0's generated leaf getters through an implementation of its
	// own.
	"internal/platform/apple/ffi/ffi_test.go",
	// Tests faking the system's objects: COM objects, and the window
	// procedures and enumeration callbacks a test hands Windows.
	"internal/platform/windows/biometric_test.go",
	"internal/platform/windows/devicelost_test.go",
	"internal/platform/windows/frontmost_native_test.go",
	"internal/platform/windows/geolocation_test.go",
	"internal/platform/windows/media_native_test.go",
	"internal/platform/windows/panelframe_native_test.go",
	"internal/platform/windows/share_test.go",
	"internal/platform/windows/toast_lifecycle_test.go",
	"internal/platform/windows/tsf_native_test.go",
	"internal/platform/windows/uiaevents_native_64_test.go",
	"internal/platform/windows/uiaevents_native_test.go",
	"internal/platform/windows/web_test.go",
}

// c0Forbidden lists, by import path, the functions of a package whose
// calls c0 bindings replace (docs/architecture/pure-go-ffi.md).
var c0Forbidden = map[string][]string{
	"github.com/ebitengine/purego":             {"NewCallback", "RegisterFunc", "RegisterLibFunc", "SyscallN"},
	"github.com/nsgo-dev/nsgo/internal/purego": {"NewCallback", "RegisterFunc", "RegisterLibFunc", "SyscallN"},
	"github.com/ebitengine/purego/objc":        {"RegisterClass", "Send", "SendSuper"},
	"syscall":                                  {"NewCallback", "NewCallbackCDecl", "Syscall", "Syscall6", "Syscall9", "Syscall12", "Syscall15", "Syscall18", "SyscallN"},
	"golang.org/x/sys/windows":                 {"NewCallback", "NewCallbackCDecl", "Syscall", "Syscall6", "Syscall9", "Syscall12", "Syscall15", "Syscall18", "SyscallN"},
}

// c0Exempt reports whether rel, a slash-separated path relative to the
// module root, may keep reflected calls.
func c0Exempt(rel string) bool {
	base := filepath.Base(rel)
	if strings.HasPrefix(base, "c0_gen") || strings.HasSuffix(base, "_386.go") || strings.HasSuffix(base, "_386_test.go") || strings.Contains(base, "_android") {
		return true
	}
	for _, e := range c0CallExceptions {
		if rel == e || strings.HasSuffix(e, "/") && strings.HasPrefix(rel, e) {
			return true
		}
	}
	return false
}

// procNames returns the names the module binds to a Windows procedure
// (NewProc, FindProc, MustFindProc), whose Call method is LazyProc.Call
// or Proc.Call: the variables, fields and exported ffi.Proc* names.
func procNames(files map[string]*ast.File) map[string]bool {
	names := map[string]bool{}
	isProc := func(e ast.Expr) bool {
		call, ok := e.(*ast.CallExpr)
		if !ok {
			return false
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		return ok && (sel.Sel.Name == "NewProc" || sel.Sel.Name == "FindProc" || sel.Sel.Name == "MustFindProc")
	}
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.ValueSpec:
				for i, v := range n.Values {
					if i < len(n.Names) && isProc(v) {
						names[n.Names[i].Name] = true
					}
				}
			case *ast.AssignStmt:
				for i, v := range n.Rhs {
					if i >= len(n.Lhs) || !isProc(v) {
						continue
					}
					switch l := n.Lhs[i].(type) {
					case *ast.Ident:
						names[l.Name] = true
					case *ast.SelectorExpr:
						names[l.Sel.Name] = true
					}
				}
			case *ast.KeyValueExpr:
				if k, ok := n.Key.(*ast.Ident); ok && isProc(n.Value) {
					names[k.Name] = true
				}
			}
			return true
		})
	}
	return names
}

// c0Violations returns the reflected calls in files, keyed by
// slash-separated path relative to the module root, outside the
// exceptions.
func c0Violations(fset *token.FileSet, files map[string]*ast.File) []string {
	procs := procNames(files)
	var found []string
	for rel, file := range files {
		if c0Exempt(rel) {
			continue
		}
		pkgs := map[string]string{} // local name → import path
		for _, spec := range file.Imports {
			p, _ := strconv.Unquote(spec.Path.Value)
			if _, ok := c0Forbidden[p]; !ok {
				continue
			}
			name := p[strings.LastIndex(p, "/")+1:]
			if spec.Name != nil {
				name = spec.Name.Name
			}
			pkgs[name] = p
		}
		objc := slices.Contains(slices.Collect(maps.Values(pkgs)), "github.com/ebitengine/purego/objc")
		report := func(pos token.Pos, what string) {
			found = append(found, fmt.Sprintf("%s: %s", fset.Position(pos), what))
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				sel, ok := n.Fun.(*ast.SelectorExpr)
				if !ok {
					// A generic call, as objc.Send[uintptr](id, sel).
					if ix, ok := n.Fun.(*ast.IndexExpr); ok {
						sel, ok = ix.X.(*ast.SelectorExpr)
						if !ok {
							return true
						}
					} else {
						return true
					}
				}
				x, isIdent := sel.X.(*ast.Ident)
				if isIdent {
					if p, ok := pkgs[x.Name]; ok {
						if slices.Contains(c0Forbidden[p], sel.Sel.Name) && !kernelSyscall(sel.Sel.Name, n) {
							report(sel.Pos(), x.Name+"."+sel.Sel.Name)
						}
						return true
					}
				}
				switch sel.Sel.Name {
				case "Send", "SendSuper":
					// objc.ID's methods, in a file that imports objc, whose
					// first argument is a selector.
					if objc && (!isIdent || !isImportName(file, x.Name)) && len(n.Args) > 0 && isSelector(n.Args[0]) {
						report(sel.Pos(), "objc.ID."+sel.Sel.Name)
					}
				case "Call":
					if isProcExpr(sel.X, procs) {
						report(sel.Pos(), "LazyProc.Call")
					}
				}
			}
			return true
		})
	}
	slices.Sort(found)
	return found
}

// kernelSyscall reports whether call, of syscall's or x/sys/windows' name,
// makes a kernel call: syscall.Syscall* whose first argument is a SYS_
// constant.
func kernelSyscall(name string, call *ast.CallExpr) bool {
	if !strings.HasPrefix(name, "Syscall") || name == "SyscallN" || len(call.Args) == 0 {
		return false
	}
	var id string
	switch a := call.Args[0].(type) {
	case *ast.SelectorExpr:
		id = a.Sel.Name
	case *ast.Ident:
		id = a.Name
	case *ast.CallExpr: // uintptr(unix.SYS_IOCTL)
		if len(a.Args) == 1 {
			if s, ok := a.Args[0].(*ast.SelectorExpr); ok {
				id = s.Sel.Name
			}
		}
	}
	return strings.HasPrefix(id, "SYS_")
}

// isSelector reports whether e names an Objective-C selector as NSGo
// writes one: sel("name"), a RegisterName call, or a variable named sel….
func isSelector(e ast.Expr) bool {
	var name string
	switch e := e.(type) {
	case *ast.CallExpr:
		switch f := e.Fun.(type) {
		case *ast.Ident:
			name = f.Name
		case *ast.SelectorExpr:
			name = f.Sel.Name
		}
		return name == "sel" || name == "RegisterName" || name == "Sel"
	case *ast.Ident:
		name = e.Name
	case *ast.SelectorExpr:
		name = e.Sel.Name
	}
	return strings.HasPrefix(name, "sel") || strings.HasPrefix(name, "Sel")
}

func isImportName(file *ast.File, name string) bool {
	for _, spec := range file.Imports {
		p, _ := strconv.Unquote(spec.Path.Value)
		if spec.Name != nil && spec.Name.Name == name || spec.Name == nil && p[strings.LastIndex(p, "/")+1:] == name {
			return true
		}
	}
	return false
}

// isProcExpr reports whether e is a Windows procedure: a name procNames
// found, or a NewProc, FindProc or MustFindProc call itself.
func isProcExpr(e ast.Expr, procs map[string]bool) bool {
	switch e := e.(type) {
	case *ast.Ident:
		return procs[e.Name]
	case *ast.SelectorExpr:
		return procs[e.Sel.Name]
	case *ast.CallExpr:
		if sel, ok := e.Fun.(*ast.SelectorExpr); ok {
			return sel.Sel.Name == "NewProc" || sel.Sel.Name == "FindProc" || sel.Sel.Name == "MustFindProc"
		}
	case *ast.ParenExpr:
		return isProcExpr(e.X, procs)
	}
	return false
}

// TestNativeCallsGoThroughC0 fails when code outside c0CallExceptions
// calls the system through purego's RegisterFunc, RegisterLibFunc,
// SyscallN or NewCallback, objc's Send, SendSuper or RegisterClass, or
// Windows' SyscallN, Syscall of a procedure, NewCallback or LazyProc.Call,
// which c0 bindings replace (docs/architecture/pure-go-ffi.md, c0
// bindings). purego's Dlopen, Dlsym and Dlclose and objc's types stay.
func TestNativeCallsGoThroughC0(t *testing.T) {
	fset := token.NewFileSet()
	files := map[string]*ast.File{}
	err := filepath.WalkDir(moduleRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(moduleRoot, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); rel != "." && (name[0] == '.' || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution|parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			p, _ := strconv.Unquote(spec.Path.Value)
			if _, ok := c0Forbidden[p]; ok {
				full, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
				if err != nil {
					return err
				}
				files[filepath.ToSlash(rel)] = full
				break
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range c0Violations(fset, files) {
		t.Errorf("%s: call the system through a c0 binding (docs/architecture/pure-go-ffi.md), or record an exception in c0CallExceptions and the doc", v)
	}
	for _, e := range c0CallExceptions {
		if _, ok := files[e]; !ok && !strings.HasSuffix(e, "/") {
			t.Errorf("c0CallExceptions names %s, which no longer imports what it excuses: drop it", e)
		}
	}
}

// TestNativeCallsScanCatchesViolations checks that the scan reports each
// kind of reflected call, and none of what stays.
func TestNativeCallsScanCatchesViolations(t *testing.T) {
	const src = `package p

import (
	"syscall"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

var proc = syscall.NewLazyDLL("user32.dll").NewProc("GetFocus")

func f(id objc.ID, sel objc.SEL) {
	var fn func()
	purego.RegisterFunc(&fn, 0)
	purego.RegisterLibFunc(&fn, 0, "x")
	purego.SyscallN(0)
	purego.NewCallback(f)
	id.Send(sel)
	id.SendSuper(sel)
	objc.Send[uintptr](id, sel)
	objc.RegisterClass("C", 0, nil, nil, nil)
	syscall.SyscallN(0)
	syscall.NewCallback(f)
	syscall.Syscall(proc.Addr(), 0, 0, 0, 0)
	proc.Call()

	// What stays.
	lib, _ := purego.Dlopen("x", purego.RTLD_NOW)
	purego.Dlsym(lib, "y")
	syscall.Syscall(syscall.SYS_IOCTL, 0, 0, 0)
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	got := c0Violations(fset, map[string]*ast.File{"pkg/p.go": file})
	want := []string{"purego.RegisterFunc", "purego.RegisterLibFunc", "purego.SyscallN", "purego.NewCallback", "objc.ID.Send", "objc.ID.SendSuper", "objc.Send", "objc.RegisterClass", "syscall.SyscallN", "syscall.NewCallback", "syscall.Syscall", "LazyProc.Call"}
	if len(got) != len(want) {
		t.Errorf("found %d calls, want %d:\n%s", len(got), len(want), strings.Join(got, "\n"))
	}
	for _, w := range want {
		if !slices.ContainsFunc(got, func(g string) bool { return strings.HasSuffix(g, ": "+w) }) {
			t.Errorf("missed %s in:\n%s", w, strings.Join(got, "\n"))
		}
	}
	for _, exempt := range []string{"examples/x/p.go", "pkg/p_386.go", "cmd/nsgo/windowsinstaller/p.go", "pkg/c0_gen_windows.go"} {
		if got := c0Violations(fset, map[string]*ast.File{exempt: file}); len(got) != 0 {
			t.Errorf("%s is exempt, but the scan found %v", exempt, got)
		}
	}
}

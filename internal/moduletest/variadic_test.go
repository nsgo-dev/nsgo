package moduletest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// variadicC lists C functions the system libraries NSGo calls declare
// variadic, by symbol. c0 declares a fixed list of arguments, which Apple's
// arm64 ABI passes in registers where it reads a variadic one from the
// stack, and which amd64 SysV and Win64 pass as a variadic integer or
// pointer but not as a variadic double (docs/architecture/pure-go-ffi.md,
// Variadic functions). Add a function here before declaring it.
var variadicC = []string{
	// libc
	"execl", "execle", "execlp", "fcntl", "ioctl", "open", "openat", "printf", "fprintf", "sprintf",
	"snprintf", "asprintf", "dprintf", "syslog", "prctl", "syscall", "sscanf", "scanf",
	// Apple
	"NSLog", "CFStringCreateWithFormat", "CFStringAppendFormat",
	"objc_msgSend", "objc_msgSendSuper", "objc_msgSendSuper2", "objc_msgSend_stret", "objc_msgSendSuper2_stret",
	// GLib, GObject, GIO
	"g_object_new", "g_object_set", "g_object_get", "g_object_connect", "g_signal_emit", "g_signal_emit_by_name",
	"g_variant_new", "g_variant_get", "g_variant_lookup", "g_variant_builder_add", "g_variant_new_parsed",
	"g_strdup_printf", "g_strconcat", "g_build_filename", "g_build_path", "g_error_new", "g_set_error",
	"g_log", "g_printerr", "g_print", "g_dbus_proxy_call_sync",
	// GTK
	"gtk_dialog_new_with_buttons", "gtk_message_dialog_new", "gtk_message_dialog_new_with_markup",
	"gtk_file_chooser_dialog_new", "gtk_widget_class_install_action", "gtk_accessible_update_property",
	"gtk_accessible_update_state", "gtk_accessible_update_relation", "gtk_alert_dialog_new",
	// GStreamer
	"gst_caps_new_simple", "gst_structure_new", "gst_structure_set", "gst_structure_get",
	"gst_element_link_many", "gst_bin_add_many", "gst_element_unlink_many", "gst_bin_remove_many",
	// X11, Wayland, fontconfig
	"XCreateIC", "XGetICValues", "XSetICValues", "XVaCreateNestedList", "XGetIMValues", "XSetIMValues",
	"wl_proxy_marshal", "wl_proxy_marshal_flags", "wl_proxy_marshal_constructor",
	"wl_proxy_marshal_constructor_versioned", "FcPatternBuild", "FcObjectSetBuild",
	// Windows
	"wsprintfW", "wsprintfA", "_snwprintf", "swprintf", "ShellMessageBoxW",
}

// variadicSelectors lists Objective-C methods that take a variadic list,
// which a message sends on Apple's arm64 ABI on the stack: send their
// fixed forms instead (predicateWithFormat:argumentArray:,
// arrayWithObjects:count:, initWithFormat:arguments:).
var variadicSelectors = []string{
	"predicateWithFormat:", "stringWithFormat:", "initWithFormat:", "localizedStringWithFormat:",
	"appendFormat:", "stringByAppendingFormat:", "arrayWithObjects:", "initWithObjects:",
	"setWithObjects:", "orderedSetWithObjects:", "dictionaryWithObjectsAndKeys:",
	"initWithObjectsAndKeys:", "raise:format:", "logWithFormat:", "expressionWithFormat:",
	"alertWithMessageText:defaultButton:alternateButton:otherButton:informativeTextWithFormat:",
	"initWithFormat:locale:", "deferredLocalizedIntentsStringWithFormat:",
}

// ffiDecl is a declaration of a platform's ffi package: its Go name, the
// C symbol it calls and the types of its parameters.
type ffiDecl struct {
	file, name, symbol string
	params             []string
}

var (
	declRE        = regexp.MustCompile(`(?m)^\t//c0:fn (\S+)\n\t([A-Za-z]\w*)\(([^)]*)\)`)
	appleBindRE   = regexp.MustCompile(`\.bind\(&(\w+), "(\w+)"\)`)
	linuxSymRE    = regexp.MustCompile(`(?m)^\t(\w+)\s+uintptr // (\w+)`)
	windowsProcRE = regexp.MustCompile(`(?m)^\t(proc\w+)\s*=\s*\w+\.NewProc\("(\w+)"\)`)
)

// ffiDecls returns the C function declarations of a platform's ffi
// package, each with the C symbol it calls.
func ffiDecls(t *testing.T, dir string) []ffiDecl {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{} // //c0:fn expression → C symbol
	var decls []ffiDecl
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasPrefix(e.Name(), "c0_gen") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		for _, m := range appleBindRE.FindAllStringSubmatch(s, -1) {
			symbols[m[1]] = m[2]
		}
		for _, m := range linuxSymRE.FindAllStringSubmatch(s, -1) {
			symbols["Sym."+m[1]] = m[2]
		}
		for _, m := range windowsProcRE.FindAllStringSubmatch(s, -1) {
			symbols[m[1]+".Addr()"] = m[2]
		}
		for _, m := range declRE.FindAllStringSubmatch(s, -1) {
			decls = append(decls, ffiDecl{file: e.Name(), name: m[2], symbol: m[1], params: paramTypes(m[3])})
		}
	}
	for i, d := range decls {
		if sym, ok := symbols[d.symbol]; ok {
			decls[i].symbol = sym
		}
	}
	return decls
}

// paramTypes returns the type of each parameter of a Go parameter list.
func paramTypes(list string) []string {
	var types []string
	pending := 0
	for p := range strings.SplitSeq(list, ",") {
		f := strings.Fields(strings.TrimSpace(p))
		switch len(f) {
		case 0:
		case 1:
			pending++
		default:
			for ; pending > 0; pending-- {
				types = append(types, f[len(f)-1])
			}
			types = append(types, f[len(f)-1])
		}
	}
	for ; pending > 0; pending-- { // unnamed parameters
		types = append(types, "?")
	}
	return types
}

// TestVariadicCalls fails when a c0 declaration calls a variadic C
// function where its ABI differs from a fixed call: anywhere on Apple,
// whose arm64 ABI puts variadic arguments on the stack, and with a float
// argument on Linux and Windows. It also fails when Apple code sends a
// variadic message, by selector name.
func TestVariadicCalls(t *testing.T) {
	variadic := map[string]bool{}
	for _, f := range variadicC {
		variadic[f] = true
	}
	for _, platform := range []string{"apple", "linux", "windows"} {
		dir := filepath.Join(moduleRoot, "internal", "platform", platform, "ffi")
		decls := ffiDecls(t, dir)
		if len(decls) == 0 {
			t.Fatalf("found no declarations in %s", dir)
		}
		found := 0
		for _, d := range decls {
			if !variadic[d.symbol] || strings.HasPrefix(d.symbol, "objc_msgSend") {
				continue
			}
			found++
			if platform == "apple" {
				t.Errorf("internal/platform/apple/ffi/%s: %s declares %s, which is variadic: call its fixed or va_list form", d.file, d.name, d.symbol)
				continue
			}
			for _, p := range d.params {
				if p == "float32" || p == "float64" {
					t.Errorf("internal/platform/%s/ffi/%s: %s passes a %s to %s, which is variadic: pass integers and pointers only", platform, d.file, d.name, p, d.symbol)
				}
			}
		}
		if platform == "linux" && found == 0 {
			t.Error("found no declaration of g_object_set and the like in linux/ffi: the scan no longer maps declarations to symbols")
		}
	}

	selectors := map[string]bool{}
	for _, s := range variadicSelectors {
		selectors[s] = true
	}
	fset := token.NewFileSet()
	err := filepath.WalkDir(moduleRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); path != moduleRoot && (name[0] == '.' || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" || strings.HasSuffix(path, "variadic_test.go") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !strings.Contains(string(b), "Format:") && !strings.Contains(string(b), "Objects") && !strings.Contains(string(b), "format:") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, b, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) != 1 {
				return true
			}
			var fn string
			switch f := call.Fun.(type) {
			case *ast.Ident:
				fn = f.Name
			case *ast.SelectorExpr:
				fn = f.Sel.Name
			}
			if fn != "sel" && fn != "Sel" && fn != "RegisterName" {
				return true
			}
			if lit, ok := call.Args[0].(*ast.BasicLit); ok {
				if s, _ := strconv.Unquote(lit.Value); selectors[s] {
					t.Errorf("%s: %s is variadic, whose arguments Apple's arm64 ABI reads from the stack: send its fixed form", fset.Position(lit.Pos()), s)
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

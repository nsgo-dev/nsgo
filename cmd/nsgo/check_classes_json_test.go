package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFindUnknownClasses(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod": "module example.com/app\n\ngo 1.26\n",
		"main.go": `package main

import (
	"example.com/other"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

const sharedClass = "flex not-in-const"

func app() {
	var th core.Theme
	th.SetColor("brand", 0)
	_ = core.View{Class: "flex p-4 bg-brand not-a-class hover:also-bogus"}
	_ = core.View{Class: "w-[max(120px,50%)] max-w-[max(120px,50%)] line-clamp-[12] tint-muted-foreground"}
	_ = core.View{Class: sharedClass}
	_ = core.View{ClassFunc: func() string { return "p-2 bad-func-class" }}
	_ = core.Box("gap-2 box-unknown")
	_ = core.PropClass("prop-unknown")
	v := core.View{}
	v.Class = "assign-unknown"
	v.SetClass("setclass-unknown")
	_ = ui.Card{HeaderClass: "header-unknown"}
	_ = other.Thing{Class: "not-a-tailwind-class-on-unrelated-pkg"}
}
`,
		"main_test.go": `package main

import "github.com/nsgo-dev/nsgo/core"

func testHelper() {
	_ = core.View{Class: "ignored-in-test-file"}
}
`,
		"plain.go": `package main

type Plain struct {
	Class string
}

func plain() {
	_ = Plain{Class: "no-nsgo-import"}
}
`,
		"broken.go": `package main
func broken( {
`,
		".hidden/a.go": `package hidden
import "github.com/nsgo-dev/nsgo/core"
var _ = core.View{Class: "ignored-in-hidden-dir"}
`,
		"vendor/a.go": `package vendor
import "github.com/nsgo-dev/nsgo/core"
var _ = core.View{Class: "ignored-in-vendor"}
`,
		"testdata/a.go": `package testdata
import "github.com/nsgo-dev/nsgo/core"
var _ = core.View{Class: "ignored-in-testdata"}
`,
		"nested/nsgo.yaml": "name: nested\n",
		"nested/a.go": `package nested
import "github.com/nsgo-dev/nsgo/core"
var _ = core.View{Class: "ignored-in-nested-app"}
`,
	})

	findings := findUnknownClasses(dir)
	var got []string
	for _, f := range findings {
		got = append(got, f.File+":"+f.Class)
	}
	want := []string{
		"main.go:not-a-class",
		"main.go:hover:also-bogus",
		"main.go:w-[max(120px,50%)]",
		"main.go:max-w-[max(120px,50%)]",
		"main.go:not-in-const",
		"main.go:bad-func-class",
		"main.go:box-unknown",
		"main.go:prop-unknown",
		"main.go:assign-unknown",
		"main.go:setclass-unknown",
		"main.go:header-unknown",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("findings =\n  %q\nwant\n  %q", got, want)
	}
	// Verify exact line and column on the first finding:
	// line 14: `_ = core.View{Class: "flex p-4 bg-brand not-a-class hover:also-bogus"}`
	if findings[0].Line != 14 || findings[0].Column <= 1 {
		t.Errorf("first finding position = %s:%d:%d, want line 14 with column > 1",
			findings[0].File, findings[0].Line, findings[0].Column)
	}
	// The second finding on line 14 must have a greater column than the first.
	if findings[1].Line != 14 || findings[1].Column <= findings[0].Column {
		t.Errorf("second finding position = %s:%d:%d, want line 14 column > %d",
			findings[1].File, findings[1].Line, findings[1].Column, findings[0].Column)
	}
}

func TestParseGoDiagnosticsAndFormat(t *testing.T) {
	if f, err := parseCheckFormat(""); err != nil || f != "human" {
		t.Fatalf("parseCheckFormat('') = %q, %v", f, err)
	}
	if f, err := parseCheckFormat("json"); err != nil || f != "json" {
		t.Fatalf("parseCheckFormat('json') = %q, %v", f, err)
	}
	if _, err := parseCheckFormat("xml"); err == nil {
		t.Fatal("parseCheckFormat('xml') succeeded, want error")
	}

	raw := strings.Join([]string{
		"# example.com/app",
		"./main.go:12:4: fmt.Printf format %d has arg s of wrong type string",
		"\tcontinuation detail",
		`C:\work\app\sub.go:9: something went wrong`,
	}, "\n")
	diags := parseGoDiagnostics(raw, "go-vet", "go")
	if len(diags) != 2 {
		t.Fatalf("parsed %d diagnostics (%+v), want 2", len(diags), diags)
	}
	if diags[0].File != "./main.go" || diags[0].Line != 12 || diags[0].Column != 4 ||
		!strings.Contains(diags[0].Message, "continuation detail") {
		t.Errorf("diag[0] = %+v", diags[0])
	}
	if diags[1].File != `C:\work\app\sub.go` || diags[1].Line != 9 || diags[1].Column != 0 ||
		diags[1].Message != "something went wrong" {
		t.Errorf("diag[1] = %+v", diags[1])
	}
}

func runCheckCLI(t *testing.T, dir string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, append([]string{"-test.run=^TestCLIProcess$", "--"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "NSGO_CLI_PROCESS=1", "NSGO_NO_DELEGATE=1", "NSGO_DELEGATED=1", "NO_COLOR=1")
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err = cmd.Run()
	return outBuf.String(), errBuf.String(), err
}

func writeStubNSGoApp(t *testing.T, dir, mainGo string) {
	t.Helper()
	writeFiles(t, dir, map[string]string{
		"go.mod":          "module example.com/app\n\ngo 1.26\n\nrequire github.com/nsgo-dev/nsgo v0.0.0\n\nreplace github.com/nsgo-dev/nsgo => ./stubnsgo\n",
		"stubnsgo/go.mod": "module github.com/nsgo-dev/nsgo\n\ngo 1.26\n",
		"stubnsgo/core/core.go": `package core

type View struct {
	Class string
}
`,
		"main.go": mainGo,
	})
}

func TestCheckFormatJSON(t *testing.T) {
	t.Run("clean project", func(t *testing.T) {
		dir := t.TempDir()
		writeStubNSGoApp(t, dir, `package main

import "github.com/nsgo-dev/nsgo/core"

func main() {
	_ = core.View{Class: "flex p-4 bg-white"}
}
`)
		stdout, stderr, err := runCheckCLI(t, dir, "check", "-format", "json")
		if err != nil {
			t.Fatalf("nsgo check -format json failed: %v\nstdout: %s\nstderr: %s", err, stdout, stderr)
		}
		var rep checkJSONReport
		if err := json.Unmarshal([]byte(stdout), &rep); err != nil {
			t.Fatalf("stdout is not a single JSON document: %v\nstdout: %s", err, stdout)
		}
		if rep.Version != 1 || !rep.OK || rep.Errors != 0 || rep.Warnings != 0 || len(rep.Diagnostics) != 0 {
			t.Fatalf("report = %+v", rep)
		}
		if rep.Root == "" {
			t.Error("report.Root is empty")
		}
		// Progress stays on stderr, never stdout.
		if strings.Contains(strings.ToLower(stdout), "checking") {
			t.Errorf("progress leaked into stdout: %s", stdout)
		}
	})

	t.Run("unknown classes only", func(t *testing.T) {
		dir := t.TempDir()
		writeStubNSGoApp(t, dir, `package main

import "github.com/nsgo-dev/nsgo/core"

func main() {
	_ = core.View{Class: "flex bogus-class p-4"}
}
`)
		stdout, stderr, err := runCheckCLI(t, dir, "check", "-format", "json")
		if err != nil {
			t.Fatalf("unknown-class warning should not fail check: %v\nstdout: %s\nstderr: %s", err, stdout, stderr)
		}
		var rep checkJSONReport
		if err := json.Unmarshal([]byte(stdout), &rep); err != nil {
			t.Fatalf("stdout JSON: %v\n%s", err, stdout)
		}
		if !rep.OK || rep.Errors != 0 || rep.Warnings != 1 || len(rep.Diagnostics) != 1 {
			t.Fatalf("report = %+v", rep)
		}
		d := rep.Diagnostics[0]
		if d.Code != "nsgo-unknown-class" || d.Severity != "warning" || d.File != "main.go" || d.Line != 6 || d.Column <= 1 || !strings.Contains(d.Message, "bogus-class") {
			t.Fatalf("diagnostic = %+v", d)
		}
	})

	t.Run("go vet error and unknown class together", func(t *testing.T) {
		dir := t.TempDir()
		// Include dir in a trailing comment so Go's vet cache does not replay
		// an absolute path from a deleted temp dir of an earlier test run.
		writeStubNSGoApp(t, dir, `package main

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
)

func main() {
	_ = core.View{Class: "flex not-a-class"}
	fmt.Printf("%d\n", "wrong")
}
// `+dir+"\n")
		stdout, stderr, err := runCheckCLI(t, dir, "check", "-format", "json")
		if err == nil {
			t.Fatalf("expected non-zero exit on go vet error; stdout: %s", stdout)
		}
		var rep checkJSONReport
		if jerr := json.Unmarshal([]byte(stdout), &rep); jerr != nil {
			t.Fatalf("stdout is not valid JSON: %v\nstdout: %s\nstderr: %s", jerr, stdout, stderr)
		}
		if rep.OK || rep.Errors < 1 || rep.Warnings < 1 {
			t.Fatalf("report = %+v, want ok=false errors>=1 warnings>=1", rep)
		}
		if strings.Contains(stderr, "error ") {
			t.Errorf("stderr should not duplicate human error line in json mode: %s", stderr)
		}
		var sawVet, sawClass bool
		for _, d := range rep.Diagnostics {
			if d.Code == "go-vet" && d.Severity == "error" && d.File == "main.go" && d.Line == 11 {
				sawVet = true
			}
			if d.Code == "nsgo-unknown-class" && d.Severity == "warning" && d.File == "main.go" && d.Line == 10 {
				sawClass = true
			}
		}
		if !sawVet || !sawClass {
			t.Fatalf("root=%q diagnostics = %+v, want both go-vet(main.go:11) and nsgo-unknown-class(main.go:10)", rep.Root, rep.Diagnostics)
		}
	})

	t.Run("invalid nsgo.yaml still prints JSON", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "nsgo.yaml"), []byte("name: [\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		stdout, _, err := runCheckCLI(t, dir, "check", "-format", "json")
		if err == nil {
			t.Fatal("expected non-zero exit for invalid nsgo.yaml")
		}
		var rep checkJSONReport
		if jerr := json.Unmarshal([]byte(stdout), &rep); jerr != nil {
			t.Fatalf("stdout is not valid JSON: %v\nstdout: %s", jerr, stdout)
		}
		if rep.OK || rep.Errors != 1 || len(rep.Diagnostics) != 1 || rep.Diagnostics[0].Code != "nsgo-error" {
			t.Fatalf("report = %+v", rep)
		}
	})
}

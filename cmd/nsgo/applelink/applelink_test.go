package applelink

import (
	"debug/macho"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/fullmatrix"
)

func TestMain(m *testing.M) { os.Exit(fullmatrix.Guard()(m.Run())) }

// A Go that changed what the patches replace fails here, before an app's build does.
func TestPatchesApply(t *testing.T) {
	goroot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	for name := range patches {
		if _, err := patch(strings.TrimSpace(string(goroot)), name); err != nil {
			t.Error(err)
		}
	}
}

func TestLink(t *testing.T) {
	fullmatrix.Needs(t, "ios/arm64")
	tools, err := Build(t.Context(), ".", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	source := filepath.Join(dir, "main.go")
	if err := os.WriteFile(source, []byte("package main\n\nimport _ \"crypto/x509\"\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, platform := range []Platform{IOS, TVOS} {
		out := filepath.Join(dir, "app")
		cmd := exec.Command(tools.Go, "build", "-ldflags", Ldflags(platform, "17.0"), "-o", out, source)
		cmd.Env = append(os.Environ(), tools.Env(platform)...)
		if text, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, text)
		}
		f, err := macho.Open(out)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		found := false
		for _, l := range f.Loads {
			raw := l.Raw()
			if le := binary.LittleEndian; le.Uint32(raw) == 0x32 { // LC_BUILD_VERSION
				found = le.Uint32(raw[8:]) == uint32(platform) && le.Uint32(raw[12:]) == 17<<16
			}
		}
		if !found {
			t.Errorf("no LC_BUILD_VERSION of platform %d and 17.0", platform)
		}
		libs, err := f.ImportedLibraries()
		if err != nil {
			t.Fatal(err)
		}
		for _, lib := range libs {
			if lib != "/usr/lib/libSystem.B.dylib" && lib != "/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation" && lib != "/System/Library/Frameworks/Security.framework/Security" && lib != "/usr/lib/libresolv.9.dylib" {
				t.Errorf("links %s", lib)
			}
		}
	}
}

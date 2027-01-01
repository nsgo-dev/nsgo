// Package applelink links iOS and tvOS programs without Xcode, by Go's own linker.
//
// Go links them only through a C toolchain, although its linker writes iOS's Mach-O files but for a load command and its runtime needs no C there. So Build makes the go command and the linker once more from the source every Go installation carries, with the few lines that refuse replaced. The programs hold no cgo: purego's own runtime takes runtime/cgo's place, as it does on a Mac.
package applelink

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

const (
	linkEnv     = "NSGO_APPLE_LINK"
	platformEnv = "NSGO_APPLE_PLATFORM"
)

// A Platform is what a program's LC_BUILD_VERSION says it runs on.
type Platform int

const (
	IOS  Platform = 2
	TVOS Platform = 3
)

// edit replaces text that a source file holds once.
type edit struct{ old, new string }

// patches are the edits to Go's source, by file under GOROOT/src. Each names the code it replaces whole, so that a Go whose code differs fails to build here instead of linking something else.
var patches = map[string][]edit{
	// The one table of what needs an external linker, which the go command and the linker both ask.
	"internal/platform/supported.go": {
		{"\tcase \"ios\":\n\t\tif goarch == \"arm64\" {\n\t\t\treturn true\n\t\t}\n\t}\n", "\t}\n"},
		{"func InternalLinkPIESupported(goos, goarch string) bool {\n\tswitch goos + \"/\" + goarch {\n", "func InternalLinkPIESupported(goos, goarch string) bool {\n\tswitch goos + \"/\" + goarch {\n\tcase \"ios/arm64\":\n\t\treturn true\n"},
	},
	"cmd/link/internal/ld/macho.go": {
		// Xcode's linker adds the platform to what it links, so Go's leaves it out for iOS.
		{"\t\tif load == nil && machoPlatform == PLATFORM_MACOS {\n", "\t\tif buildcfg.GOOS == \"ios\" && os.Getenv(\"" + platformEnv + "\") == \"3\" {\n\t\t\tmachoPlatform = PLATFORM_TVOS\n\t\t}\n\t\tif load == nil {\n"},
		// Frameworks have versions on a Mac alone, whose paths Go's packages name; Xcode's linker takes the SDK's.
		{"func machoadddynlib(lib string, linkmode LinkMode) {\n", "func machoadddynlib(lib string, linkmode LinkMode) {\n\tif i := strings.Index(lib, \".framework/Versions/\"); i >= 0 && buildcfg.GOOS == \"ios\" {\n\t\tlib = lib[:i+len(\".framework\")] + lib[strings.LastIndex(lib, \"/\"):]\n\t}\n"},
	},
	// The go command runs the linker beside it.
	"cmd/go/internal/base/tool.go": {
		{"\ttoolPath := filepath.Join(build.ToolDir, toolName) + cfg.ToolExeSuffix()\n", "\ttoolPath := filepath.Join(build.ToolDir, toolName) + cfg.ToolExeSuffix()\n\tif link := os.Getenv(\"" + linkEnv + "\"); link != \"\" && toolName == \"link\" {\n\t\ttoolPath = link\n\t}\n"},
	},
	// purego has a file that fails an iOS build without cgo, as no such build could link.
	"cmd/go/internal/work/gc.go": {
		{"\tfor _, f := range gofiles {\n\t\tf := mkAbs(p.Dir, f)\n\n\t\t// Handle overlays.", "\tfor _, f := range gofiles {\n\t\tif p.ImportPath == \"github.com/ebitengine/purego\" && f == \"is_ios.go\" {\n\t\t\tcontinue\n\t\t}\n\t\tf := mkAbs(p.Dir, f)\n\n\t\t// Handle overlays."},
	},
}

// Tools are a go command that links iOS's programs itself.
type Tools struct {
	Go, link, goroot string
}

// Env is what the go command needs to build programs for platform, whose -ldflags are Ldflags'.
func (t *Tools) Env(platform Platform) []string {
	return []string{"GOOS=ios", "GOARCH=arm64", "CGO_ENABLED=0", "GOROOT=" + t.goroot, "GOTOOLCHAIN=local",
		linkEnv + "=" + t.link, fmt.Sprintf("%s=%d", platformEnv, platform)}
}

// Ldflags are the linker's flags for a program that runs on platform's minimum and later. The variable they set, which no program has, tells builds for the two platforms apart to the go command, which keeps a program whose flags are the same. It gives minimum as the SDK's version too, the oldest system whose API it may assume: no SDK takes part.
func Ldflags(platform Platform, minimum string) string {
	return fmt.Sprintf("-X nsgo/applelink.platform=%d ", platform) + "-E runtime.rt0_go -macos=" + minimum + " -macsdk=" + minimum
}

// Build returns the tools of the Go installation that the go command selects in dir, making them under cache when it has none yet.
func Build(ctx context.Context, dir, cache string) (*Tools, error) {
	cmd := exec.CommandContext(ctx, "go", "env", "-json", "GOROOT", "GOVERSION")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go env: %w", err)
	}
	var env struct{ GOROOT, GOVERSION string }
	if err := json.Unmarshal(out, &env); err != nil {
		return nil, err
	}
	replaced := map[string][]byte{}
	sum := sha256.New()
	fmt.Fprintln(sum, env.GOROOT, env.GOVERSION)
	for _, name := range slices.Sorted(maps.Keys(patches)) {
		data, err := patch(env.GOROOT, name)
		if err != nil {
			return nil, fmt.Errorf("linking for iOS off a Mac knows no %s: %w", env.GOVERSION, err)
		}
		replaced[name] = data
		sum.Write(data)
	}
	tools := filepath.Join(cache, fmt.Sprintf("%s-%x", env.GOVERSION, sum.Sum(nil)[:8]))
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	t := &Tools{Go: filepath.Join(tools, "go"+suffix), link: filepath.Join(tools, "link"+suffix), goroot: env.GOROOT}
	if _, err := os.Stat(t.link); err == nil {
		return t, nil
	}
	if err := os.MkdirAll(cache, 0o755); err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp(cache, "tmp-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	if err := build(ctx, env.GOROOT, tmp, replaced); err != nil {
		return nil, err
	}
	// Another build may have made them meanwhile.
	if err := os.Rename(tmp, tools); err != nil {
		if _, statErr := os.Stat(t.link); statErr != nil {
			return nil, err
		}
	}
	return t, nil
}

func patch(goroot, name string) ([]byte, error) {
	data, err := os.ReadFile(filepath.Join(goroot, "src", filepath.FromSlash(name)))
	if err != nil {
		return nil, err
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	for _, e := range patches[name] {
		if strings.Count(text, e.old) != 1 {
			return nil, fmt.Errorf("its %s has changed", name)
		}
		text = strings.Replace(text, e.old, e.new, 1)
	}
	return []byte(text), nil
}

// build makes the go command and the linker in dir from goroot's source with files replaced.
func build(ctx context.Context, goroot, dir string, replaced map[string][]byte) error {
	source := filepath.Join(dir, "src")
	if err := os.Mkdir(source, 0o755); err != nil {
		return err
	}
	replace := map[string]string{}
	for name, data := range replaced {
		file := filepath.Join(source, strings.ReplaceAll(name, "/", "_"))
		if err := os.WriteFile(file, data, 0o644); err != nil {
			return err
		}
		replace[filepath.Join(goroot, "src", filepath.FromSlash(name))] = file
	}
	overlay, err := json.Marshal(map[string]any{"Replace": replace})
	if err != nil {
		return err
	}
	file := filepath.Join(source, "overlay.json")
	if err := os.WriteFile(file, overlay, 0o644); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, filepath.Join(goroot, "bin", "go"), "build", "-trimpath", "-ldflags=-s -w", "-overlay", file, "-o", dir+string(filepath.Separator), "cmd/go", "cmd/link")
	cmd.Dir = filepath.Join(goroot, "src", "cmd")
	// The tools run here whatever the app is built for, and with none of its flags.
	cmd.Env = append(os.Environ(), "GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH, "CGO_ENABLED=0", "GOFLAGS=", "GOWORK=off", "GOEXPERIMENT=", "GOROOT="+goroot, "GOTOOLCHAIN=local")
	if out, err := cmd.CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.Join(fmt.Errorf("building Go's linker for iOS: %w", err), errors.New(string(out)))
	}
	return nil
}

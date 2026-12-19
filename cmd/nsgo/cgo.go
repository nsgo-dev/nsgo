package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	projectcfg "github.com/nsgo-dev/nsgo/project"
)

const mattnSQLite = "github.com/mattn/go-sqlite3"

// targetCgoEnabled reports whether p enables cgo for target.
func (p *project) targetCgoEnabled(target string) bool {
	if p == nil {
		var zero projectcfg.Config
		return zero.CgoEnabled(target)
	}
	return p.Config.CgoEnabled(target)
}

func cgoEnvValue(enabled bool) string {
	if enabled {
		return "CGO_ENABLED=1"
	}
	return "CGO_ENABLED=0"
}

// quoteToolArg quotes s for Go's CC/CXX environment variables when it contains
// whitespace or shell-significant quote characters.
func quoteToolArg(s string) string {
	if !strings.ContainsAny(s, " \t\n'\"\\") {
		return s
	}
	return strconv.Quote(s)
}

// macOSEnv builds the Go build environment for macos_<arch>. With build.cgo
// disabled it returns CGO_ENABLED=0; with cgo enabled it configures Xcode's
// clang/clang++ with -isysroot, -arch and -mmacosx-version-min while
// preserving user-supplied CC, CXX and CGO_* flags.
func macOSEnv(ctx context.Context, p *project, arch, minimum string) ([]string, error) {
	return macOSEnvForTarget(ctx, p, "macos_"+goArchName(arch), arch, minimum)
}

func macOSEnvForTarget(ctx context.Context, p *project, target, arch, minimum string) ([]string, error) {
	if !p.targetCgoEnabled(target) {
		return []string{"GOOS=darwin", "GOARCH=" + arch, "CGO_ENABLED=0"}, nil
	}
	if minimum == "" {
		if p != nil {
			var err error
			minimum, err = p.appleMinimum(nil)
			if err != nil {
				return nil, err
			}
		} else {
			minimum = macOSRuntimeMinimum
		}
	}
	env := []string{"GOOS=darwin", "GOARCH=" + arch, "CGO_ENABLED=1"}
	needCC := os.Getenv("CC") == ""
	needCXX := os.Getenv("CXX") == ""
	if !needCC && !needCXX {
		return env, nil
	}
	if runtime.GOOS != "darwin" && !hasCustomRunner(ctx) {
		if !needCC {
			return env, nil
		}
		return nil, fmt.Errorf("%s with build.cgo needs Xcode on macOS (or CC set in the environment)", target)
	}
	sdk, err := output(ctx, "xcrun", "--sdk", "macosx", "--show-sdk-path")
	if err != nil {
		return nil, fmt.Errorf("the macOS SDK needs Xcode: %w", err)
	}
	carch := arch
	if carch == "amd64" {
		carch = "x86_64"
	}
	flags := "-isysroot " + quoteToolArg(sdk) + " -arch " + carch + " -mmacosx-version-min=" + minimum
	if needCC {
		clang, err := output(ctx, "xcrun", "--sdk", "macosx", "-f", "clang")
		if err != nil {
			return nil, err
		}
		env = append(env, "CC="+quoteToolArg(clang)+" "+flags)
	}
	if needCXX {
		clangxx, err := output(ctx, "xcrun", "--sdk", "macosx", "-f", "clang++")
		if err != nil {
			return nil, err
		}
		env = append(env, "CXX="+quoteToolArg(clangxx)+" "+flags)
	}
	return env, nil
}

// desktopEnv builds the Go build environment for a desktop target (macos, windows or linux).
func desktopEnv(ctx context.Context, p *project, system, arch string) ([]string, error) {
	if system == "darwin" || system == "macos" {
		return macOSEnv(ctx, p, arch, "")
	}
	target := system + "_" + goArchName(arch)
	return []string{"GOOS=" + system, "GOARCH=" + arch, cgoEnvValue(p.targetCgoEnabled(target))}, nil
}

// androidEnv builds the Go build environment for android_<arch>.
func androidEnv(p *project, goarch string) ([]string, error) {
	target := "android_" + goArchName(goarch)
	if !p.targetCgoEnabled(target) {
		return []string{"GOOS=android", "GOARCH=" + goarch, "CGO_ENABLED=0"}, nil
	}
	cc, err := androidClang(goarch)
	if err != nil {
		return nil, err
	}
	env := []string{"GOOS=android", "GOARCH=" + goarch, "CGO_ENABLED=1", "CC=" + cc}
	if os.Getenv("CXX") == "" {
		if cxx := androidClangXX(cc); cxx != "" {
			env = append(env, "CXX="+cxx)
		}
	}
	return env, nil
}

func androidClangXX(cc string) string {
	cxx := cc + "++"
	if base, ok := strings.CutSuffix(cc, ".cmd"); ok {
		cxx = base + "++.cmd"
	}
	if info, err := os.Stat(cxx); err == nil && !info.IsDir() {
		return cxx
	}
	return ""
}

// checksCgo reports whether NSGo deliberately disables cgo on this native build.
// Do not change how Go selects packages on cgo-enabled or WebAssembly targets.
func checksCgo(env []string) bool {
	var goos, goarch, cgo string
	for _, setting := range env {
		key, value, _ := strings.Cut(setting, "=")
		switch key {
		case "GOOS":
			goos = value
		case "GOARCH":
			goarch = value
		case "CGO_ENABLED":
			cgo = value
		}
	}
	return cgo == "0" && (goos == "darwin" || goos == "windows" || goos == "linux" || goos == "android" && goarch == "arm64")
}

type cgoDiagnostic struct {
	reason string
	refuse bool
}

// cgoTargetName preserves the NSGo target name except for a combined build,
// whose slices can select different Go sources.
func cgoTargetName(target string, env []string) string {
	if target == "" || strings.HasSuffix(target, "_universal") {
		return envTarget(env)
	}
	return target
}

func (d cgoDiagnostic) message(target string) string {
	return target + " disables cgo (CGO_ENABLED=0): " + d.reason
}

// listCgoPackages uses -e so the probe can see app cgo files even when an
// import has no implementation in one mode. The real build or vet reports the
// package loading errors; the probe only diagnoses discarded cgo code.
func listCgoPackages(ctx context.Context, goCmd, dir string, fullEnv, tags, flags []string, overlay string, patterns []string) ([]licensePackage, error) {
	return listLinkedPackages(ctx, goCmd, dir, fullEnv, tags, append([]string{"-e"}, flags...), overlay, patterns,
		"ImportPath,Dir,Standard,Module,CgoFiles,Error", "to check cgo")
}

func inspectAppCgo(ctx context.Context, dir string, env, tags, flags []string, overlay string, patterns ...string) ([]cgoDiagnostic, error) {
	if !checksCgo(env) {
		return nil, nil
	}
	fullEnv := append(os.Environ(), env...)
	linked, err := listCgoPackages(ctx, "go", dir, fullEnv, tags, flags, overlay, patterns)
	if err != nil {
		return nil, err
	}
	return inspectLinkedCgo(ctx, "go", dir, fullEnv, tags, flags, overlay, patterns, linked)
}

func enforceBuildCgo(ctx context.Context, dir, target string, env, tags, flags []string, overlay, pkg string) error {
	return enforceBuildCgoWith(ctx, dir, target, env, tags, flags, overlay, nil, pkg)
}

// enforceBuildCgoWith is enforceBuildCgo reusing the build's packages, listed
// with -e under the same environment, when the build already listed them.
func enforceBuildCgoWith(ctx context.Context, dir, target string, env, tags, flags []string, overlay string, prelisted []licensePackage, pkg string) error {
	if !checksCgo(env) {
		return nil
	}
	stage(ctx, "checking cgo dependencies")
	var ds []cgoDiagnostic
	var err error
	if prelisted != nil {
		ds, err = inspectLinkedCgo(ctx, "go", dir, append(os.Environ(), env...), tags, flags, overlay, []string{pkg}, prelisted)
	} else {
		ds, err = inspectAppCgo(ctx, dir, env, tags, flags, overlay, pkg)
	}
	if err != nil {
		return err
	}
	return reportCgo(cgoTargetName(target, env), ds, func(msg string) { warnIn(ctx, "%s", msg) })
}

func inspectLinkedCgo(ctx context.Context, goCmd, dir string, fullEnv, tags, flags []string, overlay string, patterns []string, linked []licensePackage) ([]cgoDiagnostic, error) {
	fullEnv = slices.Concat(fullEnv, []string{"CGO_ENABLED=1"})
	enabled, err := listCgoPackages(ctx, goCmd, dir, fullEnv, tags, flags, overlay, patterns)
	if err != nil {
		return nil, err
	}
	// Each actual import path maps to whether the enabled graph covered it.
	selected := make(map[string]bool, len(linked))
	for _, pkg := range linked {
		if !pkg.Standard && pkg.Error == nil && pkg.Module != nil {
			selected[listedImportPath(pkg.ImportPath)] = false
		}
	}
	for _, pkg := range enabled {
		path := listedImportPath(pkg.ImportPath)
		if _, ok := selected[path]; ok {
			selected[path] = true
		}
	}
	// Imports selected only by !cgo sources are absent from the enabled
	// graph. Check their files directly, without adding any dependencies or tests.
	var missing []string
	for path, seen := range selected {
		if !seen {
			missing = append(missing, path)
		}
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		other, err := listCgoPackages(ctx, goCmd, dir, fullEnv, tags,
			slices.Concat(flags, []string{"-deps=false", "-test=false", "-find"}), overlay, missing)
		if err != nil {
			return nil, err
		}
		enabled = append(enabled, other...)
	}
	return cgoDiagnostics(selected, enabled), nil
}

// cgoDiagnostics compares the real import graph to the one Go selects with
// cgo enabled. A cgo-only branch of a dependency may disappear entirely; warn
// only when the dependency is also selected without cgo. A known runtime stub
// is an error only in the real graph, including when imported from !cgo code.
func cgoDiagnostics(selected map[string]bool, enabled []licensePackage) []cgoDiagnostic {
	var ds []cgoDiagnostic
	_, stub := selected[mattnSQLite]
	if stub {
		ds = append(ds, cgoDiagnostic{
			reason: mattnSQLite + " is a runtime stub without cgo; use pure-Go github.com/ncruces/go-sqlite3 (for GORM, use github.com/ncruces/go-sqlite3/gormlite instead of gorm.io/driver/sqlite), or opt in to cgo with build.cgo in nsgo.yaml",
			refuse: true,
		})
	}
	seen := map[string]bool{}
	for _, pkg := range enabled {
		if pkg.Standard || len(pkg.CgoFiles) == 0 {
			continue
		}
		path := listedImportPath(pkg.ImportPath)
		if (path == mattnSQLite && stub) || seen[path] {
			continue
		}
		seen[path] = true
		if pkg.Module != nil && pkg.Module.Main {
			for i, file := range pkg.CgoFiles {
				pkg.CgoFiles[i] = filepath.Join(pkg.Dir, file)
			}
			ds = append(ds, cgoDiagnostic{
				reason: fmt.Sprintf("app package %s contains cgo files %s; use purego and nsgo-natives.yaml for native code, or opt in to cgo with build.cgo in nsgo.yaml", path, strings.Join(pkg.CgoFiles, ", ")),
				refuse: true,
			})
		} else if _, ok := selected[path]; ok {
			ds = append(ds, cgoDiagnostic{reason: "dependency " + path + " builds without its cgo files; verify its pure-Go fallback, or opt in to cgo with build.cgo in nsgo.yaml"})
		}
	}
	return ds
}

// go list -test may emit several instances of a package with the same sources.
func listedImportPath(path string) string {
	path, _, _ = strings.Cut(path, " [")
	return path
}

func reportCgo(target string, ds []cgoDiagnostic, warn func(string)) error {
	var errs []error
	for _, d := range ds {
		msg := d.message(target)
		if d.refuse {
			errs = append(errs, errors.New(msg))
		} else {
			warn(msg)
		}
	}
	return errors.Join(errs...)
}

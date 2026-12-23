package main

import (
	"bytes"
	"context"
	"debug/macho"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/fullmatrix"
	projectcfg "github.com/nsgo-dev/nsgo/project"
)

const (
	fixtureApp              = "example.com/cgoapp"
	fixtureOptionalCgo      = "example.com/optional"
	fixtureDialector        = "gorm.io/driver/sqlite"
	fixtureSQLiteNative     = "package sqlite3\n\nimport \"C\"\n"
	fixtureSQLiteStub       = "//go:build !cgo\n\npackage sqlite3\n"
	fixtureOptionalNative   = "package optional\n\nimport \"C\"\n\nconst Value = 1\n"
	fixtureOptionalFallback = "//go:build !cgo\n\npackage optional\n\nconst Value = 2\n"
)

func cgoAppFixture(t *testing.T, source string) *project {
	t.Helper()
	t.Setenv("GOENV", "off")
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOSUMDB", "off")
	t.Setenv("GOFLAGS", goFlagsWith())
	t.Setenv("GOEXPERIMENT", "")
	t.Setenv("GOTOOLCHAIN", "local")
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":    "module " + fixtureApp + "\n\ngo 1.27.5\n",
		"main.go":   source,
		"nsgo.yaml": "name: CgoApp\nversion: 1.0.0\n",
	})
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCgoBuildRejectsAppPackages(t *testing.T) {
	for _, target := range []string{"macos_arm64", "android_arm64"} {
		for _, pkg := range []string{"root", "nested"} {
			t.Run(target+"/"+pkg, func(t *testing.T) {
				p := cgoAppFixture(t, "package main\nimport \"C\"\nfunc main() {}\n")
				path, file := fixtureApp, "main.go"
				if pkg == "nested" {
					path, file = fixtureApp+"/backend/db", "native.go"
					writeFiles(t, p.Dir, map[string]string{
						"cmd/app/main.go":      "package main\nfunc main() {}\n",
						"cmd/app/db.go":        "//go:build !cgo\n\npackage main\nimport _ \"" + fixtureApp + "/backend\"\n",
						"backend/db.go":        "package backend\nimport _ \"" + path + "\"\n",
						"backend/db/native.go": "package db\nimport \"C\"\n",
						"backend/db/pure.go":   "//go:build !cgo\n\npackage db\n",
					})
					p.Dir = filepath.Join(p.Dir, "cmd", "app")
				}
				env, err := vetEnv(t.Context(), target)
				if err != nil {
					t.Fatal(err)
				}
				p.packageLicenses = true
				_, done, err := goBuildCommand(t.Context(), p, filepath.Join(t.TempDir(), "app"), env, buildExtra{target: target})
				if done != nil {
					done()
				}
				if err == nil || !strings.Contains(err.Error(), target+" disables cgo") || !strings.Contains(err.Error(), "app package "+path+" contains cgo files") || !strings.Contains(err.Error(), file) || !strings.Contains(err.Error(), "build.cgo in nsgo.yaml") {
					t.Fatalf("build must refuse %s in %s before compiling and mention build.cgo: %v", file, path, err)
				}
			})
		}
	}
}

func TestCgoBuildRejectsPackagedHelper(t *testing.T) {
	const appYAML = `name: CgoApp
version: 1.0.0
file_types:
  - name: Test document
    extensions: [cgotest]
quicklook:
  main: ./cmd/helper
`
	p := cgoAppFixture(t, "package main\nfunc main() {}\n")
	writeFiles(t, p.Dir, map[string]string{
		"nsgo.yaml":          appYAML,
		"cmd/helper/main.go": "package main\nimport \"C\"\nfunc main() {}\n",
	})
	loaded, err := load(p.Dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		run  func(string) error
	}{
		{"command", func(out string) error {
			return loaded.buildCommand(t.Context(), command{Name: "helper", Package: "./cmd/helper"}, "linux_x64", out)
		}},
		{"quicklook", func(out string) error {
			return loaded.buildQuickLook(t.Context(), loaded.quickLookExtensions()[0], "arm64", "13.0", out)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.run(filepath.Join(t.TempDir(), "helper"))
			if err == nil || !strings.Contains(err.Error(), "app package "+fixtureApp+"/cmd/helper contains cgo files") {
				t.Fatalf("packaged helper must use the app's cgo policy: %v", err)
			}
		})
	}
}

func TestCgoBuildSQLiteTargetMatrix(t *testing.T) {
	p := cgoAppFixture(t, "package main\nfunc main() {}\n")
	t.Setenv("GOFLAGS", goFlagsWith("-tags=database"))
	extraDir := t.TempDir()
	writeFiles(t, extraDir, map[string]string{
		"db.go": "//go:build database && driver\n\npackage main\n\nimport _ \"" + fixtureDialector + "\"\n",
	})
	// The app's import exists only in the overlay, and its two modules are
	// resolvable only through the same -modfile as the actual build.
	writeFiles(t, p.Dir, map[string]string{
		"planned.mod":         "module " + fixtureApp + "\n\ngo 1.27.5\n\nrequire (\n" + fixtureDialector + " v1.0.0\n" + mattnSQLite + " v1.0.0 // indirect\n)\nreplace " + fixtureDialector + " => ./dialector\nreplace " + mattnSQLite + " => ./sqlite\n",
		"dialector/go.mod":    "module " + fixtureDialector + "\n\ngo 1.27.5\n\nrequire " + mattnSQLite + " v1.0.0\n",
		"dialector/driver.go": "package sqlite\n\nimport _ \"" + mattnSQLite + "\"\n",
		"sqlite/go.mod":       "module " + mattnSQLite + "\n\ngo 1.27.5\n",
		"sqlite/cgo.go":       fixtureSQLiteNative,
		"sqlite/stub.go":      fixtureSQLiteStub,
	})

	for _, tc := range []struct {
		target string
		refuse bool
	}{
		{"macos_arm64", true}, {"macos_x64", true},
		{"windows_arm64", true}, {"windows_x64", true},
		{"linux_arm64", true}, {"linux_x64", true},
		{"android_arm64", true}, {"android_x64", false},
		{"ios", false}, {"ios_simulator", false}, {"tvos", false}, {"tvos_simulator", false},
		{"web", false},
	} {
		t.Run(tc.target, func(t *testing.T) {
			// Use the same target environments as add without finding an SDK
			// or compiler. Building must reach the policy before invoking one.
			slices, err := addTargetSlices(tc.target)
			if err != nil {
				t.Fatal(err)
			}
			extra := buildExtra{
				target: tc.target,
				tags:   []string{"driver"},
				flags:  []string{"-modfile=planned.mod"},
				files:  map[string]string{"generated.go": filepath.Join(extraDir, "db.go")},
			}
			_, done, err := goBuildCommand(t.Context(), p, filepath.Join(t.TempDir(), "app"), slices[0].env, extra)
			if done != nil {
				done()
			}
			if !tc.refuse {
				if err != nil {
					t.Fatalf("build command preparation rejected %s: %v", tc.target, err)
				}
				return
			}
			assertSQLiteRefusal(t, tc.target, err)
		})
	}
}

func assertSQLiteRefusal(t *testing.T, target string, err error) {
	t.Helper()
	for _, want := range []string{target + " disables cgo", mattnSQLite + " is a runtime stub", "github.com/ncruces/go-sqlite3/gormlite", "build.cgo in nsgo.yaml"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("expected a SQLite stub refusal naming %q, got %v", want, err)
		}
	}
}

func TestCgoBuildAndCheckKeepPureGoFallback(t *testing.T) {
	fullmatrix.Needs(t, "linux/amd64")
	p := cgoAppFixture(t, "package main\nimport \""+fixtureOptionalCgo+"\"\nfunc main() { var _ [optional.Value-2]byte }\n")
	writeFiles(t, p.Dir, map[string]string{
		"go.mod":         "module " + fixtureApp + "\n\ngo 1.27.5\n\nrequire (\n" + fixtureOptionalCgo + " v1.0.0\n" + mattnSQLite + " v1.0.0 // indirect\n)\nreplace " + fixtureOptionalCgo + " => ./dep\nreplace " + mattnSQLite + " => ./sqlite\n",
		"dep/go.mod":     "module " + fixtureOptionalCgo + "\n\ngo 1.27.5\n\nrequire " + mattnSQLite + " v1.0.0\n",
		"dep/cgo.go":     fixtureOptionalNative,
		"dep/sqlite.go":  "//go:build cgo\n\npackage optional\n\nimport _ \"" + mattnSQLite + "\"\n",
		"dep/purego.go":  fixtureOptionalFallback,
		"sqlite/go.mod":  "module " + mattnSQLite + "\n\ngo 1.27.5\n",
		"sqlite/cgo.go":  fixtureSQLiteNative,
		"sqlite/stub.go": fixtureSQLiteStub,
	})
	const target = "linux_x64"
	env, err := vetEnv(t.Context(), target)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		run  func() error
	}{
		{"build", func() error {
			return goBuildWith(t.Context(), p, filepath.Join(t.TempDir(), "app"), env, buildExtra{target: target})
		}},
		{"check", func() error { return check(t.Context(), p, target, 0) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var err error
			out := captureStderr(t, func() { err = tc.run() })
			if err != nil || !strings.Contains(out, "warn "+target+" disables cgo (CGO_ENABLED=0): dependency "+fixtureOptionalCgo) || !strings.Contains(out, "build.cgo in nsgo.yaml") || strings.Contains(out, "runtime/cgo") || strings.Contains(out, mattnSQLite) {
				t.Fatalf("%s must succeed with a warning about the dependency mentioning build.cgo: %v\n%s", tc.name, err, out)
			}
		})
	}
}

func TestCgoCheckRejectsSQLiteInNoCgoBranch(t *testing.T) {
	p := cgoAppFixture(t, "package main\nfunc main() {}\n")
	writeFiles(t, p.Dir, map[string]string{
		"go.mod":         "module " + fixtureApp + "\n\ngo 1.27.5\n\nrequire " + mattnSQLite + " v1.0.0\nreplace " + mattnSQLite + " => ./sqlite\n",
		"sqlite/go.mod":  "module " + mattnSQLite + "\n\ngo 1.27.5\n",
		"sqlite/cgo.go":  fixtureSQLiteNative,
		"sqlite/stub.go": fixtureSQLiteStub,
		"nsgo.yaml":      "name: CgoApp\nversion: 1.0.0\nbuild:\n  release_tags: [storedb]\n",
		"driver.go":      "//go:build !cgo && storedb\n\npackage main\n\nimport _ \"" + mattnSQLite + "\"\n",
	})
	loaded, err := load(p.Dir)
	if err != nil {
		t.Fatal(err)
	}
	assertSQLiteRefusal(t, "android_arm64", check(t.Context(), loaded, "android_arm64", 0))
	if host := hostTargetName(); host != "" {
		assertSQLiteRefusal(t, host, check(t.Context(), loaded, "", 0))
	}
}

func TestCgoAddPlanWarnsOrRefuses(t *testing.T) {
	proxy := t.TempDir()
	mit := licenseFixtureText(t, "MIT")
	addProxyModule(t, proxy, mattnSQLite, "v1.0.0", "module "+mattnSQLite+"\n\ngo 1.27.5\n", map[string]string{
		"native.go": fixtureSQLiteNative, "stub.go": fixtureSQLiteStub, "LICENSE": mit,
	})
	addProxyModule(t, proxy, fixtureDialector, "v1.0.0", "module "+fixtureDialector+"\n\ngo 1.27.5\n\nrequire "+mattnSQLite+" v1.0.0\n", map[string]string{
		"driver.go": "package sqlite\n\nimport _ \"" + mattnSQLite + "\"\n", "LICENSE": mit,
	})
	addProxyModule(t, proxy, fixtureOptionalCgo, "v1.0.0", "module "+fixtureOptionalCgo+"\n\ngo 1.27.5\n", map[string]string{
		"native.go": fixtureOptionalNative, "fallback.go": fixtureOptionalFallback, "LICENSE": mit,
	})
	p := cgoAppFixture(t, "package main\nfunc main() {}\n")
	offlineAdd(t, proxy)
	writeFiles(t, p.Dir, map[string]string{
		"nsgo.yaml": "name: CgoApp\nversion: 1.0.0\nbuild:\n  targets: [macos_arm64, windows_x64, linux_x64, android_arm64, android_x64, ios, tvos, web]\n",
	})
	oldMod, oldSum := moduleFiles(t, p.Dir)
	for _, opts := range []addOptions{{dryRun: true}, {yes: true}} {
		plan, err := runAdd(t, p.Dir, opts, nil, fixtureDialector)
		for _, target := range []string{"macos_arm64", "windows_x64", "linux_x64", "android_arm64"} {
			assertSQLiteRefusal(t, target, err)
			if !strings.Contains(plan, target+" disables cgo (CGO_ENABLED=0): "+mattnSQLite) {
				t.Errorf("missing %s SQLite refusal from plan:\n%s", target, plan)
			}
		}
		for _, target := range []string{"android_x64", "ios", "tvos", "web"} {
			if strings.Contains(plan, target+" disables cgo") {
				t.Errorf("plan diagnosed untouched target %s:\n%s", target, plan)
			}
		}
		if gotMod, gotSum := moduleFiles(t, p.Dir); !bytes.Equal(gotMod, oldMod) || !bytes.Equal(gotSum, oldSum) {
			t.Fatal("refused plan changed go.mod or go.sum")
		}
	}
	plan, err := runAdd(t, p.Dir, addOptions{yes: true}, nil, fixtureOptionalCgo)
	if err != nil || !strings.Contains(plan, "warn android_arm64 disables cgo (CGO_ENABLED=0): dependency "+fixtureOptionalCgo) {
		t.Fatalf("optional cgo should warn without refusing -y: %v\n%s", err, plan)
	}
	if mod, _ := moduleFiles(t, p.Dir); !bytes.Contains(mod, []byte(fixtureOptionalCgo+" v1.0.0")) {
		t.Fatalf("confirmed plan did not add the optional dependency:\n%s", mod)
	}
}

func TestCgoAddPlanSkipsOptedInTargets(t *testing.T) {
	proxy := t.TempDir()
	mit := licenseFixtureText(t, "MIT")
	addProxyModule(t, proxy, mattnSQLite, "v1.0.0", "module "+mattnSQLite+"\n\ngo 1.27.5\n", map[string]string{
		"native.go": fixtureSQLiteNative, "stub.go": fixtureSQLiteStub, "LICENSE": mit,
	})
	addProxyModule(t, proxy, fixtureDialector, "v1.0.0", "module "+fixtureDialector+"\n\ngo 1.27.5\n\nrequire "+mattnSQLite+" v1.0.0\n", map[string]string{
		"driver.go": "package sqlite\n\nimport _ \"" + mattnSQLite + "\"\n", "LICENSE": mit,
	})
	p := cgoAppFixture(t, "package main\nfunc main() {}\n")
	offlineAdd(t, proxy)
	writeFiles(t, p.Dir, map[string]string{
		"nsgo.yaml": "name: CgoApp\nversion: 1.0.0\nbuild:\n  targets: [macos_arm64, windows_x64, linux_x64, android_arm64, web]\n  cgo: [macos_arm64, android_arm64]\n",
	})
	plan, err := runAdd(t, p.Dir, addOptions{dryRun: true}, nil, fixtureDialector)
	for _, target := range []string{"windows_x64", "linux_x64"} {
		assertSQLiteRefusal(t, target, err)
		if !strings.Contains(plan, target+" disables cgo (CGO_ENABLED=0): "+mattnSQLite) {
			t.Errorf("missing %s SQLite refusal from plan:\n%s", target, plan)
		}
	}
	for _, target := range []string{"macos_arm64", "android_arm64", "web"} {
		if strings.Contains(plan, target+" disables cgo") {
			t.Errorf("plan should not refuse cgo-enabled or web target %s:\n%s", target, plan)
		}
	}
}

func TestCgoTargetEnvResolution(t *testing.T) {
	t.Setenv("CC", "")
	t.Setenv("CXX", "")

	// Fake Android NDK with both arm64 and amd64 clang/clang++.
	ndk := t.TempDir()
	binDir := filepath.Join(ndk, "toolchains", "llvm", "prebuilt", "darwin-x86_64", "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".cmd"
	}
	api := strconv.Itoa(androidAPI)
	for _, name := range []string{
		"aarch64-linux-android" + api + "-clang" + ext,
		"aarch64-linux-android" + api + "-clang++" + ext,
		"x86_64-linux-android" + api + "-clang" + ext,
		"x86_64-linux-android" + api + "-clang++" + ext,
	} {
		if err := os.WriteFile(filepath.Join(binDir, name), []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("ANDROID_NDK_HOME", ndk)
	t.Setenv("ANDROID_NDK_ROOT", "")

	ctx := withProcessRunner(t, func(_ context.Context, c processCommand) ([]byte, error) {
		if c.name != "xcrun" {
			t.Fatalf("unexpected tool %s %v", c.name, c.args)
		}
		if slices.Contains(c.args, "--show-sdk-path") {
			return []byte("/SDKs/MacOSX 27.sdk"), nil
		}
		if slices.Contains(c.args, "clang++") {
			return []byte("/Toolchains/clang++"), nil
		}
		return []byte("/Toolchains/clang"), nil
	})

	p := &project{
		Name: "CgoEnv",
		Apple: projectcfg.AppleConfig{
			Info: map[string]any{"LSMinimumSystemVersion": "14.5"},
		},
		Build: projectcfg.BuildConfig{
			Cgo: projectcfg.BuildCgoConfig{
				Targets: []string{"macos_universal", "windows_x64", "linux_arm64", "android_arm64", "tui_macos_x64", "tui_linux_x64"},
			},
		},
	}

	// macOS arm64 & x64 (enabled via macos_universal) get Xcode flags + quoted SDK path + minimum version.
	for _, tc := range []struct {
		target string
		goarch string
		carch  string
	}{
		{"macos_arm64", "arm64", "arm64"},
		{"macos_x64", "amd64", "x86_64"},
		{"tui_macos_x64", "amd64", "x86_64"},
	} {
		env, err := vetEnvFor(ctx, p, tc.target)
		if err != nil {
			t.Fatalf("vetEnvFor(%s): %v", tc.target, err)
		}
		if !slices.Contains(env, "GOOS=darwin") || !slices.Contains(env, "GOARCH="+tc.goarch) || !slices.Contains(env, "CGO_ENABLED=1") {
			t.Fatalf("%s env missing base vars: %v", tc.target, env)
		}
		wantFlags := `-isysroot "/SDKs/MacOSX 27.sdk" -arch ` + tc.carch + ` -mmacosx-version-min=14.5`
		if !slices.Contains(env, "CC=/Toolchains/clang "+wantFlags) {
			t.Errorf("%s CC mismatch: %v", tc.target, env)
		}
		if !slices.Contains(env, "CXX=/Toolchains/clang++ "+wantFlags) {
			t.Errorf("%s CXX mismatch: %v", tc.target, env)
		}
	}

	// Windows and Linux respect per-arch opt-in without overwriting CC/CXX/CGO_*.
	for _, tc := range []struct {
		target string
		want   []string
	}{
		{"windows_x64", []string{"GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=1"}},
		{"windows_arm64", []string{"GOOS=windows", "GOARCH=arm64", "CGO_ENABLED=0"}},
		{"linux_arm64", []string{"GOOS=linux", "GOARCH=arm64", "CGO_ENABLED=1"}},
		{"linux_x64", []string{"GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=0"}},
		{"tui_linux_x64", []string{"GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=1"}},
		{"tui_windows_x64", []string{"GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0"}},
	} {
		env, err := vetEnvFor(ctx, p, tc.target)
		if err != nil {
			t.Fatalf("vetEnvFor(%s): %v", tc.target, err)
		}
		if !slices.Equal(env, tc.want) {
			t.Errorf("vetEnvFor(%s) = %v, want %v", tc.target, env, tc.want)
		}
	}

	// Android arm64 uses NDK clang + clang++ when enabled.
	env, err := vetEnvFor(ctx, p, "android_arm64")
	if err != nil {
		t.Fatalf("vetEnvFor(android_arm64): %v", err)
	}
	wantCC := filepath.Join(binDir, "aarch64-linux-android"+api+"-clang"+ext)
	wantCXX := filepath.Join(binDir, "aarch64-linux-android"+api+"-clang++"+ext)
	if !slices.Contains(env, "CGO_ENABLED=1") || !slices.Contains(env, "CC="+wantCC) || !slices.Contains(env, "CXX="+wantCXX) {
		t.Errorf("vetEnvFor(android_arm64) = %v, want CGO_ENABLED=1, CC=%s, CXX=%s", env, wantCC, wantCXX)
	}

	// addTargetSlicesFor reflects build.cgo without invoking xcrun or NDK.
	for _, tc := range []struct {
		target  string
		wantCgo []string
	}{
		{"macos_universal", []string{"CGO_ENABLED=1", "CGO_ENABLED=1"}},
		{"android_universal", []string{"CGO_ENABLED=1", "CGO_ENABLED=1"}},
		{"windows_x64", []string{"CGO_ENABLED=1"}},
		{"windows_arm64", []string{"CGO_ENABLED=0"}},
		{"linux_arm64", []string{"CGO_ENABLED=1"}},
		{"tui_macos_x64", []string{"CGO_ENABLED=1"}},
		{"web", []string{"CGO_ENABLED=0"}},
	} {
		slicesForTarget, err := addTargetSlicesFor(p.Build.Cgo, tc.target)
		if err != nil {
			t.Fatalf("addTargetSlicesFor(%s): %v", tc.target, err)
		}
		if len(slicesForTarget) != len(tc.wantCgo) {
			t.Fatalf("addTargetSlicesFor(%s): got %d slices, want %d", tc.target, len(slicesForTarget), len(tc.wantCgo))
		}
		for i, want := range tc.wantCgo {
			if !slices.Contains(slicesForTarget[i].env, want) {
				t.Errorf("addTargetSlicesFor(%s)[%d] = %v, want %s", tc.target, i, slicesForTarget[i].env, want)
			}
		}
	}

	// User-supplied CC and CXX are preserved on macOS.
	t.Setenv("CC", "/custom/cc")
	t.Setenv("CXX", "/custom/cxx")
	env, err = macOSEnv(ctx, p, "arm64", "14.5")
	if err != nil {
		t.Fatalf("macOSEnv with custom CC/CXX: %v", err)
	}
	if !slices.Equal(env, []string{"GOOS=darwin", "GOARCH=arm64", "CGO_ENABLED=1"}) {
		t.Errorf("macOSEnv with custom CC/CXX = %v, want only GOOS/GOARCH/CGO_ENABLED", env)
	}

	// Missing NDK returns a clear android_arm64 error when cgo is enabled.
	t.Setenv("ANDROID_NDK_HOME", "")
	t.Setenv("ANDROID_HOME", t.TempDir())
	t.Setenv("ANDROID_SDK_ROOT", "")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	if _, err := androidEnv(p, "arm64"); err == nil || !strings.Contains(err.Error(), "android_arm64 with build.cgo needs an Android NDK") || !strings.Contains(err.Error(), "ANDROID_NDK_HOME") {
		t.Fatalf("androidEnv without NDK = %v, want clear android_arm64 NDK error", err)
	}
}

func TestCgoGoListForHonorsBuildCgo(t *testing.T) {
	p := &project{
		Dir: t.TempDir(),
		Build: projectcfg.BuildConfig{
			Cgo: projectcfg.BuildCgoConfig{Targets: []string{"android_arm64", "macos_" + goArchName(runtime.GOARCH)}},
		},
	}
	for _, tc := range []struct {
		target   string
		wantGOOS string
		wantCgo  string
	}{
		{"android", "GOOS=android", "CGO_ENABLED=1"},
		{"macos", "GOOS=darwin", "CGO_ENABLED=1"},
		{"linux", "GOOS=linux", "CGO_ENABLED=0"},
	} {
		t.Run(tc.target, func(t *testing.T) {
			var sawList bool
			ctx := withProcessRunner(t, func(_ context.Context, cmd processCommand) ([]byte, error) {
				if !slices.Contains(cmd.env, tc.wantGOOS) || !slices.Contains(cmd.env, tc.wantCgo) {
					t.Fatalf("goListFor(%s) env = %v, want %s and %s", tc.target, cmd.env, tc.wantGOOS, tc.wantCgo)
				}
				if len(cmd.args) > 0 && cmd.args[0] == "env" {
					return []byte("\n"), nil
				}
				sawList = true
				return []byte("ok\n"), nil
			})
			if _, err := goListFor(ctx, p, tc.target, "-f", "{{.ImportPath}}"); err != nil {
				t.Fatalf("goListFor(%s): %v", tc.target, err)
			}
			if !sawList {
				t.Fatalf("goListFor(%s) did not run go list", tc.target)
			}
		})
	}
}

func assertMachOMinos(t *testing.T, f *macho.File, want string) {
	t.Helper()
	version, ok := appleVersion(want)
	if !ok {
		t.Fatalf("invalid apple version %q", want)
	}
	expected := version[0]<<16 | version[1]<<8 | version[2]
	for _, load := range f.Loads {
		data := load.Raw()
		if len(data) >= 24 && binary.LittleEndian.Uint32(data) == 0x32 {
			if got := binary.LittleEndian.Uint32(data[12:16]); got != expected {
				t.Fatalf("Mach-O minos = %#x, want %#x (%s)", got, expected, want)
			}
			return
		}
	}
	t.Fatal("binary has no LC_BUILD_VERSION")
}

func TestMacOSCgoBuildCheckAndTest(t *testing.T) {
	fullmatrix.Needs(t, "darwin/amd64", "darwin/arm64")
	if runtime.GOOS != "darwin" {
		t.Skip("real macOS cgo compilation needs macOS with Xcode")
	}
	const cgoMain = `package main

/*
#ifndef CGO_USER_OFFSET
#define CGO_USER_OFFSET 0
#endif
int cgo_add(int a, int b) { return a + b + CGO_USER_OFFSET; }
*/
import "C"
import "fmt"

func cgoSum(a, b int) int { return int(C.cgo_add(C.int(a), C.int(b))) }

func main() {
	fmt.Println(cgoSum(20, 17))
}
`
	const cgoTestSrc = `package main

import "testing"

func TestCgoSum(t *testing.T) {
	if got := cgoSum(10, 32); got != 47 {
		t.Fatalf("cgoSum = %d, want 47", got)
	}
}
`
	const helperMain = `package main

/*
int helper_val(void) { return 99; }
*/
import "C"
import "fmt"

func main() { fmt.Println(int(C.helper_val())) }
`
	t.Setenv("CGO_CFLAGS", "-DCGO_USER_OFFSET=5")

	p := cgoAppFixture(t, cgoMain)
	writeFiles(t, p.Dir, map[string]string{
		"nsgo.yaml": `name: CgoMac
id: dev.nsgo.cgomac
version: 1.0.0
apple:
  info:
    LSMinimumSystemVersion: "14.2.1"
build:
  cgo: [macos]
  installers: false
commands:
  - name: helper
    package: ./cmd/helper
file_types:
  - name: Test document
    extensions: [cgotest]
quicklook:
  main: ./cmd/helper
`,
		"main_test.go":       cgoTestSrc,
		"cmd/helper/main.go": helperMain,
	})
	loaded, err := load(p.Dir)
	if err != nil {
		t.Fatal(err)
	}

	// 1. nsgo check (host, macos_arm64, macos_x64, macos_universal) succeeds.
	for _, target := range []string{"", "macos_arm64", "macos_x64", "macos_universal"} {
		if err := check(t.Context(), loaded, target, 1); err != nil {
			t.Fatalf("check(%q) failed on cgo-enabled macOS app: %v", target, err)
		}
	}

	// 2. Single-arch builds (both arm64 and cross-arch amd64) succeed with expected arch, minos, and C behavior.
	for _, tc := range []struct {
		arch string
		cpu  macho.Cpu
	}{
		{"arm64", macho.CpuArm64},
		{"amd64", macho.CpuAmd64},
	} {
		t.Run("build_"+tc.arch, func(t *testing.T) {
			app, err := buildMacApp(t.Context(), loaded, t.TempDir(), tc.arch)
			if err != nil {
				t.Fatalf("buildMacApp(%s): %v", tc.arch, err)
			}
			bin := filepath.Join(app, "Contents", "MacOS", loaded.Name)
			f, err := macho.Open(bin)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if f.Cpu != tc.cpu {
				t.Fatalf("Mach-O cpu = %v, want %v", f.Cpu, tc.cpu)
			}
			assertMachOMinos(t, f, "14.2.1")

			// Verify companion command and QuickLook extension also compiled with cgo and minos.
			for _, extra := range []string{
				filepath.Join(app, "Contents", "MacOS", "helper"),
				filepath.Join(app, "Contents", "PlugIns", "QuickLookPreview.appex", "Contents", "MacOS", "QuickLookPreview"),
			} {
				ef, err := macho.Open(extra)
				if err != nil {
					t.Fatalf("open %s: %v", extra, err)
				}
				if ef.Cpu != tc.cpu {
					t.Errorf("%s cpu = %v, want %v", extra, ef.Cpu, tc.cpu)
				}
				assertMachOMinos(t, ef, "14.2.1")
				ef.Close()
			}

			if tc.arch == runtime.GOARCH {
				out, err := exec.Command(bin).CombinedOutput()
				if err != nil || strings.TrimSpace(string(out)) != "42" {
					t.Fatalf("running %s = %q (%v), want 42", bin, out, err)
				}
				helperOut, err := exec.Command(filepath.Join(app, "Contents", "MacOS", "helper")).CombinedOutput()
				if err != nil || strings.TrimSpace(string(helperOut)) != "99" {
					t.Fatalf("running helper = %q (%v), want 99", helperOut, err)
				}
			}
		})
	}

	// 3. Universal build (via build.cgo: [macos_universal]) joins both arm64 and amd64 slices with expected minos.
	t.Run("macos_universal", func(t *testing.T) {
		uniDir := t.TempDir()
		writeFiles(t, uniDir, map[string]string{
			"go.mod":  "module example.com/cgouni\n\ngo 1.27.5\n",
			"main.go": cgoMain,
			"nsgo.yaml": `name: CgoUni
id: dev.nsgo.cgouni
version: 1.0.0
apple:
  info:
    LSMinimumSystemVersion: "14.2.1"
build:
  cgo: [macos_universal]
  installers: false
`,
		})
		uni, err := load(uniDir)
		if err != nil {
			t.Fatal(err)
		}
		uni.Sign.Identity = "-"
		outDir := t.TempDir()
		if err := buildMacUniversal(t.Context(), uni, outDir); err != nil {
			t.Fatalf("buildMacUniversal: %v", err)
		}
		bin := filepath.Join(outDir, uni.Name+".app", "Contents", "MacOS", uni.Name)
		fat, err := macho.OpenFat(bin)
		if err != nil {
			t.Fatalf("OpenFat(%s): %v", bin, err)
		}
		defer fat.Close()
		var cpus []macho.Cpu
		for _, a := range fat.Arches {
			cpus = append(cpus, a.Cpu)
			assertMachOMinos(t, a.File, "14.2.1")
		}
		if !slices.Contains(cpus, macho.CpuArm64) || !slices.Contains(cpus, macho.CpuAmd64) {
			t.Fatalf("universal binary cpus = %v, want arm64 and amd64", cpus)
		}
		out, err := exec.Command(bin).CombinedOutput()
		if err != nil || strings.TrimSpace(string(out)) != "42" {
			t.Fatalf("running universal binary = %q (%v), want 42", out, err)
		}
	})

	// 4. macOS in-place dev binary update compiles cgo cleanly.
	t.Run("macdev_inplace_update", func(t *testing.T) {
		app, err := buildMacApp(t.Context(), loaded, t.TempDir(), runtime.GOARCH)
		if err != nil {
			t.Fatalf("buildMacApp: %v", err)
		}
		if err := updateMacAppBinary(t.Context(), loaded, app, runtime.GOARCH); err != nil {
			t.Fatalf("updateMacAppBinary: %v", err)
		}
		bin := filepath.Join(app, "Contents", "MacOS", loaded.Name)
		out, err := exec.Command(bin).CombinedOutput()
		if err != nil || strings.TrimSpace(string(out)) != "42" {
			t.Fatalf("running updated dev binary = %q (%v), want 42", out, err)
		}
	})

	// 5. macOS target test runner builds and executes cgo tests.
	t.Run("target_test_runner", func(t *testing.T) {
		testProj := *loaded
		testProj.testBinary = true
		runner, err := buildTargetRunner(t.Context(), &testProj, t.TempDir(), testOptions{target: "macos"})
		if err != nil {
			t.Fatalf("buildTargetRunner(macos): %v", err)
		}
		defer runner.close()
		var out bytes.Buffer
		code, err := runner.run(t.Context(), []string{"-test.v", "-test.run=^TestCgoSum$"}, nil, &out)
		if err != nil || code != 0 || !strings.Contains(out.String(), "PASS: TestCgoSum") {
			t.Fatalf("target test exited %d (%v):\n%s", code, err, out.String())
		}
	})

	// 6. Partial macOS opt-in (macos_arm64 only) still rejects macos_x64 and macos_universal checks.
	t.Run("partial_macos_check", func(t *testing.T) {
		partial := *loaded
		partial.Build.Cgo = projectcfg.BuildCgoConfig{Targets: []string{"macos_arm64"}}
		if err := check(t.Context(), &partial, "macos_arm64", 1); err != nil {
			t.Fatalf("check(macos_arm64) failed: %v", err)
		}
		if err := check(t.Context(), &partial, "macos_x64", 1); err == nil || !strings.Contains(err.Error(), "macos_x64 disables cgo") {
			t.Fatalf("check(macos_x64) = %v, want cgo refusal", err)
		}
		if err := check(t.Context(), &partial, "macos_universal", 1); err == nil || !strings.Contains(err.Error(), "macos_x64 disables cgo") {
			t.Fatalf("check(macos_universal) = %v, want macos_x64 cgo refusal", err)
		}
	})
}

func TestHostLinuxOrWindowsCgoBuild(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		t.Skip("runs on Linux or Windows hosts")
	}
	if _, err := exec.LookPath("gcc"); err != nil {
		if _, cerr := exec.LookPath("clang"); cerr != nil {
			t.Skip("no C compiler on PATH")
		}
	}
	const cgoMain = `package main

/*
int cgo_val(void) { return 42; }
*/
import "C"
import "fmt"

func main() { fmt.Println(int(C.cgo_val())) }
`
	p := cgoAppFixture(t, cgoMain)
	target := runtime.GOOS + "_" + goArchName(runtime.GOARCH)
	writeFiles(t, p.Dir, map[string]string{
		"nsgo.yaml": "name: CgoHost\nid: dev.nsgo.cgohost\nversion: 1.0.0\nbuild:\n  cgo: [" + target + "]\n  installers: false\n",
	})
	loaded, err := load(p.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := check(t.Context(), loaded, target, 1); err != nil {
		t.Fatalf("check(%s): %v", target, err)
	}
	outDir := t.TempDir()
	var bin string
	if runtime.GOOS == "linux" {
		if err := buildLinux(t.Context(), loaded, outDir, runtime.GOARCH); err != nil {
			t.Fatalf("buildLinux: %v", err)
		}
		bin = filepath.Join(outDir, loaded.Name)
	} else {
		if err := buildWindows(t.Context(), loaded, outDir, runtime.GOARCH); err != nil {
			t.Fatalf("buildWindows: %v", err)
		}
		bin = filepath.Join(outDir, loaded.Name+".exe")
	}
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "42" {
		t.Fatalf("running %s = %q (%v), want 42", bin, out, err)
	}
}

func TestListedPackagesScanCgoFiles(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"main.go": "package main\nimport \"C\"\nimport \"github.com/nsgo-dev/nsgo/core\"\nvar _ = core.ThirdPartyNotices\nvar _ = core.WebView{}\n",
	})
	pkgs := []licensePackage{{
		ImportPath: "example.com/cgoapp",
		Dir:        dir,
		Imports:    []string{corePath},
		CgoFiles:   []string{"main.go"},
	}}
	if !listedPackagesUseThirdPartyNotices(pkgs, nil) {
		t.Fatal("listedPackagesUseThirdPartyNotices missed reference in CgoFiles")
	}
	feats := listedPackagesCoreFeatures(pkgs, nil)
	if !feats.webView {
		t.Fatal("listedPackagesCoreFeatures missed core.WebView reference in CgoFiles")
	}
}

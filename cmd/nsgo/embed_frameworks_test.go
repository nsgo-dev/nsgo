package main

import (
	"bytes"
	"context"
	"debug/macho"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// frameworkMachOArch writes a thin Mach-O dynamic library for cpu (CpuArm64 or CpuAmd64).
func frameworkMachOArch(cpu macho.Cpu, platform uint32, minos, install string, rpaths []string, loads ...string) []byte {
	data := frameworkMachORpaths(platform, minos, install, rpaths, loads...)
	binary.LittleEndian.PutUint32(data[4:], uint32(cpu))
	if cpu == macho.CpuAmd64 {
		binary.LittleEndian.PutUint32(data[8:], 3)
	}
	return data
}

func makeEmbedNativeLib(t *testing.T, depDir, name, relPath string, data []byte) nativeLibrary {
	t.Helper()
	full := filepath.Join(depDir, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return nativeLibrary{
		Name:       name,
		Path:       relPath,
		SHA256:     nativeDigest(data),
		Licenses:   []string{"LICENSE"},
		packageDir: depDir,
		owner:      "example.com/native",
		version:    2,
	}
}

type recordedXCFrameworkCall struct {
	output     string
	frameworks []string
}

func TestEmbedCompanionXCFrameworkMultiSliceIOS(t *testing.T) {
	dep := t.TempDir()
	deviceData := frameworkMachO(2, "15.0", "@rpath/Fixture.framework/Fixture")
	simArm := frameworkMachO(7, "15.0", "@rpath/Fixture.framework/Fixture")
	simX64 := frameworkMachOArch(macho.CpuAmd64, 7, "15.0", "@rpath/Fixture.framework/Fixture", nil)
	simUniversal := fatMachO(simArm, simX64)

	p := &project{
		Name: "HostApp",
		ID:   "dev.example.hostapp",
		nativeLibraries: map[string][]nativeLibrary{
			"ios":           {makeEmbedNativeLib(t, dep, "Fixture.framework", "lib/ios/Fixture", deviceData)},
			"ios_simulator": {makeEmbedNativeLib(t, dep, "Fixture.framework", "lib/sim/Fixture", simUniversal)},
		},
	}
	p.Apple.Info = map[string]any{"MinimumOSVersion": "17.2"}

	out := t.TempDir()
	tmp := t.TempDir()
	var signed []string
	var lipoCalls []string
	var xcCalls []recordedXCFrameworkCall
	ctx := withProcessRunner(t, func(_ context.Context, cmd processCommand) ([]byte, error) {
		switch cmd.name {
		case "codesign":
			signed = append(signed, strings.Join(cmd.args, " "))
			return nil, nil
		case "lipo":
			lipoCalls = append(lipoCalls, strings.Join(cmd.args, " "))
			return nil, nil
		case "xcodebuild":
			var call recordedXCFrameworkCall
			for i := 0; i < len(cmd.args); i++ {
				switch cmd.args[i] {
				case "-framework":
					i++
					call.frameworks = append(call.frameworks, cmd.args[i])
				case "-output":
					i++
					call.output = cmd.args[i]
				}
			}
			xcCalls = append(xcCalls, call)
			if err := os.MkdirAll(call.output, 0o755); err != nil {
				return nil, err
			}
			return nil, nil
		default:
			t.Fatalf("unexpected command: %s %q", cmd.name, cmd.args)
			return nil, nil
		}
	})

	// Default iOS slices include device, simulator (arm64+amd64), and catalyst (which has no nsgo-natives.yaml target).
	if err := addAppleEmbeddedPackageFrameworks(ctx, p, iOS, appleEmbedSlices(iOS), out, tmp, "17.2", false); err != nil {
		t.Fatalf("addAppleEmbeddedPackageFrameworks: %v", err)
	}
	if len(lipoCalls) != 0 {
		t.Fatalf("universal simulator binary with exact requested archs should not invoke lipo, ran: %v", lipoCalls)
	}
	if len(xcCalls) != 1 {
		t.Fatalf("xcodebuild calls = %d, want 1", len(xcCalls))
	}
	call := xcCalls[0]
	wantOut := filepath.Join(out, "Fixture.xcframework")
	if call.output != wantOut {
		t.Fatalf("xcframework output = %q, want %q", call.output, wantOut)
	}
	if len(call.frameworks) != 2 {
		t.Fatalf("xcframework slices = %v, want 2 (device + simulator)", call.frameworks)
	}
	if len(signed) != 2 {
		t.Fatalf("codesign calls = %v, want 2 ad-hoc signs", signed)
	}

	wantSlices := []struct {
		platform string
		bytes    []byte
	}{
		{"iPhoneOS", deviceData},
		{"iPhoneSimulator", simUniversal},
	}
	for i, fw := range call.frameworks {
		if wantSign := "--force --sign - " + fw; signed[i] != wantSign {
			t.Errorf("codesign[%d] = %q, want %q", i, signed[i], wantSign)
		}
		gotBin, err := os.ReadFile(filepath.Join(fw, "Fixture"))
		if err != nil || !bytes.Equal(gotBin, wantSlices[i].bytes) {
			t.Errorf("slice %d binary mismatch: err=%v", i, err)
		}
		// Runtime-only companion framework must not expose app headers or modulemap (matching GhosttyVT).
		for _, unwanted := range []string{"Headers", "Modules"} {
			if _, err := os.Stat(filepath.Join(fw, unwanted)); !os.IsNotExist(err) {
				t.Errorf("slice %d exposed %s", i, unwanted)
			}
		}
		plist := readFrameworkPlist(t, fw)
		for key, want := range map[string]any{
			"CFBundleExecutable":         "Fixture",
			"CFBundleIdentifier":         "dev.example.hostapp.fixture.framework",
			"CFBundleName":               "Fixture",
			"CFBundlePackageType":        "FMWK",
			"CFBundleShortVersionString": "1.0",
			"CFBundleVersion":            "1",
			"CFBundleSupportedPlatforms": []any{wantSlices[i].platform},
			"MinimumOSVersion":           "17.2",
		} {
			if got := plist[key]; fmt.Sprint(got) != fmt.Sprint(want) {
				t.Errorf("slice %d Info.plist %s = %v, want %v", i, key, got, want)
			}
		}
	}
}

func TestEmbedCompanionXCFrameworkSingleSliceAndTVOSAndThinning(t *testing.T) {
	t.Run("iOS single-slice device only", func(t *testing.T) {
		dep := t.TempDir()
		deviceData := frameworkMachO(2, "15.0", "@rpath/OnlyDevice.framework/OnlyDevice")
		p := &project{
			Name: "Sample",
			ID:   "dev.example.sample",
			nativeLibraries: map[string][]nativeLibrary{
				"ios":           {makeEmbedNativeLib(t, dep, "OnlyDevice.framework", "lib/OnlyDevice", deviceData)},
				"ios_simulator": nil,
			},
		}
		out := t.TempDir()
		var xcCalls []recordedXCFrameworkCall
		ctx := withProcessRunner(t, func(_ context.Context, cmd processCommand) ([]byte, error) {
			if cmd.name == "xcodebuild" {
				var call recordedXCFrameworkCall
				for i := 0; i < len(cmd.args); i++ {
					if cmd.args[i] == "-framework" {
						i++
						call.frameworks = append(call.frameworks, cmd.args[i])
					} else if cmd.args[i] == "-output" {
						i++
						call.output = cmd.args[i]
					}
				}
				xcCalls = append(xcCalls, call)
				return nil, os.MkdirAll(call.output, 0o755)
			}
			return nil, nil
		})
		if err := addAppleEmbeddedPackageFrameworks(ctx, p, iOS, appleEmbedSlices(iOS), out, t.TempDir(), "15.0", false); err != nil {
			t.Fatal(err)
		}
		if len(xcCalls) != 1 || len(xcCalls[0].frameworks) != 1 || filepath.Base(xcCalls[0].output) != "OnlyDevice.xcframework" {
			t.Fatalf("unexpected single-slice xcodebuild calls: %+v", xcCalls)
		}
	})

	t.Run("tvOS multi-slice device and thin-arm64 simulator", func(t *testing.T) {
		dep := t.TempDir()
		devData := frameworkMachO(3, "17.0", "@rpath/TVCodec.framework/TVCodec")
		simData := frameworkMachO(8, "17.0", "@rpath/TVCodec.framework/TVCodec")
		p := &project{
			Name: "TVApp",
			ID:   "dev.example.tvapp",
			nativeLibraries: map[string][]nativeLibrary{
				"tvos":           {makeEmbedNativeLib(t, dep, "TVCodec.framework", "lib/tvos/TVCodec", devData)},
				"tvos_simulator": {makeEmbedNativeLib(t, dep, "TVCodec.framework", "lib/tvsim/TVCodec", simData)},
			},
		}
		out := t.TempDir()
		var xcCalls []recordedXCFrameworkCall
		ctx := withProcessRunner(t, func(_ context.Context, cmd processCommand) ([]byte, error) {
			if cmd.name == "xcodebuild" {
				var call recordedXCFrameworkCall
				for i := 0; i < len(cmd.args); i++ {
					if cmd.args[i] == "-framework" {
						i++
						call.frameworks = append(call.frameworks, cmd.args[i])
					} else if cmd.args[i] == "-output" {
						i++
						call.output = cmd.args[i]
					}
				}
				xcCalls = append(xcCalls, call)
				return nil, os.MkdirAll(call.output, 0o755)
			}
			return nil, nil
		})
		if err := addAppleEmbeddedPackageFrameworks(ctx, p, tvOS, appleEmbedSlices(tvOS), out, t.TempDir(), "17.0", false); err != nil {
			t.Fatal(err)
		}
		if len(xcCalls) != 1 || len(xcCalls[0].frameworks) != 2 {
			t.Fatalf("tvOS xcCalls = %+v", xcCalls)
		}
		for i, wantPlatform := range []string{"AppleTVOS", "AppleTVSimulator"} {
			plist := readFrameworkPlist(t, xcCalls[0].frameworks[i])
			if fmt.Sprint(plist["CFBundleSupportedPlatforms"]) != "["+wantPlatform+"]" || plist["MinimumOSVersion"] != "17.0" {
				t.Errorf("tvOS slice %d plist = %v", i, plist)
			}
		}
	})

	t.Run("slices selection thins universal binary and drops arm64e", func(t *testing.T) {
		dep := t.TempDir()
		simArm := frameworkMachO(7, "15.0", "@rpath/SimLib.framework/SimLib")
		simX64 := frameworkMachOArch(macho.CpuAmd64, 7, "15.0", "@rpath/SimLib.framework/SimLib", nil)
		simFat := fatMachO(simArm, simX64)
		simWithArm64e := fatMachO(simArm, simX64, arm64e(simArm))

		for _, tc := range []struct {
			name        string
			sliceFilter []string
			data        []byte
			wantLipo    []string
			wantErr     string
		}{
			{
				name:        "simulator/arm64 thins universal",
				sliceFilter: []string{"simulator/arm64"},
				data:        simFat,
				wantLipo:    []string{"-thin arm64"},
			},
			{
				name:        "simulator/amd64 thins universal",
				sliceFilter: []string{"simulator/amd64"},
				data:        simFat,
				wantLipo:    []string{"-thin x86_64"},
			},
			{
				name:        "simulator/amd64 rejects arm64-only",
				sliceFilter: []string{"simulator/amd64"},
				data:        simArm,
				wantErr:     "has no x86_64 Mach-O dynamic library slice",
			},
			{
				name:        "simulator drops extra arm64e slice",
				sliceFilter: []string{"simulator"},
				data:        simWithArm64e,
				wantLipo:    []string{"-thin arm64", "-thin x86_64", "-create"},
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				p := &project{
					Name: "Sample",
					ID:   "dev.example.sample",
					nativeLibraries: map[string][]nativeLibrary{
						"ios_simulator": {makeEmbedNativeLib(t, dep, "SimLib.framework", "lib/"+strings.ReplaceAll(tc.name, "/", "_")+"/SimLib", tc.data)},
					},
				}
				selected, err := selectEmbedSlices(appleEmbedSlices(iOS), tc.sliceFilter)
				if err != nil {
					t.Fatal(err)
				}
				var lipoCmds []string
				ctx := withProcessRunner(t, func(_ context.Context, cmd processCommand) ([]byte, error) {
					if cmd.name == "lipo" {
						lipoCmds = append(lipoCmds, strings.Join(cmd.args, " "))
					}
					return nil, nil
				})
				err = addAppleEmbeddedPackageFrameworks(ctx, p, iOS, selected, t.TempDir(), t.TempDir(), "15.0", false)
				if tc.wantErr != "" {
					if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
						t.Fatalf("got %v, want %q", err, tc.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if len(lipoCmds) != len(tc.wantLipo) {
					t.Fatalf("lipo commands = %v, want %d matching %v", lipoCmds, len(tc.wantLipo), tc.wantLipo)
				}
				for i, wantSub := range tc.wantLipo {
					if !strings.Contains(lipoCmds[i], wantSub) {
						t.Errorf("lipo[%d] = %q, want substring %q", i, lipoCmds[i], wantSub)
					}
				}
			})
		}
	})
}

func TestEmbedCompanionXCFrameworkErrorsAndPeers(t *testing.T) {
	noop := func(context.Context, processCommand) ([]byte, error) { return nil, nil }

	t.Run("peer frameworks emit both in sorted order", func(t *testing.T) {
		dep := t.TempDir()
		peerData := frameworkMachO(2, "15.0", "@rpath/Alpha.framework/Alpha")
		mainData := frameworkMachORpaths(2, "15.0", "@rpath/Beta.framework/Beta", []string{"@loader_path/.."}, "@rpath/Alpha.framework/Alpha")
		p := &project{
			Name: "Sample",
			ID:   "dev.example.sample",
			nativeLibraries: map[string][]nativeLibrary{
				"ios": {
					makeEmbedNativeLib(t, dep, "Beta.framework", "lib/Beta", mainData),
					makeEmbedNativeLib(t, dep, "Alpha.framework", "lib/Alpha", peerData),
				},
			},
		}
		var outputs []string
		ctx := withProcessRunner(t, func(_ context.Context, cmd processCommand) ([]byte, error) {
			if cmd.name == "xcodebuild" {
				outputs = append(outputs, filepath.Base(cmd.args[len(cmd.args)-1]))
			}
			return nil, nil
		})
		if err := addAppleEmbeddedPackageFrameworks(ctx, p, iOS, appleEmbedSlices(iOS), t.TempDir(), t.TempDir(), "15.0", false); err != nil {
			t.Fatal(err)
		}
		if want := []string{"Alpha.xcframework", "Beta.xcframework"}; !slices.Equal(outputs, want) {
			t.Fatalf("emitted %v, want %v", outputs, want)
		}
	})

	t.Run("conflicts and invalid binaries", func(t *testing.T) {
		dep := t.TempDir()
		iosOK := frameworkMachO(2, "15.0", "@rpath/Sample.framework/Sample")
		ghosttyOK := frameworkMachO(2, "15.0", "@rpath/GhosttyVT.framework/GhosttyVT")
		macBad := frameworkMachO(1, "13.0", "@rpath/BadPlat.framework/BadPlat")
		simMixed := fatMachO(
			frameworkMachO(7, "15.0", "@rpath/Mixed.framework/Mixed"),
			frameworkMachOArch(macho.CpuAmd64, 1, "13.0", "@rpath/Mixed.framework/Mixed", nil),
		)
		caseA := frameworkMachO(2, "15.0", "@rpath/DupCase.framework/DupCase")
		caseB := frameworkMachO(7, "15.0", "@rpath/dupcase.framework/dupcase")

		for _, tc := range []struct {
			name       string
			appName    string
			hasGhostty bool
			libs       map[string][]nativeLibrary
			wantErr    string
		}{
			{
				name:    "conflicts with app framework name case-insensitively",
				appName: "sample",
				libs:    map[string][]nativeLibrary{"ios": {makeEmbedNativeLib(t, dep, "Sample.framework", "lib/Sample", iosOK)}},
				wantErr: "conflicts with the app framework sample.xcframework",
			},
			{
				name:       "conflicts with GhosttyVT companion",
				appName:    "HostApp",
				hasGhostty: true,
				libs:       map[string][]nativeLibrary{"ios": {makeEmbedNativeLib(t, dep, "GhosttyVT.framework", "lib/GhosttyVT", ghosttyOK)}},
				wantErr:    "conflicts with the terminal companion GhosttyVT.xcframework",
			},
			{
				name:    "conflicts across slices by case",
				appName: "HostApp",
				libs: map[string][]nativeLibrary{
					"ios":           {makeEmbedNativeLib(t, dep, "DupCase.framework", "lib/DupCase", caseA)},
					"ios_simulator": {makeEmbedNativeLib(t, dep, "dupcase.framework", "lib/dupcase", caseB)},
				},
				wantErr: "conflicts with DupCase.framework from another slice",
			},
			{
				name:    "rejects wrong platform binary",
				appName: "HostApp",
				libs:    map[string][]nativeLibrary{"ios": {makeEmbedNativeLib(t, dep, "BadPlat.framework", "lib/BadPlat", macBad)}},
				wantErr: "built for macOS, not iOS devices",
			},
			{
				name:    "rejects wrong platform x86_64 slice inside universal simulator binary",
				appName: "HostApp",
				libs:    map[string][]nativeLibrary{"ios_simulator": {makeEmbedNativeLib(t, dep, "Mixed.framework", "lib/Mixed", simMixed)}},
				wantErr: "built for macOS, not the iOS simulator",
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				p := &project{Name: tc.appName, ID: "dev.example.app", nativeLibraries: tc.libs}
				ctx := withProcessRunner(t, noop)
				err := addAppleEmbeddedPackageFrameworks(ctx, p, iOS, appleEmbedSlices(iOS), t.TempDir(), t.TempDir(), "15.0", tc.hasGhostty)
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("got %v, want %q", err, tc.wantErr)
				}
			})
		}
	})
}

func TestEmbedCompanionXCFrameworkStaleCleanupAndNoDuplicates(t *testing.T) {
	dep := t.TempDir()
	data := frameworkMachO(2, "15.0", "@rpath/Current.framework/Current")
	lib := makeEmbedNativeLib(t, dep, "Current.framework", "lib/Current", data)

	out := t.TempDir()
	for _, pre := range []string{"HostApp.xcframework", "GhosttyVT.xcframework", "StaleLib.xcframework", "Current.xcframework"} {
		if err := os.MkdirAll(filepath.Join(out, pre), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	var xcOutputs []string
	ctx := withProcessRunner(t, func(_ context.Context, cmd processCommand) ([]byte, error) {
		if cmd.name == "xcodebuild" {
			target := cmd.args[len(cmd.args)-1]
			xcOutputs = append(xcOutputs, filepath.Base(target))
			return nil, os.MkdirAll(target, 0o755)
		}
		return nil, nil
	})

	// Duplicate entries of the same framework in the slice must emit only one XCFramework.
	p := &project{
		Name: "HostApp",
		ID:   "dev.example.hostapp",
		nativeLibraries: map[string][]nativeLibrary{
			"ios": {lib, lib},
		},
	}
	if err := addAppleEmbeddedPackageFrameworks(ctx, p, iOS, appleEmbedSlices(iOS), out, t.TempDir(), "15.0", true); err != nil {
		t.Fatal(err)
	}
	if want := []string{"Current.xcframework"}; !slices.Equal(xcOutputs, want) {
		t.Fatalf("xcodebuild outputs = %v, want %v", xcOutputs, want)
	}
	if _, err := os.Stat(filepath.Join(out, "StaleLib.xcframework")); !os.IsNotExist(err) {
		t.Fatalf("stale companion StaleLib.xcframework was not removed: %v", err)
	}
	for _, keep := range []string{"HostApp.xcframework", "GhosttyVT.xcframework", "Current.xcframework"} {
		if _, err := os.Stat(filepath.Join(out, keep)); err != nil {
			t.Fatalf("expected %s to remain: %v", keep, err)
		}
	}

	// Rebuilding without any third-party frameworks removes Current.xcframework while preserving the app and GhosttyVT.
	p.nativeLibraries = nil
	if err := addAppleEmbeddedPackageFrameworks(ctx, p, iOS, appleEmbedSlices(iOS), out, t.TempDir(), "15.0", true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "Current.xcframework")); !os.IsNotExist(err) {
		t.Fatalf("stale Current.xcframework remained after removal: %v", err)
	}
	for _, keep := range []string{"HostApp.xcframework", "GhosttyVT.xcframework"} {
		if _, err := os.Stat(filepath.Join(out, keep)); err != nil {
			t.Fatalf("expected %s to remain: %v", keep, err)
		}
	}
}

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/fullmatrix"
)

func TestEmbedOnly(t *testing.T) {
	for _, tc := range []struct {
		name    string
		targets []string
		want    []string
	}{
		{"ios collapsed", []string{"ios", "ios_simulator"}, []string{"ios"}},
		{"tvos simulator", []string{"tvos_simulator"}, []string{"tvos"}},
		{"tvos collapsed", []string{"tvos", "tvos_simulator"}, []string{"tvos"}},
		{"mixed", []string{"macos_arm64", "ios_simulator", "tvos_simulator", "android_arm64", "web"}, []string{"ios", "tvos", "android_arm64"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := embedOnly(tc.targets)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("embedOnly(%v) = %v, want %v", tc.targets, got, tc.want)
			}
		})
	}
	if _, err := embedOnly([]string{"macos_arm64", "web"}); err == nil ||
		!strings.Contains(err.Error(), "tvos") || !strings.Contains(err.Error(), "tvos_simulator") {
		t.Fatalf("embedOnly(desktop/web) = %v, want error naming tvos and tvos_simulator", err)
	}
}

func TestAppleEmbedSlices(t *testing.T) {
	tv := appleEmbedSlices(tvOS)
	if len(tv) != 2 {
		t.Fatalf("tvosSlices = %d slices, want 2", len(tv))
	}
	if tv[0].sdk != "appletvos" || tv[0].goos != "ios" || !slices.Equal(tv[0].archs, []string{"arm64"}) ||
		tv[0].target != "%s-apple-tvos%s" || tv[0].nativeTarget != "tvos" ||
		tv[0].ghosttyPlatform != "tvos" || tv[0].supportedPlatform != "AppleTVOS" || tv[0].catalyst {
		t.Fatalf("unexpected tvOS device slice: %+v", tv[0])
	}
	if tv[1].sdk != "appletvsimulator" || tv[1].goos != "ios" || !slices.Equal(tv[1].archs, []string{"arm64", "amd64"}) ||
		tv[1].target != "%s-apple-tvos%s-simulator" || tv[1].nativeTarget != "tvos_simulator" ||
		tv[1].ghosttyPlatform != "tvossimulator" || tv[1].supportedPlatform != "AppleTVSimulator" || tv[1].catalyst {
		t.Fatalf("unexpected tvOS simulator slice: %+v", tv[1])
	}
	ios := appleEmbedSlices(iOS)
	if len(ios) != 3 || ios[0].supportedPlatform != "iPhoneOS" || ios[1].supportedPlatform != "iPhoneSimulator" || !ios[2].catalyst {
		t.Fatalf("unexpected iOS slices: %+v", ios)
	}
}

func TestSelectEmbedSlices(t *testing.T) {
	for _, tc := range []struct {
		sys   *appleOS
		names []string
		want  string
	}{
		{iOS, nil, "device:arm64 simulator:arm64,amd64 catalyst:arm64,amd64"},
		{iOS, []string{"device"}, "device:arm64"},
		{iOS, []string{"simulator/arm64", "device"}, "device:arm64 simulator:arm64"},
		{iOS, []string{"simulator", "simulator/arm64"}, "simulator:arm64,amd64"},
		{tvOS, []string{"simulator/amd64"}, "simulator:amd64"},
	} {
		got, err := selectEmbedSlices(appleEmbedSlices(tc.sys), tc.names)
		if err != nil {
			t.Fatalf("selectEmbedSlices(%s, %v): %v", tc.sys.name, tc.names, err)
		}
		var parts []string
		for _, sl := range got {
			parts = append(parts, sl.name()+":"+strings.Join(sl.archs, ","))
		}
		if s := strings.Join(parts, " "); s != tc.want {
			t.Errorf("selectEmbedSlices(%s, %v) = %q, want %q", tc.sys.name, tc.names, s, tc.want)
		}
	}
	// The selection must not narrow the shared slices.
	if n := len(iosSlices[1].archs); n != 2 {
		t.Errorf("iosSlices simulator has %d architectures after selecting, want 2", n)
	}
	for _, tc := range []struct {
		sys  *appleOS
		name string
	}{{iOS, "watch"}, {iOS, "device/amd64"}, {tvOS, "catalyst"}} {
		if _, err := selectEmbedSlices(appleEmbedSlices(tc.sys), []string{tc.name}); err == nil || !strings.Contains(err.Error(), "simulator/arm64") {
			t.Errorf("selectEmbedSlices(%s, %q) = %v, want an error naming the accepted slices", tc.sys.name, tc.name, err)
		}
	}
}

func TestSlicesNeedAnAppleEmbed(t *testing.T) {
	for _, tc := range []struct {
		embed  bool
		target string
		want   string
	}{{false, "ios", "-slices needs -embed"}, {true, "android_arm64", "ios or tvos"}} {
		p := &project{Name: "Sample", ID: "dev.nsgo.sample", Version: "1.0.0"}
		p.Build.Targets = []string{tc.target}
		p.buildEmbed, p.buildSlices = tc.embed, []string{"device"}
		if err := buildAll(t.Context(), p); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("buildAll(-embed=%v, %s) = %v, want %q", tc.embed, tc.target, err, tc.want)
		}
	}
}

func TestAppleCgoEnvKeepsTheUsersFlags(t *testing.T) {
	t.Setenv("CGO_CFLAGS", "")
	t.Setenv("CGO_LDFLAGS", "-L/opt/lib -lanswer")
	env := appleCgoEnv("clang", "-isysroot SDK")
	for _, want := range []string{"CGO_ENABLED=1", "CC=clang -isysroot SDK", "CGO_CFLAGS=-isysroot SDK", "CGO_LDFLAGS=-isysroot SDK -L/opt/lib -lanswer"} {
		if !slices.Contains(env, want) {
			t.Errorf("appleCgoEnv = %q, missing %q", env, want)
		}
	}
}

func TestWriteTVOSFrameworkBundle(t *testing.T) {
	for _, tc := range []struct {
		name     string
		platform string
		header   string
	}{
		{"device app", "AppleTVOS", "/* header */"},
		{"simulator app", "AppleTVSimulator", "/* header */"},
		{"device runtime-only", "AppleTVOS", ""},
		{"simulator runtime-only", "AppleTVSimulator", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fw, err := writeFrameworkBundle(t.TempDir(), "SampleTV", "dev.nsgo.sampletv", tc.header, "17.0", tc.platform, false)
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(fw, "Info.plist"))
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := decodePlist(data)
			if err != nil {
				t.Fatal(err)
			}
			plist := decoded.(map[string]any)
			if plist["MinimumOSVersion"] != "17.0" {
				t.Errorf("MinimumOSVersion = %v, want 17.0", plist["MinimumOSVersion"])
			}
			platforms, _ := plist["CFBundleSupportedPlatforms"].([]any)
			if len(platforms) != 1 || platforms[0] != tc.platform {
				t.Errorf("CFBundleSupportedPlatforms = %v, want [%s]", platforms, tc.platform)
			}
			_, headerErr := os.Stat(filepath.Join(fw, "Headers", "NSGo.h"))
			_, moduleErr := os.Stat(filepath.Join(fw, "Modules", "module.modulemap"))
			if tc.header != "" {
				if headerErr != nil || moduleErr != nil {
					t.Errorf("app framework missing headers/modulemap: %v %v", headerErr, moduleErr)
				}
			} else {
				if !os.IsNotExist(headerErr) || !os.IsNotExist(moduleErr) {
					t.Errorf("runtime-only framework exposed headers/modulemap: %v %v", headerErr, moduleErr)
				}
			}
		})
	}
}

func TestEmbedHeaderDeclaresBackgroundAudioProperty(t *testing.T) {
	header := strings.NewReplacer("{{name}}", "Sample", "{{platform}}", "an iOS").Replace(embedHeader)
	dir := t.TempDir()
	if err := writeIOSHeaders(dir, header, "module Sample {}\n"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "NSGo.h"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(got)
	iface := strings.Index(text, "@interface NSGoView : UIView")
	prop := strings.Index(text, "@property (nonatomic) BOOL backgroundAudioPlaybackEnabled;")
	tvGuard := strings.Index(text, "#if !TARGET_OS_TV")
	if iface < 0 || prop < 0 || prop < iface || (tvGuard >= 0 && prop > tvGuard) {
		t.Fatalf("NSGo.h missing backgroundAudioPlaybackEnabled property on NSGoView:\n%s", text)
	}
}

func TestEmbedHeaderDeclaresBackgroundDownloadsMethod(t *testing.T) {
	header := strings.NewReplacer("{{name}}", "Sample", "{{platform}}", "an iOS").Replace(embedHeader)
	dir := t.TempDir()
	if err := writeIOSHeaders(dir, header, "module Sample {}\n"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "NSGo.h"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(got)
	iface := strings.Index(text, "@interface NSGoView : UIView")
	method := strings.Index(text, "+ (BOOL)handleEventsForBackgroundURLSession:(NSString *)identifier")
	tvGuard := strings.Index(text, "#if !TARGET_OS_TV")
	tvEnd := strings.Index(text, "#endif")
	if iface < 0 || method < 0 || method < iface || (tvGuard >= 0 && tvEnd > tvGuard && method > tvGuard && method < tvEnd) {
		t.Fatalf("NSGo.h missing unconditional +handleEventsForBackgroundURLSession:completionHandler: on NSGoView:\n%s", text)
	}
}

func TestEmbedTVOSMinimumValidation(t *testing.T) {
	p := &project{Name: "SampleTV", ID: "dev.nsgo.sampletv", Version: "1.0.0"}
	p.buildEmbed = true
	p.Apple.Info = map[string]any{"MinimumOSVersion": "16.0"}
	if err := buildTarget(t.Context(), p, "tvos", t.TempDir()); err == nil || !strings.Contains(err.Error(), "17.0") {
		t.Fatalf("tvos -embed with MinimumOSVersion 16.0 = %v, want error naming 17.0", err)
	}
}

func TestEmbedHeaderCompilesForAppleTargets(t *testing.T) {
	fullmatrix.Needs(t, "ios/arm64")
	if runtime.GOOS != "darwin" {
		t.Skip("requires macOS with Xcode SDKs")
	}
	for _, tc := range []struct {
		sdk    string
		target string
		source string
	}{
		{
			sdk:    "appletvos",
			target: "arm64-apple-tvos17.0",
			source: "#import \"NSGo.h\"\nBOOL f(NSGoView *v) { NSGoStart(); v.backgroundAudioPlaybackEnabled = YES; [v stop]; return [NSGoView handleEventsForBackgroundURLSession:@\"com.example.nsgo.downloads.system\" completionHandler:^{}] || v.backgroundAudioPlaybackEnabled; }\n",
		},
		{
			sdk:    "appletvsimulator",
			target: "arm64-apple-tvos17.0-simulator",
			source: "#import \"NSGo.h\"\nBOOL f(NSGoView *v) { NSGoStart(); [v setBackgroundAudioPlaybackEnabled:YES]; [v stop]; return [NSGoView handleEventsForBackgroundURLSession:@\"id\" completionHandler:^{}] || [v backgroundAudioPlaybackEnabled]; }\n",
		},
		{
			sdk:    "appletvsimulator",
			target: "x86_64-apple-tvos17.0-simulator",
			source: "#import \"NSGo.h\"\nvoid f(NSGoView *v) { NSGoStart(); [v stop]; }\n",
		},
		{
			sdk:    "iphoneos",
			target: "arm64-apple-ios15.0",
			source: "#import \"NSGo.h\"\nUIStatusBarStyle f(NSGoView *v) { v.backgroundAudioPlaybackEnabled = YES; (void)[NSGoView handleEventsForBackgroundURLSession:@\"com.example.nsgo.downloads.system\" completionHandler:^{}]; return v.backgroundAudioPlaybackEnabled ? v.preferredStatusBarStyle : UIStatusBarStyleDefault; }\n",
		},
		{
			sdk:    "iphonesimulator",
			target: "arm64-apple-ios15.0-simulator",
			source: "#import \"NSGo.h\"\nBOOL f(NSString *id, void (^done)(void)) { NSGoStart(); return [NSGoView handleEventsForBackgroundURLSession:id completionHandler:done]; }\n",
		},
	} {
		t.Run(tc.sdk+"/"+tc.target, func(t *testing.T) {
			sdk, err := output(t.Context(), "xcrun", "--sdk", tc.sdk, "--show-sdk-path")
			if err != nil {
				t.Skipf("%s SDK unavailable: %v", tc.sdk, err)
			}
			clang, err := output(t.Context(), "xcrun", "--sdk", tc.sdk, "-f", "clang")
			if err != nil {
				t.Skipf("clang for %s unavailable: %v", tc.sdk, err)
			}
			dir := t.TempDir()
			header := strings.NewReplacer("{{name}}", "Sample", "{{platform}}", "a tvOS").Replace(embedHeader)
			writeFiles(t, dir, map[string]string{
				"NSGo.h": header,
				"main.m": tc.source,
			})
			cmd := exec.CommandContext(t.Context(), clang, "-fobjc-arc", "-Wall", "-Werror", "-isysroot", sdk, "-target", tc.target, "-c", filepath.Join(dir, "main.m"), "-o", filepath.Join(dir, "main.o"))
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("compile NSGo.h for %s: %v\n%s", tc.target, err, out)
			}
		})
	}
}

func TestEmbedTVOSXCFramework(t *testing.T) {
	fullmatrix.Needs(t, "ios/arm64")
	if testing.Short() {
		t.Skip("builds real tvOS XCFrameworks with Go and Xcode")
	}
	if runtime.GOOS != "darwin" {
		t.Skip("requires macOS with Xcode tvOS SDKs")
	}
	for _, sdk := range []string{"appletvos", "appletvsimulator"} {
		if _, err := output(t.Context(), "xcrun", "--sdk", sdk, "--show-sdk-path"); err != nil {
			t.Skipf("%s SDK unavailable: %v", sdk, err)
		}
	}
	for _, tc := range []struct {
		name    string
		target  string
		dynamic bool
		linked  bool
	}{
		{"static_simulator_target_with_terminal", "tvos_simulator", false, true},
		{"dynamic_device_target", "tvos", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := ghosttyProject(t, tc.linked)
			p.Name = "TVEmbed"
			p.ID = "dev.nsgo.test.tvembed"
			p.buildEmbed = true
			p.buildDynamic = tc.dynamic
			p.packageLicenses = false
			writeFiles(t, p.Dir, map[string]string{
				"resources/hello.txt": "tvos-resource",
			})
			out := t.TempDir()
			if err := buildTarget(t.Context(), p, tc.target, out); err != nil {
				t.Fatal(err)
			}
			xcfw := filepath.Join(out, "TVEmbed.xcframework")
			plistBytes, err := os.ReadFile(filepath.Join(xcfw, "Info.plist"))
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := decodePlist(plistBytes)
			if err != nil {
				t.Fatal(err)
			}
			libs, _ := decoded.(map[string]any)["AvailableLibraries"].([]any)
			if len(libs) != 2 {
				t.Fatalf("AvailableLibraries count = %d, want 2: %v", len(libs), libs)
			}
			for _, slice := range []struct {
				dir      string
				platform string
				archs    string
			}{
				{"tvos-arm64", "AppleTVOS", "arm64"},
				{"tvos-arm64_x86_64-simulator", "AppleTVSimulator", "x86_64 arm64"},
			} {
				sliceDir := filepath.Join(xcfw, slice.dir)
				if !tc.dynamic {
					lib := filepath.Join(sliceDir, "libTVEmbed.a")
					gotArchs, err := output(t.Context(), "lipo", "-archs", lib)
					if err != nil {
						t.Fatalf("lipo %s: %v", lib, err)
					}
					if gotArchs != slice.archs {
						t.Errorf("%s archs = %q, want %q", slice.dir, gotArchs, slice.archs)
					}
					for _, name := range []string{"NSGo.h", "module.modulemap"} {
						if _, err := os.Stat(filepath.Join(sliceDir, "Headers", name)); err != nil {
							t.Errorf("%s missing Headers/%s: %v", slice.dir, name, err)
						}
					}
				} else {
					fw := filepath.Join(sliceDir, "TVEmbed.framework")
					bin := filepath.Join(fw, "TVEmbed")
					gotArchs, err := output(t.Context(), "lipo", "-archs", bin)
					if err != nil {
						t.Fatalf("lipo %s: %v", bin, err)
					}
					if gotArchs != slice.archs {
						t.Errorf("%s archs = %q, want %q", slice.dir, gotArchs, slice.archs)
					}
					syms, err := output(t.Context(), "nm", "-gU", bin)
					if err != nil || !strings.Contains(syms, "_NSGoStart") {
						t.Errorf("%s missing exported _NSGoStart: %v\n%s", slice.dir, err, syms)
					}
					fwPlistBytes, err := os.ReadFile(filepath.Join(fw, "Info.plist"))
					if err != nil {
						t.Fatal(err)
					}
					fwPlist, err := decodePlist(fwPlistBytes)
					if err != nil {
						t.Fatal(err)
					}
					dict := fwPlist.(map[string]any)
					if dict["MinimumOSVersion"] != "17.0" {
						t.Errorf("%s MinimumOSVersion = %v, want 17.0", slice.dir, dict["MinimumOSVersion"])
					}
					platforms, _ := dict["CFBundleSupportedPlatforms"].([]any)
					if len(platforms) != 1 || platforms[0] != slice.platform {
						t.Errorf("%s CFBundleSupportedPlatforms = %v, want [%s]", slice.dir, platforms, slice.platform)
					}
					for _, rel := range []string{"Headers/NSGo.h", "Modules/module.modulemap", "PrivacyInfo.xcprivacy"} {
						if _, err := os.Stat(filepath.Join(fw, rel)); err != nil {
							t.Errorf("%s missing %s: %v", slice.dir, rel, err)
						}
					}
				}
			}
			res, err := os.ReadFile(filepath.Join(out, "TVEmbedResources", "hello.txt"))
			if err != nil || string(res) != "tvos-resource" {
				t.Errorf("TVEmbedResources/hello.txt = %q, %v", res, err)
			}
			companion := filepath.Join(out, "GhosttyVT.xcframework")
			if tc.linked {
				for _, platform := range []string{"tvos-arm64", "tvos-arm64_x86_64-simulator"} {
					fw := filepath.Join(companion, platform, ghosttyFramework)
					if _, err := os.Stat(filepath.Join(fw, "GhosttyVT")); err != nil {
						t.Errorf("companion missing %s: %v", platform, err)
					}
				}
			} else if _, err := os.Stat(companion); !os.IsNotExist(err) {
				t.Errorf("unexpected GhosttyVT.xcframework without base/terminal: %v", err)
			}
		})
	}
}

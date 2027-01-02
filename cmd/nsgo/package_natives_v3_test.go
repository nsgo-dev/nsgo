package main

import (
	"archive/zip"
	"bytes"
	"context"
	"debug/elf"
	"debug/macho"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/licenseclassifier/v2/assets"
	"github.com/nsgo-dev/nsgo/cmd/nsgo/apk"
	"github.com/nsgo-dev/nsgo/internal/fullmatrix"
)

func v3Fixture(t *testing.T, manifest string, depFiles map[string]string) *project {
	t.Helper()
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", goFlagsWith())
	dir := t.TempDir()
	app := filepath.Join(dir, "app")
	license, err := assets.ReadLicenseFile("License/MIT/pristine.txt")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"app/go.mod":                "module example.com/app\ngo 1.27.5\nrequire example.com/native v0.0.0\nreplace example.com/native => ../dep\n",
		"app/main.go":               "package main\nimport _ \"example.com/native\"\nfunc main() {}\n",
		"dep/go.mod":                "module example.com/native\ngo 1.27.5\n",
		"dep/native.go":             "package native\n",
		"dep/LICENSE":               string(license),
		"dep/legal/native.txt":      string(license),
		"dep/" + nativeManifestName: manifest,
	}
	for rel, content := range depFiles {
		files["dep/"+rel] = content
	}
	writeFiles(t, dir, files)
	return &project{Dir: app, Name: "Fixture", ID: "dev.example.fixture", Version: "1.0.0", packageLicenses: true}
}

func nativeELFWithInterp(arm bool) []byte {
	// Minimal 64-bit ELF ET_DYN with one PT_INTERP program header (an executable, not a shared library).
	data := make([]byte, 64+56)
	copy(data, "\x7fELF\x02\x01\x01")
	binary.LittleEndian.PutUint16(data[16:], uint16(elf.ET_DYN))
	machine := elf.EM_X86_64
	if arm {
		machine = elf.EM_AARCH64
	}
	binary.LittleEndian.PutUint16(data[18:], uint16(machine))
	binary.LittleEndian.PutUint32(data[20:], 1)
	binary.LittleEndian.PutUint64(data[32:], 64) // e_phoff
	binary.LittleEndian.PutUint16(data[52:], 64) // e_ehsize
	binary.LittleEndian.PutUint16(data[54:], 56) // e_phentsize
	binary.LittleEndian.PutUint16(data[56:], 1)  // e_phnum
	binary.LittleEndian.PutUint32(data[64:], uint32(elf.PT_INTERP))
	return data
}

func TestPackageNativesV3ManifestValidation(t *testing.T) {
	sum := strings.Repeat("a", 64)
	validAll := fmt.Sprintf(`version: 3
libraries:
  macos_arm64: []
  macos_x64: []
  windows_arm64: []
  windows_x64: []
  linux_arm64: []
  linux_x64: []
  ios: []
  ios_simulator: []
  tvos: []
  tvos_simulator: []
  watchos:
    - name: WatchLib.framework
      url: https://example.com/watchos/WatchLib
      sha256: %s
      licenses: [LICENSE]
  watchos_simulator:
    - name: WatchLib.framework
      path: lib/watchsim/WatchLib
      sha256: %s
      licenses: [LICENSE]
  android_arm64:
    - name: libexample.so
      path: lib/android-arm64/libexample.so
      sha256: %s
      licenses: [LICENSE]
  android_x64:
    - name: libexample.so
      url: https://example.com/android-x64/libexample.so
      sha256: %s
      licenses: [LICENSE]
  harmonyos_arm64:
    - name: libharmony.so.1
      path: lib/harmony-arm64/libharmony.so.1
      sha256: %s
      licenses: [LICENSE]
  harmonyos_x64:
    - name: libharmony.so
      path: lib/harmony-x64/libharmony.so
      sha256: %s
      licenses: [LICENSE]
linux:
  linux_x64:
    depends:
      deb: [libva2]
`, sum, sum, sum, sum, sum, sum)

	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, nativeManifestName), []byte(validAll), 0o644)
	manifest, err := readNativeManifest(dir)
	if err != nil {
		t.Fatalf("refused valid v3 manifest: %v", err)
	}
	if manifest.Version != 3 || len(manifest.Libraries["android_arm64"]) != 1 || len(manifest.Libraries["watchos"]) != 1 || len(manifest.Libraries["harmonyos_arm64"]) != 1 {
		t.Fatalf("unexpected parsed v3 manifest: %+v", manifest)
	}

	baseV3 := func(target, name, src string) string {
		return fmt.Sprintf("version: 3\nlibraries:\n  %s:\n    - name: %s\n      %s\n      sha256: %s\n      licenses: [LICENSE]\n", target, name, src, sum)
	}

	cases := map[string]struct {
		manifest string
		reason   string
	}{
		"version 4":                {"version: 4\nlibraries:\n  android_arm64: []\n", "this nsgo reads versions 1, 2 and 3"},
		"android in version 1":     {"version: 1\nlibraries:\n  android_arm64: []\n", "native-library target android_arm64 needs version: 3"},
		"android in version 2":     {"version: 2\nlibraries:\n  android_x64: []\n", "native-library target android_x64 needs version: 3"},
		"watchos in version 2":     {"version: 2\nlibraries:\n  watchos: []\n", "native-library target watchos needs version: 3"},
		"watchos_sim in version 2": {"version: 2\nlibraries:\n  watchos_simulator: []\n", "native-library target watchos_simulator needs version: 3"},
		"harmonyos in version 2":   {"version: 2\nlibraries:\n  harmonyos_arm64: []\n", "native-library target harmonyos_arm64 needs version: 3"},
		"harmonyos x64 in v2":      {"version: 2\nlibraries:\n  harmonyos_x64: []\n", "native-library target harmonyos_x64 needs version: 3"},
		"web excluded":             {"version: 3\nlibraries:\n  web: []\n", "web and mini-program builds cannot package native libraries"},
		"miniprogram excluded":     {"version: 3\nlibraries:\n  miniprogram: []\n", "web and mini-program builds cannot package native libraries"},
		"miniprogram_wechat excl":  {"version: 3\nlibraries:\n  miniprogram_wechat: []\n", "web and mini-program builds cannot package native libraries"},
		"miniprogram_qq excl":      {"version: 3\nlibraries:\n  miniprogram_qq: []\n", "web and mini-program builds cannot package native libraries"},
		"miniprogram_alipay excl":  {"version: 3\nlibraries:\n  miniprogram_alipay: []\n", "web and mini-program builds cannot package native libraries"},
		"miniprogram_douyin excl":  {"version: 3\nlibraries:\n  miniprogram_douyin: []\n", "web and mini-program builds cannot package native libraries"},
		"minigame excluded":        {"version: 3\nlibraries:\n  minigame: []\n", "web and mini-program builds cannot package native libraries"},
		"minigame_wechat excl":     {"version: 3\nlibraries:\n  minigame_wechat: []\n", "web and mini-program builds cannot package native libraries"},
		"minigame_douyin excl":     {"version: 3\nlibraries:\n  minigame_douyin: []\n", "web and mini-program builds cannot package native libraries"},
		"android missing lib":      {baseV3("android_arm64", "example.so", "path: lib/example.so"), "must be lib<name>.so"},
		"android versioned so":     {baseV3("android_arm64", "libexample.so.1", "path: lib/libexample.so.1"), "must be lib<name>.so"},
		"android bare lib.so":      {baseV3("android_arm64", "lib.so", "path: lib/lib.so"), "must be lib<name>.so"},
		"android reserved libnsgo": {baseV3("android_arm64", "libnsgo.so", "path: lib/libnsgo.so"), "reserved for the Android app executable"},
		"android path traversal":   {baseV3("android_arm64", "../libexample.so", "path: lib/libexample.so"), "portable file name"},
		"android dll name":         {baseV3("android_x64", "libexample.dll", "path: lib/libexample.dll"), "must be lib<name>.so"},
		"harmonyos bare .so":       {baseV3("harmonyos_arm64", ".so", "path: lib/a.so"), "not a shared-library name for harmonyos_arm64"},
		"harmonyos dll name":       {baseV3("harmonyos_x64", "libexample.dll", "path: lib/a.dll"), "not a shared-library name for harmonyos_x64"},
		"harmonyos path traversal": {baseV3("harmonyos_arm64", "../libexample.so", "path: lib/a.so"), "portable file name"},
		"watchos non framework":    {baseV3("watchos", "libwatch.dylib", "path: lib/a.dylib"), "must be <Name>.framework"},
		"watchos bad name":         {baseV3("watchos_simulator", "Bad_Watch.framework", "path: lib/a"), "must be <Name>.framework"},
		"v3 http url rejected":     {baseV3("android_arm64", "libexample.so", "url: http://example.com/libexample.so"), "needs an https URL"},
		"v3 path escape rejected":  {baseV3("harmonyos_arm64", "libexample.so", "path: ../libexample.so"), "must stay in its Go package directory"},
		"v3 license escape":        {"version: 3\nlibraries:\n  android_arm64:\n    - name: libexample.so\n      path: lib/a.so\n      sha256: " + sum + "\n      licenses: [../LICENSE]\n", "must stay in its Go package directory"},
		"bare harmonyos target":    {"version: 3\nlibraries:\n  harmonyos: []\n", `unsupported native-library target "harmonyos"`},
		"bare android target":      {"version: 3\nlibraries:\n  android: []\n", `unsupported native-library target "android"`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			d := t.TempDir()
			os.WriteFile(filepath.Join(d, nativeManifestName), []byte(tc.manifest), 0o644)
			if _, err := readNativeManifest(d); err == nil || !strings.Contains(err.Error(), tc.reason) {
				t.Fatalf("got %v, want substring %q", err, tc.reason)
			}
		})
	}
}

func TestPackageNativesV3AndroidPackagingAndValidation(t *testing.T) {
	fullmatrix.Needs(t, "android/arm64")
	armELF := nativeELF(true)
	x64ELF := nativeELF(false)
	manifest := fmt.Sprintf(`version: 3
libraries:
  android_arm64:
    - name: libfixture.so
      path: lib/arm64/libfixture.so
      sha256: %s
      licenses: [legal/native.txt]
  android_x64:
    - name: libfixture.so
      path: lib/x64/libfixture.so
      sha256: %s
      licenses: [legal/native.txt]
`, nativeDigest(armELF), nativeDigest(x64ELF))

	p := v3Fixture(t, manifest, map[string]string{
		"lib/arm64/libfixture.so": string(armELF),
		"lib/x64/libfixture.so":   string(x64ELF),
	})

	// Standalone APK packages lib/arm64-v8a/libfixture.so and license notices.
	apkDir := t.TempDir()
	apkPath, err := buildAndroidAPK(t.Context(), p, apkDir, "arm64")
	if err != nil {
		t.Fatalf("buildAndroidAPK: %v", err)
	}
	apkEntries, _ := readZipMap(t, apkPath)
	if got := apkEntries["lib/arm64-v8a/libfixture.so"]; !bytes.Equal(got, armELF) {
		t.Fatalf("APK lib/arm64-v8a/libfixture.so mismatch: len=%d", len(got))
	}
	if notices := string(apkEntries["assets/"+noticesName]); !strings.Contains(notices, "native library libfixture.so") {
		t.Fatalf("APK notices missing native library libfixture.so:\n%s", notices)
	}

	// -embed AAR packages jni/arm64-v8a/libfixture.so beside jni/arm64-v8a/libnsgo.so.
	aarProj := *p
	aarProj.buildEmbed = true
	aarProj.packageLicenses = false
	aarDir := t.TempDir()
	if err := buildAndroidAAR(t.Context(), &aarProj, aarDir, "arm64"); err != nil {
		t.Fatalf("buildAndroidAAR: %v", err)
	}
	aarEntries, _ := readZipMap(t, filepath.Join(aarDir, "Fixture.aar"))
	if got := aarEntries["jni/arm64-v8a/libfixture.so"]; !bytes.Equal(got, armELF) {
		t.Fatalf("AAR jni/arm64-v8a/libfixture.so mismatch: len=%d", len(got))
	}
	if len(aarEntries["jni/arm64-v8a/libnsgo.so"]) == 0 {
		t.Fatal("AAR missing jni/arm64-v8a/libnsgo.so")
	}

	// x86_64 AAR writer packages jni/x86_64/libfixture.so.
	if _, err := p.collectLicenseNotices(t.Context(), "android_x64", []string{"GOOS=android", "GOARCH=amd64", "CGO_ENABLED=1"}, nil, nil, ""); err != nil {
		t.Fatal(err)
	}
	x64Natives, err := p.androidNativeLibraries(t.Context(), "android_x64", "x86_64")
	if err != nil {
		t.Fatal(err)
	}
	if len(x64Natives) != 1 || x64Natives[0].Name != "lib/x86_64/libfixture.so" || !bytes.Equal(x64Natives[0].Data, x64ELF) {
		t.Fatalf("x64 androidNativeLibraries = %+v", x64Natives)
	}
	var aarBuf bytes.Buffer
	if err := writeAndroidAAR(&aarBuf, p, makeMinimalJar(t), nil, "x86_64", []byte("ELF"), x64Natives...); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(aarBuf.Bytes()), int64(aarBuf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	foundX64 := false
	for _, f := range zr.File {
		if f.Name == "jni/x86_64/libfixture.so" {
			rc, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			got, _ := io.ReadAll(rc)
			rc.Close()
			if !bytes.Equal(got, x64ELF) {
				t.Fatal("x86_64 AAR library bytes mismatch")
			}
			foundX64 = true
		}
	}
	if !foundX64 {
		t.Fatal("x86_64 AAR missing jni/x86_64/libfixture.so")
	}

	// checkBuiltAndroidCgoDeps recognizes declared v3 Android native libraries.
	cgoBin := syntheticELF64WithNeeded(elf.EM_AARCH64, androidLinker, "libc.so", "libfixture.so")
	cgoProj := &project{Name: "Fixture", Release: true}
	cgoProj.Build.Cgo.Targets = []string{"android_arm64"}
	if err := cgoProj.checkBuiltAndroidCgoDeps("android_arm64", cgoBin, nil); err == nil || !strings.Contains(err.Error(), "nsgo-natives.yaml") {
		t.Fatalf("undeclared android cgo dep = %v, want error naming nsgo-natives.yaml", err)
	}
	cgoProj.nativeLibraries = map[string][]nativeLibrary{"android_arm64": {{Name: "libfixture.so"}}}
	if err := cgoProj.checkBuiltAndroidCgoDeps("android_arm64", cgoBin, nil); err != nil {
		t.Fatalf("declared android cgo dep failed: %v", err)
	}
}

func TestPackageNativesV3AndroidErrorsAndConflicts(t *testing.T) {
	armELF := nativeELF(true)
	x64ELF := nativeELF(false)
	execELF := nativeELFWithInterp(true)
	dep := t.TempDir()
	writeFiles(t, dep, map[string]string{
		"arm.so":  string(armELF),
		"x64.so":  string(x64ELF),
		"exec.so": string(execELF),
		"mac.so":  string(nativeMachO(true)),
	})

	for _, tc := range []struct {
		name     string
		target   string
		abi      string
		lib      nativeLibrary
		existing []apk.File
		wantErr  string
	}{
		{
			name:    "wrong arch x64 for android_arm64",
			target:  "android_arm64",
			abi:     "arm64-v8a",
			lib:     nativeLibrary{Name: "libbad.so", Path: "x64.so", SHA256: nativeDigest(x64ELF), packageDir: dep, owner: "example.com/a"},
			wantErr: "not a shared library for android_arm64",
		},
		{
			name:    "wrong arch arm64 for android_x64",
			target:  "android_x64",
			abi:     "x86_64",
			lib:     nativeLibrary{Name: "libbad.so", Path: "arm.so", SHA256: nativeDigest(armELF), packageDir: dep, owner: "example.com/a"},
			wantErr: "not a shared library for android_x64",
		},
		{
			name:    "rejects ELF executable with PT_INTERP",
			target:  "android_arm64",
			abi:     "arm64-v8a",
			lib:     nativeLibrary{Name: "libexec.so", Path: "exec.so", SHA256: nativeDigest(execELF), packageDir: dep, owner: "example.com/a"},
			wantErr: "not a shared library for android_arm64",
		},
		{
			name:    "rejects Mach-O",
			target:  "android_arm64",
			abi:     "arm64-v8a",
			lib:     nativeLibrary{Name: "libmac.so", Path: "mac.so", SHA256: nativeDigest(nativeMachO(true)), packageDir: dep, owner: "example.com/a"},
			wantErr: "not a shared library for android_arm64",
		},
		{
			name:     "collision with libghostty-vt.so of different content",
			target:   "android_arm64",
			abi:      "arm64-v8a",
			lib:      nativeLibrary{Name: "libghostty-vt.so", Path: "arm.so", SHA256: nativeDigest(armELF), packageDir: dep, owner: "example.com/a"},
			existing: []apk.File{{Name: "lib/arm64-v8a/libghostty-vt.so", Data: []byte("other-ghostty-bytes")}},
			wantErr:  "collides with another packaged file",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := &project{nativeLibraries: map[string][]nativeLibrary{tc.target: {tc.lib}}}
			_, err := p.androidNativeLibraries(t.Context(), tc.target, tc.abi, tc.existing...)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("got %v, want %q", err, tc.wantErr)
			}
		})
	}

	// Version 2 manifest stays silent on Android builds.
	v2 := v3Fixture(t, "version: 2\nlibraries:\n  linux_x64: []\n", nil)
	if _, err := v2.collectLicenseNotices(t.Context(), "android_arm64", []string{"GOOS=android", "GOARCH=arm64", "CGO_ENABLED=0"}, nil, nil, ""); err != nil {
		t.Fatalf("v2 manifest should not fail on android_arm64: %v", err)
	}
	if len(v2.nativeLibraries["android_arm64"]) != 0 {
		t.Fatalf("v2 manifest populated android_arm64: %+v", v2.nativeLibraries)
	}

	// Version 3 manifest missing android_arm64 fails cleanly.
	v3Missing := v3Fixture(t, "version: 3\nlibraries:\n  android_x64: []\n", nil)
	if _, err := v3Missing.collectLicenseNotices(t.Context(), "android_arm64", []string{"GOOS=android", "GOARCH=arm64", "CGO_ENABLED=0"}, nil, nil, ""); err == nil || !strings.Contains(err.Error(), "has no android_arm64 entry") {
		t.Fatalf("missing android_arm64 entry: %v", err)
	}
}

func TestPackageNativesV3WatchOS(t *testing.T) {
	const install = "@rpath/WatchLib.framework/WatchLib"
	declared := []string{"WatchLib.framework", "WatchPeer.framework"}

	for _, tc := range []struct {
		name      string
		simulator bool
		data      []byte
		reason    string
	}{
		{"device valid", false, frameworkMachORpaths(4, "26.0", install, []string{"@loader_path/.."}, "@rpath/WatchPeer.framework/WatchPeer"), ""},
		{"simulator valid", true, frameworkMachO(9, "26.0", install), ""},
		{"iOS binary for watchOS", false, frameworkMachO(2, "15.0", install), "built for iOS devices, not watchOS devices"},
		{"simulator binary for watchOS device", false, frameworkMachO(9, "26.0", install), "built for the watchOS simulator, not watchOS devices"},
		{"device binary for watchOS simulator", true, frameworkMachO(4, "26.0", install), "built for watchOS devices, not the watchOS simulator"},
		{"newer watchOS minimum", true, frameworkMachO(9, "26.1", install), "needs watchOS 26.1, newer than the app's minimum 26.0"},
		{"missing peer", false, frameworkMachO(4, "26.0", install, "@rpath/Other.framework/Other"), "no framework packaged for watchos provides"},
	} {
		t.Run("check/"+tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "WatchLib")
			if err := os.WriteFile(path, tc.data, 0o644); err != nil {
				t.Fatal(err)
			}
			err := checkFramework(path, watchOS, tc.simulator, "WatchLib.framework", watchOS.minimum, declared)
			if tc.reason == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.reason) {
				t.Fatalf("got %v, want %q", err, tc.reason)
			}
		})
	}

	// Simulator bundle writes Info.plist with WatchSimulator and ad-hoc signs; device bundle leaves it unsigned and packageWatchStoreIPA includes it.
	devBin := frameworkMachO(4, "26.0", install)
	simBin := frameworkMachO(9, "26.0", install)
	manifest := fmt.Sprintf(`version: 3
libraries:
  watchos:
    - name: WatchLib.framework
      path: lib/dev/WatchLib
      sha256: %s
      licenses: [legal/native.txt]
  watchos_simulator:
    - name: WatchLib.framework
      path: lib/sim/WatchLib
      sha256: %s
      licenses: [legal/native.txt]
`, nativeDigest(devBin), nativeDigest(simBin))
	p := v3Fixture(t, manifest, map[string]string{
		"lib/dev/WatchLib": string(devBin),
		"lib/sim/WatchLib": string(simBin),
	})

	// Simulator
	if _, err := p.collectLicenseNotices(t.Context(), "watchos_simulator", iosListEnv, []string{"nsgowatch"}, nil, ""); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(p.thirdPartyNotices, "native library WatchLib.framework") {
		t.Fatalf("watchos_simulator notices missing WatchLib.framework:\n%s", p.thirdPartyNotices)
	}
	simApp := filepath.Join(t.TempDir(), "Fixture.app")
	var signed []string
	ctx := withProcessRunner(t, func(_ context.Context, cmd processCommand) ([]byte, error) {
		signed = append(signed, cmd.name+" "+strings.Join(cmd.args, " "))
		return nil, nil
	})
	if err := addPackageFrameworks(ctx, p, watchOS, simApp, true); err != nil {
		t.Fatal(err)
	}
	simFW := filepath.Join(simApp, "Frameworks", "WatchLib.framework")
	if plist := readFrameworkPlist(t, simFW); fmt.Sprint(plist["CFBundleSupportedPlatforms"]) != "[WatchSimulator]" || plist["MinimumOSVersion"] != "26.0" {
		t.Fatalf("watchos_simulator Info.plist = %v", plist)
	}
	if want := []string{"codesign --force --sign - " + simFW}; !slices.Equal(signed, want) {
		t.Fatalf("watchos_simulator signed = %q, want %q", signed, want)
	}

	// Device + Watch Store IPA packaging
	if _, err := p.collectLicenseNotices(t.Context(), "watchos", iosListEnv, []string{"nsgowatch"}, nil, ""); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	watchApp := makeWatchFixtureApp(t, dir, p)
	signed = nil
	if err := addPackageFrameworks(ctx, p, watchOS, watchApp, false); err != nil {
		t.Fatal(err)
	}
	if len(signed) != 0 {
		t.Fatalf("watchos device signed ad hoc: %v", signed)
	}
	if plist := readFrameworkPlist(t, filepath.Join(watchApp, "Frameworks", "WatchLib.framework")); fmt.Sprint(plist["CFBundleSupportedPlatforms"]) != "[WatchOS]" {
		t.Fatalf("watchos device Info.plist = %v", plist)
	}
	iphonePlatform, watchSDK := makeFakeXcodePlatforms(t, []byte("thin-ios-stub"), []byte("watchkit-wk"))
	ipaCtx := withProcessRunner(t, func(_ context.Context, cmd processCommand) ([]byte, error) {
		switch cmd.name {
		case "xcrun":
			switch {
			case slices.Equal(cmd.args, []string{"--sdk", "iphoneos", "--show-sdk-platform-path"}):
				return []byte(iphonePlatform + "\n"), nil
			case slices.Equal(cmd.args, []string{"--sdk", "iphoneos", "--show-sdk-version"}):
				return []byte("27.2\n"), nil
			case slices.Equal(cmd.args, []string{"--sdk", "iphoneos", "--show-sdk-build-version"}):
				return []byte("24B8118\n"), nil
			case slices.Equal(cmd.args, []string{"--sdk", "watchos", "--show-sdk-path"}):
				return []byte(watchSDK + "\n"), nil
			}
		case "xcodebuild":
			return []byte("Xcode 27.2\nBuild version 27B52\n"), nil
		}
		return nil, nil
	})
	ipa, err := packageWatchStoreIPA(ipaCtx, p, watchApp, dir)
	if err != nil {
		t.Fatalf("packageWatchStoreIPA: %v", err)
	}
	ipaFiles, _ := readZipMap(t, ipa)
	if got := ipaFiles["Payload/Fixture.app/Watch/Fixture.app/Frameworks/WatchLib.framework/WatchLib"]; !bytes.Equal(got, devBin) {
		t.Fatalf("watch IPA missing WatchLib.framework binary: len=%d", len(got))
	}

	// WatchKitApp.framework collides with the nested <id>.watchkitapp bundle ID.
	collisionData := frameworkMachO(4, "26.0", "@rpath/WatchKitApp.framework/WatchKitApp")
	colliding := &project{
		Name: "Fixture",
		ID:   "dev.example.fixture",
		nativeLibraries: map[string][]nativeLibrary{
			"watchos": {makeEmbedNativeLib(t, t.TempDir(), "WatchKitApp.framework", "lib/WatchKitApp", collisionData)},
		},
	}
	if err := addPackageFrameworks(ctx, colliding, watchOS, t.TempDir(), false); err == nil || !strings.Contains(err.Error(), "dev.example.fixture.watchkitapp") {
		t.Fatalf("WatchKitApp.framework bundle ID collision = %v, want error", err)
	}

	// checkBuiltIOSCgoDeps checks watchOS executables too.
	cgoApp := filepath.Join(t.TempDir(), "Fixture.app")
	if err := os.MkdirAll(filepath.Join(cgoApp, "Frameworks"), 0o755); err != nil {
		t.Fatal(err)
	}
	watchExec := syntheticMachOExec(macho.CpuArm64, nil,
		machoTestLoad{name: "/usr/lib/libSystem.B.dylib"},
		machoTestLoad{name: "@rpath/WatchLib.framework/WatchLib"},
	)
	if err := os.WriteFile(filepath.Join(cgoApp, "Fixture"), watchExec, 0o755); err != nil {
		t.Fatal(err)
	}
	cgoProj := &project{Name: "Fixture", Release: true}
	if err := cgoProj.checkBuiltIOSCgoDeps("watchos", cgoApp); err == nil || !strings.Contains(err.Error(), "WatchLib.framework") {
		t.Fatalf("undeclared watchOS cgo framework = %v", err)
	}
	cgoProj.nativeLibraries = map[string][]nativeLibrary{"watchos": {{Name: "WatchLib.framework"}}}
	if err := cgoProj.checkBuiltIOSCgoDeps("watchos", cgoApp); err != nil {
		t.Fatalf("declared watchOS cgo framework failed: %v", err)
	}
}

func TestPackageNativesV3HarmonyOS(t *testing.T) {
	fullmatrix.Needs(t, "js/wasm")
	armELF := nativeELF(true)
	x64ELF := nativeELF(false)
	manifest := fmt.Sprintf(`version: 3
libraries:
  harmonyos_arm64:
    - name: libfixture.so
      path: lib/arm64/libfixture.so
      sha256: %s
      licenses: [legal/native.txt]
  harmonyos_x64:
    - name: libfixture.so
      path: lib/x64/libfixture.so
      sha256: %s
      licenses: [legal/native.txt]
`, nativeDigest(armELF), nativeDigest(x64ELF))

	p := v3Fixture(t, manifest, map[string]string{
		"lib/arm64/libfixture.so": string(armELF),
		"lib/x64/libfixture.so":   string(x64ELF),
	})
	p.Build.HarmonyosBundles = "padded"

	out := t.TempDir()
	site := filepath.Join(out, "web")
	if err := buildHarmony(t.Context(), p, site); err != nil {
		t.Fatalf("buildHarmony: %v", err)
	}
	hap, err := buildHarmonyHAP(t.Context(), p, out, site, 1)
	if err != nil {
		t.Fatalf("buildHarmonyHAP: %v", err)
	}
	zr, err := zip.OpenReader(hap)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	files := map[string][]byte{}
	methods := map[string]uint16{}
	for _, f := range zr.File {
		methods[f.Name] = f.Method
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		files[f.Name] = data
	}
	if !bytes.Equal(files["libs/arm64-v8a/libfixture.so"], armELF) {
		t.Fatalf("HAP libs/arm64-v8a/libfixture.so mismatch: len=%d", len(files["libs/arm64-v8a/libfixture.so"]))
	}
	if !bytes.Equal(files["libs/x86_64/libfixture.so"], x64ELF) {
		t.Fatalf("HAP libs/x86_64/libfixture.so mismatch: len=%d", len(files["libs/x86_64/libfixture.so"]))
	}
	if methods["libs/arm64-v8a/libfixture.so"] != zip.Store || methods["libs/x86_64/libfixture.so"] != zip.Store {
		t.Fatalf("HAP native library zip methods = %v, %v; want zip.Store", methods["libs/arm64-v8a/libfixture.so"], methods["libs/x86_64/libfixture.so"])
	}
	if notices := string(files["resources/rawfile/web/resources/"+noticesName]); !strings.Contains(notices, "native library libfixture.so") {
		t.Fatalf("HAP notices missing native library libfixture.so:\n%s", notices)
	}

	// Wrong ELF architecture is rejected.
	badArch := &project{
		nativeLibraries: map[string][]nativeLibrary{
			"harmonyos_arm64": {{
				Name:       "libfixture.so",
				Path:       "lib/x64/libfixture.so",
				SHA256:     nativeDigest(x64ELF),
				packageDir: filepath.Join(filepath.Dir(p.Dir), "dep"),
				owner:      "example.com/native",
			}},
		},
	}
	if _, err := badArch.harmonyNativeLibraries(t.Context()); err == nil || !strings.Contains(err.Error(), "not a shared library for harmonyos_arm64") {
		t.Fatalf("wrong harmonyos_arm64 arch: %v", err)
	}

	// Missing harmonyos_x64 in v3 manifest fails cleanly.
	missingX64 := v3Fixture(t, fmt.Sprintf("version: 3\nlibraries:\n  harmonyos_arm64:\n    - name: libfixture.so\n      path: lib/arm64/libfixture.so\n      sha256: %s\n      licenses: [legal/native.txt]\n", nativeDigest(armELF)), map[string]string{"lib/arm64/libfixture.so": string(armELF)})
	if _, err := missingX64.collectLicenseNotices(t.Context(), "harmonyos", []string{"GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0"}, []string{"nsgoharmony"}, nil, ""); err == nil || !strings.Contains(err.Error(), "has no harmonyos_x64 entry") {
		t.Fatalf("missing harmonyos_x64 entry: %v", err)
	}

	// Version 2 manifest packages nothing on harmonyos.
	v2 := v3Fixture(t, "version: 2\nlibraries:\n  linux_x64: []\n", nil)
	if _, err := v2.collectLicenseNotices(t.Context(), "harmonyos", []string{"GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0"}, []string{"nsgoharmony"}, nil, ""); err != nil {
		t.Fatalf("v2 manifest should not fail on harmonyos: %v", err)
	}
	if len(v2.nativeLibraries) != 0 {
		t.Fatalf("v2 manifest populated harmonyos libraries: %+v", v2.nativeLibraries)
	}
}

func TestPackageNativesV3WebAndMiniProgramExclusion(t *testing.T) {
	armELF := nativeELF(true)
	validV3 := fmt.Sprintf(`version: 3
libraries:
  android_arm64:
    - name: libfixture.so
      path: lib/libfixture.so
      sha256: %s
      licenses: [legal/native.txt]
`, nativeDigest(armELF))

	// Valid v3 manifest for native targets does not package anything or add native notices on web, mini programs or mini games.
	p := v3Fixture(t, validV3, map[string]string{"lib/libfixture.so": string(armELF)})
	wasmEnv := []string{"GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0"}
	for _, target := range []string{"web", "miniprogram_wechat", "miniprogram_qq", "miniprogram_alipay", "miniprogram_douyin", "minigame_wechat", "minigame_douyin"} {
		if _, err := p.collectLicenseNotices(t.Context(), target, wasmEnv, targetTags(target), nil, ""); err != nil {
			t.Fatalf("%s with valid native-only v3 manifest failed: %v", target, err)
		}
		if len(p.nativeLibraries) != 0 {
			t.Fatalf("%s packaged native libraries: %+v", target, p.nativeLibraries)
		}
		if strings.Contains(p.thirdPartyNotices, "native library") {
			t.Fatalf("%s included native library notices:\n%s", target, p.thirdPartyNotices)
		}
	}

	// A manifest that attempts to declare web or a mini program is rejected cleanly during those builds.
	for _, tc := range []struct {
		target      string
		manifestKey string
	}{
		{"web", "web"},
		{"miniprogram_wechat", "miniprogram_wechat"},
		{"minigame_wechat", "minigame_wechat"},
	} {
		t.Run("rejects/"+tc.target, func(t *testing.T) {
			bad := fmt.Sprintf("version: 3\nlibraries:\n  %s:\n    - name: libbad.so\n      path: lib/libbad.so\n      sha256: %s\n      licenses: [legal/native.txt]\n", tc.manifestKey, nativeDigest(armELF))
			q := v3Fixture(t, bad, map[string]string{"lib/libbad.so": string(armELF)})
			if _, err := q.collectLicenseNotices(t.Context(), tc.target, wasmEnv, targetTags(tc.target), nil, ""); err == nil || !strings.Contains(err.Error(), "web and mini-program builds cannot package native libraries") {
				t.Fatalf("%s accepted excluded native target: %v", tc.target, err)
			}
		})
	}

	// addTargetSlicesFor maps v3 targets accurately.
	for target, wantNativeTargets := range map[string][]string{
		"android_arm64":      {"android_arm64"},
		"android_x64":        {"android_x64"},
		"android_universal":  {"android_arm64", "android_x64"},
		"watchos":            {"watchos"},
		"watchos_simulator":  {"watchos_simulator"},
		"harmonyos":          {"harmonyos_arm64", "harmonyos_x64"},
		"web":                {"web"},
		"miniprogram_wechat": {"miniprogram_wechat"},
		"minigame_wechat":    {"minigame_wechat"},
	} {
		gotSlices, err := addTargetSlices(target)
		if err != nil {
			t.Fatalf("addTargetSlices(%q): %v", target, err)
		}
		var got []string
		for _, sl := range gotSlices {
			got = append(got, sl.nativeTarget)
		}
		if !slices.Equal(got, wantNativeTargets) {
			t.Errorf("addTargetSlices(%q) nativeTargets = %v, want %v", target, got, wantNativeTargets)
		}
	}
}

func makeMinimalJar(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("META-INF/MANIFEST.MF")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("Manifest-Version: 1.0\n")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

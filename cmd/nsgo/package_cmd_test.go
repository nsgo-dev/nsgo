package main

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"flag"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/authenticode"
	"github.com/nsgo-dev/nsgo/cmd/nsgo/windowsinstaller"
	"github.com/nsgo-dev/nsgo/internal/fullmatrix"
)

func writeTestICO(t *testing.T, path string) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	img.Set(0, 0, color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff})
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatal(err)
	}
	var ico bytes.Buffer
	binary.Write(&ico, binary.LittleEndian, [3]uint16{0, 1, 1})
	binary.Write(&ico, binary.LittleEndian, [4]uint8{32, 32, 0, 0})
	binary.Write(&ico, binary.LittleEndian, [2]uint16{1, 32})
	binary.Write(&ico, binary.LittleEndian, [2]uint32{uint32(pngBuf.Len()), 22})
	ico.Write(pngBuf.Bytes())
	if err := os.WriteFile(path, ico.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writePackageFixture(t *testing.T) (appDir, fromDir string) {
	t.Helper()
	root := t.TempDir()
	appDir = filepath.Join(root, "app")
	fromDir = filepath.Join(root, "payload")
	localesDir := filepath.Join(root, "locales")
	writeFiles(t, localesDir, map[string]string{
		"en.yaml":      "appName: Crychic\n",
		"zh-Hans.yaml": "appName: Crychic\n",
		"zh-Hant.yaml": "appName: Crychic\n",
	})
	writeFiles(t, appDir, map[string]string{
		"nsgo.yaml": "name: Crychic\nid: crychic.moe\ni18n:\n  dir: ../locales\n  source: en\nwindows:\n  publisher: Crychic Contributors\n  installer_icon: app.ico\n",
	})
	writeTestICO(t, filepath.Join(appDir, "app.ico"))
	writeFiles(t, fromDir, map[string]string{
		"crychic.exe":             "synthetic windows executable",
		"LICENSE":                 "AGPL-3.0-or-later",
		"THIRD_PARTY_NOTICES.txt": "notices",
	})
	return appDir, fromDir
}

func TestPackageCommandWindowsInstaller(t *testing.T) {
	fullmatrix.Needs(t, "windows/amd64")
	appDir, fromDir := writePackageFixture(t)
	// Packaging must work when outer Go tooling sets GOFLAGS=-mod=vendor and
	// when -from is read-only.
	t.Setenv("GOFLAGS", goFlagsWith("-mod=vendor"))
	if err := os.Chmod(fromDir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(fromDir, 0o755) })

	outPath := filepath.Join(t.TempDir(), "out", "crychic-setup.exe")
	fs := flag.NewFlagSet("package", flag.ContinueOnError)
	o := bindPackageFlags(fs)
	if err := fs.Parse([]string{
		"-target", "windows_x64",
		"-from", fromDir,
		"-exe", "crychic.exe",
		"-version", "canary-20261218.000000-abc1234",
		"-o", outPath,
	}); err != nil {
		t.Fatal(err)
	}
	got, err := packageCommand(t.Context(), appDir, o)
	if err != nil {
		t.Fatal(err)
	}
	if got != outPath {
		t.Fatalf("got path %q, want %q", got, outPath)
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	verifyInstallerPE(t, data)
	peFile, err := pe.NewFile(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	defer peFile.Close()
	if peFile.Machine != pe.IMAGE_FILE_MACHINE_AMD64 {
		t.Fatalf("machine %#x, want AMD64", peFile.Machine)
	}
	_, res := decodeResources(t, peFile, peFile.Section(".rsrc").VirtualAddress)
	if len(res[resourceKey{rtGroupIcon, iconGroupID, langEnUS}]) == 0 {
		t.Fatal("installer missing group icon 1")
	}
	if len(res[resourceKey{rtVersion, 1, 0x0804}]) == 0 || len(res[resourceKey{rtVersion, 1, 0x0404}]) == 0 {
		t.Fatal("installer missing Chinese version tables from i18n catalogs")
	}

	zr, closer, err := windowsinstaller.OpenPayload(outPath)
	if err != nil {
		t.Fatal(err)
	}
	defer closer.Close()
	names := map[string]bool{}
	for _, f := range zr.File {
		names[f.Name] = true
		if f.Name == "Uninstall.exe" {
			rc, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			uninstallData, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				t.Fatal(err)
			}
			verifyInstallerPE(t, uninstallData)
		}
	}
	for _, want := range []string{"crychic.exe", "LICENSE", "THIRD_PARTY_NOTICES.txt", "Uninstall.exe"} {
		if !names[want] {
			t.Errorf("payload missing %q", want)
		}
	}
}

func TestPackageCommandWindowsArm64AndReproducible(t *testing.T) {
	fullmatrix.Needs(t, "windows/arm64")
	appDir, fromDir := writePackageFixture(t)
	t.Setenv("SOURCE_DATE_EPOCH", "1700000000")
	out1 := filepath.Join(t.TempDir(), "setup.exe")
	out2 := filepath.Join(t.TempDir(), "setup.exe")

	build := func(out string) []byte {
		fs := flag.NewFlagSet("package", flag.ContinueOnError)
		o := bindPackageFlags(fs)
		if err := fs.Parse([]string{
			"-target", "windows_arm64",
			"-from", fromDir,
			"-exe", "crychic.exe",
			"-version", "1.0.0",
			"-o", out,
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := packageCommand(t.Context(), appDir, o); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}

	a := build(out1)
	// Change payload file mtime between runs; SOURCE_DATE_EPOCH must keep output identical.
	later := time.Unix(1800000000, 0)
	if err := os.Chtimes(filepath.Join(fromDir, "crychic.exe"), later, later); err != nil {
		t.Fatal(err)
	}
	b := build(out2)
	if !bytes.Equal(a, b) {
		t.Fatal("outputs with identical SOURCE_DATE_EPOCH and basename differ")
	}
	peFile, err := pe.NewFile(bytes.NewReader(a))
	if err != nil {
		t.Fatal(err)
	}
	defer peFile.Close()
	if peFile.Machine != pe.IMAGE_FILE_MACHINE_ARM64 {
		t.Fatalf("machine %#x, want ARM64", peFile.Machine)
	}
}

func TestPackageCommandValidation(t *testing.T) {
	appDir, fromDir := writePackageFixture(t)
	regularFile := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(regularFile, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		opts packageOptions
		want string
	}{
		{name: "missing from", opts: packageOptions{target: "windows_x64"}, want: "-from is required"},
		{name: "from not dir", opts: packageOptions{target: "windows_x64", from: regularFile}, want: "not a directory"},
		{name: "unsupported target", opts: packageOptions{target: "linux_x64", from: fromDir}, want: "not supported"},
		{name: "exe with slash", opts: packageOptions{target: "windows_x64", from: fromDir, exe: "sub/app.exe"}, want: "must be a filename"},
		{name: "missing exe", opts: packageOptions{target: "windows_x64", from: fromDir, exe: "missing.exe"}, want: "no application executable"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := packageCommand(t.Context(), appDir, &tc.opts)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got err %v, want substring %q", err, tc.want)
			}
		})
	}

	t.Run("invalid SOURCE_DATE_EPOCH", func(t *testing.T) {
		t.Setenv("SOURCE_DATE_EPOCH", "not-a-number")
		_, err := packageCommand(t.Context(), appDir, &packageOptions{
			target: "windows_x64",
			from:   fromDir,
			exe:    "crychic.exe",
			out:    filepath.Join(t.TempDir(), "setup.exe"),
		})
		if err == nil || !strings.Contains(err.Error(), "SOURCE_DATE_EPOCH") {
			t.Fatalf("got err %v, want SOURCE_DATE_EPOCH error", err)
		}
	})
}

// readPayload returns the files an installer's payload holds by name.
func readPayload(t *testing.T, setup string) map[string][]byte {
	t.Helper()
	zr, closer, err := windowsinstaller.OpenPayload(setup)
	if err != nil {
		t.Fatal(err)
	}
	defer closer.Close()
	files := map[string][]byte{}
	for _, f := range zr.File {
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
	return files
}

// With signing configured, nsgo package signs the app's programs as nsgo build does, in a copy that leaves -from untouched, and an installer written into -from stays out of the next one's payload.
func TestPackageCommandSignsPrograms(t *testing.T) {
	image := buildTestPE(t)
	appDir, fromDir := writePackageFixture(t)
	writeFiles(t, fromDir, map[string]string{
		"crychic.exe":    string(image),
		"lib/native.dll": string(image),
	})
	cert := filepath.Join(t.TempDir(), "release.p12")
	writeTestCertificate(t, cert, testWindowsKey(t))
	config := filepath.Join(appDir, "nsgo.yaml")
	data, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, []byte("sign:\n  certificate: "+cert+"\n  timestamp_url: none\n")...)
	if err := os.WriteFile(config, data, 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("SOURCE_DATE_EPOCH", "")
	if runtime.GOOS != "windows" {
		// A read-only program, as a Nix store holds, keeps its mode though signing has to write it.
		if err := os.Chmod(filepath.Join(fromDir, "crychic.exe"), 0o555); err != nil {
			t.Fatal(err)
		}
	}
	modified := time.Date(2025, 5, 6, 7, 8, 10, 0, time.UTC)
	for _, name := range []string{"crychic.exe", "lib/native.dll"} {
		if err := os.Chtimes(filepath.Join(fromDir, name), modified, modified); err != nil {
			t.Fatal(err)
		}
	}

	out := filepath.Join(fromDir, "dist", "crychic-setup.exe")
	run := func() {
		t.Helper()
		_, err := packageCommand(t.Context(), appDir, &packageOptions{target: "windows_x64", from: fromDir, exe: "crychic.exe", out: out})
		if err != nil {
			t.Fatal(err)
		}
	}
	run()
	run()

	setup, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !authenticode.Signed(setup) {
		t.Error("the setup program is unsigned")
	}
	payload := readPayload(t, out)
	for _, name := range []string{"crychic.exe", "lib/native.dll", "Uninstall.exe"} {
		if !authenticode.Signed(payload[name]) {
			t.Errorf("payload %s is unsigned", name)
		}
	}
	for name := range payload {
		if strings.HasPrefix(name, "dist/") {
			t.Errorf("payload holds the previous installer %s", name)
		}
	}
	// The setup embeds its manifest's JSON, whose Dirs lists the directories it creates: lib, without the dist that held only the previous installer.
	if !bytes.Contains(setup, []byte(`"Dirs":["lib"]`)) {
		t.Error("the setup's manifest does not list exactly -from's lib directory")
	}
	zr, closer, err := windowsinstaller.OpenPayload(out)
	if err != nil {
		t.Fatal(err)
	}
	defer closer.Close()
	for _, f := range zr.File {
		if f.Name == "Uninstall.exe" {
			continue
		}
		info, err := os.Stat(filepath.Join(fromDir, filepath.FromSlash(f.Name)))
		if err != nil {
			t.Fatal(err)
		}
		if f.Modified.Unix() != info.ModTime().Unix() || f.Mode() != info.Mode() {
			t.Errorf("payload %s has time %v and mode %v, want -from's %v and %v", f.Name, f.Modified, f.Mode(), info.ModTime(), info.Mode())
		}
	}
	for _, name := range []string{"crychic.exe", "lib/native.dll"} {
		data, err := os.ReadFile(filepath.Join(fromDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(data, image) {
			t.Errorf("-from's %s was changed", name)
		}
	}
}

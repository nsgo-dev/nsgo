package main

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestWindowsReservedDeviceNames(t *testing.T) {
	for _, reserved := range []string{
		"CON", "con", "PRN", "AUX", "NUL", "nul.exe", "aux.v2",
		"CONIN$", "conout$.log",
		"COM1", "com9", "Com1 .txt", "LPT1", "lpt9.dat",
		"COM¹", "com²", "COM³.txt", "LPT¹", "lpt².bin", "LPT³",
	} {
		if !isWindowsReservedDeviceName(reserved) {
			t.Errorf("isWindowsReservedDeviceName(%q) = false, want true", reserved)
		}
	}
	for _, ok := range []string{
		"Console", "COM10", "COM0", "LPT0", "LPT10", "null", "auxiliary", "App.exe", "normal.txt",
	} {
		if isWindowsReservedDeviceName(ok) {
			t.Errorf("isWindowsReservedDeviceName(%q) = true, want false", ok)
		}
	}
}

func TestWindowsPackagedPathsRejectReservedNames(t *testing.T) {
	for _, bad := range []string{
		"NUL", "NUL.exe", "con.txt", "dir/aux.v2", "sub/COM1/file.txt",
		"lpt¹.dat", "CONIN$", "dir./file.txt", "dir /file.txt", "file.", "file ",
		"bad:name.txt", "bad?.txt", "bad*.txt",
	} {
		if err := validateWindowsPath(bad); err == nil {
			t.Errorf("validateWindowsPath(%q) = nil, want error", bad)
		}
	}
	for _, good := range []string{"App.exe", "fonts/a$b.ttf", "resources/Console.txt", "COM10.dll", "a/b/file.tar.gz"} {
		if err := validateWindowsPath(good); err != nil {
			t.Errorf("validateWindowsPath(%q) = %v, want nil", good, err)
		}
	}
}

func TestWindowsPackagingRefusesReservedDeviceNames(t *testing.T) {
	t.Run("compileWindowsExe refuses reserved app name", func(t *testing.T) {
		for _, name := range []string{"NUL", "con", "aux.v2", "Com1", "LPT¹", "App.", "App ", "My:App"} {
			p := &project{Dir: t.TempDir(), Name: name, ID: "dev.example.app", Version: "1.0.0"}
			if _, err := compileWindowsExe(t.Context(), p, t.TempDir(), "amd64"); err == nil {
				t.Errorf("compileWindowsExe accepted app name %q", name)
			}
		}
	})

	t.Run("windowsInstallerPlan refuses reserved payload files", func(t *testing.T) {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{"App.exe": "exe", "sub/NUL.txt": "bad"})
		p := &project{Dir: dir, Name: "App", ID: "dev.example.app", Version: "1.0.0"}
		if _, err := windowsInstallerPlan(t.Context(), p, dir, "x64"); err == nil || !strings.Contains(err.Error(), "reserved Windows device name") {
			t.Fatalf("windowsInstallerPlan error = %v, want reserved device name error", err)
		}
	})

	t.Run("packageCommand refuses reserved -exe and payload", func(t *testing.T) {
		appDir, fromDir := writePackageFixture(t)
		_, err := packageCommand(t.Context(), appDir, &packageOptions{target: "windows_x64", from: fromDir, exe: "NUL.exe"})
		if err == nil || !strings.Contains(err.Error(), "reserved Windows device name") {
			t.Fatalf("packageCommand -exe NUL.exe error = %v", err)
		}
		badFrom := t.TempDir()
		writeFiles(t, badFrom, map[string]string{"crychic.exe": "exe", "CON/data.txt": "bad"})
		_, err = packageCommand(t.Context(), appDir, &packageOptions{target: "windows_x64", from: badFrom, exe: "crychic.exe"})
		if err == nil || !strings.Contains(err.Error(), "reserved Windows device name") {
			t.Fatalf("packageCommand reserved dir error = %v", err)
		}
	})

	t.Run("buildMSIX refuses reserved payload names and case collisions", func(t *testing.T) {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{"App.exe": "exe", "assets/aux.v2": "bad"})
		p := &project{Dir: dir, Name: "App", ID: "dev.example.app", Version: "1.0.0"}
		if _, err := buildMSIX(t.Context(), p, dir, "amd64"); err == nil || !strings.Contains(err.Error(), "reserved Windows device name") {
			t.Fatalf("buildMSIX reserved file error = %v", err)
		}

		// Case-insensitive collision on case-sensitive filesystems.
		colliding := t.TempDir()
		writeFiles(t, colliding, map[string]string{"App.exe": "exe", "Readme.txt": "a"})
		if err := os.WriteFile(filepath.Join(colliding, "readme.txt"), []byte("b"), 0o644); err != nil {
			t.Fatal(err)
		}
		entries, err := os.ReadDir(colliding)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) == 3 {
			if _, err := buildMSIX(t.Context(), p, colliding, "amd64"); err == nil || !strings.Contains(err.Error(), "collide on Windows") {
				t.Fatalf("buildMSIX case collision error = %v", err)
			}
		}
	})

	t.Run("releaseWindowsPortable uses safe stem for reserved app name", func(t *testing.T) {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{"_NUL.exe": "exe"})
		p := &project{Dir: dir, Name: "NUL", ID: "dev.example.app", Version: "1.0.0"}
		p.Build.Output = t.TempDir()
		if err := os.MkdirAll(p.releaseDir(), 0o755); err != nil {
			t.Fatal(err)
		}
		got, err := releaseWindowsPortable(p, dir, "x64")
		if err != nil {
			t.Fatalf("releaseWindowsPortable: %v", err)
		}
		if _, err := os.Stat(got); err != nil {
			t.Fatalf("portable release missing at %s: %v", got, err)
		}
	})
}

func TestMSIXIdentityAndPublisherLimits(t *testing.T) {
	// Long ID with a dot right at byte 50 trims the trailing dot instead of emitting an invalid identity.
	longID := strings.Repeat("a", 49) + ".rest"
	p := &project{Name: "My App", ID: longID, Version: "1.0.0"}
	id, err := msixIdentityName(p)
	if err != nil {
		t.Fatalf("long ID failed: %v", err)
	}
	if len(id) != 49 || strings.HasSuffix(id, ".") {
		t.Fatalf("trimmed identity = %q", id)
	}

	// Reserved or malformed explicit/derived identities are refused.
	for _, tc := range []struct {
		name     string
		id       string
		explicit string
	}{
		{"too short derived", "ab", ""},
		{"reserved derived CON", "CON", ""},
		{"reserved derived segment", "com1.example", ""},
		{"reserved derived NUL segment", "dev.nul.app", ""},
		{"reserved punycode", "xn--example", ""},
		{"explicit too short", "dev.example.app", "ab"},
		{"explicit too long", "dev.example.app", strings.Repeat("a", 51)},
		{"explicit trailing dot", "dev.example.app", "dev.example."},
		{"explicit leading dot", "dev.example.app", ".dev.example"},
		{"explicit empty segment", "dev.example.app", "dev..example"},
		{"explicit invalid char", "dev.example.app", "dev_example"},
		{"explicit reserved NUL", "dev.example.app", "NUL"},
		{"explicit reserved LPT9", "dev.example.app", "app.LPT9"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := &project{Name: "My App", ID: tc.id, Version: "1.0.0"}
			p.Windows.Store.Identity = tc.explicit
			if _, err := msixManifest(p, "amd64"); err == nil {
				t.Errorf("msixManifest accepted identity id=%q explicit=%q", tc.id, tc.explicit)
			}
			if _, err := msixResourceFiles(p, testIcon(32)); err == nil {
				t.Errorf("msixResourceFiles accepted identity id=%q explicit=%q", tc.id, tc.explicit)
			}
		})
	}

	// Invalid Publisher and PublisherDisplayName are refused.
	for _, pub := range []string{"NotADN", "=NoKey", "CN=", "CN=" + strings.Repeat("a", 8190)} {
		p := &project{Name: "My App", ID: "dev.example.app", Version: "1.0.0"}
		p.Windows.Store.Publisher = pub
		if _, err := msixManifest(p, "amd64"); err == nil {
			t.Errorf("msixManifest accepted publisher %q", pub)
		}
	}
	pOver := &project{Name: "My App", ID: "dev.example.app", Version: "1.0.0"}
	pOver.Windows.Store.PublisherName = strings.Repeat("a", 257)
	if _, err := msixManifest(pOver, "amd64"); err == nil {
		t.Error("msixManifest accepted 257-character PublisherDisplayName")
	}
}

func TestMSIXProtocolLimits(t *testing.T) {
	// Boundary lengths: 2 and 39 characters are valid.
	p := &project{Name: "My App", ID: "dev.example.app", Version: "1.0.0", URLSchemes: []string{"ab", strings.Repeat("a", 39)}}
	if _, err := msixManifest(p, "amd64"); err != nil {
		t.Fatalf("valid boundary schemes failed: %v", err)
	}

	for _, schemes := range [][]string{
		{"a"},
		{strings.Repeat("a", 40)},
		{"1bad"},
		{"my app"},
		{"myapp", "MYAPP"},
		{"shell"},
		{"search-ms"},
		{"vbscript"},
		{"ms-settings"},
		{"windows.app"},
		{"bingmaps"},
		{"mailto"},
	} {
		p := &project{Name: "My App", ID: "dev.example.app", Version: "1.0.0", URLSchemes: schemes}
		if _, err := msixManifest(p, "amd64"); err == nil {
			t.Errorf("msixManifest accepted invalid schemes %v", schemes)
		}
	}
}

func TestMSIXFileTypeLimitsAndWarnings(t *testing.T) {
	longValid := strings.Repeat("x", 63)
	longInvalid := strings.Repeat("y", 64)
	longTypeName := strings.Repeat("LongTypeName", 7) // 84 chars
	p := &project{
		Name:    "My App",
		ID:      "dev.example.app",
		Version: "1.0.0",
		FileTypes: []fileType{
			{Name: "Video & Audio", Extensions: []string{"mp4", "MOV", longValid}},
			{Name: "video-audio", Extensions: []string{"mkv"}},
			{Name: "Plain Text", Extensions: []string{"txt", "TXT"}},
			{Name: "Duplicate Only", Extensions: []string{"txt"}},
			{Name: "Archive", Extensions: []string{"tar.gz", "foo.", longInvalid, "tgz"}},
			{Name: longTypeName, Extensions: []string{"aaa"}},
			{Name: longTypeName + "!", Extensions: []string{"bbb"}},
		},
	}
	var warnings []string
	data, err := msixManifestWithWarn(p, "amd64", func(msg string) { warnings = append(warnings, msg) })
	if err != nil {
		t.Fatalf("msixManifestWithWarn failed: %v", err)
	}

	var parsed struct {
		Extensions []struct {
			Category string `xml:"Category,attr"`
			Assoc    struct {
				Name        string   `xml:"Name,attr"`
				DisplayName string   `xml:"DisplayName"`
				FileTypes   []string `xml:"SupportedFileTypes>FileType"`
			} `xml:"FileTypeAssociation"`
		} `xml:"Applications>Application>Extensions>Extension"`
	}
	if err := xml.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("invalid MSIX XML: %v\n%s", err, data)
	}
	type gotAssoc struct {
		name, display string
		exts          []string
	}
	var assocs []gotAssoc
	for _, ext := range parsed.Extensions {
		if ext.Category == "windows.fileTypeAssociation" {
			assocs = append(assocs, gotAssoc{ext.Assoc.Name, ext.Assoc.DisplayName, ext.Assoc.FileTypes})
		}
	}
	// Duplicate Only must be omitted completely because all its extensions were already declared.
	if len(assocs) != 6 {
		t.Fatalf("got %d associations: %+v", len(assocs), assocs)
	}
	if assocs[0].name != "videoaudio" || !slices.Equal(assocs[0].exts, []string{".mp4", ".mov", "." + longValid}) {
		t.Errorf("assoc[0] = %+v", assocs[0])
	}
	if assocs[1].name != "videoaudio2" || !slices.Equal(assocs[1].exts, []string{".mkv"}) {
		t.Errorf("assoc[1] = %+v", assocs[1])
	}
	if assocs[2].name != "plaintext" || !slices.Equal(assocs[2].exts, []string{".txt"}) {
		t.Errorf("assoc[2] = %+v", assocs[2])
	}
	if assocs[3].name != "archive" || !slices.Equal(assocs[3].exts, []string{".tgz"}) {
		t.Errorf("assoc[3] = %+v", assocs[3])
	}
	if len(assocs[4].name) != 64 || len(assocs[5].name) != 64 || assocs[4].name == assocs[5].name || !strings.HasSuffix(assocs[5].name, "2") {
		t.Errorf("long association names = %q (%d), %q (%d)", assocs[4].name, len(assocs[4].name), assocs[5].name, len(assocs[5].name))
	}
	// 5 warnings: duplicate TXT in Plain Text, duplicate txt in Duplicate Only, tar.gz, foo., and 64-char ext in Archive.
	if len(warnings) != 5 {
		t.Fatalf("got %d warnings: %v", len(warnings), warnings)
	}
	for _, sub := range []string{".TXT", "Duplicate Only", ".tar.gz", ".foo.", "." + longInvalid} {
		if !slices.ContainsFunc(warnings, func(w string) bool { return strings.Contains(w, sub) }) {
			t.Errorf("missing warning mentioning %q in %v", sub, warnings)
		}
	}

	// DisplayName exceeding 256 characters fails.
	pBad := &project{
		Name:      "My App",
		ID:        "dev.example.app",
		Version:   "1.0.0",
		FileTypes: []fileType{{Name: strings.Repeat("a", 257), Extensions: []string{"doc"}}},
	}
	if _, err := msixManifest(pBad, "amd64"); err == nil {
		t.Error("msixManifest accepted 257-character FileTypeAssociation DisplayName")
	}
}

func TestOutputStemSanitizesUnsafeAndReservedNames(t *testing.T) {
	for _, tc := range []struct {
		name, want string
	}{
		{"My App", "My App"},
		{"C:escape", "Cescape"},
		{"NUL", "_NUL"},
		{"Com1", "_Com1"},
		{"aux.v2", "_aux.v2"},
		{"Console", "Console"},
		{"COM10", "COM10"},
		{"AC DC: Live..", "AC DC Live"},
		{"My?App", "MyApp"},
		{"...", "App"},
		{":::", "App"},
		{"..", "App"},
		{"", "App"},
		{"a/b\\c\x00d", "abcd"},
	} {
		if got := outputStem(tc.name); got != tc.want {
			t.Errorf("outputStem(%q) = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestCrossPlatformOutputPathsUseSafeStem(t *testing.T) {
	for _, tc := range []struct {
		name, stem string
	}{
		{"AC DC: Live..", "AC DC Live"},
		{"NUL", "_NUL"},
		{"My?App", "MyApp"},
		{"My App", "My App"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := t.TempDir()
			p := &project{Dir: t.TempDir(), Name: tc.name, ID: "dev.example.app", Version: "1.0.0"}
			p.Build.Output = out

			if got, want := p.packageDir("web"), filepath.Join(out, tc.stem+"-1.0.0-web"); got != want {
				t.Errorf("packageDir(web) = %q, want %q", got, want)
			}
			if got, want := tuiBinary(p, out, "tui_windows_x64"), filepath.Join(out, tc.stem+".exe"); got != want {
				t.Errorf("tuiBinary(windows) = %q, want %q", got, want)
			}
			if got, want := tuiBinary(p, out, "tui_linux_x64"), filepath.Join(out, tc.stem); got != want {
				t.Errorf("tuiBinary(linux) = %q, want %q", got, want)
			}

			// Windows installer keeps display name in Name and uses safe stem for Exe.
			winDir := t.TempDir()
			writeFiles(t, winDir, map[string]string{tc.stem + ".exe": "exe"})
			plan, err := windowsInstallerPlan(t.Context(), p, winDir, "x64")
			if err != nil {
				t.Fatalf("windowsInstallerPlan: %v", err)
			}
			if plan.Name != tc.name || plan.Exe != tc.stem+".exe" {
				t.Errorf("windowsInstallerPlan Name=%q Exe=%q, want Name=%q Exe=%q", plan.Name, plan.Exe, tc.name, tc.stem+".exe")
			}

			// MSIX manifest uses safe stem for Executable while accepting the display name.
			manifest, err := msixManifest(p, "amd64")
			if err != nil {
				t.Fatalf("msixManifest: %v", err)
			}
			if !strings.Contains(string(manifest), `Executable="`+tc.stem+`.exe"`) {
				t.Errorf("msixManifest missing safe Executable %q:\n%s", tc.stem+".exe", manifest)
			}

			// Linux desktop entry keeps display name in Name= and uses safe stem in Exec=.
			linuxDir := t.TempDir()
			writeFiles(t, linuxDir, map[string]string{tc.stem: "bin"})
			if err := writeLinuxIcon(p, linuxDir); err != nil {
				t.Fatalf("writeLinuxIcon: %v", err)
			}
			desktopBytes, err := os.ReadFile(filepath.Join(linuxDir, p.ID+".desktop"))
			if err != nil {
				t.Fatal(err)
			}
			desktop := string(desktopBytes)
			if !strings.Contains(desktop, "Name="+tc.name+"\n") {
				t.Errorf("desktop missing display Name=%q:\n%s", tc.name, desktop)
			}
			if !strings.Contains(desktop, `Exec="`+tc.stem+`"`) {
				t.Errorf("desktop missing safe Exec=%q:\n%s", tc.stem, desktop)
			}

			// AppImage AppRun links to the safe stem.
			entries, err := appDirEntries(p, linuxDir)
			if err != nil {
				t.Fatalf("appDirEntries: %v", err)
			}
			foundAppRun := false
			for _, e := range entries {
				if e.name == "AppRun" {
					foundAppRun = true
					if e.link != tc.stem {
						t.Errorf("AppRun link = %q, want %q", e.link, tc.stem)
					}
				}
			}
			if !foundAppRun {
				t.Error("appDirEntries missing AppRun")
			}
		})
	}
}

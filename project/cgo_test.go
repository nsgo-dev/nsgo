package project_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/project"
	"github.com/nsgo-dev/nsgo/targets"
)

func TestBuildCgoDefaultsAndBooleans(t *testing.T) {
	for _, tc := range []struct {
		name      string
		yaml      string
		wantAll   bool
		wantMac   bool
		wantWin   bool
		wantLinux bool
		wantAnd   bool
		wantTUI   bool
	}{
		{
			name: "omitted",
			yaml: "name: App\n",
		},
		{
			name: "null",
			yaml: "name: App\nbuild:\n  cgo: null\n",
		},
		{
			name: "false",
			yaml: "name: App\nbuild:\n  cgo: false\n",
		},
		{
			name:      "true",
			yaml:      "name: App\nbuild:\n  cgo: true\n",
			wantAll:   true,
			wantMac:   true,
			wantWin:   true,
			wantLinux: true,
			wantAnd:   true,
			wantTUI:   true,
		},
		{
			name: "empty list",
			yaml: "name: App\nbuild:\n  cgo: []\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeYAML(t, dir, tc.yaml)
			cfg, err := project.Load(dir)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if cfg.Build.Cgo.All != tc.wantAll {
				t.Errorf("Build.Cgo.All = %v, want %v", cfg.Build.Cgo.All, tc.wantAll)
			}
			for _, target := range []string{"macos_arm64", "macos_x64", "macos_universal"} {
				if got := cfg.CgoEnabled(target); got != tc.wantMac {
					t.Errorf("CgoEnabled(%q) = %v, want %v", target, got, tc.wantMac)
				}
			}
			for _, target := range []string{"windows_arm64", "windows_x64"} {
				if got := cfg.CgoEnabled(target); got != tc.wantWin {
					t.Errorf("CgoEnabled(%q) = %v, want %v", target, got, tc.wantWin)
				}
			}
			for _, target := range []string{"linux_arm64", "linux_x64"} {
				if got := cfg.CgoEnabled(target); got != tc.wantLinux {
					t.Errorf("CgoEnabled(%q) = %v, want %v", target, got, tc.wantLinux)
				}
			}
			for _, target := range []string{"android_arm64", "android_universal"} {
				if got := cfg.CgoEnabled(target); got != tc.wantAnd {
					t.Errorf("CgoEnabled(%q) = %v, want %v", target, got, tc.wantAnd)
				}
			}
			for _, target := range []string{"tui_macos_arm64", "tui_macos_x64", "tui_windows_arm64", "tui_windows_x64", "tui_linux_arm64", "tui_linux_x64"} {
				if got := cfg.CgoEnabled(target); got != tc.wantTUI {
					t.Errorf("CgoEnabled(%q) = %v, want %v", target, got, tc.wantTUI)
				}
			}
			// Inherently cgo targets are always enabled; Wasm targets are never enabled.
			for _, target := range []string{"ios", "ios_simulator", "tvos", "tvos_simulator", "watchos", "watchos_simulator", "android_x64"} {
				if !cfg.CgoEnabled(target) {
					t.Errorf("CgoEnabled(%q) = false, want true", target)
				}
			}
			for _, target := range []string{"web", "harmonyos", "miniprogram_wechat", "miniprogram_qq", "miniprogram_alipay", "miniprogram_douyin", "minigame_wechat", "minigame_douyin"} {
				if cfg.CgoEnabled(target) {
					t.Errorf("CgoEnabled(%q) = true, want false", target)
				}
			}
		})
	}
}

func TestBuildCgoTargetListsAndGroups(t *testing.T) {
	for _, tc := range []struct {
		name        string
		yaml        string
		wantTargets []string
		wantEnabled []string
		wantOff     []string
	}{
		{
			name:        "macos group",
			yaml:        "name: App\nbuild:\n  cgo: [macos]\n",
			wantTargets: []string{"macos_arm64", "macos_x64"},
			wantEnabled: []string{"macos_arm64", "macos_x64", "macos_universal"},
			wantOff:     []string{"windows_x64", "linux_x64", "android_arm64", "tui_macos_arm64", "web"},
		},
		{
			name:        "macos_universal",
			yaml:        "name: App\nbuild:\n  cgo: [macos_universal]\n",
			wantTargets: []string{"macos_universal"},
			wantEnabled: []string{"macos_arm64", "macos_x64", "macos_universal"},
			wantOff:     []string{"windows_x64", "linux_x64", "android_arm64"},
		},
		{
			name:        "single macos arch",
			yaml:        "name: App\nbuild:\n  cgo: [macos_arm64]\n",
			wantTargets: []string{"macos_arm64"},
			wantEnabled: []string{"macos_arm64"},
			wantOff:     []string{"macos_x64", "macos_universal", "windows_x64"},
		},
		{
			name:        "windows and linux groups",
			yaml:        "name: App\nbuild:\n  cgo: [windows, linux]\n",
			wantTargets: []string{"windows_arm64", "windows_x64", "linux_arm64", "linux_x64"},
			wantEnabled: []string{"windows_arm64", "windows_x64", "linux_arm64", "linux_x64"},
			wantOff:     []string{"macos_arm64", "android_arm64"},
		},
		{
			name:        "android group",
			yaml:        "name: App\nbuild:\n  cgo: [android]\n",
			wantTargets: []string{"android_arm64"},
			wantEnabled: []string{"android_arm64", "android_x64", "android_universal"},
			wantOff:     []string{"macos_arm64", "linux_x64"},
		},
		{
			name:        "tui group",
			yaml:        "name: App\nbuild:\n  cgo: [tui]\n",
			wantTargets: []string{"tui_macos_arm64", "tui_macos_x64", "tui_windows_arm64", "tui_windows_x64", "tui_linux_arm64", "tui_linux_x64"},
			wantEnabled: []string{"tui_macos_arm64", "tui_linux_x64", "tui_windows_x64"},
			wantOff:     []string{"macos_arm64", "linux_x64", "windows_x64"},
		},
		{
			name:        "deduplicated and inherently cgo targets accepted",
			yaml:        "name: App\nbuild:\n  cgo: [macos_arm64, macos_arm64, ios, android_x64]\n",
			wantTargets: []string{"macos_arm64", "ios", "android_x64"},
			wantEnabled: []string{"macos_arm64", "ios", "android_x64"},
			wantOff:     []string{"macos_x64", "android_arm64"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeYAML(t, dir, tc.yaml)
			cfg, err := project.Load(dir)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if !slices.Equal(cfg.Build.Cgo.Targets, tc.wantTargets) {
				t.Errorf("Build.Cgo.Targets = %v, want %v", cfg.Build.Cgo.Targets, tc.wantTargets)
			}
			for _, target := range tc.wantEnabled {
				if !cfg.CgoEnabled(target) {
					t.Errorf("CgoEnabled(%q) = false, want true", target)
				}
			}
			for _, target := range tc.wantOff {
				if cfg.CgoEnabled(target) {
					t.Errorf("CgoEnabled(%q) = true, want false", target)
				}
			}
		})
	}
}

func TestBuildCgoTrueWithWebInBuildTargets(t *testing.T) {
	dir := t.TempDir()
	writeYAML(t, dir, "name: App\nbuild:\n  targets: [macos, web]\n  cgo: true\n")
	cfg, err := project.Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.CgoEnabled("macos_arm64") || !cfg.CgoEnabled("macos_x64") {
		t.Fatal("expected macOS targets to have cgo enabled")
	}
	if cfg.CgoEnabled("web") {
		t.Fatal("expected web to keep cgo disabled under build.cgo: true")
	}
}

func TestBuildCgoValidationErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		yaml string
		want string
	}{
		{
			name: "scalar string",
			yaml: "name: App\nbuild:\n  cgo: macos\n",
			want: "build.cgo must be true, false or a list of targets",
		},
		{
			name: "scalar int",
			yaml: "name: App\nbuild:\n  cgo: 1\n",
			want: "build.cgo must be true, false or a list of targets",
		},
		{
			name: "mapping",
			yaml: "name: App\nbuild:\n  cgo:\n    macos: true\n",
			want: "build.cgo must be true, false or a list of targets",
		},
		{
			name: "non-string list entry",
			yaml: "name: App\nbuild:\n  cgo: [true]\n",
			want: "build.cgo entries must be target names",
		},
		{
			name: "unknown target",
			yaml: "name: App\nbuild:\n  cgo: [freebsd_x64]\n",
			want: `unknown target "freebsd_x64"`,
		},
		{
			name: "web rejected",
			yaml: "name: App\nbuild:\n  cgo: [web]\n",
			want: `target "web" does not support cgo`,
		},
		{
			name: "harmonyos rejected",
			yaml: "name: App\nbuild:\n  cgo: [harmonyos]\n",
			want: `target "harmonyos" does not support cgo`,
		},
		{
			name: "miniprogram rejected",
			yaml: "name: App\nbuild:\n  cgo: [miniprogram]\n",
			want: `does not support cgo`,
		},
		{
			name: "minigame rejected",
			yaml: "name: App\nbuild:\n  cgo: [minigame_wechat]\n",
			want: `target "minigame_wechat" does not support cgo`,
		},
		{
			name: "all group rejected because it includes web",
			yaml: "name: App\nbuild:\n  cgo: [all]\n",
			want: `build.cgo: true`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeYAML(t, dir, tc.yaml)
			if _, err := project.Load(dir); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Load() error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestBuildCgoCoversAllKnownTargets(t *testing.T) {
	dir := t.TempDir()
	writeYAML(t, dir, "name: App\nbuild:\n  cgo: true\n")
	cfg, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range targets.Names() {
		wasm := target == "web" || target == "harmonyos" || strings.HasPrefix(target, "miniprogram_") || strings.HasPrefix(target, "minigame_")
		if got := cfg.CgoEnabled(target); got == wasm {
			t.Errorf("CgoEnabled(%q) = %v under build.cgo: true, want %v", target, got, !wasm)
		}
	}
}

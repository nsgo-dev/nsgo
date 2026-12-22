package project_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/project"
)

func loadLinuxDesktopYAML(t *testing.T, desktopYAML string) (*project.Config, error) {
	t.Helper()
	dir := t.TempDir()
	content := "name: Terminal\nid: dev.example.terminal\nversion: 1.0.0\nlinux:\n  desktop:\n" + desktopYAML
	if err := os.WriteFile(filepath.Join(dir, "nsgo.yaml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return project.Load(dir)
}

func TestLinuxDesktopValidKeys(t *testing.T) {
	cfg, err := loadLinuxDesktopYAML(t, `    X-TerminalArgExec: "-e"
    X-TerminalArgDir: "--working-directory="
    X-TerminalArgAppId: ""
    Implements: org.freedesktop.Terminal1;
    DBusActivatable: true
    StartupNotify: "true"
    GenericName: Terminal Emulator
    GenericName[zh_CN]: 终端模拟器
    Comment[sr@latin]: Brzi terminal
    Comment[en_US.UTF-8]: Fast terminal
    X-Custom-123: "1"
`)
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	want := map[string]string{
		"X-TerminalArgExec":    "-e",
		"X-TerminalArgDir":     "--working-directory=",
		"X-TerminalArgAppId":   "",
		"Implements":           "org.freedesktop.Terminal1;",
		"DBusActivatable":      "true",
		"StartupNotify":        "true",
		"GenericName":          "Terminal Emulator",
		"GenericName[zh_CN]":   "终端模拟器",
		"Comment[sr@latin]":    "Brzi terminal",
		"Comment[en_US.UTF-8]": "Fast terminal",
		"X-Custom-123":         "1",
	}
	if len(cfg.Linux.Desktop) != len(want) {
		t.Fatalf("len(Linux.Desktop) = %d, want %d", len(cfg.Linux.Desktop), len(want))
	}
	for k, w := range want {
		if got := cfg.Linux.Desktop[k]; got != w {
			t.Errorf("Linux.Desktop[%q] = %q, want %q", k, got, w)
		}
	}
}

func TestLinuxDesktopRejectsInvalidKeys(t *testing.T) {
	for _, key := range []string{
		"",
		"Bad Key",
		"Bad_Key",
		"Bad=Key",
		"Bad.Key",
		"[Desktop Entry]",
		"Comment[]",
		"Comment[en US]",
		"Comment[zh/CN]",
		"Comment[zh_CN]extra",
		"Comment[[zh_CN]]",
		"Key\nInjected",
	} {
		err := project.ValidateLinuxDesktop(map[string]string{key: "val"})
		if err == nil {
			t.Errorf("ValidateLinuxDesktop(%q) succeeded, want invalid key error", key)
			continue
		}
		if !strings.Contains(err.Error(), "not a valid freedesktop Desktop Entry key") {
			t.Errorf("ValidateLinuxDesktop(%q) = %v, want key grammar error", key, err)
		}
	}
}

func TestLinuxDesktopRejectsOwnedKeys(t *testing.T) {
	for _, key := range []string{
		"Type",
		"Name",
		"Name[zh_CN]",
		"Name[en_US.UTF-8]",
		"Exec",
		"Icon",
		"Icon[fr]",
		"Terminal",
		"StartupWMClass",
		"MimeType",
		"Categories",
		"X-Flatpak",
		"X-Flatpak[en]",
	} {
		err := project.ValidateLinuxDesktop(map[string]string{key: "value"})
		if err == nil {
			t.Errorf("ValidateLinuxDesktop(%q) succeeded, want managed-key error", key)
			continue
		}
		if !strings.Contains(err.Error(), "managed by NSGo") {
			t.Errorf("ValidateLinuxDesktop(%q) = %v, want managed by NSGo", key, err)
		}
	}
}

func TestLinuxDesktopRejectsControlCharacters(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value string
	}{
		{"newline", "ok\nExec=evil"},
		{"carriage return", "ok\rExec=evil"},
		{"crlf", "ok\r\nExec=evil"},
		{"nul", "ok\x00evil"},
		{"tab", "ok\tevil"},
		{"escape", "ok\x1bevil"},
		{"del", "ok\x7fevil"},
		{"c1 nel", "ok\u0085evil"},
		{"line separator", "ok\u2028evil"},
		{"paragraph separator", "ok\u2029evil"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := project.ValidateLinuxDesktop(map[string]string{"Comment": tc.value})
			if err == nil {
				t.Fatalf("ValidateLinuxDesktop(Comment=%q) succeeded, want error", tc.value)
			}
			if !strings.Contains(err.Error(), "control character or line break") {
				t.Errorf("err = %v, want control character or line break error", err)
			}
		})
	}
}

func TestLinuxDesktopRejectsDuplicateYAMLKey(t *testing.T) {
	_, err := loadLinuxDesktopYAML(t, "    X-TerminalArgExec: \"-e\"\n    X-TerminalArgExec: \"-x\"\n")
	if err == nil {
		t.Fatal("Load() accepted duplicate key in linux.desktop")
	}
}

func TestLinuxDesktopLoadValidationErrors(t *testing.T) {
	if _, err := loadLinuxDesktopYAML(t, "    Name: Override\n"); err == nil || !strings.Contains(err.Error(), "managed by NSGo") {
		t.Fatalf("Load() with Name = %v, want managed by NSGo", err)
	}
	if _, err := loadLinuxDesktopYAML(t, "    Bad_Key: x\n"); err == nil || !strings.Contains(err.Error(), "not a valid freedesktop Desktop Entry key") {
		t.Fatalf("Load() with Bad_Key = %v, want key grammar error", err)
	}
	if _, err := loadLinuxDesktopYAML(t, "    Comment: \"line1\\nline2\"\n"); err == nil || !strings.Contains(err.Error(), "control character or line break") {
		t.Fatalf("Load() with newline = %v, want control character or line break", err)
	}
}

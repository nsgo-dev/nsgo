package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func loadConfigYAML(t *testing.T, body string) (*Config, error) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "nsgo.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return Load(dir)
}

func TestShortcutsValidation(t *testing.T) {
	cfg, err := loadConfigYAML(t, `
name: Notes
id: com.example.notes
url_schemes: [notes]
shortcuts:
  - title: New Note
    subtitle: Start a blank note
    icon: square.and.pencil
    link: notes://new
  - id: search
    title: Search
    icon: magnifyingglass
    link: https://example.com/search
`)
	if err != nil {
		t.Fatalf("Load valid shortcuts: %v", err)
	}
	if len(cfg.Shortcuts) != 2 {
		t.Fatalf("got %d shortcuts, want 2", len(cfg.Shortcuts))
	}
	if cfg.Shortcuts[0].ID != "shortcut_1" || cfg.Shortcuts[1].ID != "search" {
		t.Fatalf("shortcut IDs = %q, %q", cfg.Shortcuts[0].ID, cfg.Shortcuts[1].ID)
	}

	cases := []struct {
		name string
		yaml string
		want string
	}{
		{
			name: "missing title",
			yaml: "name: A\nid: com.example.a\nshortcuts:\n  - link: myapp://x\n",
			want: "title is required",
		},
		{
			name: "missing link",
			yaml: "name: A\nid: com.example.a\nshortcuts:\n  - title: Open\n",
			want: "link: is required",
		},
		{
			name: "invalid link scheme",
			yaml: "name: A\nid: com.example.a\nshortcuts:\n  - title: Bad\n    link: javascript:alert(1)\n",
			want: "not allowed",
		},
		{
			name: "duplicate id",
			yaml: "name: A\nid: com.example.a\nshortcuts:\n  - id: dup\n    title: One\n    link: myapp://1\n  - id: dup\n    title: Two\n    link: myapp://2\n",
			want: "listed twice",
		},
		{
			name: "conflicts with apple.info.UIApplicationShortcutItems",
			yaml: "name: A\nid: com.example.a\napple:\n  info:\n    UIApplicationShortcutItems: []\nshortcuts:\n  - title: New\n    link: myapp://new\n",
			want: "UIApplicationShortcutItems",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := loadConfigYAML(t, tc.yaml); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Load(%s) = %v, want substring %q", tc.name, err, tc.want)
			}
		})
	}
}

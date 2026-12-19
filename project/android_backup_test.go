package project

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAndroidAllowsBackup(t *testing.T) {
	for _, tc := range []struct {
		name, android string
		want          bool
	}{
		{"omitted", "", true},
		{"on", "android:\n  allow_backup: true\n", true},
		{"off", "android:\n  allow_backup: false\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			yaml := "name: Backup\nid: dev.example.backup\n" + tc.android
			if err := os.WriteFile(filepath.Join(dir, "nsgo.yaml"), []byte(yaml), 0o644); err != nil {
				t.Fatal(err)
			}
			cfg, err := Load(dir)
			if err != nil {
				t.Fatal(err)
			}
			if got := cfg.Android.AllowsBackup(); got != tc.want {
				t.Errorf("AllowsBackup() = %t, want %t", got, tc.want)
			}
		})
	}
}

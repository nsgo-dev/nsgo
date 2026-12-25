package appdirs

import (
	"path/filepath"
	"testing"
)

func TestResolve(t *testing.T) {
	baseEnv := map[string]string{
		"HOME":         "/h",
		"APPDATA":      `C:\r`,
		"LOCALAPPDATA": `C:\l`,
	}
	get := func(m map[string]string) func(string) string {
		return func(k string) string { return m[k] }
	}
	match := func(got, want string) bool {
		return got == want || got == filepath.FromSlash(want)
	}

	for _, tc := range []struct {
		name string
		goos string
		id   string
		env  map[string]string
		want Dirs
	}{
		{
			name: "darwin",
			goos: "darwin",
			id:   "dev.app",
			env:  baseEnv,
			want: Dirs{
				Data:   "/h/Library/Application Support/dev.app",
				Cache:  "/h/Library/Caches/dev.app",
				Logs:   "/h/Library/Logs/dev.app",
				Config: "/h/Library/Application Support/dev.app",
			},
		},
		{
			name: "darwin_missing_home",
			goos: "darwin",
			id:   "dev.app",
			env:  nil,
			want: Dirs{},
		},
		{
			name: "ios",
			goos: "ios",
			id:   "dev.app",
			env:  baseEnv,
			want: Dirs{
				Data:   "/h/Library/Application Support/dev.app",
				Cache:  "/h/Library/Caches/dev.app",
				Logs:   "/h/Library/Application Support/dev.app/logs",
				Config: "/h/Library/Application Support/dev.app",
			},
		},
		{
			name: "windows",
			goos: "windows",
			id:   "dev.app",
			env:  baseEnv,
			want: Dirs{
				Data:   filepath.Join(`C:\r`, "dev.app"),
				Cache:  filepath.Join(`C:\l`, "dev.app"),
				Logs:   filepath.Join(`C:\l`, "dev.app", "Logs"),
				Config: filepath.Join(`C:\r`, "dev.app"),
			},
		},
		{
			name: "windows_without_localappdata",
			goos: "windows",
			id:   "dev.app",
			env:  map[string]string{"APPDATA": `C:\r`},
			want: Dirs{
				Data:   filepath.Join(`C:\r`, "dev.app"),
				Config: filepath.Join(`C:\r`, "dev.app"),
			},
		},
		{
			name: "windows_without_appdata",
			goos: "windows",
			id:   "dev.app",
			env:  map[string]string{"LOCALAPPDATA": `C:\l`},
			want: Dirs{
				Cache: filepath.Join(`C:\l`, "dev.app"),
				Logs:  filepath.Join(`C:\l`, "dev.app", "Logs"),
			},
		},
		{
			name: "linux_defaults",
			goos: "linux",
			id:   "io.github.everyx.xtty",
			env:  map[string]string{"HOME": "/h"},
			want: Dirs{
				Data:   "/h/.local/share/io.github.everyx.xtty",
				Cache:  "/h/.cache/io.github.everyx.xtty",
				Logs:   "/h/.local/state/io.github.everyx.xtty",
				Config: "/h/.config/io.github.everyx.xtty",
			},
		},
		{
			name: "linux_xdg_overrides",
			goos: "linux",
			id:   "dev.app",
			env: map[string]string{
				"HOME":            "/h",
				"XDG_DATA_HOME":   "/d",
				"XDG_CACHE_HOME":  "/c",
				"XDG_STATE_HOME":  "/s",
				"XDG_CONFIG_HOME": "/cfg",
			},
			want: Dirs{
				Data:   "/d/dev.app",
				Cache:  "/c/dev.app",
				Logs:   "/s/dev.app",
				Config: "/cfg/dev.app",
			},
		},
		{
			name: "linux_relative_xdg_ignored",
			goos: "linux",
			id:   "dev.app",
			env: map[string]string{
				"HOME":            "/h",
				"XDG_DATA_HOME":   "data",
				"XDG_CACHE_HOME":  "./cache",
				"XDG_STATE_HOME":  "../state",
				"XDG_CONFIG_HOME": "cfg",
			},
			want: Dirs{
				Data:   "/h/.local/share/dev.app",
				Cache:  "/h/.cache/dev.app",
				Logs:   "/h/.local/state/dev.app",
				Config: "/h/.config/dev.app",
			},
		},
		{
			name: "linux_relative_home_ignored",
			goos: "linux",
			id:   "dev.app",
			env:  map[string]string{"HOME": "relative/home"},
			want: Dirs{},
		},
		{
			name: "linux_relative_home_with_absolute_xdg",
			goos: "linux",
			id:   "dev.app",
			env: map[string]string{
				"HOME":            "relative/home",
				"XDG_DATA_HOME":   "/data",
				"XDG_CONFIG_HOME": "/cfg",
				"XDG_CACHE_HOME":  "../cache",
			},
			want: Dirs{
				Data:   "/data/dev.app",
				Config: "/cfg/dev.app",
			},
		},
		{
			name: "linux_no_env",
			goos: "linux",
			id:   "dev.app",
			env:  nil,
			want: Dirs{},
		},
		{
			name: "freebsd_uses_xdg",
			goos: "freebsd",
			id:   "dev.app",
			env:  map[string]string{"HOME": "/h"},
			want: Dirs{
				Data:   "/h/.local/share/dev.app",
				Cache:  "/h/.cache/dev.app",
				Logs:   "/h/.local/state/dev.app",
				Config: "/h/.config/dev.app",
			},
		},
		{
			name: "android_without_env",
			goos: "android",
			id:   "dev.app",
			env:  baseEnv,
			want: Dirs{},
		},
		{
			name: "android_with_runtime_env",
			goos: "android",
			id:   "dev.app",
			env: map[string]string{
				"NSGO_DATA_DIR":  "/app/files",
				"NSGO_CACHE_DIR": "/app/cache",
			},
			want: Dirs{
				Data:   "/app/files",
				Cache:  "/app/cache",
				Logs:   "/app/files/logs",
				Config: "/app/files",
			},
		},
		{
			name: "js",
			goos: "js",
			id:   "dev.app",
			env:  baseEnv,
			want: Dirs{},
		},
		{
			name: "wasip1",
			goos: "wasip1",
			id:   "dev.app",
			env:  baseEnv,
			want: Dirs{},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Resolve(tc.goos, tc.id, get(tc.env))
			if !match(got.Data, tc.want.Data) || !match(got.Cache, tc.want.Cache) ||
				!match(got.Logs, tc.want.Logs) || !match(got.Config, tc.want.Config) {
				t.Fatalf("Resolve(%q, %q) = %+v, want %+v", tc.goos, tc.id, got, tc.want)
			}
		})
	}
}

func TestDirNameSanitization(t *testing.T) {
	invalid := []string{
		"",
		".",
		"..",
		"../escape",
		"..\\escape",
		"a/b",
		`a\b`,
		"a\x00b",
		":",
		"C:",
		"C:evil",
		"dev.app:stream",
		"foo:bar",
	}
	for _, id := range invalid {
		if got := DirName(id); got != "default" {
			t.Errorf("DirName(%q) = %q, want %q", id, got, "default")
		}
		for _, goos := range []string{"darwin", "ios", "windows", "linux"} {
			env := map[string]string{
				"HOME":         "/h",
				"APPDATA":      `C:\r`,
				"LOCALAPPDATA": `C:\l`,
			}
			got := Resolve(goos, id, func(k string) string { return env[k] })
			want := Resolve(goos, "default", func(k string) string { return env[k] })
			if got != want {
				t.Errorf("Resolve(%q, %q) = %+v, want default %+v", goos, id, got, want)
			}
		}
	}

	for _, id := range []string{"dev.app", "io.github.everyx.xtty", "my-app_1", "app..name", ".hidden"} {
		if got := DirName(id); got != id {
			t.Errorf("DirName(%q) = %q, want %q", id, got, id)
		}
	}
}

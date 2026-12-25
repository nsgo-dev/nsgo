package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestWindowsThemeDark(t *testing.T) {
	makeReader := func(values map[string]uint32) func(path, name string, fallback uint32) uint32 {
		return func(path, name string, fallback uint32) uint32 {
			if path != personalizeRegPath {
				t.Fatalf("unexpected registry path %q", path)
			}
			if v, ok := values[name]; ok {
				return v
			}
			return fallback
		}
	}

	tests := []struct {
		name   string
		kind   driver.SurfaceKind
		values map[string]uint32
		want   bool
	}{
		{
			name:   "custom theme light apps dark taskbar: tray is dark",
			kind:   driver.SurfaceTrayIcon,
			values: map[string]uint32{"AppsUseLightTheme": 1, "SystemUsesLightTheme": 0},
			want:   true,
		},
		{
			name:   "custom theme light apps dark taskbar: window is light",
			kind:   driver.SurfaceWindow,
			values: map[string]uint32{"AppsUseLightTheme": 1, "SystemUsesLightTheme": 0},
			want:   false,
		},
		{
			name:   "custom theme dark apps light taskbar: tray is light",
			kind:   driver.SurfaceTrayIcon,
			values: map[string]uint32{"AppsUseLightTheme": 0, "SystemUsesLightTheme": 1},
			want:   false,
		},
		{
			name:   "custom theme dark apps light taskbar: panel is dark",
			kind:   driver.SurfacePanel,
			values: map[string]uint32{"AppsUseLightTheme": 0, "SystemUsesLightTheme": 1},
			want:   true,
		},
		{
			name:   "missing SystemUsesLightTheme defaults taskbar to dark",
			kind:   driver.SurfaceTrayIcon,
			values: map[string]uint32{"AppsUseLightTheme": 1},
			want:   true,
		},
		{
			name:   "missing AppsUseLightTheme defaults window to light",
			kind:   driver.SurfaceWindow,
			values: map[string]uint32{"SystemUsesLightTheme": 0},
			want:   false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := windowsThemeDark(tc.kind, makeReader(tc.values)); got != tc.want {
				t.Fatalf("windowsThemeDark(%v) = %v, want %v", tc.kind, got, tc.want)
			}
		})
	}
}

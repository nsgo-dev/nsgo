package project_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/project"
)

// widgetsYAML lists kinds k0, k1, ...; the first has a parameter when params is set.
func widgetsYAML(kinds int, params, liveActivities bool) string {
	var b strings.Builder
	b.WriteString("name: App\nid: dev.example.app\nwidgets:\n")
	for i := range kinds {
		fmt.Fprintf(&b, "  - kind: k%d\n", i)
		if i == 0 && params {
			b.WriteString("    parameters:\n      - name: account\n")
		}
	}
	if liveActivities {
		b.WriteString("live_activities:\n  enabled: true\n")
	}
	return b.String()
}

func TestLoadWidgetParameters(t *testing.T) {
	cases := []struct {
		name string
		yaml string
		want string // "" loads
	}{
		{"parameters", "name: App\nid: dev.example.app\nwidgets:\n  - kind: account\n    parameters:\n      - name: account\n        title: Account\n      - name: view_2\n", ""},
		{"name with a dash", "name: App\nid: dev.example.app\nwidgets:\n  - kind: account\n    parameters:\n      - name: my-account\n", "is not a parameter name"},
		{"name starting with a digit", "name: App\nid: dev.example.app\nwidgets:\n  - kind: account\n    parameters:\n      - name: 1account\n", "is not a parameter name"},
		{"empty name", "name: App\nid: dev.example.app\nwidgets:\n  - kind: account\n    parameters:\n      - title: Account\n", "is not a parameter name"},
		{"long name", "name: App\nid: dev.example.app\nwidgets:\n  - kind: account\n    parameters:\n      - name: a" + strings.Repeat("b", 32) + "\n", "is not a parameter name"},
		{"duplicate name", "name: App\nid: dev.example.app\nwidgets:\n  - kind: account\n    parameters:\n      - name: account\n      - name: account\n", `"account" is listed twice`},
		{"same name in two kinds", "name: App\nid: dev.example.app\nwidgets:\n  - kind: a\n    parameters:\n      - name: account\n  - kind: b\n    parameters:\n      - name: account\n", ""},
		// The configurable forms take one of the bundle's ten places, and Live Activities another.
		{"ten kinds", widgetsYAML(10, false, false), ""},
		{"nine kinds with parameters", widgetsYAML(9, true, false), ""},
		{"ten kinds with parameters", widgetsYAML(10, true, false), "more than the 9"},
		{"eight kinds with parameters and Live Activities", widgetsYAML(8, true, true), ""},
		{"nine kinds with parameters and Live Activities", widgetsYAML(9, true, true), "more than the 8"},
		{"platforms", "name: App\nid: dev.example.app\nwidgets:\n  - kind: a\n    platforms: [ios, android]\n", ""},
		{"no platform", "name: App\nid: dev.example.app\nwidgets:\n  - kind: a\n    platforms: []\n", "list at least one of ios, macos, android"},
		{"unknown platform", "name: App\nid: dev.example.app\nwidgets:\n  - kind: a\n    platforms: [web]\n", `"web" is not one of`},
		{"repeated platform", "name: App\nid: dev.example.app\nwidgets:\n  - kind: a\n    platforms: [ios, ios]\n", `"ios" is listed twice`},
		// Each platform's extension holds ten, and Android has no such bound.
		{"eleven kinds on Android", strings.ReplaceAll(widgetsYAML(11, false, true), "\n  - kind: ", "\n  - platforms: [android]\n    kind: "), ""},
		{"ten kinds on macOS with Live Activities", strings.ReplaceAll(widgetsYAML(10, false, true), "\n  - kind: ", "\n  - platforms: [macos]\n    kind: "), ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeYAML(t, dir, tc.yaml)
			_, err := project.Load(dir)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("Load: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Load error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

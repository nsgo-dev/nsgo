package windows

import "testing"

func TestDirectWriteFontRuntime(t *testing.T) {
	installed := map[string]string{
		"Segoe UI":        "Segoe UI",
		"Times New Roman": "Times New Roman",
		"Consolas":        "Consolas",
	}
	got := directWriteFontRuntime("Segoe UI", func(candidate string) string { return installed[candidate] })
	if got.Engine != "directwrite" || got.UI != "Segoe UI" || got.SansSerif != "Segoe UI" ||
		got.Serif != "Times New Roman" || got.Monospace != "Consolas" {
		t.Fatalf("directWriteFontRuntime = %+v", got)
	}

	// Missing serif/monospace families fall back to the installed UI font, matching metricsOf.
	onlyUI := directWriteFontRuntime("Segoe UI", func(candidate string) string {
		if candidate == "Segoe UI" {
			return "Segoe UI"
		}
		return ""
	})
	if onlyUI.Serif != "Segoe UI" || onlyUI.Monospace != "Segoe UI" {
		t.Fatalf("missing generic fallback = %+v, want Segoe UI", onlyUI)
	}

	// Nil lookup (DirectWrite unavailable) keeps the requested defaults.
	noDW := directWriteFontRuntime("Segoe UI", nil)
	if noDW.Engine != "directwrite" || noDW.UI != "Segoe UI" || noDW.Serif != "Times New Roman" || noDW.Monospace != "Consolas" {
		t.Fatalf("nil lookup = %+v", noDW)
	}
}

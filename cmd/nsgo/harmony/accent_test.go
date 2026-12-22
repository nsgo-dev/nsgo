package harmony_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestHostReportsAccent checks that deviceJSON reads the theme's brand color and sends it as Accent, which the engine reports as Env.AccentColor.
func TestHostReportsAccent(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("templates", "entry", "src", "main", "ets", "pages", "Index.ets"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(data)
	for _, want := range []string{"  Accent: number;", "getColorSync($r('sys.color.brand').id)", "Accent: accent"} {
		if !strings.Contains(src, want) {
			t.Errorf("Index.ets lacks %q", want)
		}
	}
}

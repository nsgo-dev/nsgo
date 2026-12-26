package driver

import (
	"reflect"
	"testing"
)

func TestNormalizeSystemFonts(t *testing.T) {
	in := []SystemFontFamily{
		{Name: "  Inter  "},
		{Name: ".AppleSystemUIFont"},
		{Name: "@Microsoft YaHei"},
		{Name: "Bad, Font"},
		{Name: ""},
		{Name: "JetBrains Mono", Latin: true},
		{Name: "jetbrains mono", Monospace: true},
		{Name: "DejaVu Sans"},
		{Name: "inter"},
	}
	got := NormalizeSystemFonts(in)
	want := []SystemFontFamily{
		{Name: "DejaVu Sans"},
		{Name: "Inter"},
		{Name: "JetBrains Mono", Monospace: true, Latin: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("NormalizeSystemFonts() = %+v, want %+v", got, want)
	}
	if got := NormalizeSystemFonts([]SystemFontFamily{{Name: ".hidden"}, {Name: "@vertical"}}); got != nil {
		t.Fatalf("NormalizeSystemFonts(filtered) = %+v, want nil", got)
	}
}

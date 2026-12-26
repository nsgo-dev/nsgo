package driver

import (
	"cmp"
	"slices"
	"strings"
)

// SystemFontFamily describes an installed font family reported by the platform.
type SystemFontFamily struct {
	Name      string
	Monospace bool
	// Latin tells that the font has the letters A to Z, which fonts of emoji, symbols and some scripts lack.
	Latin bool
}

// SystemFontLister is set by a backend that enumerates installed system font families.
var SystemFontLister func() []SystemFontFamily

// NormalizeSystemFonts trims, filters unusable internal/comma-bearing names,
// deduplicates case-insensitively (combining the flags), and sorts
// system font families by name.
func NormalizeSystemFonts(in []SystemFontFamily) []SystemFontFamily {
	if len(in) == 0 {
		return nil
	}
	byKey := make(map[string]int, len(in))
	out := make([]SystemFontFamily, 0, len(in))
	for _, f := range in {
		name := strings.TrimSpace(f.Name)
		if name == "" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "@") || strings.ContainsRune(name, ',') {
			continue
		}
		key := strings.ToLower(name)
		if idx, ok := byKey[key]; ok {
			out[idx].Monospace = out[idx].Monospace || f.Monospace
			out[idx].Latin = out[idx].Latin || f.Latin
			continue
		}
		byKey[key] = len(out)
		out = append(out, SystemFontFamily{Name: name, Monospace: f.Monospace, Latin: f.Latin})
	}
	if len(out) == 0 {
		return nil
	}
	slices.SortFunc(out, func(a, b SystemFontFamily) int {
		if c := cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); c != 0 {
			return c
		}
		return cmp.Compare(a.Name, b.Name)
	})
	return out
}

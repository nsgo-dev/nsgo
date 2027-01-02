package windows

import (
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// directWriteFontRuntime resolves DirectWrite's UI and generic font families
// using lookup, falling back to the requested family name or fallbackUI when
// lookup returns empty.
func directWriteFontRuntime(fallbackUI string, lookup func(candidate string) string) driver.FontRuntime {
	pick := func(primary string) string {
		if lookup != nil {
			if resolved := strings.TrimSpace(lookup(primary)); resolved != "" {
				return resolved
			}
			if fallbackUI != "" && fallbackUI != primary {
				if resolved := strings.TrimSpace(lookup(fallbackUI)); resolved != "" {
					return resolved
				}
			}
		}
		if primary != "" {
			return primary
		}
		return fallbackUI
	}
	ui := pick(fallbackUI)
	return driver.FontRuntime{
		Engine:    "directwrite",
		UI:        ui,
		SansSerif: ui,
		Serif:     pick("Times New Roman"),
		Monospace: pick("Consolas"),
	}
}

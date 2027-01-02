package apple

import (
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// coreTextRuntimeInfo assembles Apple's RuntimeInfo from a CoreText family
// resolver and ImageIO's supported MIME types.
func coreTextRuntimeInfo(resolveFamily func(string) string, imageIOMimes []string) driver.RuntimeInfo {
	ui := strings.TrimSpace(resolveFamily(""))
	sans := strings.TrimSpace(resolveFamily("sans-serif"))
	if sans == "" {
		sans = ui
	}
	return driver.RuntimeInfo{
		Fonts: driver.FontRuntime{
			Engine:    "coretext",
			UI:        ui,
			SansSerif: sans,
			Serif:     strings.TrimSpace(resolveFamily("serif")),
			Monospace: strings.TrimSpace(resolveFamily(driver.FontMonospace)),
		},
		Images: []driver.ImageDecoder{
			{Name: "imageio", MIMETypes: slices.Clone(imageIOMimes)},
			{Name: "svgdecode", MIMETypes: []string{"image/svg+xml"}},
		},
	}
}

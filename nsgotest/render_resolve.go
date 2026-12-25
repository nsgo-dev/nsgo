//go:build (darwin && !ios) || (linux && !android) || windows

package nsgotest

import (
	"image"
	"slices"
	"sync"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

type standalonePaletteLookup core.Palette

func (p *standalonePaletteLookup) LookupColorRole(role uint8, name string) core.Color {
	pal := (*core.Palette)(p)
	switch role {
	case driver.PaletteRoleBackground:
		return pal.Background
	case driver.PaletteRoleSurface:
		return pal.Surface
	case driver.PaletteRoleSurfaceHover:
		return pal.SurfaceHover
	case driver.PaletteRoleSurfacePressed:
		return pal.SurfacePressed
	case driver.PaletteRoleBorder:
		return pal.Border
	case driver.PaletteRoleText:
		return pal.Text
	case driver.PaletteRoleTextMuted:
		return pal.TextMuted
	case driver.PaletteRoleAccent:
		return pal.Accent
	case driver.PaletteRoleAccentHover:
		return pal.AccentHover
	case driver.PaletteRoleAccentPressed:
		return pal.AccentPressed
	case driver.PaletteRoleAccentText:
		return pal.AccentText
	case driver.PaletteRoleDanger:
		return pal.Danger
	case driver.PaletteRoleWarning:
		return pal.Warning
	case driver.PaletteRoleSuccess:
		return pal.Success
	case driver.PaletteRoleSelection:
		return pal.Selection
	case driver.PaletteRoleFocus:
		return pal.Focus
	case driver.PaletteRoleScrollbar:
		return pal.Scrollbar
	}
	if name != "" {
		if c, ok := pal.Color(name); ok {
			return c
		}
	}
	return 0
}

var defaultLightPalette = sync.OnceValue(func() *core.Palette {
	p := core.DefaultTheme().Light
	return &p
})

func resolveStandaloneDrawing(d *core.Drawing) *core.Drawing {
	d = packDrawingPixels(d)
	if d == nil || !driver.DrawingHasDeferredColors(d) || len(d.ViewPaints) != 0 {
		return d
	}
	p := defaultLightPalette()
	return driver.PaintDrawing(d, &driver.PaintStyle{}, p.Text, (*standalonePaletteLookup)(p))
}

// packDrawingPixels returns d with the Pixels of its images and its shaders' images packed, as platforms expect them: Render bypasses core, which packs them otherwise.
func packDrawingPixels(d *core.Drawing) *core.Drawing {
	if d == nil || len(d.Images) == 0 && !d.Shaded() {
		return d
	}
	copies := map[*image.RGBA]*image.RGBA{}
	pack := func(img *core.ImageSource) {
		from := img.Pixels
		if from == nil || driver.Packed(from) {
			return
		}
		if copies[from] == nil {
			copies[from] = driver.CopyPixels(from)
		}
		img.Pixels = copies[from]
	}
	out := *d
	out.Images = slices.Clone(d.Images)
	for i := range out.Images {
		pack(&out.Images[i])
	}
	if out.Shaded() {
		out.Ops = slices.Clone(d.Ops)
		driver.EachShaderImage(&out, pack)
	}
	return &out
}

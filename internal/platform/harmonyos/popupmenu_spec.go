package harmonyos

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"math"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/desktop/locales"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imagedecode"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

const (
	// menuIconPoints is the square icon side in vp for ArkUI MenuItem.startIcon.
	menuIconPoints = 24
	menuIconMinPx  = 24
	menuIconMaxPx  = 96
)

// harmonyMenuIcons decodes menu item icons once an app gives a menu item one
// (EnableMenuIcons), keeping imagedecode unlinked in apps without menu icons.
var harmonyMenuIcons driver.Service[func(icon driver.MenuIcon, size int, dark bool) (uri string, template bool)]

type popupMenuIconEncoder func(driver.MenuIcon) (uri string, template bool)

type popupMenuOptions struct {
	rtl        bool
	lang       string
	encodeIcon popupMenuIconEncoder
}

// menuEntrySpec is an item as PopupMenu.ets reads it. One without an ID draws disabled, and Sections are a submenu's items.
type menuEntrySpec struct {
	Label     string            `json:"l"`
	Subtitle  string            `json:"sub,omitempty"`
	Icon      string            `json:"ic,omitempty"`
	Template  bool              `json:"t,omitempty"`
	Shortcut  string            `json:"sc,omitempty"`
	ID        uint32            `json:"i,omitempty"`
	Disabled  bool              `json:"d,omitempty"`
	Checkable bool              `json:"c,omitempty"`
	Checked   bool              `json:"k,omitempty"`
	Sections  [][]menuEntrySpec `json:"s,omitempty"`
}

// popupMenuSpec is an ItemPopupMenu as PopupMenu.ets reads it: the frame it opens from in the page's points, a point when it has no size.
type popupMenuSpec struct {
	ID       uint32            `json:"id"`
	X        float64           `json:"x"`
	Y        float64           `json:"y"`
	Width    float64           `json:"w"`
	Height   float64           `json:"h"`
	RTL      bool              `json:"rtl,omitempty"`
	Sections [][]menuEntrySpec `json:"s"`
}

// marshalPopupMenu encodes it's menu for the ArkTS host, and is empty when the menu has no items to show.
func marshalPopupMenu(it *driver.MountItem, opts popupMenuOptions) string {
	sections := menuSpecSections(it.Menu(), opts)
	if len(sections) == 0 {
		return ""
	}
	frame := it.Frame
	if frame.Size.Height <= 0 {
		frame = driver.Bounds{Origin: it.Point}
	}
	data, err := json.Marshal(popupMenuSpec{ID: it.Count, RTL: opts.rtl, Sections: sections,
		X: float64(frame.Origin.X), Y: float64(frame.Origin.Y), Width: float64(frame.Size.Width), Height: float64(frame.Size.Height)})
	if err != nil {
		return ""
	}
	return string(data)
}

// menuSpecSections splits entries at their separators, which ArkUI draws between groups, leaving out empty sections.
func menuSpecSections(entries []driver.MenuEntry, opts popupMenuOptions) [][]menuEntrySpec {
	var out [][]menuEntrySpec
	var section []menuEntrySpec
	for i := range entries {
		e := &entries[i]
		if e.Separator {
			if len(section) > 0 {
				out, section = append(out, section), nil
			}
			continue
		}
		sections := menuSpecSections(e.Items, opts)
		isSubmenu := len(e.Items) > 0 || e.Role.HoldsMenu()
		var icon string
		var template bool
		// Symbol is Apple-only; off Apple platforms fall back directly to Icon.
		if opts.encodeIcon != nil && !e.Icon.Empty() {
			icon, template = opts.encodeIcon(e.Icon)
			if icon == "" {
				template = false
			}
		}
		var subtitle, shortcut string
		if !isSubmenu {
			subtitle = e.Subtitle
			shortcut = popupMenuShortcut(e, opts.lang)
		}
		section = append(section, menuEntrySpec{
			Label:     e.Label,
			Subtitle:  subtitle,
			Icon:      icon,
			Template:  template,
			Shortcut:  shortcut,
			ID:        e.ID,
			Disabled:  e.Disabled,
			Checkable: e.Checkable,
			Checked:   e.Checked,
			Sections:  sections,
		})
	}
	if len(section) > 0 {
		out = append(out, section)
	}
	return out
}

// popupMenuShortcut formats an entry's shortcut (or its role's default shortcut)
// for ArkUI MenuItem.labelInfo, such as "Ctrl+C" or "Ctrl+Shift+N".
func popupMenuShortcut(e *driver.MenuEntry, lang string) string {
	key := driver.MenuShortcutKey(*e, false)
	if key == "" {
		return ""
	}
	strokes := driver.NormalizeKeySequence(key)
	if len(strokes) == 0 {
		return ""
	}
	if len(strokes) == 1 {
		return popupMenuStrokeLabel(strokes[0], lang)
	}
	parts := make([]string, 0, len(strokes))
	for _, s := range strokes {
		if label := popupMenuStrokeLabel(s, lang); label != "" {
			parts = append(parts, label)
		}
	}
	return strings.Join(parts, " ")
}

func popupMenuStrokeLabel(stroke, lang string) string {
	mods, name := driver.SplitKeyStroke(stroke)
	if name == "" {
		return ""
	}
	has := func(m string) bool { return slices.Contains(mods, m) }
	var b strings.Builder
	for _, m := range []struct {
		on   bool
		name string
	}{
		{has("mod") || has("ctrl"), "Ctrl+"},
		{has("alt"), "Alt+"},
		{has("shift"), "Shift+"},
		{has("meta"), "Super+"},
	} {
		if m.on {
			b.WriteString(m.name)
		}
	}
	b.WriteString(popupMenuKeyName(name, lang))
	return b.String()
}

func popupMenuKeyName(name, lang string) string {
	switch name {
	case "up":
		return "↑"
	case "down":
		return "↓"
	case "left":
		return "←"
	case "right":
		return "→"
	case "printscreen":
		return "PrtSc"
	case "contextmenu":
		return "Menu"
	}
	msgs := locales.In(lang)
	switch name {
	case "enter":
		return msgs.KeyEnter()
	case "escape":
		return msgs.KeyEscape()
	case "tab":
		return msgs.KeyTab()
	case "backspace":
		return msgs.KeyBackspace()
	case "delete":
		return msgs.KeyDelete()
	case "home":
		return msgs.KeyHome()
	case "end":
		return msgs.KeyEnd()
	case "pageup":
		return msgs.KeyPageUp()
	case "pagedown":
		return msgs.KeyPageDown()
	case "space":
		return msgs.KeySpace()
	}
	return strings.ToUpper(name)
}

// menuIconSize returns the pixel side for a menu item icon at the screen's ratio.
func menuIconSize(ratio float32) int {
	scale := float64(ratio)
	if scale <= 0 {
		scale = 1
	}
	return max(menuIconMinPx, min(menuIconMaxPx, int(math.Round(menuIconPoints*scale))))
}

// encodePopupMenuIcon encodes icon for PopupMenu.ets: either a fitted PNG data
// URI (with monochrome/template icons tinted for light or dark menus) or a
// validated "asset:<rel>" path read from the HAP rawfile directory by the host.
func encodePopupMenuIcon(icon driver.MenuIcon, size int, dark bool) (string, bool) {
	if icon.Empty() || size <= 0 {
		return "", false
	}
	ink := driver.RGB(0x000000)
	if dark {
		ink = driver.RGB(0xffffff)
	}
	template := icon.IsTemplate()
	var pix []byte
	if icon.SVG != nil {
		img, err := imagedecode.RasterizeSVG(icon.SVG, size, size, ink, imagedecode.RGBA)
		if err != nil || img == nil || len(img.Frames) == 0 {
			return "", false
		}
		pix = img.Frames[0].Pix
		if icon.Template && !icon.SVG.Monochrome() {
			imagedecode.TintPremultiplied(pix, imagedecode.RGBA, ink)
		}
	} else {
		// Precedence: Data > Source (per driver.MenuIcon).
		if len(icon.Data) == 0 && len(icon.Source.Data) == 0 && icon.Source.Pixels == nil && driver.HasSchemePrefix(icon.Source.URI, "asset") {
			rel, err := driver.ParseAssetURI(icon.Source.URI)
			if err != nil {
				return "", false
			}
			return "asset:" + rel, icon.Template
		}
		img := decodeHarmonyMenuIcon(icon, size)
		if img == nil || len(img.Frames) == 0 || img.Width <= 0 || img.Height <= 0 {
			return "", false
		}
		pix = imagedecode.FitPremultiplied(img.Frames[0].Pix, img.Width, img.Height, size, size)
		if pix == nil {
			return "", false
		}
		if icon.Template {
			imagedecode.TintPremultiplied(pix, imagedecode.RGBA, ink)
		}
	}
	encoded, err := imagedecode.EncodePNG(pix, size, size, imagedecode.RGBA)
	if err != nil || len(encoded) == 0 {
		return "", false
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded), template
}

func decodeHarmonyMenuIcon(icon driver.MenuIcon, size int) *imagedecode.Image {
	opts := imagedecode.Options{Layout: imagedecode.RGBA, Cover: size}
	if len(icon.Data) > 0 {
		img, err := imagedecode.Decode(icon.Data, opts)
		if err != nil {
			return nil
		}
		return img
	}
	src := icon.Source
	if src.Empty() {
		return nil
	}
	if src.Pixels != nil && !src.Pixels.Rect.Empty() {
		return imagedecode.FromPixels(src.Pixels, imagedecode.RGBA)
	}
	if len(src.Data) > 0 {
		img, err := imagedecode.Decode(src.Data, opts)
		if err != nil {
			return nil
		}
		return img
	}
	// Never block opening a system menu on a remote network fetch.
	if driver.HasSchemePrefix(src.URI, "http") || driver.HasSchemePrefix(src.URI, "https") {
		return nil
	}
	data, err := imageload.Load(context.Background(), src, nil)
	if err != nil || len(data) == 0 {
		return nil
	}
	img, err := imagedecode.Decode(data, opts)
	if err != nil {
		return nil
	}
	return img
}

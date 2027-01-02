package harmonyos

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func testMenuPNG(t *testing.T, w, h int, c color.NRGBA) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetNRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func decodeDataURIPNG(t *testing.T, uri string) image.Image {
	t.Helper()
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(uri, prefix) {
		t.Fatalf("icon URI = %q, want %q prefix", uri, prefix)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(uri, prefix))
	if err != nil {
		t.Fatalf("decode icon base64: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode icon PNG: %v", err)
	}
	return img
}

// TestMarshalPopupMenu checks the JSON PopupMenu.ets reads: the frame a menu opens from, its separators as sections, and what an item is, omitting optional fields when unset.
func TestMarshalPopupMenu(t *testing.T) {
	entries := []driver.MenuEntry{
		{Separator: true},
		{ID: 3, Label: "Name", Checkable: true, Checked: true},
		{ID: 4, Label: "Date", Checkable: true, Disabled: true},
		{Separator: true}, {Separator: true},
		{Label: "More", Items: []driver.MenuEntry{{ID: 5, Label: "Copy"}, {Separator: true}, {Label: "Plain"}}},
	}
	button := driver.NewPopupMenuItem(9, driver.Bounds{Origin: driver.Point{X: 12.5, Y: 10}, Size: driver.Size{Width: 80, Height: 30}}, entries)
	const items = `"s":[[{"l":"Name","i":3,"c":true,"k":true},{"l":"Date","i":4,"d":true,"c":true}],[{"l":"More","s":[[{"l":"Copy","i":5}],[{"l":"Plain"}]]}]]}`
	if got, want := marshalPopupMenu(&button, popupMenuOptions{}), `{"id":9,"x":12.5,"y":10,"w":80,"h":30,`+items; got != want {
		t.Errorf("from a button:\n got %s\nwant %s", got, want)
	}
	if got, want := marshalPopupMenu(&button, popupMenuOptions{rtl: true}), `{"id":9,"x":12.5,"y":10,"w":80,"h":30,"rtl":true,`+items; got != want {
		t.Errorf("right to left:\n got %s\nwant %s", got, want)
	}
	point := driver.NewPopupMenuItem(10, driver.Bounds{Origin: driver.Point{X: 7, Y: 8}}, entries[1:2])
	if got, want := marshalPopupMenu(&point, popupMenuOptions{}), `{"id":10,"x":7,"y":8,"w":0,"h":0,"s":[[{"l":"Name","i":3,"c":true,"k":true}]]}`; got != want {
		t.Errorf("at a point:\n got %s\nwant %s", got, want)
	}
	for _, none := range [][]driver.MenuEntry{nil, {{Separator: true}}} {
		if it := driver.NewPopupMenuItem(11, driver.Bounds{}, none); marshalPopupMenu(&it, popupMenuOptions{}) != "" {
			t.Errorf("a menu of %v has something to show", none)
		}
	}
}

// TestPopupMenuShortcutsAndSubtitles verifies shortcut formatting (explicit, role default, multi-stroke, localized), subtitles on action items, and omission on submenus.
func TestPopupMenuShortcutsAndSubtitles(t *testing.T) {
	entries := []driver.MenuEntry{
		{ID: 1, Label: "Copy", Role: driver.MenuCopy, Subtitle: "Plain text"},
		{ID: 2, Label: "New Window", Shortcut: "mod+shift+n"},
		{ID: 3, Label: "Delete", Shortcut: "ctrl+alt+delete", Disabled: true},
		{ID: 4, Label: "Chord", Shortcut: "mod+k mod+c"},
		{ID: 5, Label: "Zoom In", Shortcut: "mod++"},
		{ID: 6, Label: "Move Up", Shortcut: "alt+up"},
		{ID: 7, Label: "Launch", Shortcut: "meta+f5"},
		{
			Label:    "Share",
			Subtitle: "ignored on submenu",
			Shortcut: "mod+s",
			Items: []driver.MenuEntry{
				{ID: 8, Label: "Copy Link", Subtitle: "Public URL", Shortcut: "mod+l", Checkable: true, Checked: true},
			},
		},
	}
	it := driver.NewPopupMenuItem(12, driver.Bounds{Origin: driver.Point{X: 1, Y: 2}}, entries)
	raw := marshalPopupMenu(&it, popupMenuOptions{lang: "en"})
	var spec popupMenuSpec
	if err := json.Unmarshal([]byte(raw), &spec); err != nil {
		t.Fatalf("unmarshal popup menu: %v\n%s", err, raw)
	}
	if len(spec.Sections) != 1 || len(spec.Sections[0]) != 8 {
		t.Fatalf("sections = %+v", spec.Sections)
	}
	got := spec.Sections[0]
	wantShortcuts := []string{"Ctrl+C", "Ctrl+Shift+N", "Ctrl+Alt+Del", "Ctrl+K Ctrl+C", "Ctrl++", "Alt+↑", "Super+F5", ""}
	for i, want := range wantShortcuts {
		if got[i].Shortcut != want {
			t.Errorf("item %d (%s) shortcut = %q, want %q", i, got[i].Label, got[i].Shortcut, want)
		}
	}
	if got[0].Subtitle != "Plain text" {
		t.Errorf("item 0 subtitle = %q, want %q", got[0].Subtitle, "Plain text")
	}
	if got[1].Subtitle != "" {
		t.Errorf("item 1 subtitle = %q, want empty", got[1].Subtitle)
	}
	if got[7].Subtitle != "" || got[7].Shortcut != "" {
		t.Errorf("submenu kept subtitle=%q shortcut=%q, want both empty", got[7].Subtitle, got[7].Shortcut)
	}
	if len(got[7].Sections) != 1 || len(got[7].Sections[0]) != 1 {
		t.Fatalf("submenu sections = %+v", got[7].Sections)
	}
	sub := got[7].Sections[0][0]
	if sub.Subtitle != "Public URL" || sub.Shortcut != "Ctrl+L" || !sub.Checkable || !sub.Checked {
		t.Errorf("submenu leaf = %+v, want subtitle/shortcut/checked preserved", sub)
	}
}

// TestEncodePopupMenuIcon verifies SVG, multicolor vs monochrome light/dark tinting, Symbol fallback to Icon, PNG/Pixels/data URI/asset URI encoding, and skipping remote/invalid icons.
func TestEncodePopupMenuIcon(t *testing.T) {
	monoSVG, err := driver.ParseSVG([]byte(`<svg viewBox="0 0 24 24"><rect x="2" y="2" width="20" height="20" fill="currentColor"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	colorSVG, err := driver.ParseSVG([]byte(`<svg viewBox="0 0 24 24"><rect x="2" y="2" width="20" height="20" fill="#1080e0"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	pngBytes := testMenuPNG(t, 16, 16, color.NRGBA{R: 0x20, G: 0x90, B: 0xd0, A: 0xff})

	// Monochrome SVG adapts to light (black) and dark (white) and sets template=true.
	lightURI, lightTpl := encodePopupMenuIcon(driver.MenuIcon{SVG: monoSVG}, 24, false)
	darkURI, darkTpl := encodePopupMenuIcon(driver.MenuIcon{SVG: monoSVG}, 24, true)
	if !lightTpl || !darkTpl {
		t.Fatalf("monochrome SVG template flags = (%v, %v), want (true, true)", lightTpl, darkTpl)
	}
	lightImg := decodeDataURIPNG(t, lightURI)
	darkImg := decodeDataURIPNG(t, darkURI)
	if lightImg.Bounds().Dx() != 24 || darkImg.Bounds().Dx() != 24 {
		t.Fatalf("SVG sizes = (%v, %v), want 24x24", lightImg.Bounds(), darkImg.Bounds())
	}
	if r, g, b, a := lightImg.At(12, 12).RGBA(); r != 0 || g != 0 || b != 0 || a != 0xffff {
		t.Errorf("light mono SVG center = (%x,%x,%x,%x), want opaque black", r, g, b, a)
	}
	if r, g, b, a := darkImg.At(12, 12).RGBA(); r != 0xffff || g != 0xffff || b != 0xffff || a != 0xffff {
		t.Errorf("dark mono SVG center = (%x,%x,%x,%x), want opaque white", r, g, b, a)
	}

	// Multicolor SVG keeps its color unless Template is set.
	colorURI, colorTpl := encodePopupMenuIcon(driver.MenuIcon{SVG: colorSVG}, 24, true)
	if colorTpl {
		t.Error("multicolor SVG unexpectedly marked template")
	}
	colorImg := decodeDataURIPNG(t, colorURI)
	if r, g, b, _ := colorImg.At(12, 12).RGBA(); r>>8 != 0x10 || g>>8 != 0x80 || b>>8 != 0xe0 {
		t.Errorf("multicolor SVG center = (%02x,%02x,%02x), want (10,80,e0)", r>>8, g>>8, b>>8)
	}
	tintedSVGURI, tintedSVGTpl := encodePopupMenuIcon(driver.MenuIcon{SVG: colorSVG, Template: true}, 24, true)
	if !tintedSVGTpl {
		t.Error("Template multicolor SVG not marked template")
	}
	if r, g, b, a := decodeDataURIPNG(t, tintedSVGURI).At(12, 12).RGBA(); r != 0xffff || g != 0xffff || b != 0xffff || a != 0xffff {
		t.Errorf("Template multicolor SVG in dark = (%x,%x,%x,%x), want opaque white", r, g, b, a)
	}

	// PNG bytes keep original colors, and Template PNG tints for dark mode.
	pngURI, pngTpl := encodePopupMenuIcon(driver.MenuIcon{Data: pngBytes}, 24, true)
	if pngTpl {
		t.Error("plain PNG marked template")
	}
	if r, g, b, _ := decodeDataURIPNG(t, pngURI).At(12, 12).RGBA(); r>>8 != 0x20 || g>>8 != 0x90 || b>>8 != 0xd0 {
		t.Errorf("plain PNG center = (%02x,%02x,%02x), want (20,90,d0)", r>>8, g>>8, b>>8)
	}
	tplPNGURI, tplPNG := encodePopupMenuIcon(driver.MenuIcon{Data: pngBytes, Template: true}, 24, true)
	if !tplPNG {
		t.Error("template PNG not marked template")
	}
	if r, g, b, a := decodeDataURIPNG(t, tplPNGURI).At(12, 12).RGBA(); r != 0xffff || g != 0xffff || b != 0xffff || a != 0xffff {
		t.Errorf("template PNG in dark = (%x,%x,%x,%x), want opaque white", r, g, b, a)
	}

	// ImageSource.Pixels and data: URIs decode synchronously.
	rgba := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for i := 0; i < len(rgba.Pix); i += 4 {
		rgba.Pix[i], rgba.Pix[i+1], rgba.Pix[i+2], rgba.Pix[i+3] = 0xe0, 0x30, 0x40, 0xff
	}
	pixURI, _ := encodePopupMenuIcon(driver.MenuIcon{Source: driver.ImageSource{Pixels: rgba}}, 24, false)
	if r, g, b, _ := decodeDataURIPNG(t, pixURI).At(12, 12).RGBA(); r>>8 != 0xe0 || g>>8 != 0x30 || b>>8 != 0x40 {
		t.Errorf("Pixels icon center = (%02x,%02x,%02x), want (e0,30,40)", r>>8, g>>8, b>>8)
	}
	dataURI := "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)
	fromDataURI, _ := encodePopupMenuIcon(driver.MenuIcon{Source: driver.ImageSource{URI: dataURI}}, 24, false)
	if r, g, b, _ := decodeDataURIPNG(t, fromDataURI).At(12, 12).RGBA(); r>>8 != 0x20 || g>>8 != 0x90 || b>>8 != 0xd0 {
		t.Errorf("data URI icon center = (%02x,%02x,%02x), want (20,90,d0)", r>>8, g>>8, b>>8)
	}

	// Valid asset: URIs pass through for the ArkTS host's rawfile reader; traversal paths, remote URLs and bad bytes are dropped.
	if got, tpl := encodePopupMenuIcon(driver.MenuIcon{Source: driver.ImageSource{URI: "asset:icons/edit.png"}, Template: true}, 24, false); got != "asset:icons/edit.png" || !tpl {
		t.Errorf("asset icon = (%q, %v), want (asset:icons/edit.png, true)", got, tpl)
	}
	for _, bad := range []driver.MenuIcon{
		{},
		{Data: []byte("not-an-image")},
		{Source: driver.ImageSource{URI: "https://example.invalid/icon.png"}},
		{Source: driver.ImageSource{URI: "http://example.invalid/icon.png"}},
		{Source: driver.ImageSource{URI: "asset:../escape.png"}},
	} {
		if got, tpl := encodePopupMenuIcon(bad, 24, false); got != "" || tpl {
			t.Errorf("bad icon %+v = (%q, %v), want empty", bad, got, tpl)
		}
	}

	// Symbol is ignored off Apple platforms, so Icon is used as fallback (including in submenus).
	entries := []driver.MenuEntry{
		{
			ID:     1,
			Label:  "Edit",
			Symbol: "pencil",
			Icon:   driver.MenuIcon{SVG: monoSVG},
		},
		{
			Label:  "More",
			Symbol: "ellipsis.circle",
			Icon:   driver.MenuIcon{Data: pngBytes},
			Items: []driver.MenuEntry{
				{ID: 2, Label: "Inspect", Symbol: "magnifyingglass", Icon: driver.MenuIcon{SVG: monoSVG}},
				{ID: 3, Label: "Symbol Only", Symbol: "star"},
			},
		},
	}
	it := driver.NewPopupMenuItem(15, driver.Bounds{Origin: driver.Point{X: 1, Y: 2}}, entries)
	raw := marshalPopupMenu(&it, popupMenuOptions{
		encodeIcon: func(icon driver.MenuIcon) (string, bool) {
			return encodePopupMenuIcon(icon, menuIconSize(2), false)
		},
	})
	var spec popupMenuSpec
	if err := json.Unmarshal([]byte(raw), &spec); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if sec := spec.Sections[0]; !strings.HasPrefix(sec[0].Icon, "data:image/png;base64,") || !sec[0].Template {
		t.Errorf("top-level Symbol+Icon fallback = (%q, tpl=%v)", sec[0].Icon, sec[0].Template)
	} else if !strings.HasPrefix(sec[1].Icon, "data:image/png;base64,") || sec[1].Template {
		t.Errorf("submenu header icon = (%q, tpl=%v)", sec[1].Icon, sec[1].Template)
	} else if sub := sec[1].Sections[0]; !strings.HasPrefix(sub[0].Icon, "data:image/png;base64,") || !sub[0].Template {
		t.Errorf("submenu child icon = (%q, tpl=%v)", sub[0].Icon, sub[0].Template)
	} else if sub[1].Icon != "" || sub[1].Template {
		t.Errorf("symbol-only item produced icon = (%q, tpl=%v), want empty", sub[1].Icon, sub[1].Template)
	}

	// menuIconSize scales with PixelRatio and clamps to [24, 96].
	if got := menuIconSize(0); got != 24 {
		t.Errorf("menuIconSize(0) = %d, want 24", got)
	}
	if got := menuIconSize(3); got != 72 {
		t.Errorf("menuIconSize(3) = %d, want 72", got)
	}
	if got := menuIconSize(5); got != 96 {
		t.Errorf("menuIconSize(5) = %d, want 96", got)
	}
}

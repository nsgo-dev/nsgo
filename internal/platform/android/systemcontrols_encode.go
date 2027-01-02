package android

import (
	"encoding/base64"
	"encoding/json"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// systemIconPoints is the canonical square size in points at which system
// button and segmented control SVG icons are recorded for CanvasNode.play.
const systemIconPoints driver.Points = 24

// argbColor converts a driver RGBA color (or float64 encoding of one) to an
// Android ARGB int64 so unsigned 32-bit colors do not overflow through JSON.
// Zero stays zero so Java restores its Material 3 baseline color.
func argbColor(value any) int64 {
	var rgba uint32
	switch c := value.(type) {
	case driver.Color:
		rgba = uint32(c)
	case uint32:
		rgba = c
	case float64:
		rgba = uint32(c)
	case int64:
		rgba = uint32(c)
	case int:
		rgba = uint32(c)
	default:
		return 0
	}
	if rgba == 0 {
		return 0
	}
	return int64(rgba>>8 | rgba<<24)
}

// encodeSVGDrawing records svg as CanvasNode drawing operations at 24x24 points.
func encodeSVGDrawing(svg *driver.SVG, sendLanguage bool) []byte {
	if svg == nil {
		return nil
	}
	d := &driver.Drawing{}
	svg.Draw(d, driver.Size{Width: systemIconPoints, Height: systemIconPoints}, driver.RGB(0x000000))
	w := &writer{}
	writeDrawing(w, d, sendLanguage)
	r := &reader{buf: w.buf}
	n := r.u32()
	if n == 0 || int(4+n) > len(w.buf) {
		return nil
	}
	return append([]byte(nil), w.buf[4:4+int(n)]...)
}

// encodeButtonIcon encodes icon's SVG into base64 CanvasNode operations and
// reports whether the icon should be tinted as a monochrome template.
func encodeButtonIcon(icon driver.MenuIcon, sendLanguage bool) (drawing string, template bool) {
	ops := encodeSVGDrawing(icon.SVG, sendLanguage)
	if len(ops) == 0 {
		return "", true
	}
	return base64.StdEncoding.EncodeToString(ops), icon.IsTemplate()
}

type androidSegmentItem struct {
	Title        string `json:"title"`
	Drawing      []byte `json:"drawing,omitempty"`
	IconTemplate bool   `json:"iconTemplate,omitempty"`
	Disabled     bool   `json:"disabled,omitempty"`
}

// encodeSegmentItems serializes SystemSegmented's items as JSON for
// SegmentedButton.java, encoding SVG icons as base64 CanvasNode operations.
func encodeSegmentItems(items []driver.SegmentItem, sendLanguage bool) ([]byte, error) {
	list := make([]androidSegmentItem, len(items))
	for i, it := range items {
		ops := encodeSVGDrawing(it.Icon.SVG, sendLanguage)
		list[i] = androidSegmentItem{
			Title:        it.Title,
			Drawing:      ops,
			IconTemplate: len(ops) > 0 && it.Icon.IsTemplate(),
			Disabled:     it.Disabled,
		}
	}
	return json.Marshal(list)
}

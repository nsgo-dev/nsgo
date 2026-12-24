package geometry

// SelectionHighlight is the color a selection's highlight is drawn in from
// a SelectionColor c (or the platform's accent where it sets none). A color
// with an alpha of its own, any alpha below 1, is the highlight as the app
// wrote it (selection:bg-accent/20, as CSS's ::selection draws it); only a
// fully opaque one is a tint, drawn at tint, the platform's system
// highlight opacity, so an accent that also colors the handles and the
// caret keeps the text behind it readable. The line is exact: a threshold
// would turn an alpha the app chose into another. Every backend that draws
// or colors a highlight takes it from here, so one color looks the same
// everywhere.
func (c Color) SelectionHighlight(tint float32) Color {
	if c&0xff == 0xff {
		return c.Faded(tint)
	}
	return c
}

// SelectionHandle is the color a selection's touch handles are drawn in
// from a SelectionColor c: c made opaque, as a handle is a control the
// finger has to find, as solid as the system's own. A transparent color
// stays transparent: apps set one to show no selection of the platform's,
// and the handles go with the highlight. As only the alpha changes, a
// highlight's handles are its color's.
func (c Color) SelectionHandle() Color {
	if c&0xff == 0 {
		return c
	}
	return c | 0xff
}

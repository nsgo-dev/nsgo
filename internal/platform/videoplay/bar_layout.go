package videoplay

// Bar layout geometry and hit zones shared by the drawing layer and
// pointer dispatch so drawn controls and hit targets cannot drift apart.
// The layout follows native browser video controls: a thin progress track
// across the bottom edge, and above it a row with a round play button and
// the time on the left, and volume and fullscreen buttons on the right.

// Control bar layout constants in points, shared with the drawing layer.
const (
	BarHeight = 48 // total control bar height
	BarPad    = 12 // horizontal edge padding
	PlaySize  = 28 // round play button diameter
	IconSize  = 28 // volume and fullscreen button width
	TimeWidth = 88 // time readout width beside the play button
	// TrackH is the bottom progress track's hit height; the track itself
	// draws 3pt tall centered inside it.
	TrackH = 9
	// RowGap is the horizontal gap between adjacent row elements.
	RowGap = 8

	// MinBarWidth is the minimum view width that fits play, volume and
	// fullscreen buttons without overlapping.
	MinBarWidth = BarPad + PlaySize + RowGap + IconSize + RowGap + IconSize + BarPad
	// MinTimeBarWidth is the minimum view width that also fits the time
	// readout between the play and volume buttons without overlapping.
	MinTimeBarWidth = BarPad + PlaySize + RowGap + TimeWidth + RowGap + IconSize + RowGap + IconSize + BarPad
)

// Zone is the control bar hit region for a press.
type Zone uint8

const (
	// ZoneNone is outside the control bar or on blank bar space: inert,
	// matching browser bars so blank clicks neither seek nor pass through.
	ZoneNone Zone = iota
	ZonePlay
	// ZoneTime is the time readout region: inert, kept distinct so nearby
	// buttons do not absorb presses over the time text.
	ZoneTime
	// ZoneTrack is the bottom progress track: a press starts scrubbing.
	ZoneTrack
	ZoneVolume
	ZoneFullscreen
)

// FitsBar reports whether a view of width w by height h points has room
// to draw and hit-test the control bar.
func FitsBar(w, h float32) bool {
	return w >= MinBarWidth && h >= BarHeight
}

// ShowTime reports whether a bar of width w points has room for the time
// readout without overlapping the volume button.
func ShowTime(w float32) bool {
	return w >= MinTimeBarWidth
}

// Hit returns the control bar zone at (x, y) in view-local points for a
// bar anchored to the bottom of a w by h area, or ZoneNone outside the
// bar or on blank space.
func Hit(x, y, w, h float32) Zone {
	if !FitsBar(w, h) || x < 0 || x >= w || y < h-BarHeight || y >= h {
		return ZoneNone
	}
	if y >= h-TrackH {
		return ZoneTrack
	}
	switch {
	case x >= BarPad && x < BarPad+PlaySize:
		return ZonePlay
	case ShowTime(w) && x >= BarPad+PlaySize+RowGap && x < BarPad+PlaySize+RowGap+TimeWidth:
		return ZoneTime
	case x >= w-BarPad-IconSize-RowGap-IconSize && x < w-BarPad-IconSize-RowGap:
		return ZoneVolume
	case x >= w-BarPad-IconSize && x < w-BarPad:
		return ZoneFullscreen
	}
	return ZoneNone
}

// TrackFraction maps a horizontal point coordinate x on a bar of width w
// to a playback fraction in [0, 1], clamped at both ends (0 for a
// degenerate narrow bar).
func TrackFraction(x, w float32) float64 {
	start, end := float64(BarPad), float64(w-BarPad)
	if end <= start {
		return 0
	}
	f := (float64(x) - start) / (end - start)
	if f < 0 {
		return 0
	}
	if f > 1 {
		return 1
	}
	return f
}

// TrackX is the inverse of TrackFraction: it maps a playback fraction f
// in [0, 1] to the playhead's point X coordinate on a bar of width w.
func TrackX(f float64, w float32) float32 {
	start, end := float64(BarPad), float64(w-BarPad)
	if end <= start {
		return float32(start)
	}
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	return float32(start + f*(end-start))
}

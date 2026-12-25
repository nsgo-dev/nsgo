package videoplay

import "testing"

func hitZonesTable() []struct {
	name       string
	x, y, w, h float32
	want       Zone
} {
	const w, h = float32(640), float32(360)
	rowMid := h - BarHeight + (BarHeight-TrackH)/2
	return []struct {
		name       string
		x, y, w, h float32
		want       Zone
	}{
		{"bottom strip hits track", w / 2, h - 3, w, h, ZoneTrack},
		{"track top edge hits track", w / 2, h - TrackH, w, h, ZoneTrack},
		{"track left of view is none", -1, h - 3, w, h, ZoneNone},
		{"track past right of view is none", w, h - 3, w, h, ZoneNone},
		{"round play button center", BarPad + PlaySize/2, rowMid, w, h, ZonePlay},
		{"play button left edge", BarPad, rowMid, w, h, ZonePlay},
		{"time readout is ZoneTime", BarPad + PlaySize + RowGap + TimeWidth/2, rowMid, w, h, ZoneTime},
		{"volume button center", w - BarPad - IconSize - RowGap - IconSize/2, rowMid, w, h, ZoneVolume},
		{"gap between volume and fullscreen is none", w - BarPad - IconSize - RowGap/2, rowMid, w, h, ZoneNone},
		{"fullscreen button center", w - BarPad - IconSize/2, rowMid, w, h, ZoneFullscreen},
		{"blank space on button row is none", w / 2, rowMid, w, h, ZoneNone},
		{"above control bar is none", w / 2, h - BarHeight - 1, w, h, ZoneNone},
		{"below control bar is none", w / 2, h, w, h, ZoneNone},
		// Narrow bar without room for time keeps volume clickable and omits ZoneTime.
		{"narrow bar volume is not shadowed by time", 180 - BarPad - IconSize - RowGap - IconSize/2, rowMid, 180, h, ZoneVolume},
		{"narrow bar omits time zone", BarPad + PlaySize + RowGap + 4, rowMid, 180, h, ZoneNone},
		{"narrow bar keeps play button", BarPad + PlaySize/2, rowMid, 180, h, ZonePlay},
		{"narrow bar keeps fullscreen button", 180 - BarPad - IconSize/2, rowMid, 180, h, ZoneFullscreen},
		// Too small to fit the bar returns ZoneNone everywhere.
		{"too narrow returns none on play", BarPad + PlaySize/2, rowMid, MinBarWidth - 1, h, ZoneNone},
		{"too narrow returns none on track", 50, h - 3, MinBarWidth - 1, h, ZoneNone},
		{"too short returns none on track", w / 2, BarHeight - 4, w, BarHeight - 1, ZoneNone},
	}
}

func TestBarHit(t *testing.T) {
	for _, c := range hitZonesTable() {
		if got := Hit(c.x, c.y, c.w, c.h); got != c.want {
			t.Fatalf("%s: Hit(%v,%v,%v,%v) = %v, want %v", c.name, c.x, c.y, c.w, c.h, got, c.want)
		}
	}
}

func TestBarFitsAndShowTime(t *testing.T) {
	if FitsBar(MinBarWidth-1, BarHeight) || FitsBar(MinBarWidth, BarHeight-1) {
		t.Fatal("FitsBar returned true below minimum size")
	}
	if !FitsBar(MinBarWidth, BarHeight) {
		t.Fatal("FitsBar returned false at minimum size")
	}
	if ShowTime(MinTimeBarWidth - 1) {
		t.Fatal("ShowTime returned true below minimum time width")
	}
	if !ShowTime(MinTimeBarWidth) {
		t.Fatal("ShowTime returned false at minimum time width")
	}
}

func TestTrackFraction(t *testing.T) {
	const w = float32(640)
	if got := TrackFraction(BarPad, w); got != 0 {
		t.Fatalf("track left edge = %v, want 0", got)
	}
	if got := TrackFraction(w-BarPad, w); got != 1 {
		t.Fatalf("track right edge = %v, want 1", got)
	}
	if got := TrackFraction(w/2, w); got <= 0.49 || got >= 0.51 {
		t.Fatalf("track midpoint = %v, want ~0.5", got)
	}
	if got := TrackFraction(0, w); got != 0 {
		t.Fatalf("left clamp = %v, want 0", got)
	}
	if got := TrackFraction(w+10, w); got != 1 {
		t.Fatalf("right clamp = %v, want 1", got)
	}
	if got := TrackFraction(100, BarPad); got != 0 {
		t.Fatalf("degenerate narrow bar = %v, want 0", got)
	}
}

func TestTrackX(t *testing.T) {
	const w = float32(640)
	if got := TrackX(0, w); got != BarPad {
		t.Fatalf("TrackX(0) = %v, want %v", got, float32(BarPad))
	}
	if got := TrackX(1, w); got != w-BarPad {
		t.Fatalf("TrackX(1) = %v, want %v", got, w-BarPad)
	}
	if got := TrackX(0.5, w); got != w/2 {
		t.Fatalf("TrackX(0.5) = %v, want %v", got, w/2)
	}
	if got := TrackX(-0.5, w); got != BarPad {
		t.Fatalf("TrackX(-0.5) = %v, want %v", got, float32(BarPad))
	}
	if got := TrackX(1.5, w); got != w-BarPad {
		t.Fatalf("TrackX(1.5) = %v, want %v", got, w-BarPad)
	}
	if got := TrackX(0.5, BarPad); got != BarPad {
		t.Fatalf("TrackX degenerate = %v, want %v", got, float32(BarPad))
	}
}

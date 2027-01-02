package windows

import "testing"

func TestPlaceRectCenteredIn(t *testing.T) {
	work := rect{Left: 0, Top: 40, Right: 1920, Bottom: 1080}
	tests := []struct {
		name         string
		cx, cy       int32
		work         rect
		fit          bool
		wantX, wantY int32
		wantW, wantH int32
	}{
		{
			name: "fits inside work area",
			cx:   400, cy: 300, work: work, fit: true,
			wantX: 760, wantY: 410, wantW: 400, wantH: 300,
		},
		{
			name: "larger than work area with fit",
			cx:   2400, cy: 1400, work: work, fit: true,
			wantX: 0, wantY: 40, wantW: 1920, wantH: 1040,
		},
		{
			name: "larger than work area without fit",
			cx:   2400, cy: 1400, work: work, fit: false,
			wantX: 0, wantY: 40, wantW: 2400, wantH: 1400,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x, y, w, h := placeRectCenteredIn(tt.cx, tt.cy, tt.work, tt.fit)
			if x != tt.wantX || y != tt.wantY || w != tt.wantW || h != tt.wantH {
				t.Errorf("got (%d, %d, %d, %d), want (%d, %d, %d, %d)", x, y, w, h, tt.wantX, tt.wantY, tt.wantW, tt.wantH)
			}
		})
	}
}

func TestPlaceRectCenteredOver(t *testing.T) {
	work := rect{Left: 0, Top: 40, Right: 1920, Bottom: 1080}
	leftMonitor := rect{Left: -1920, Top: 0, Right: 0, Bottom: 1040}
	tests := []struct {
		name         string
		parent       rect
		cx, cy       int32
		work         rect
		fit          bool
		wantX, wantY int32
		wantW, wantH int32
	}{
		{
			name:   "smaller child centered over parent",
			parent: rect{Left: 200, Top: 160, Right: 800, Bottom: 660},
			cx:     300, cy: 200, work: work, fit: true,
			wantX: 350, wantY: 310, wantW: 300, wantH: 200,
		},
		{
			name:   "larger child centered over smaller parent",
			parent: rect{Left: 500, Top: 400, Right: 700, Bottom: 520},
			cx:     400, cy: 300, work: work, fit: true,
			wantX: 400, wantY: 310, wantW: 400, wantH: 300,
		},
		{
			name:   "clamped to top-left taskbar work area",
			parent: rect{Left: 10, Top: 45, Right: 210, Bottom: 145},
			cx:     400, cy: 300, work: work, fit: true,
			wantX: 0, wantY: 40, wantW: 400, wantH: 300,
		},
		{
			name:   "clamped to bottom-right work area",
			parent: rect{Left: 1750, Top: 940, Right: 1950, Bottom: 1090},
			cx:     300, cy: 200, work: work, fit: true,
			wantX: 1620, wantY: 880, wantW: 300, wantH: 200,
		},
		{
			name:   "negative multi-monitor coordinates",
			parent: rect{Left: -1100, Top: 200, Right: -500, Bottom: 600},
			cx:     200, cy: 100, work: leftMonitor, fit: true,
			wantX: -900, wantY: 350, wantW: 200, wantH: 100,
		},
		{
			name:   "negative multi-monitor clamped to right edge of left monitor",
			parent: rect{Left: -120, Top: 200, Right: 80, Bottom: 400},
			cx:     300, cy: 200, work: leftMonitor, fit: true,
			wantX: -300, wantY: 200, wantW: 300, wantH: 200,
		},
		{
			name:   "child larger than work area with fit",
			parent: rect{Left: 400, Top: 300, Right: 800, Bottom: 600},
			cx:     2400, cy: 1400, work: work, fit: true,
			wantX: 0, wantY: 40, wantW: 1920, wantH: 1040,
		},
		{
			name:   "child larger than work area without fit stays reachable",
			parent: rect{Left: 400, Top: 300, Right: 800, Bottom: 600},
			cx:     2400, cy: 1400, work: work, fit: false,
			wantX: 0, wantY: 40, wantW: 2400, wantH: 1400,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x, y, w, h := placeRectCenteredOver(tt.parent, tt.cx, tt.cy, tt.work, tt.fit)
			if x != tt.wantX || y != tt.wantY || w != tt.wantW || h != tt.wantH {
				t.Errorf("got (%d, %d, %d, %d), want (%d, %d, %d, %d)", x, y, w, h, tt.wantX, tt.wantY, tt.wantW, tt.wantH)
			}
		})
	}
}

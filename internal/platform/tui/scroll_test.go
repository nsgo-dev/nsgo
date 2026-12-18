package tui

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCellWheelStopsAtSnapPoints(t *testing.T) {
	for _, tc := range []struct {
		name     string
		behavior driver.ScrollBehavior
		want     []driver.Points // offsets after each notch down, then one up
	}{
		{"free", driver.ScrollBehavior{}, []driver.Points{48, 96, 48}},
		{"paging", driver.ScrollBehavior{Paging: true}, []driver.Points{160, 320, 160}},
		{"interval", driver.ScrollBehavior{SnapToInterval: 100}, []driver.Points{100, 200, 100}},
		{"offsets", driver.ScrollBehavior{SnapToOffsets: []driver.Points{30, 250}}, []driver.Points{250, 640, 250}},
	} {
		tr, events := contentTree(driver.KindScroll, driver.Size{Width: 160, Height: 160},
			driver.MountItem{Kind: driver.ItemScrollConfig, ID: 2, Payload: &driver.ScrollConfig{Behavior: tc.behavior}},
			driver.MountItem{Kind: driver.ItemScrollContent, ID: 2, Size: driver.Size{Width: 160, Height: 800}})
		at := driver.Point{X: 40, Y: 40}
		var got []driver.Points
		for _, d := range []driver.Points{48, 48, -48} {
			tr.wheel(at, driver.Point{Y: d})
			got = append(got, tr.views[2].offset.Y)
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Fatalf("%s: offsets %v, want %v", tc.name, got, tc.want)
			}
		}
		if last := (*events)[len(*events)-1]; last.Kind != driver.EventScrollEnd || last.Point.Y != got[2] {
			t.Fatalf("%s: last event %+v", tc.name, last)
		}
	}
}

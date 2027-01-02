package linux

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCenterOverParentPosition(t *testing.T) {
	primary := driver.DisplayInfo{
		ID:           "DP-1",
		Frame:        driver.Bounds{Origin: driver.Point{X: 0, Y: 0}, Size: driver.Size{Width: 1920, Height: 1080}},
		VisibleFrame: driver.Bounds{Origin: driver.Point{X: 0, Y: 27}, Size: driver.Size{Width: 1920, Height: 1053}},
		Main:         true,
	}
	right := driver.DisplayInfo{
		ID:           "DP-2",
		Frame:        driver.Bounds{Origin: driver.Point{X: 1920, Y: 0}, Size: driver.Size{Width: 1280, Height: 720}},
		VisibleFrame: driver.Bounds{Origin: driver.Point{X: 1920, Y: 0}, Size: driver.Size{Width: 1280, Height: 720}},
	}
	left := driver.DisplayInfo{
		ID:           "HDMI-1",
		Frame:        driver.Bounds{Origin: driver.Point{X: -1920, Y: 0}, Size: driver.Size{Width: 1920, Height: 1080}},
		VisibleFrame: driver.Bounds{Origin: driver.Point{X: -1920, Y: 0}, Size: driver.Size{Width: 1920, Height: 1040}},
	}
	screens := []driver.DisplayInfo{primary, right, left}

	tests := []struct {
		name    string
		parent  driver.Bounds
		child   driver.Size
		screens []driver.DisplayInfo
		want    driver.Point
	}{
		{
			name:    "smaller child centered over parent",
			parent:  driver.Bounds{Origin: driver.Point{X: 200, Y: 150}, Size: driver.Size{Width: 400, Height: 300}},
			child:   driver.Size{Width: 200, Height: 100},
			screens: screens,
			want:    driver.Point{X: 300, Y: 250},
		},
		{
			name:    "larger child centered over smaller parent",
			parent:  driver.Bounds{Origin: driver.Point{X: 500, Y: 400}, Size: driver.Size{Width: 200, Height: 120}},
			child:   driver.Size{Width: 400, Height: 300},
			screens: screens,
			want:    driver.Point{X: 400, Y: 310},
		},
		{
			name:    "clamped to top-left visible frame respecting panel inset",
			parent:  driver.Bounds{Origin: driver.Point{X: 10, Y: 30}, Size: driver.Size{Width: 160, Height: 100}},
			child:   driver.Size{Width: 300, Height: 240},
			screens: screens,
			want:    driver.Point{X: 0, Y: 27},
		},
		{
			name:    "clamped to bottom-right visible frame",
			parent:  driver.Bounds{Origin: driver.Point{X: 1750, Y: 950}, Size: driver.Size{Width: 200, Height: 120}},
			child:   driver.Size{Width: 300, Height: 200},
			screens: screens,
			want:    driver.Point{X: 1620, Y: 880},
		},
		{
			name:    "child larger than visible frame pins top-left inside visible frame",
			parent:  driver.Bounds{Origin: driver.Point{X: 400, Y: 300}, Size: driver.Size{Width: 200, Height: 150}},
			child:   driver.Size{Width: 2400, Height: 1400},
			screens: screens,
			want:    driver.Point{X: 0, Y: 27},
		},
		{
			name:    "multi-monitor secondary right display clamps to its own visible frame",
			parent:  driver.Bounds{Origin: driver.Point{X: 1930, Y: 100}, Size: driver.Size{Width: 200, Height: 120}},
			child:   driver.Size{Width: 300, Height: 200},
			screens: screens,
			want:    driver.Point{X: 1920, Y: 60},
		},
		{
			name:    "multi-monitor negative left display",
			parent:  driver.Bounds{Origin: driver.Point{X: -1000, Y: 200}, Size: driver.Size{Width: 400, Height: 300}},
			child:   driver.Size{Width: 200, Height: 100},
			screens: screens,
			want:    driver.Point{X: -900, Y: 300},
		},
		{
			name:    "off-screen parent clamps to nearest display",
			parent:  driver.Bounds{Origin: driver.Point{X: 5000, Y: 200}, Size: driver.Size{Width: 200, Height: 120}},
			child:   driver.Size{Width: 300, Height: 200},
			screens: screens,
			want:    driver.Point{X: 2900, Y: 160},
		},
		{
			name:   "empty visible frame falls back to display frame",
			parent: driver.Bounds{Origin: driver.Point{X: 10, Y: 10}, Size: driver.Size{Width: 100, Height: 100}},
			child:  driver.Size{Width: 200, Height: 200},
			screens: []driver.DisplayInfo{{
				ID:    "DP-1",
				Frame: driver.Bounds{Origin: driver.Point{X: 0, Y: 0}, Size: driver.Size{Width: 800, Height: 600}},
			}},
			want: driver.Point{X: 0, Y: 0},
		},
		{
			name:    "without screens returns unclamped centered origin",
			parent:  driver.Bounds{Origin: driver.Point{X: 100, Y: 80}, Size: driver.Size{Width: 400, Height: 300}},
			child:   driver.Size{Width: 200, Height: 100},
			screens: nil,
			want:    driver.Point{X: 200, Y: 180},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := centerOverParentPosition(tt.parent, tt.child, tt.screens); got != tt.want {
				t.Errorf("centerOverParentPosition(%+v, %+v) = %+v, want %+v", tt.parent, tt.child, got, tt.want)
			}
		})
	}
}

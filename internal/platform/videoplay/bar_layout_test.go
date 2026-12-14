//go:build !js

package videoplay

import "testing"

// bar_layout_test.go 控制条布局与命中分区（纯几何，无平台依赖——mac 可
// 跑）。布局对齐浏览器原生视频控件（2026-12-14 全套对齐定案）：底部细
// 进度条贯穿全宽，其上一行按钮——播放圆钮、时间、音量、全屏。

func hitZonesTable() []struct {
	name       string
	x, y, w, h float32
	want       Zone
} {
	const w, h = float32(640), float32(360)
	return []struct {
		name       string
		x, y, w, h float32
		want       Zone
	}{
		{"底条命中进度条", w / 2, h - 3, w, h, ZoneTrack},
		{"底条上沿命中进度条", w / 2, h - TrackH, w, h, ZoneTrack},
		{"播放圆钮", BarPad + PlaySize/2, h - BarHeight + (BarHeight-TrackH)/2, w, h, ZonePlay},
		{"播放钮左边界", BarPad, h - BarHeight + (BarHeight-TrackH)/2, w, h, ZonePlay},
		{"时间区无操作", BarPad + PlaySize + 8 + TimeWidth/2, h - BarHeight + (BarHeight-TrackH)/2, w, h, ZoneTime},
		{"音量钮", w - BarPad - IconSize - RowGap - IconSize/2, h - BarHeight + (BarHeight-TrackH)/2, w, h, ZoneVolume},
		{"音量全屏间隙无操作", w - BarPad - IconSize - RowGap/2, h - BarHeight + (BarHeight-TrackH)/2, w, h, ZoneNone},
		{"全屏钮", w - BarPad - IconSize/2, h - BarHeight + (BarHeight-TrackH)/2, w, h, ZoneFullscreen},
		{"按钮行空白无操作", w / 2, h - BarHeight + (BarHeight-TrackH)/2, w, h, ZoneNone},
		{"控制条之外", w / 2, h - BarHeight - 1, w, h, ZoneNone},
		{"条上边界外", w / 2, h, w, h, ZoneNone},
	}
}

func TestBarHit(t *testing.T) {
	for _, c := range hitZonesTable() {
		if got := Hit(c.x, c.y, c.w, c.h); got != c.want {
			t.Fatalf("%s: Hit(%v,%v,%v,%v) = %v, want %v", c.name, c.x, c.y, c.w, c.h, got, c.want)
		}
	}
}

func TestTrackFraction(t *testing.T) {
	const w = float32(640)
	if got := TrackFraction(BarPad, w); got != 0 {
		t.Fatalf("条左端 = %v, want 0", got)
	}
	if got := TrackFraction(w-BarPad, w); got != 1 {
		t.Fatalf("条右端 = %v, want 1", got)
	}
	if got := TrackFraction(w/2, w); got <= 0.49 || got >= 0.51 {
		t.Fatalf("条中点 = %v, want ~0.5", got)
	}
	if got := TrackFraction(0, w); got != 0 {
		t.Fatalf("条左外 clamp = %v, want 0", got)
	}
	if got := TrackFraction(w+10, w); got != 1 {
		t.Fatalf("条右外 clamp = %v, want 1", got)
	}
	if got := TrackFraction(100, BarPad); got != 0 {
		t.Fatalf("退化窄条 = %v, want 0", got)
	}
}

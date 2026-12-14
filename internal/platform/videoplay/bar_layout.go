//go:build !js

// bar_layout.go 视频控制条的布局与命中分区——平台绘制层（画按钮/进度条）
// 与命中层（指针分派）共用的唯一几何事实源。布局对齐浏览器原生视频控件
// （2026-12-14 服务卡视频/控制条全套对齐定案）：底部细进度条贯穿全宽，
// 其上一行按钮——播放圆钮、时间（紧随其后）、音量与全屏（右端）。
package videoplay

// 控制条布局常量（pt）。导出给平台绘制层按同值作画。
const (
	BarHeight = 48 // 控制条总高
	BarPad    = 12 // 左右留白
	PlaySize  = 28 // 播放圆钮直径
	IconSize  = 28 // 音量/全屏钮宽
	TimeWidth = 88 // 时间文本宽（紧跟播放钮）
	// TrackH 是底部进度条的点击区高；条本身画 3pt 居其中。
	TrackH = 9
	// RowGap 是播放钮与时间文本的间距。
	RowGap = 8
)

// Zone 是一次按压命中控制条后落进的分区。
type Zone uint8

const (
	// ZoneNone 是控制条空白与条外：不承载操作（浏览器同语义——空白点
	// 击不 seek、不翻页面）。
	ZoneNone Zone = iota
	ZonePlay
	// ZoneTime 是时间文本区：无操作，单独分区是命中面不越过它吸走
	// 旁边按钮的点击。
	ZoneTime
	// ZoneTrack 是底部进度条：按压开始拖动 seek。
	ZoneTrack
	ZoneVolume
	ZoneFullscreen
)

// Hit 返回控制条内点 (x, y)（视图本地 pt，条底在 y=h）落进的分区；条外
// 与空白回 ZoneNone。
func Hit(x, y, w, h float32) Zone {
	if y < h-BarHeight || y >= h {
		return ZoneNone
	}
	if y >= h-TrackH {
		return ZoneTrack
	}
	switch {
	case x >= BarPad && x < BarPad+PlaySize:
		return ZonePlay
	case x >= BarPad+PlaySize+RowGap && x < BarPad+PlaySize+RowGap+TimeWidth:
		return ZoneTime
	case x >= w-BarPad-IconSize-RowGap-IconSize && x < w-BarPad-IconSize-RowGap:
		return ZoneVolume
	case x >= w-BarPad-IconSize && x < w-BarPad:
		return ZoneFullscreen
	}
	return ZoneNone
}

// TrackFraction 返回进度条上 pt x 的播放比例（0..1，两端外 clamp；退化
// 窄条回 0）。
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

// TrackX 是 TrackFraction 的逆：播放比例 f 在进度条上的 pt x（绘制层画
// playhead 用）。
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

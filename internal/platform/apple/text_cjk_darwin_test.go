//go:build darwin

package apple

import (
	"math"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestHardBreaksAfterMixedCJKHaveSeparateCaretLines(t *testing.T) {
	eng := TextEngine{}
	for _, tc := range []struct {
		count int
		tail  string
	}{
		{3, "文"},
		{9, "\u200b"},
		{26, "\\"},
	} {
		text := "a中" + strings.Repeat("\n", tc.count) + tc.tail
		p := eng.Prepare(&driver.AttributedText{
			Text: text,
			Style: driver.TextStyle{
				Font:  driver.Font{Size: 14, Weight: driver.FontWeightNormal, Language: "en-CN"},
				Color: driver.RGB(0x111111),
			},
		})
		defer p.Release()
		sz := p.Measure(320)
		l := p.Layout(sz).(*Layout)
		defer l.Release()
		lines := l.TextLines()
		if len(lines) != tc.count+1 {
			t.Fatalf("count=%d tail=%q: got %d lines, want %d", tc.count, tc.tail, len(lines), tc.count+1)
		}
		prevY := lines[0].Bounds.Origin.Y
		for i := 1; i < len(lines); i++ {
			caret, ok := l.CaretRect(driver.Caret{Offset: utf16LenOf(text[:lines[i].Start])})
			if !ok {
				t.Fatalf("count=%d break %d: missing caret rect", tc.count, i)
			}
			if caret.Origin.Y <= prevY {
				t.Fatalf("count=%d break %d: caret Y=%v did not advance past %v", tc.count, i, caret.Origin.Y, prevY)
			}
			prevY = caret.Origin.Y
		}
	}
}

func TestNaturalFixedLineHeightPureCJK(t *testing.T) {
	eng := TextEngine{}
	for _, tc := range []struct {
		size driver.Points
		lh   driver.Points
	}{
		{13, 16},
		{22, 26},
		{28, 33},
	} {
		for _, sample := range []struct {
			text  string
			lines int
		}{
			{"用于新对话。", 1},
			{"2 个模型\n暂时无法读取额度", 2},
		} {
			p := eng.Prepare(&driver.AttributedText{
				Text: sample.text,
				Style: driver.TextStyle{
					Font:       driver.Font{Size: tc.size, Weight: driver.FontWeightNormal, Language: "zh-CN"},
					Color:      driver.RGB(0x111111),
					LineHeight: tc.lh,
				},
			})
			defer p.Release()
			sz := p.Measure(300)
			wantH := float64(tc.lh) * float64(sample.lines)
			if math.Abs(float64(sz.Height)-wantH) > 0.01 {
				t.Fatalf("%v/%v %q: measured height=%v, want %v", tc.size, tc.lh, sample.text, sz.Height, wantH)
			}
			l := p.Layout(sz).(*Layout)
			defer l.Release()
			lines := l.TextLines()
			if len(lines) != sample.lines {
				t.Fatalf("%v/%v %q: got %d lines, want %d", tc.size, tc.lh, sample.text, len(lines), sample.lines)
			}
			for i, ln := range lines {
				if math.Abs(float64(ln.Bounds.Size.Height)-float64(tc.lh)) > 0.01 {
					t.Fatalf("%v/%v %q line %d: box height=%v, want %v", tc.size, tc.lh, sample.text, i, ln.Bounds.Size.Height, tc.lh)
				}
			}
		}
	}
}

func TestTallerEllipsisTruncationFitsMeasuredBox(t *testing.T) {
	eng := TextEngine{}
	sample := "测试完整中文截断文字高度问题应该能正常测量显示中文截断文字高度问题中文文字中文文字中文文字"
	for _, tc := range []struct {
		size   driver.Points
		weight driver.FontWeight
	}{
		{20, driver.FontWeightNormal},
		{14, driver.FontWeight(900)},
		{14, 450},
		{14, driver.FontWeightMedium},
	} {
		for _, lh := range []driver.Points{0, 24} {
			for _, maxLines := range []int{1, 2} {
				for _, mode := range []driver.EllipsizeMode{driver.EllipsizeTail, driver.EllipsizeHead, driver.EllipsizeMiddle} {
					p := eng.Prepare(&driver.AttributedText{
						Text:      sample,
						MaxLines:  maxLines,
						Ellipsize: mode,
						Style: driver.TextStyle{
							Font:       driver.Font{Size: tc.size, Weight: tc.weight, Language: "zh-CN"},
							Color:      driver.RGB(0x111111),
							LineHeight: lh,
						},
					})
					sz := p.Measure(140)
					l := p.Layout(sz).(*Layout)
					lines := l.TextLines()
					if len(lines) != maxLines {
						l.Release()
						p.Release()
						t.Fatalf("size=%v weight=%v lh=%v max=%d mode=%v: got %d lines",
							tc.size, tc.weight, lh, maxLines, mode, len(lines))
					}
					if lh > 0 && math.Abs(float64(sz.Height)-float64(lh)*float64(maxLines)) > 0.01 {
						l.Release()
						p.Release()
						t.Fatalf("size=%v weight=%v lh=%v max=%d mode=%v: height=%v want %v",
							tc.size, tc.weight, lh, maxLines, mode, sz.Height, float64(lh)*float64(maxLines))
					}
					last := lines[len(lines)-1]
					bottom := last.Bounds.Origin.Y + last.Bounds.Size.Height
					if float64(bottom) > float64(sz.Height)+1.0 {
						l.Release()
						p.Release()
						t.Fatalf("size=%v weight=%v lh=%v max=%d mode=%v: last line bottom %v exceeds measured height %v",
							tc.size, tc.weight, lh, maxLines, mode, bottom, sz.Height)
					}
					l.Release()
					p.Release()
				}
			}
		}
	}
}

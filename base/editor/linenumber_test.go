package editor

import (
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// lineCountEngine is the headless text engine, counting the lines each text was last laid out on.
type lineCountEngine struct {
	core.ApproxTextEngine
	mu    sync.Mutex
	lines map[string]int
}

func (e *lineCountEngine) Prepare(t *driver.AttributedText) driver.PreparedText {
	return lineCountText{e.ApproxTextEngine.Prepare(t), t.Text, e}
}

type lineCountText struct {
	driver.PreparedText
	text   string
	engine *lineCountEngine
}

func (p lineCountText) Layout(size core.Size) driver.TextLayout {
	l := p.PreparedText.Layout(size)
	p.engine.mu.Lock()
	defer p.engine.mu.Unlock()
	p.engine.lines[p.text] = len(l.(core.LineLayout).TextLines())
	return l
}

// TestLineNumbersStayOnOneLine lays out numbers of one to three digits in the gutter, whose width follows them: none wraps between its digits, at any font size or in a wider style of the app's.
func TestLineNumbersStayOnOneLine(t *testing.T) {
	const rows = 120
	for name, tc := range map[string]struct {
		size  core.Points
		style core.Style
	}{
		"size 11": {size: 11},
		"size 12": {size: 12},
		"size 13": {size: 13},
		"size 14": {size: 14},
		"wider":   {size: 13, style: core.Style{FontSize: 16, LetterSpacing: 1}},
	} {
		t.Run(name, func(t *testing.T) {
			engine := &lineCountEngine{lines: map[string]int{}}
			nsgotest.Start(t, func(*core.Scope) core.Node {
				return Editor{DefaultValue: strings.Repeat("\n", rows-1), FontSize: tc.size, LineHeight: 10,
					Style: core.Style{Width: core.Pt(400), Height: core.Pt(10 * rows)}, Styles: Styles{LineNumber: tc.style}}
			}, nsgotest.TextEngine(engine), nsgotest.Size(400, 10*rows), nsgotest.Environment(core.Environment{Idiom: core.IdiomDesktop, OS: core.OSLinux}))
			engine.mu.Lock()
			defer engine.mu.Unlock()
			for _, n := range []int{1, 9, 10, 11, 48, 99, 100, 111, rows} {
				if got := engine.lines[strconv.Itoa(n)]; got != 1 {
					t.Errorf("line number %d is laid out on %d lines, want 1", n, got)
				}
			}
		})
	}
}

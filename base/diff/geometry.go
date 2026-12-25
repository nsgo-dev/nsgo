package diff

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Rows are not of one height: a row is its lines (one, or with SoftWrap
// the wrapped lines of its line, in a split row the taller side's) times
// the line height, or a separator's height, plus the annotations under
// it. rowGeometry holds per-row heights in a 1-indexed Fenwick tree so
// height() is O(1), top()/bottom()/rowAt() are O(log N), and updating one
// row's annotation height on OnLayout is O(log N) instead of O(N).

type rowGeometry struct {
	n     int
	base  []float32
	extra []float32
	bit   []float64
	total float64
}

func (g *rowGeometry) build(base, extra []float32) {
	g.n = len(base)
	g.base = base
	g.extra = extra
	if cap(g.bit) < g.n+1 {
		g.bit = make([]float64, g.n+1)
	} else {
		g.bit = g.bit[:g.n+1]
		clear(g.bit)
	}
	total := 0.0
	for i := range g.n {
		h := float64(base[i]) + float64(extra[i])
		total += h
		idx := i + 1
		g.bit[idx] += h
		if parent := idx + (idx & -idx); parent <= g.n {
			g.bit[parent] += g.bit[idx]
		}
	}
	g.total = total
}

func (g *rowGeometry) height() float32 {
	return float32(g.total)
}

func (g *rowGeometry) top(i int) float32 {
	if i <= 0 {
		return 0
	}
	if i >= g.n {
		return float32(g.total)
	}
	sum := 0.0
	for idx := i; idx > 0; idx -= idx & -idx {
		sum += g.bit[idx]
	}
	return float32(sum)
}

func (g *rowGeometry) bottom(i int) float32 {
	return g.top(i + 1)
}

func (g *rowGeometry) rowAt(y float32) int {
	if g.n == 0 || y < 0 {
		return 0
	}
	target := float64(y)
	idx := 0
	acc := 0.0
	bit := 1
	for bit<<1 <= g.n {
		bit <<= 1
	}
	for ; bit > 0; bit >>= 1 {
		next := idx + bit
		if next <= g.n && acc+g.bit[next] <= target {
			idx = next
			acc += g.bit[next]
		}
	}
	return min(idx, g.n-1)
}

func (g *rowGeometry) setExtra(row int, extra float32) bool {
	if row < 0 || row >= g.n || g.extra[row] == extra {
		return false
	}
	delta := float64(extra) - float64(g.extra[row])
	g.extra[row] = extra
	g.total += delta
	for idx := row + 1; idx <= g.n; idx += idx & -idx {
		g.bit[idx] += delta
	}
	return true
}

// layoutRows computes every row's base height, indexes annotations by ID
// and row, and builds the Fenwick tree geometry in O(N + A).
func (v *dv) layoutRows() {
	v.layoutRowsCount++
	n := len(v.rows)
	base := v.rowGeo.base
	if cap(base) < n {
		base = make([]float32, n)
	} else {
		base = base[:n]
	}
	extra := v.rowGeo.extra
	if cap(extra) < n {
		extra = make([]float32, n)
	} else {
		extra = extra[:n]
		clear(extra)
	}
	for i, r := range v.rows {
		base[i] = v.rowHeight(r)
	}
	v.indexAnnotations(extra)
	v.rowGeo.build(base, extra)
}

// rowTop returns the y offset of row i's top edge in O(log N).
func (v *dv) rowTop(i int) float32 {
	return v.rowGeo.top(i)
}

// rowBottom returns the y offset of row i's bottom edge in O(log N).
func (v *dv) rowBottom(i int) float32 {
	return v.rowGeo.bottom(i)
}

// height is the rows' height in O(1).
func (v *dv) height() float32 {
	return v.rowGeo.height()
}

// rowAt is the row at height y, clamped to the rows, in O(log N).
func (v *dv) rowAt(y float32) int {
	return v.rowGeo.rowAt(y)
}

// rowHeight is row r's height, without its annotations.
func (v *dv) rowHeight(r row) float32 {
	if r.kind == rowSeparator || r.kind == rowFile {
		return v.sepH
	}
	return float32(v.lineCount(r)) * v.lh
}

// lineCount is how many lines row r takes: its wrapped lines with
// SoftWrap, else one.
func (v *dv) lineCount(r row) int {
	if !v.p.SoftWrap || v.wrapCols <= 0 || r.kind == rowSeparator || r.kind == rowFile {
		return 1
	}
	n := 1
	if r.old >= 0 && (!v.unified || r.kind == rowDeleted) {
		n = max(n, len(v.wrapped(true, r.old)))
	}
	if r.new >= 0 && (!v.unified || r.kind != rowDeleted) {
		n = max(n, len(v.wrapped(false, r.new)))
	}
	return n
}

// wrapped is where line's wrapped lines start, in bytes.
func (v *dv) wrapped(isOld bool, line int) []int {
	return wrapStarts(strings.TrimSuffix(v.lineText(isOld, line), "\n"), v.wrapCols, v.runeColumns)
}

// wrapStarts is where text's wrapped lines start at cols columns a line,
// each character as many columns as width says: each broken after its last
// white space that fits, else at the edge, white space hanging past it.
func wrapStarts(text string, cols int, width func(rune) float32) []int {
	starts := []int{0}
	if cols <= 0 {
		return starts
	}
	limit := float32(cols)
	col, lastSpace := float32(0), -1
	start := 0
	for i, r := range text {
		w := width(r)
		if unicode.IsSpace(r) {
			col += w
			lastSpace = i + utf8.RuneLen(r)
			continue
		}
		for col+w > limit && i > start {
			cut := i
			if lastSpace > start {
				cut = lastSpace
			}
			starts = append(starts, cut)
			start, lastSpace = cut, -1
			col = 0
			for _, r := range text[cut:i] {
				col += width(r)
			}
		}
		col += w
	}
	return starts
}

package ios

import "github.com/nsgo-dev/nsgo/internal/driver"

// UIKit NSUnderlineStyle values (UIKit/NSAttributedString.h).
const (
	nsUnderlineStyleMask   = 0x00ff
	nsUnderlinePatternMask = 0x0f00

	nsUnderlineStyleNone   = 0x00
	nsUnderlineStyleSingle = 0x01
	nsUnderlineStyleThick  = 0x02
	nsUnderlineStyleDouble = 0x09

	nsUnderlinePatternSolid      = 0x0000
	nsUnderlinePatternDot        = 0x0100
	nsUnderlinePatternDash       = 0x0200
	nsUnderlinePatternDashDot    = 0x0300
	nsUnderlinePatternDashDotDot = 0x0400
)

// markedClauseRun describes one attribute run read from a UIKit
// NSAttributedString passed to setAttributedMarkedText:selectedRange:.
type markedClauseRun struct {
	start, end   int
	underline    int
	hasUnderline bool
	segment      int
	hasSegment   bool
	color        driver.Color
	background   driver.Color
	lineColor    driver.Color
}

// packSRGBColor packs normalized sRGB components (0..1) into an RGBA
// driver.Color, returning 0 when fully transparent so unset/clear colors fall
// back to the field's own styling.
func packSRGBColor(r, g, b, a float64) driver.Color {
	part := func(v float64) uint32 {
		// Rounded before the add, so arm64 cannot fuse the two and the channel matches amd64's (#6079).
		return uint32(float64(max(min(v, 1), 0)*255) + 0.5)
	}
	alpha := part(a)
	if alpha == 0 {
		return 0
	}
	return driver.Color(part(r)<<24 | part(g)<<16 | part(b)<<8 | alpha)
}

// buildMarkedClauses converts UIKit marked-text attribute runs over a marked
// string of n UTF-16 units into normalized CompositionClauses covering [0, n)
// in order. Adjacent runs with identical styling and segment ID coalesce;
// distinct NSMarkedClauseSegment values stay separate. Returns nil when no run
// carries composition styling attributes.
func buildMarkedClauses(runs []markedClauseRun, n int) []driver.CompositionClause {
	if n <= 0 || len(runs) == 0 {
		return nil
	}
	type segmentKey struct {
		has bool
		id  int
	}
	var clauses []driver.CompositionClause
	var keys []segmentKey
	styled := false
	at := 0
	appendClause := func(c driver.CompositionClause, key segmentKey) {
		if k := len(clauses); k > 0 {
			prev := clauses[k-1]
			if prev.Range.End == c.Range.Start &&
				prev.Underline == c.Underline &&
				prev.Thick == c.Thick &&
				prev.Color == c.Color &&
				prev.Background == c.Background &&
				prev.LineColor == c.LineColor &&
				keys[k-1] == key {
				clauses[k-1].Range.End = c.Range.End
				return
			}
		}
		clauses = append(clauses, c)
		keys = append(keys, key)
	}
	for _, run := range runs {
		from := min(max(run.start, at), n)
		to := min(max(run.end, 0), n)
		if from >= to {
			continue
		}
		if from > at {
			appendClause(driver.CompositionClause{Range: driver.TextRange{Start: at, End: from}}, segmentKey{})
		}
		c := driver.CompositionClause{
			Range:      driver.TextRange{Start: from, End: to},
			Color:      run.color,
			Background: run.background,
			LineColor:  run.lineColor,
		}
		if run.hasUnderline {
			styled = true
			styleBits := run.underline & nsUnderlineStyleMask
			patternBits := run.underline & nsUnderlinePatternMask
			if styleBits == nsUnderlineStyleNone {
				c.Underline = driver.CompositionUnderlineNone
			} else {
				c.Thick = styleBits == nsUnderlineStyleThick || styleBits == nsUnderlineStyleDouble
				switch patternBits {
				case nsUnderlinePatternDot:
					c.Underline = driver.CompositionUnderlineDotted
				case nsUnderlinePatternDash, nsUnderlinePatternDashDot, nsUnderlinePatternDashDotDot:
					c.Underline = driver.CompositionUnderlineDashed
				default:
					c.Underline = driver.CompositionUnderlineSolid
				}
			}
		}
		if run.hasSegment || run.color != 0 || run.background != 0 || run.lineColor != 0 {
			styled = true
		}
		appendClause(c, segmentKey{has: run.hasSegment, id: run.segment})
		at = to
	}
	if !styled {
		return nil
	}
	if at < n {
		appendClause(driver.CompositionClause{Range: driver.TextRange{Start: at, End: n}}, segmentKey{})
	}
	return clauses
}

// selectedRangeClauses derives composition clauses from a non-empty selected
// range inside marked text of n UTF-16 units when UIKit provided no explicit
// attributed clause runs: the selected range takes a thick solid underline and
// surrounding ranges take thin solid underlines. A nil or collapsed selection
// returns nil so unstyled typing reports no synthetic clauses.
func selectedRangeClauses(sel *driver.TextRange, n int) []driver.CompositionClause {
	if sel == nil || n <= 0 {
		return nil
	}
	start, end := sel.Start, sel.End
	if start > end {
		start, end = end, start
	}
	start = min(max(start, 0), n)
	end = min(max(end, start), n)
	if start == end {
		return nil
	}
	var clauses []driver.CompositionClause
	if start > 0 {
		clauses = append(clauses, driver.CompositionClause{
			Range:     driver.TextRange{Start: 0, End: start},
			Underline: driver.CompositionUnderlineSolid,
		})
	}
	clauses = append(clauses, driver.CompositionClause{
		Range:     driver.TextRange{Start: start, End: end},
		Underline: driver.CompositionUnderlineSolid,
		Thick:     true,
	})
	if end < n {
		clauses = append(clauses, driver.CompositionClause{
			Range:     driver.TextRange{Start: end, End: n},
			Underline: driver.CompositionUnderlineSolid,
		})
	}
	return clauses
}

// resolveMarkedClauses returns explicit attributed clauses when present,
// falling back to selectedRangeClauses when no explicit clause attributes were
// provided.
func resolveMarkedClauses(explicit []driver.CompositionClause, sel *driver.TextRange, n int) []driver.CompositionClause {
	if len(explicit) > 0 {
		return explicit
	}
	return selectedRangeClauses(sel, n)
}

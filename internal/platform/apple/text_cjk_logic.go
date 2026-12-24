package apple

import (
	"math"
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

type langRuneClass uint8

const (
	langClassNeutral langRuneClass = iota
	langClassCJK
	langClassOther
)

func isCJKScriptRune(r rune) bool {
	switch {
	case r >= 0x1100 && r <= 0x11FF, // Hangul Jamo
		r >= 0x2E80 && r <= 0x2EFF,   // CJK Radicals Supplement
		r >= 0x2F00 && r <= 0x2FDF,   // Kangxi Radicals
		r >= 0x3000 && r <= 0x30FF,   // CJK Symbols, Hiragana, Katakana
		r >= 0x3100 && r <= 0x31EF,   // Bopomofo, Hangul Compat Jamo, Kanbun, CJK Strokes
		r >= 0x31F0 && r <= 0x31FF,   // Katakana Phonetic Extensions
		r >= 0x3200 && r <= 0x4DBF,   // Enclosed CJK, CJK Compat, Extension A
		r >= 0x4E00 && r <= 0x9FFF,   // CJK Unified Ideographs
		r >= 0xA960 && r <= 0xA97F,   // Hangul Jamo Extended-A
		r >= 0xAC00 && r <= 0xD7FF,   // Hangul Syllables, Extended-B
		r >= 0xF900 && r <= 0xFAFF,   // CJK Compatibility Ideographs
		r >= 0xFE30 && r <= 0xFE4F,   // CJK Compatibility Forms
		r >= 0xFF00 && r <= 0xFFEF,   // Halfwidth and Fullwidth Forms
		r >= 0x20000 && r <= 0x3FFFF: // CJK Extensions B..I, Compat Ideographs Supplement
		return true
	}
	return false
}

func isVariationOrMarkRune(r rune) bool {
	return unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) ||
		(r >= 0xFE00 && r <= 0xFE0F) || (r >= 0xE0100 && r <= 0xE01EF)
}

func isMandatoryBreakRune(r rune) bool {
	switch r {
	case '\n', '\r', '\v', '\f', '\u0085', '\u2028', '\u2029':
		return true
	}
	return false
}

// cjkLanguageRanges returns the UTF-16 [start, end) ranges of text that should
// carry kCTLanguageAttributeName for lang.
//
// In en, zh, ja and ko, only CJK script runs (plus adjacent punctuation,
// symbols and spaces) receive the attribute so Latin text avoids CoreText's
// per-line ICU break-iterator overhead, and ranges stop at mandatory line
// breaks so CoreText never collapses consecutive breaks after mixed CJK text.
// Other languages tag the whole string.
func cjkLanguageRanges(text, lang string) [][2]int {
	if lang == "" || text == "" {
		return nil
	}
	base := lang
	if i := strings.IndexAny(base, "-_"); i >= 0 {
		base = base[:i]
	}
	switch {
	case strings.EqualFold(base, "en"),
		strings.EqualFold(base, "zh"),
		strings.EqualFold(base, "ja"),
		strings.EqualFold(base, "ko"):
	default:
		n := 0
		for _, r := range text {
			if r >= 0x10000 {
				n += 2
			} else {
				n++
			}
		}
		if n == 0 {
			return nil
		}
		return [][2]int{{0, n}}
	}

	type langRun struct {
		start, end int
		class      langRuneClass
	}
	var runs []langRun
	pos := 0
	for _, r := range text {
		units := 1
		if r >= 0x10000 {
			units = 2
		}
		var cls langRuneClass
		switch {
		case isCJKScriptRune(r):
			cls = langClassCJK
		case isVariationOrMarkRune(r):
			if len(runs) > 0 {
				cls = runs[len(runs)-1].class
			} else {
				cls = langClassNeutral
			}
		case unicode.IsLetter(r) || (r >= '0' && r <= '9') || isMandatoryBreakRune(r):
			cls = langClassOther
		default:
			cls = langClassNeutral
		}
		if len(runs) > 0 && runs[len(runs)-1].class == cls {
			runs[len(runs)-1].end = pos + units
		} else {
			runs = append(runs, langRun{start: pos, end: pos + units, class: cls})
		}
		pos += units
	}

	var out [][2]int
	for i, run := range runs {
		tagged := run.class == langClassCJK ||
			(run.class == langClassNeutral &&
				((i > 0 && runs[i-1].class == langClassCJK) ||
					(i+1 < len(runs) && runs[i+1].class == langClassCJK)))
		if !tagged {
			continue
		}
		if len(out) > 0 && out[len(out)-1][1] == run.start {
			out[len(out)-1][1] = run.end
		} else {
			out = append(out, [2]int{run.start, run.end})
		}
	}
	return out
}

// isNearNaturalLineHeight reports whether lineHeight equals a font's natural
// rounded integer height (round(ascent) + round(descent)), where CoreText
// takes a natural-line-height fast path and leaves fallback-font CTLine
// typographic bounds unexpanded.
func isNearNaturalLineHeight(ascent, descent, lineHeight float64) bool {
	if lineHeight <= 0 || math.Abs(lineHeight-math.Round(lineHeight)) > 1e-4 {
		return false
	}
	natural := math.Round(ascent) + math.Round(descent)
	return math.Abs(lineHeight-natural) <= 1e-4
}

// fixedLineTops computes the top edge (in CoreText y-up frame coordinates) of
// each line laid out under MinimumLineHeight = lineHeight and MaximumLineHeight
// = maxLineHeight.
func fixedLineTops(height, lineHeight, maxLineHeight float64, originsY []float64, bounds [][3]float64) []float64 {
	n := min(len(originsY), len(bounds))
	if n == 0 {
		return nil
	}
	tops := make([]float64, n)
	if maxLineHeight <= lineHeight+1e-4 {
		for i := range n {
			tops[i] = height - float64(i)*lineHeight
		}
		return tops
	}
	tops[0] = height
	for i := 1; i < n; i++ {
		an, dn, ln := bounds[i][0], bounds[i][1], bounds[i][2]
		if an+dn+ln >= lineHeight-0.01 {
			tops[i] = originsY[i] + math.Round(an)
			continue
		}
		ap, dp, lp := bounds[i-1][0], bounds[i-1][1], bounds[i-1][2]
		prevTop := tops[i-1]
		if ap+dp+lp < lineHeight-0.01 {
			tops[i] = prevTop - lineHeight
			continue
		}
		upPrev := prevTop - originsY[i-1]
		downQ := max(math.Round(dp)+math.Round(lp), lineHeight-upPrev)
		downC := max(dp+lp, lineHeight-upPrev)
		downPrev := downQ
		if math.Abs((ap+dp+lp)-maxLineHeight) < 1e-2 &&
			math.Abs(ap-upPrev) < 1e-2 &&
			math.Abs(downC-downQ) > 1e-3 {
			delta := originsY[i-1] - originsY[i]
			errQ := math.Abs((delta - downQ) - math.Round(delta-downQ))
			errC := math.Abs((delta - downC) - math.Round(delta-downC))
			if errC < errQ {
				downPrev = downC
			}
		}
		tops[i] = originsY[i-1] - downPrev
	}
	return tops
}

// placedLineAscent returns the distance from a line's top to CoreText's placed
// baseline under a fixed lineHeight, preventing double-shifting on lines where
// CoreText took its natural-line-height fast path.
func placedLineAscent(ascent, descent, leading, lineTop, originY, lineHeight float64) float64 {
	if ascent+descent+leading >= lineHeight-0.01 {
		return math.Round(ascent)
	}
	return max(lineTop-originY, math.Round(ascent))
}

// shouldApplyWeightAxis reports whether CoreText should write the OpenType
// wght variation axis for family and weight. Generic Apple system families
// (System, Serif, Monospace, Rounded) at the nine standard CSS weights
// (100..900) keep the platform's calibrated UI face so CJK fallback metrics
// (.PingFangUITextSC-*) are preserved; named variable fonts and intermediate
// weights apply the exact wght coordinate.
func shouldApplyWeightAxis(kind driver.FamilyKind, weight driver.FontWeight) bool {
	if weight <= 0 {
		return false
	}
	if kind == driver.FamilyNamed {
		return true
	}
	switch weight {
	case 100, 200, 300, 400, 500, 600, 700, 800, 900:
		return false
	default:
		return true
	}
}

func metricsReachPast(a, d, l, thanA, thanD, thanL float64) bool {
	const eps = 1e-3
	return a > thanA+eps || d > thanD+eps || l > thanL+eps
}

func utf16LenOf(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

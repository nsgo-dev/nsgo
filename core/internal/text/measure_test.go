package text

import (
	"fmt"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

type stubPrepared struct {
	measures *int
	size     driver.Size
}

func (p stubPrepared) Measure(width driver.Points) driver.Size {
	*p.measures++
	if !width.IsAuto() && width < p.size.Width {
		return driver.Size{Width: width, Height: p.size.Height * 2}
	}
	return p.size
}

func (stubPrepared) Layout(driver.Size) driver.TextLayout { return nil }
func (stubPrepared) Release()                             {}

type stubEngine struct {
	prepares *int
	measures *int
}

func (e stubEngine) Prepare(at *driver.AttributedText) driver.PreparedText {
	*e.prepares++
	return stubPrepared{
		measures: e.measures,
		size:     driver.Size{Width: driver.Points(len(at.Text) * 8), Height: 14},
	}
}

func TestMeasureCacheCachesAndPromotes(t *testing.T) {
	c := NewMeasureCache()
	measures := 0
	p := stubPrepared{measures: &measures, size: driver.Size{Width: 40, Height: 14}}
	h := c.Hash(&driver.AttributedText{Text: "hello"})

	s1 := c.Size(h, p, 100)
	s2 := c.Size(h, p, 100)
	if s1 != s2 || measures != 1 {
		t.Fatalf("second lookup measured %d times (%v vs %v), want 1", measures, s1, s2)
	}

	// Auto width uses a distinct key (handling NaN safely).
	sAuto := c.Size(h, p, driver.Auto)
	if sAuto != s1 || measures != 2 {
		t.Fatalf("Auto lookup measured %d times (%v), want 2", measures, sAuto)
	}

	// Rotate into old generation, then promote back to current generation.
	for i := range MeasureCacheSize {
		c.Size(c.Hash(&driver.AttributedText{Text: fmt.Sprintf("fill-%d", i)}), p, 100)
	}
	beforePromote := measures
	if got := c.Size(h, p, 100); got != s1 || measures != beforePromote {
		t.Fatalf("old-gen hit remeasured: %d -> %d", beforePromote, measures)
	}
	// Another full rotation must preserve the promoted entry.
	for i := range MeasureCacheSize {
		c.Size(c.Hash(&driver.AttributedText{Text: fmt.Sprintf("fill2-%d", i)}), p, 100)
	}
	beforeSecond := measures
	if got := c.Size(h, p, 100); got != s1 || measures != beforeSecond {
		t.Fatalf("promoted entry was evicted: %d -> %d", beforeSecond, measures)
	}
}

func TestMeasureCacheIsBounded(t *testing.T) {
	c := NewMeasureCache()
	measures := 0
	p := stubPrepared{measures: &measures, size: driver.Size{Width: 10, Height: 10}}
	for i := range MeasureCacheSize * 3 {
		c.Size(c.Hash(&driver.AttributedText{Text: fmt.Sprint(i)}), p, 100)
	}
	if n := c.Len(); n > 2*MeasureCacheSize {
		t.Fatalf("cache holds %d entries, want <= %d", n, 2*MeasureCacheSize)
	}
}

func TestMeasureCacheWordCachesPreparations(t *testing.T) {
	c := NewMeasureCache()
	prepares, measures := 0, 0
	eng := stubEngine{prepares: &prepares, measures: &measures}
	st := driver.TextStyle{Font: driver.Font{Size: 14}}

	at := &driver.AttributedText{Text: "world", Style: st}
	w1 := c.Word(eng, at)
	w2 := c.Word(eng, at)
	if w1 != 40 || w2 != 40 || prepares != 1 || measures != 1 {
		t.Fatalf("Word = (%v, %v), prepares=%d measures=%d; want 40, 1, 1", w1, w2, prepares, measures)
	}
}

func TestMeasureCacheHashIgnoresColorsAndTracksLayoutProps(t *testing.T) {
	c := NewMeasureCache()
	base := driver.AttributedText{
		Text:  "price",
		Style: driver.TextStyle{Font: driver.Font{Size: 14}, Color: 0x111111ff, DecorationColor: 0x222222ff},
	}
	recolored := base
	recolored.Style.Color = 0xff0000ff
	recolored.Style.DecorationColor = 0x00ff00ff
	if c.Hash(&base) != c.Hash(&recolored) {
		t.Fatal("Hash differed for color-only change")
	}

	diffLines := base
	diffLines.MaxLines = 2
	if c.Hash(&base) == c.Hash(&diffLines) {
		t.Fatal("Hash ignored MaxLines")
	}

	diffFeatures := base
	diffFeatures.Style.Font.Features = map[string]int{"tnum": 1}
	if c.Hash(&base) == c.Hash(&diffFeatures) {
		t.Fatal("Hash ignored Font.Features")
	}
}

type stubSharedLayout struct {
	refs  int
	freed *int
}

func (l *stubSharedLayout) Retain() { l.refs++ }
func (l *stubSharedLayout) Release() {
	l.refs--
	if l.refs == 0 {
		*l.freed++
	}
}

func TestMeasureCacheOverwriteDoesNotRotateOlderGeneration(t *testing.T) {
	c := NewMeasureCache()
	freed := 0
	// Fill current generation completely, then rotate once so sentinel moves to old gen.
	sentinelText := &driver.AttributedText{Text: "sentinel"}
	sentinelHash := c.Hash(sentinelText)
	sentinel := &stubSharedLayout{refs: 1, freed: &freed}
	c.PutLaid(sentinelHash, driver.Size{Width: 80, Height: 20}, sentinelText, sentinel)
	sentinel.Release()

	for i := range LaidCacheSize {
		at := &driver.AttributedText{Text: fmt.Sprintf("fill-%d", i)}
		l := &stubSharedLayout{refs: 1, freed: &freed}
		c.PutLaid(c.Hash(at), driver.Size{Width: 80, Height: 20}, at, l)
		l.Release()
	}
	// Now sentinel is in old gen and now gen has 1 entry; fill now gen to capacity - 1,
	// then overwrite an existing key in now gen repeatedly — must NOT rotate old gen!
	overwriteText := &driver.AttributedText{Text: "fill-0"}
	overwriteHash := c.Hash(overwriteText)
	for i := range LaidCacheSize - 2 {
		at := &driver.AttributedText{Text: fmt.Sprintf("gen2-%d", i)}
		l := &stubSharedLayout{refs: 1, freed: &freed}
		c.PutLaid(c.Hash(at), driver.Size{Width: 80, Height: 20}, at, l)
		l.Release()
	}
	for range 10 {
		l := &stubSharedLayout{refs: 1, freed: &freed}
		c.PutLaid(overwriteHash, driver.Size{Width: 80, Height: 20}, overwriteText, l)
		l.Release()
	}
	got := c.LaidOut(sentinelHash, driver.Size{Width: 80, Height: 20}, sentinelText, true)
	if got == nil {
		t.Fatal("overwriting existing key in current generation rotated and evicted older generation")
	}
	got.Release()
	c.Clear()
}

func TestSharedPreparedAndLaidCachesBoundedAndReleaseCleanly(t *testing.T) {
	c := NewMeasureCache()
	freedLayouts := 0
	for i := range LaidCacheSize * 3 {
		at := &driver.AttributedText{Text: fmt.Sprintf("laid-%d", i)}
		l := &stubSharedLayout{refs: 1, freed: &freedLayouts}
		c.PutLaid(c.Hash(at), driver.Size{Width: 100, Height: 20}, at, l)
		l.Release()
	}
	if got := len(c.laidNow) + len(c.laidOld); got > 2*LaidCacheSize {
		t.Fatalf("laid cache size = %d, want <= %d", got, 2*LaidCacheSize)
	}
	c.ClearLaid()
	if freedLayouts != LaidCacheSize*3 {
		t.Fatalf("freed layouts = %d, want %d (leaked)", freedLayouts, LaidCacheSize*3)
	}

	measures := 0
	for i := range SharedPreparedSize * 3 {
		at := &driver.AttributedText{Text: fmt.Sprintf("prep-%d", i)}
		lease := NewPreparedLease(stubPrepared{measures: &measures})
		c.PutSharedPrepared(c.Hash(at), at, lease)
		lease.Release()
	}
	if got := len(c.sharedNow) + len(c.sharedOld); got > 2*SharedPreparedSize {
		t.Fatalf("shared prepared cache size = %d, want <= %d", got, 2*SharedPreparedSize)
	}
	c.ClearSharedPrepared()
	if len(c.sharedNow) != 0 || len(c.sharedOld) != 0 {
		t.Fatal("ClearSharedPrepared did not empty cache")
	}
}

package windows

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestMakeEmojiAtlasKey(t *testing.T) {
	base := driver.Font{Size: 20, Language: "zh-Hans"}
	kZH := makeEmojiAtlasKey("😀", base, driver.RGB(0x111111), 2)
	kEN := makeEmojiAtlasKey("😀", driver.Font{Size: 20, Language: "en-US"}, driver.RGB(0x111111), 2)
	if kZH != kEN {
		t.Fatalf("default-family emoji keys differed by language: %+v vs %+v", kZH, kEN)
	}

	// Explicit font family keeps its language tag.
	kFamZH := makeEmojiAtlasKey("😀", driver.Font{Family: "Custom", Size: 20, Language: "zh-Hans"}, driver.RGB(0x111111), 2)
	kFamEN := makeEmojiAtlasKey("😀", driver.Font{Family: "Custom", Size: 20, Language: "en-US"}, driver.RGB(0x111111), 2)
	if kFamZH == kFamEN {
		t.Fatalf("explicit-family emoji keys should preserve language")
	}

	// Different foreground color or DPI scale must produce distinct keys.
	kDark := makeEmojiAtlasKey("❤️", base, driver.RGB(0xffffff), 2)
	kLight := makeEmojiAtlasKey("❤️", base, driver.RGB(0x111111), 2)
	if kDark == kLight {
		t.Fatalf("different foreground colors collided")
	}
	kScale1 := makeEmojiAtlasKey("😀", base, driver.RGB(0x111111), 1)
	if kScale1 == kZH {
		t.Fatalf("different DPI scales collided")
	}
}

func TestPlanEmojiTile(t *testing.T) {
	// Typical 20pt centered emoji in a 36pt box at 2x DPI with unbounded height.
	plan, ok := planEmojiTile(4.27, 0, 27.46, 26.60, 36.01, 1e7, -7.45, -3.97, -7.45, -9999975, 20, 2)
	if !ok {
		t.Fatal("expected valid tile plan")
	}
	if plan.padLeft < 3 || plan.padTop < 3 {
		t.Fatalf("unexpectedly small padding: %+v", plan)
	}
	// Left/top padding must align to whole device pixels.
	if math.Abs(float64(plan.padLeft*2)-math.Round(float64(plan.padLeft*2))) > 1e-4 {
		t.Fatalf("padLeft %v not pixel-aligned at 2x", plan.padLeft)
	}
	if math.Abs(float64(plan.padTop*2)-math.Round(float64(plan.padTop*2))) > 1e-4 {
		t.Fatalf("padTop %v not pixel-aligned at 2x", plan.padTop)
	}
	if plan.w < 60 || plan.w > 100 || plan.h < 60 || plan.h > 100 {
		t.Fatalf("unexpected tile dimensions %dx%d", plan.w, plan.h)
	}

	// Positive overhangs expand padding so ink is never clipped.
	overPlan, ok := planEmojiTile(0, 0, 20, 20, 20, 20, 6, 5, 7, 8, 20, 2)
	if !ok {
		t.Fatal("expected valid overhang tile plan")
	}
	if overPlan.padLeft < 7 || overPlan.padTop < 6 {
		t.Fatalf("overhang not included in padding: %+v", overPlan)
	}
	if overPlan.w < uint32((20+7+8)*2) || overPlan.h < uint32((20+6+9)*2) {
		t.Fatalf("overhang not included in tile size: %+v", overPlan)
	}

	// Oversized hero emoji (> emojiAtlasMaxTile px) declines atlas packing.
	if _, ok := planEmojiTile(0, 0, 150, 150, 150, 150, 0, 0, 0, 0, 150, 2); ok {
		t.Fatal("expected oversized emoji to decline atlas packing")
	}
	// Zero or invalid scale declines.
	if _, ok := planEmojiTile(0, 0, 20, 20, 20, 20, 0, 0, 0, 0, 20, 0); ok {
		t.Fatal("expected zero scale to decline")
	}
}

func TestDecideEmojiBake(t *testing.T) {
	if !decideEmojiBake(true, 0, 100*time.Millisecond) {
		t.Error("unlimited budget (<=0) must always bake")
	}
	if decideEmojiBake(true, 4*time.Millisecond, 0) {
		t.Error("active scrolling with bounded budget must defer")
	}
	if !decideEmojiBake(false, 4*time.Millisecond, 0) {
		t.Error("resting frame with unused budget must bake")
	}
	if decideEmojiBake(false, 4*time.Millisecond, 4*time.Millisecond) {
		t.Error("resting frame at budget must defer")
	}
}

func TestEmojiAtlasIndexPackingAndLRU(t *testing.T) {
	// Small 64x64 pages (max 2 pages) with 30x30 tiles + 1px gutter = 4 tiles/page.
	idx := newEmojiAtlasIndex(64, 2, 1)
	plan := emojiTilePlan{padLeft: 2, padTop: 2, w: 30, h: 30}
	keyOf := func(s string, scale float32) emojiAtlasKey {
		return makeEmojiAtlasKey(s, driver.Font{Size: 20}, driver.RGB(0x111111), scale)
	}

	// Fill page 0 (4 tiles).
	for i, name := range []string{"a", "b", "c", "d"} {
		alloc, ok := idx.allocate(keyOf(name, 2), 2, plan)
		if !ok {
			t.Fatalf("tile %s failed to allocate", name)
		}
		if alloc.slot.page != 0 {
			t.Fatalf("tile %s placed on page %d, want 0", name, alloc.slot.page)
		}
		if alloc.createPage != (i == 0) {
			t.Fatalf("tile %s createPage=%v, want %v", name, alloc.createPage, i == 0)
		}
	}

	// Fill page 1 (4 tiles).
	for i, name := range []string{"e", "f", "g", "h"} {
		alloc, ok := idx.allocate(keyOf(name, 2), 2, plan)
		if !ok {
			t.Fatalf("tile %s failed to allocate", name)
		}
		if alloc.slot.page != 1 {
			t.Fatalf("tile %s placed on page %d, want 1", name, alloc.slot.page)
		}
		if alloc.createPage != (i == 0) {
			t.Fatalf("tile %s createPage=%v, want %v", name, alloc.createPage, i == 0)
		}
	}

	// Touch page 0 so page 1 becomes least-recently-used.
	if _, ok := idx.lookup(keyOf("a", 2)); !ok {
		t.Fatal("expected hit on page 0 key")
	}

	// Next allocation at scale 2 must evict page 1 and clear it in place.
	alloc, ok := idx.allocate(keyOf("i", 2), 2, plan)
	if !ok {
		t.Fatal("evicting allocation failed")
	}
	if alloc.slot.page != 1 || !alloc.clearPage || alloc.recreateBMP || alloc.createPage {
		t.Fatalf("unexpected eviction alloc: %+v", alloc)
	}
	if _, ok := idx.lookup(keyOf("e", 2)); ok {
		t.Fatal("evicted page 1 key should be removed from index")
	}
	if _, ok := idx.lookup(keyOf("a", 2)); !ok {
		t.Fatal("page 0 key should remain cached")
	}

	// Touch page 1 so page 0 becomes LRU, then allocate at a different DPI scale (1.5).
	if _, ok := idx.lookup(keyOf("i", 2)); !ok {
		t.Fatal("expected hit on page 1 key")
	}
	allocDiffDPI, ok := idx.allocate(keyOf("j", 1.5), 1.5, plan)
	if !ok {
		t.Fatal("different-DPI allocation failed")
	}
	if allocDiffDPI.slot.page != 0 || !allocDiffDPI.recreateBMP || allocDiffDPI.clearPage {
		t.Fatalf("expected recreateBMP on page 0 for new DPI scale, got %+v", allocDiffDPI)
	}
	if _, ok := idx.lookup(keyOf("a", 2)); ok {
		t.Fatal("evicted page 0 key should be removed")
	}

	idx.reset()
	if len(idx.entries) != 0 || len(idx.pages) != 0 {
		t.Fatalf("reset left entries=%d pages=%d", len(idx.entries), len(idx.pages))
	}
}

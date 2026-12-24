//go:build linux && !android

package linux

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestLargeContinuousShapeDrawsThroughOneMask checks that a continuous box
// longer than GSK's path cache keeps one mask texture for its fill, border
// and clip across snapshots, and that each draws as the path GSK would
// raster again every frame.
func TestLargeContinuousShapeDrawsThroughOneMask(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	defer continuousPaths.clear(gskPathUnref)
	defer shapeMasks.clear(gObjectUnref)

	const w, h = 600, 400
	s := driver.DefaultViewStyle
	s.CornerRadius = 24
	s.ContinuousCorners = true
	red, blue := driver.RGB(0xff0000), driver.RGB(0x0000ff)
	draws := []struct {
		name string
		draw func(sh *shape, snap uintptr)
	}{
		{"fill", func(sh *shape, snap uintptr) { sh.fill(snap, red) }},
		{"border", func(sh *shape, snap uintptr) { sh.stroke(snap, 1, 2, blue, driver.BorderSolid) }},
		{"dashed border", func(sh *shape, snap uintptr) { sh.stroke(snap, 2, 4, blue, driver.BorderDashed) }},
		{"dotted border", func(sh *shape, snap uintptr) { sh.stroke(snap, 2, 4, blue, driver.BorderDotted) }},
		{"clip", func(sh *shape, snap uintptr) {
			sh.pushClip(snap)
			c := rgba(red)
			gtkSnapshotAppendColor(snap, &c, &grapheneRect{-10, -10, w + 20, h + 20})
			gtkSnapshotPop(snap)
		}},
	}
	render := func(scale float32, draw func(*shape, uintptr)) []byte {
		sh := newShape(&s, w, h)
		sh.scale = scale
		snap := gtkSnapshotNew()
		draw(&sh, snap)
		node := gtkSnapshotFreeToNode(snap)
		if node == 0 {
			t.Fatal("no node")
		}
		defer gskRenderNodeUnref(node)
		pix, _ := renderNodePixels(t, node, w, h)
		return pix
	}
	for _, d := range draws {
		t.Run(d.name, func(t *testing.T) {
			shapeMasks.clear(gObjectUnref)
			masked := render(1, d.draw)
			if len(shapeMasks.entries) != 1 {
				t.Fatalf("masks after one snapshot = %d, want 1", len(shapeMasks.entries))
			}
			tex := shapeMasks.entries[0].handle
			render(1, d.draw)
			if len(shapeMasks.entries) != 1 || shapeMasks.entries[0].handle != tex {
				t.Fatal("a second snapshot made a new mask")
			}
			// At one pixel per point the mask lands on the pixel grid, where
			// Cairo rasters it as it rasters the path.
			path := render(0, d.draw)
			worst := 0
			for i := range masked {
				diff := int(masked[i]) - int(path[i])
				worst = max(worst, diff, -diff)
			}
			if worst != 0 {
				t.Fatalf("masked pixels differ from the path's by up to %d", worst)
			}
		})
	}
}

// TestSmallShapeKeepsPathsToGSK checks that a box GSK caches the paths of
// draws no mask.
func TestSmallShapeKeepsPathsToGSK(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	defer continuousPaths.clear(gskPathUnref)
	defer shapeMasks.clear(gObjectUnref)
	shapeMasks.clear(gObjectUnref)

	s := driver.DefaultViewStyle
	s.CornerRadius = 12
	s.ContinuousCorners = true
	sh := newShape(&s, 120, 200)
	sh.scale = 1.25
	snap := gtkSnapshotNew()
	sh.fill(snap, driver.RGB(0xff0000))
	if node := gtkSnapshotFreeToNode(snap); node != 0 {
		gskRenderNodeUnref(node)
	}
	if len(shapeMasks.entries) != 0 {
		t.Fatalf("masks = %d, want 0", len(shapeMasks.entries))
	}
}

// TestLargeBorderSidesDrawThroughMasks checks that the sides of a border
// that differ keep a mask each on a box longer than GSK's path cache, and
// draw as their paths do.
func TestLargeBorderSidesDrawThroughMasks(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	defer continuousPaths.clear(gskPathUnref)
	defer shapeMasks.clear(gObjectUnref)

	const w, h = 600, 400
	red, blue := driver.RGB(0xff0000), driver.RGB(0x0000ff)
	for _, tc := range []struct {
		name       string
		style      driver.BorderStyle
		continuous bool
		borders    driver.Edges
		masks      int
	}{
		{"one side", driver.BorderSolid, true, driver.Edges{Bottom: 6}, 1},
		{"every side", driver.BorderSolid, true, driver.Edges{Top: 2, Right: 4, Bottom: 6, Left: 8}, 4},
		{"dashed", driver.BorderDashed, true, driver.Edges{Top: 2, Right: 4, Bottom: 6, Left: 8}, 4},
		{"dotted, round corners", driver.BorderDotted, false, driver.Edges{Top: 4, Bottom: 8}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shapeMasks.clear(gObjectUnref)
			s := driver.DefaultViewStyle
			s.CornerRadius, s.ContinuousCorners = 24, tc.continuous
			s.BorderStyle, s.Borders = tc.style, tc.borders
			s.BorderColors = driver.EdgeColors{Top: red, Right: blue, Bottom: blue, Left: red}
			render := func(scale float32) []byte {
				sh := newShape(&s, w, h)
				sh.scale = scale
				snap := gtkSnapshotNew()
				snapshotBorder(snap, &sh, &s)
				node := gtkSnapshotFreeToNode(snap)
				if node == 0 {
					t.Fatal("no node")
				}
				defer gskRenderNodeUnref(node)
				pix, _ := renderNodePixels(t, node, w, h)
				return pix
			}
			masked := render(1)
			render(1)
			if n := len(shapeMasks.entries); n != tc.masks {
				t.Fatalf("masks after two snapshots = %d, want %d", n, tc.masks)
			}
			path := render(0)
			if len(masked) != len(path) || len(path) == 0 {
				t.Fatalf("%d masked bytes and %d of paths", len(masked), len(path))
			}
			worst, off := 0, 0
			for i := range masked {
				diff := int(masked[i]) - int(path[i])
				worst = max(worst, diff, -diff)
				if diff != 0 {
					off++
				}
			}
			t.Logf("%d of %d bytes differ, by up to %d", off, len(path), worst)
			// The part and the line round apart where both cut a pixel.
			if worst > 3 {
				t.Errorf("masked pixels differ from the paths' by up to %d", worst)
			}
		})
	}
}

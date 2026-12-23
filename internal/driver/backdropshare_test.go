package driver

import "testing"

func TestClusterBackdropsSideBySideAndSlack(t *testing.T) {
	// Four 64x44 pt readers separated by 8 pt at 2x scale: union fits well within 2x pixel slack.
	const scale = 2.0
	var areas []BackdropArea
	for i := range 4 {
		areas = append(areas, BackdropArea{
			Rect: BackdropRect{X: float64(i * 72), Y: 10, W: 64, H: 44},
			PW:   128,
			PH:   88,
		})
	}
	clusters := ClusterBackdrops(areas, scale, 4096)
	if len(clusters) != 1 || len(clusters[0]) != 4 {
		t.Fatalf("expected 1 cluster of 4 nearby readers, got %v", clusters)
	}
	cut, ok := CutBackdrops(areas, scale, 4096)
	if !ok {
		t.Fatal("CutBackdrops failed for whole-pixel aligned nearby readers")
	}
	if cut.Union != (BackdropRect{X: 0, Y: 10, W: 280, H: 44}) || cut.PW != 560 || cut.PH != 88 {
		t.Fatalf("unexpected union/size: %+v", cut)
	}
	for i, off := range cut.Offsets {
		if off != [2]int{i * 144, 0} {
			t.Fatalf("offset[%d] = %v, want [%d 0]", i, off, i*144)
		}
	}
	if !FitsBackdropSlack(areas, cut.PW, cut.PH) {
		t.Fatal("expected nearby readers to stay within 2x slack")
	}

	// Far-apart readers exceed 2x slack and stay separate.
	far := []BackdropArea{
		{Rect: BackdropRect{X: 0, Y: 0, W: 50, H: 50}, PW: 100, PH: 100},
		{Rect: BackdropRect{X: 400, Y: 400, W: 50, H: 50}, PW: 100, PH: 100},
	}
	if got := ClusterBackdrops(far, scale, 4096); len(got) != 0 {
		t.Fatalf("far readers should not cluster, got %v", got)
	}

	// Sub-pixel misaligned readers do not share.
	misaligned := []BackdropArea{
		{Rect: BackdropRect{X: 0, Y: 0, W: 50, H: 50}, PW: 100, PH: 100},
		{Rect: BackdropRect{X: 50.25, Y: 0, W: 50, H: 50}, PW: 100, PH: 100},
	}
	if got := ClusterBackdrops(misaligned, scale, 4096); len(got) != 0 {
		t.Fatalf("sub-pixel misaligned readers should not cluster, got %v", got)
	}

	// Union exceeding maxSide does not share.
	if got := ClusterBackdrops(areas, scale, 200); len(got) != 0 {
		t.Fatalf("oversized union should not cluster under maxSide=200, got %v", got)
	}
}

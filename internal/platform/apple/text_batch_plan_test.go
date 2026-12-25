package apple

import "testing"

func TestPlanPrepareBatchThresholdsAndCoverage(t *testing.T) {
	// Below prepareBatchMin (32): single sequential range.
	for _, n := range []int{0, 1, 7, 31} {
		got := planPrepareBatch(n, 8)
		if n == 0 {
			if len(got) != 0 {
				t.Fatalf("planPrepareBatch(0, 8) = %v, want empty", got)
			}
			continue
		}
		if len(got) != 1 || got[0] != [2]int{0, n} {
			t.Fatalf("planPrepareBatch(%d, 8) = %v, want [[0 %d]]", n, got, n)
		}
	}

	// Single-CPU host stays sequential even for large batches.
	if got := planPrepareBatch(64, 1); len(got) != 1 || got[0] != [2]int{0, 64} {
		t.Fatalf("planPrepareBatch(64, 1) = %v, want [[0 64]]", got)
	}

	// At and above prepareBatchMin: splits into up to prepareThreads (4) chunks,
	// each at least prepareMinPerThread (8) items, covering [0, n) contiguously.
	for _, procs := range []int{2, 4, 8} {
		for _, n := range []int{32, 33, 40, 64, 100, 1000} {
			got := planPrepareBatch(n, procs)
			wantMax := min(procs, prepareThreads)
			if len(got) < 2 || len(got) > wantMax {
				t.Fatalf("planPrepareBatch(%d, %d) workers = %d, want in [2, %d]", n, procs, len(got), wantMax)
			}
			pos := 0
			for i, r := range got {
				if r[0] != pos || r[1] <= r[0] {
					t.Fatalf("planPrepareBatch(%d, %d)[%d] = %v, expected start %d", n, procs, i, r, pos)
				}
				if r[1]-r[0] < prepareMinPerThread {
					t.Fatalf("planPrepareBatch(%d, %d)[%d] size = %d, want >= %d", n, procs, i, r[1]-r[0], prepareMinPerThread)
				}
				pos = r[1]
			}
			if pos != n {
				t.Fatalf("planPrepareBatch(%d, %d) ended at %d, want %d", n, procs, pos, n)
			}
		}
	}
}

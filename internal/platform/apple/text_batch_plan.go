package apple

const (
	// prepareThreads caps CoreText batch preparation parallelism; beyond four
	// workers, cache and CoreText internal lock contention erases gains.
	prepareThreads = 4
	// prepareBatchMin is the smallest batch split across worker goroutines.
	prepareBatchMin = 32
	// prepareMinPerThread is the minimum number of texts assigned per worker.
	prepareMinPerThread = 8
)

// planPrepareBatch computes how many workers (1..prepareThreads) and what
// contiguous [start, end) ranges to use for preparing n texts on a host with
// procs available logical CPUs.
func planPrepareBatch(n, procs int) [][2]int {
	if n <= 0 {
		return nil
	}
	threads := min(max(procs, 1), prepareThreads, n/prepareMinPerThread)
	if n < prepareBatchMin || threads <= 1 {
		return [][2]int{{0, n}}
	}
	ranges := make([][2]int, threads)
	for i := range threads {
		ranges[i] = [2]int{i * n / threads, (i + 1) * n / threads}
	}
	return ranges
}

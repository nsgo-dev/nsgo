package systrash

// recycleBinKeeps reports whether a Recycle Bin of maxMB megabytes, capped at
// policyPercent of a volume of volume bytes, keeps a file of size bytes.
// Windows 11 compares a file's length with the whole bin, not its free room:
// a 1 MB bin kept a file of 1 MiB, compressed or not, and deleted one a byte
// larger. This answers false at the bin's size exactly, a byte stricter, and
// for a bin of 0, which is what a size it cannot read is.
func recycleBinKeeps(size uint64, maxMB, policyPercent uint32, volume uint64) bool {
	return size < min(uint64(maxMB)<<20, volume/100*uint64(policyPercent))
}

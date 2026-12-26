package windows

// placeholderLines is how many lines of a multiline input's placeholder fit in
// its content box height, each lineHeight tall: at least one, so a box shorter
// than a line still shows the first, ellipsized.
func placeholderLines(height, lineHeight float32) int {
	if lineHeight <= 0 {
		return 1
	}
	// A box sized to whole lines in fractional points still holds them all.
	return max(1, int((height+0.5)/lineHeight))
}

// placeholderTrimHeight returns the DirectWrite max height that keeps the first
// maxLines placeholder lines and trims the rest, and whether trimming applies
// when the wrapped line heights hold more lines than maxLines.
func placeholderTrimHeight(lineHeights []float32, maxLines int) (limit float32, trim bool) {
	if maxLines <= 0 || len(lineHeights) <= maxLines {
		return 0, false
	}
	for _, h := range lineHeights[:maxLines] {
		limit += h
	}
	return limit + 0.01, true
}

package harmonyos

import "github.com/nsgo-dev/nsgo/internal/driver"

// clampInputEdit enforces maxLength (in UTF-16 code units) on a text change
// from prev to next. When next exceeds maxLength, it identifies the inserted
// span between the longest common rune prefix and suffix and limits it with
// driver.LimitEdit so middle insertions, replacements, surrogate pairs, and
// deletions from an already over-cap programmatic value all match native
// platform behavior.
func clampInputEdit(prev, next string, maxLength int) string {
	if maxLength <= 0 || driver.UTF16Len(next) <= maxLength {
		return next
	}
	prevRunes := []rune(prev)
	nextRunes := []rune(next)
	prefix := 0
	for prefix < len(prevRunes) && prefix < len(nextRunes) && prevRunes[prefix] == nextRunes[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(prevRunes)-prefix && suffix < len(nextRunes)-prefix &&
		prevRunes[len(prevRunes)-1-suffix] == nextRunes[len(nextRunes)-1-suffix] {
		suffix++
	}
	oldMid := string(prevRunes[prefix : len(prevRunes)-suffix])
	newMid := string(nextRunes[prefix : len(nextRunes)-suffix])
	kept, ok := driver.LimitEdit(prev, driver.UTF16Len(oldMid), newMid, maxLength)
	if !ok {
		return prev
	}
	return string(prevRunes[:prefix]) + kept + string(prevRunes[len(prevRunes)-suffix:])
}

// spliceComposition inserts an active IME composition at UTF-16 offset
// offsetUTF16 of base, honoring maxLength (in UTF-16 code units) when positive.
func spliceComposition(base string, offsetUTF16 int, composed string, maxLength int) string {
	if composed == "" {
		return base
	}
	n := driver.UTF16Len(base)
	off := min(max(offsetUTF16, 0), n)
	byteOff := driver.UTF16Offset(base, off)
	kept, ok := driver.LimitEdit(base, 0, composed, maxLength)
	if !ok || kept == "" {
		return base
	}
	return base[:byteOff] + kept + base[byteOff:]
}

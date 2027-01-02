package windows

// placeRectCenteredIn sizes a window of outer size (cx, cy), shrinking to fit
// work when fit is set, and returns its centered top-left corner in work.
func placeRectCenteredIn(cx, cy int32, work rect, fit bool) (x, y, outW, outH int32) {
	workW, workH := work.Right-work.Left, work.Bottom-work.Top
	if fit {
		if workW > 0 {
			cx = min(cx, workW)
		}
		if workH > 0 {
			cy = min(cy, workH)
		}
	}
	x = work.Left + max(workW-cx, 0)/2
	y = work.Top + max(workH-cy, 0)/2
	return x, y, cx, cy
}

// placeRectCenteredOver sizes a window of outer size (cx, cy), shrinking to fit
// work when fit is set, centers it over parent, and clamps it inside work so
// its top-left corner remains reachable even when larger than work.
func placeRectCenteredOver(parent rect, cx, cy int32, work rect, fit bool) (x, y, outW, outH int32) {
	workW, workH := work.Right-work.Left, work.Bottom-work.Top
	if fit {
		if workW > 0 {
			cx = min(cx, workW)
		}
		if workH > 0 {
			cy = min(cy, workH)
		}
	}
	x = parent.Left + (parent.Right-parent.Left-cx)/2
	y = parent.Top + (parent.Bottom-parent.Top-cy)/2
	x = min(max(x, work.Left), work.Left+max(workW-cx, 0))
	y = min(max(y, work.Top), work.Top+max(workH-cy, 0))
	return x, y, cx, cy
}

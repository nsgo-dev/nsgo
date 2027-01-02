package android

import "github.com/nsgo-dev/nsgo/internal/driver"

// writeBatchFooter ends a batch with what follows its items, which earlier runtimes stop reading where their footer ends: the geometry version, the texts' copies, the restyled views' backdrop filters, and when batchAckSeq is nonzero, the batch sequence Java acknowledges via msgBatchApplied.
func writeBatchFooter(w *writer, b *driver.MountBatch) {
	hasBackdrop := hasViewStyles(b)
	hasAck := w.batchAckSeq != 0
	writeTextCopyFooter(w, b, hasBackdrop || hasAck)
	writeBackdropFooterWith(w, b, hasAck)
	if hasAck {
		w.u64(w.batchAckSeq)
	}
}

// hasViewStyles reports whether the batch restyles any view, so its footer carries their backdrop filters.
func hasViewStyles(b *driver.MountBatch) bool {
	for i := range b.Items {
		if b.Items[i].Kind == driver.ItemViewStyle {
			return true
		}
	}
	return false
}

// writeBackdropFooter follows the text copies with the backdrop filters of every view the batch restyles, none included, as NsgoView reads them after the items: a count, then each view's ID and writeBackdrop's filters. It is the footer's last section before an optional batch acknowledgement sequence; runtimes from before backdrop filters stop short of it, as ItemViewStyle itself is not framed and cannot grow.
func writeBackdropFooter(w *writer, b *driver.MountBatch) {
	writeBackdropFooterWith(w, b, false)
}

func writeBackdropFooterWith(w *writer, b *driver.MountBatch, more bool) {
	if !hasViewStyles(b) && !more {
		return
	}
	count := 0
	for i := range b.Items {
		if b.Items[i].Kind == driver.ItemViewStyle {
			count++
		}
	}
	w.u32(uint32(count))
	for i := range b.Items {
		it := &b.Items[i]
		if it.Kind != driver.ItemViewStyle {
			continue
		}
		w.u32(uint32(it.ID))
		writeBackdrop(w, it.ViewStyle)
	}
}

// writeBackdrop keeps the fallback matrix and blur in their old positions. Runtimes predating glass read only bit zero of the flags.
func writeBackdrop(w *writer, style *driver.ViewStyle) {
	var filters []driver.Filter
	var glass driver.GlassEffect
	var interactive bool
	if style != nil {
		glass = style.Glass
		interactive = style.GlassInteractive && glass != driver.GlassNone
		if style.Effects != nil {
			filters = style.Effects.BackdropFilters
		}
	}
	m, color, blur, _ := driver.SplitFilters(filters)
	w.flags(color, glass == driver.GlassRegular, glass == driver.GlassClear, interactive)
	if color {
		w.floats(m[:]...)
	}
	w.points(blur)
}

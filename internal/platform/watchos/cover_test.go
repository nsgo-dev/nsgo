package watchos

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A sheet the page opens over a dialog leaves VoiceOver both, and the dialog alone keeps it from the page.
func TestAPageSheetOverADialogStaysWithVoiceOver(t *testing.T) {
	add := func(kind driver.ViewKind, parent *watchNode) *watchNode {
		n := &watchNode{kind: kind, parent: parent}
		if parent != nil {
			parent.children = append(parent.children, n)
		}
		return n
	}
	root := add(driver.KindView, nil)
	page, dialog := add(driver.KindView, root), add(driver.KindModal, root)
	panel, sheet := add(driver.KindView, dialog), add(driver.KindView, root)
	sheet.ownStyle().Hidden = true
	check := func(when string, page0, panel0, sheet0 uint8) {
		t.Helper()
		c := accessCoverOf(root)
		for _, n := range []struct {
			name      string
			node      *watchNode
			has, want uint8
		}{{"page", page, 0, page0}, {"dialog", panel, accessModal, panel0}, {"sheet", sheet, accessModal, sheet0}} {
			if got := c.flags(n.node, n.has); got != n.want {
				t.Errorf("%s: the %s has flags %b, want %b", when, n.name, got, n.want)
			}
		}
	}
	check("dialog", accessHidden, accessModal, accessModal)
	if got := accessCoverOf(root).flags(page, accessModal); got != accessHidden {
		t.Errorf("sheet under a dialog has flags %b, want hidden only", got)
	}
	sheet.ownStyle().Hidden = false
	check("sheet over it", accessHidden, 0, 0)
	dialog.ownStyle().Hidden = true
	check("dialog hidden", 0, accessModal, accessModal)
}

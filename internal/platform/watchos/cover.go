package watchos

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/viewtree"
)

// accessCover is what the newest modal shown does to what VoiceOver reaches. Its zero value is for no modal.
type accessCover struct {
	covered map[*watchNode]bool // the outermost views it covers
	topped  bool                // something shows above it
}

func watchParent(n *watchNode) *watchNode     { return n.parent }
func watchChildren(n *watchNode) []*watchNode { return n.children }

// accessCoverOf returns the cover of the newest modal shown under root, the last in tree order.
func accessCoverOf(root *watchNode) accessCover {
	var modal *watchNode
	var find func(n *watchNode)
	find = func(n *watchNode) {
		if n == nil || n.viewStyle().Hidden {
			return
		}
		if n.kind == driver.KindModal {
			modal = n
		}
		for _, c := range n.children {
			find(c)
		}
	}
	find(root)
	var c accessCover
	if modal == nil {
		return c
	}
	viewtree.Covered(modal, watchParent, watchChildren, func(n *watchNode) {
		if c.covered == nil {
			c.covered = map[*watchNode]bool{}
		}
		c.covered[n] = true
	})
	c.topped = viewtree.Topped(modal, watchParent, watchChildren, func(n *watchNode) bool { return !n.viewStyle().Hidden })
	return c
}

// flags returns n's access flags under c: hidden when the modal covers it, and, while something shows above the modal, no dialog VoiceOver keeps to, as it would not reach that.
func (c accessCover) flags(n *watchNode, flags uint8) uint8 {
	if c.covered[n] {
		flags |= accessHidden
	}
	if c.topped {
		flags &^= accessModal
	}
	return flags
}

package core

import (
	"slices"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A Dynamic that runs again hands the views it built before on to what it
// builds now: a new node in the place of an old one of the same kind takes
// the old one's ID and what was sent for it, so the platform keeps its
// native view (a scroll view's offset among it) and only gets what changed,
// as NSH's reconcile_region keeps a region's nodes. The old nodes and their
// bindings still go, so nothing of a run binds against what replaced it.

// handOn hands the native views of old, a region's children before it ran
// again, on to what took their places among its children now. The caller
// discards old.
func (t *Tree) handOn(region *node, old []*node) {
	if len(old) == 0 || len(region.children) == 0 {
		return
	}
	var pairs [][2]*node
	pairs = t.matchViews(pairs, appendNative(nil, old), appendNative(nil, region.children))
	if len(pairs) == 0 {
		return
	}
	handed := make(map[*node]*node, len(pairs))
	for _, p := range pairs {
		handed[p[0]] = p[1]
	}
	for _, p := range pairs {
		t.takeView(p[0], p[1])
	}
	// Each parent lists the new node where it listed the old one: a kept
	// parent, or the one outside the region, in what it was sent.
	for _, p := range pairs {
		o, n := p[0], p[1]
		sp := n.sent.parent
		if sp == nil {
			continue
		}
		if np, ok := handed[sp]; ok {
			n.sent.parent, sp = np, np
		}
		if i := slices.Index(sp.sent.children, o); i >= 0 {
			sp.sent.children[i] = n
		}
	}
}

// matchViews pairs the views of old with those of now that take their
// places, and their children likewise: a view with a TestID takes the
// place of the one with its TestID, any other that of the next one of its
// kind with none, in order.
func (t *Tree) matchViews(pairs [][2]*node, old, now []*node) [][2]*node {
	if len(old) == 0 || len(now) == 0 {
		return pairs
	}
	used := make([]bool, len(old))
	next := 0
	for _, n := range now {
		if n.created || !handsOn(n) {
			continue
		}
		id := n.props.TestID
		at := -1
		for i, o := range old {
			if used[i] || o.props.TestID != id || id == "" && i < next {
				continue
			}
			if sameView(o, n) {
				at = i
				break
			}
			if id != "" {
				break
			}
		}
		if at < 0 {
			continue
		}
		used[at] = true
		if id == "" {
			next = at + 1
		}
		o := old[at]
		pairs = append(pairs, [2]*node{o, n})
		pairs = t.matchViews(pairs, appendNative(nil, o.children), appendNative(nil, n.children))
	}
	return pairs
}

// sameView reports whether n may take o's view.
func sameView(o, n *node) bool {
	return o.created && handsOn(o) && o.kind == n.kind &&
		(o.text == nil) == (n.text == nil) && (o.scroll == nil) == (n.scroll == nil) && (o.image == nil) == (n.image == nil)
}

// handsOn reports whether n's view may pass from one node to another: a
// plain view, a text, an image or a scroll view, not one whose platform
// state the new node would build again, as an input's, a list's, a
// hosted view's, an animated one's or one placed elsewhere.
func handsOn(n *node) bool {
	if n.kind == 0 || n.deleted || n.hasFlag(flagElement) || n.headerView || n.inputBar || n.isStack ||
		n.style.Animated != nil || (n.text != nil && n.text.attachments > 0) {
		return false
	}
	x := n.nodeExtra
	if x == &zeroExtra {
		return true
	}
	return x.anim == nil && x.match == "" && x.follow == nil && x.input == nil && x.hoist == nil && len(x.hosted) == 0 &&
		x.attach == nil && x.screen == nil && x.list == nil && x.canvas == nil && x.gpu == nil && x.shader == nil &&
		x.fx == nil && x.web == nil && x.video == nil && x.native == nil && x.accessory == nil && x.pip == nil &&
		x.place == nil && x.held == nil && x.elemState == nil && x.selection == nil && x.edgeBar == nil &&
		x.cursorPixels == nil && x.drop == nil
}

// takeView has n take o's view: its ID and what was sent for it. o goes
// with its region's other old nodes, its view staying.
func (t *Tree) takeView(o, n *node) {
	id := n.id
	t.nodes[id] = nil
	t.free = append(t.free, id)
	n.id = o.id
	t.nodes[n.id] = n
	// What mounting n asked of its view goes to the one it takes, but
	// where a scroll view starts: the kept one has started.
	kept := t.commands[:0]
	for _, it := range t.commands {
		if it.ID == id {
			if n.scroll != nil && (it.Kind == driver.ItemScrollTo || it.Kind == driver.ItemScrollBy) {
				continue
			}
			it.ID = n.id
		}
		kept = append(kept, it)
	}
	clear(t.commands[len(kept):])
	t.commands = kept
	n.created = true
	n.sent = o.sent
	n.sent.children = slices.Clone(o.sent.children)
	// Its frame goes again, a frame no view has, so its OnLayout hears it.
	n.sent.frame = Bounds{Size: Size{Width: -1}}
	if o.hasFlag(flagSentVSOwned) {
		n.flags |= flagSentVSOwned
	}
	n.transformed = o.transformed
	if os, ns := o.scroll, n.scroll; os != nil && ns != nil {
		ns.sent, ns.sentContent, ns.sentFitted = os.sent, os.sentContent, os.sentFitted
		ns.Tracker, ns.zoom, ns.latest, ns.reported = os.Tracker, os.zoom, os.latest, os.reported
	}
	o.flags |= flagHandedOn
	n.childrenDirty = true
	t.mark(n)
}

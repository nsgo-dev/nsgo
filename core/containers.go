package core

import (
	"math"
	"slices"
)

// Container queries (NSH's Core::sync_containers): a view with the class
// `@container` is a container, and the `@md:` classes of the views in it
// hold against its content width as last laid out. A commit lays the
// tree out, resolves again what reads each container whose width changed
// and lays it out again, so no frame shows the old style.

// classContainer is an @container view's state.
type classContainer struct {
	// width is the content width its readers were resolved at, once
	// known.
	width Points
	known bool
	// seen are the widths it was resolved at in this commit, and stuck a
	// width it came back to: the cycle rule. A container as wide as its
	// content, which its own queries resize, keeps its last resolve until
	// its width changes otherwise, where CSS's container-type: inline-size
	// forbids the loop instead.
	seen    []Points
	stuck   Points
	isStuck bool
}

// maxContainerPasses bounds the layouts a commit round spends on
// containers whose readers resize them.
const maxContainerPasses = 8

// trackContainers registers n as a container when l makes it one, and
// queues it to resolve again once it is in the tree when l reads one: a
// view's classes are first resolved before it is inserted.
func (t *Tree) trackContainers(n *node, l *classList) {
	if len(l.containers) > 0 {
		if t.containers == nil {
			t.containers = make(map[*node]*classContainer)
		}
		if t.containers[n] == nil {
			t.containers[n] = &classContainer{}
			t.changed = true
		}
	}
	if l.container {
		if t.containerReaders == nil {
			t.containerReaders = make(map[*node]struct{})
		}
		t.containerReaders[n] = struct{}{}
		t.changed = true
	}
}

// containerWidth returns the content width of the nearest ancestor of n
// that is container name ("" any), false without one or before its first
// layout.
func (t *Tree) containerWidth(n *node, name string) (Points, bool) {
	for p := n.parent; p != nil; p = p.parent {
		if p.cls == nil || len(p.cls.list.containers) == 0 || name != "" && !slices.Contains(p.cls.list.containers, name) {
			continue
		}
		if c := t.containers[p]; c != nil && c.known {
			return c.width, true
		}
		return 0, false
	}
	return 0, false
}

// beginContainers starts a commit: each container has been resolved at
// its width alone.
func (t *Tree) beginContainers() {
	for _, c := range t.containers {
		c.seen = c.seen[:0]
		if c.known {
			c.seen = append(c.seen, c.width)
		}
	}
}

// updateContainerReaders resolves the queued readers' classes for the
// containers they are in now.
func (t *Tree) updateContainerReaders() {
	if len(t.containerReaders) == 0 {
		return
	}
	for n := range t.containerReaders {
		delete(t.containerReaders, n)
		if !n.deleted {
			t.restyleContainerReader(n)
		}
	}
}

func (t *Tree) restyleContainerReader(n *node) bool {
	if n.cls == nil || !n.cls.list.container {
		return false
	}
	prevNormal, prevImportant, prevSpacing := n.cls.normal, n.cls.important, n.cls.spacing
	t.resolveClasses(n)
	if sameStyle(n.cls.normal, prevNormal) && sameStyle(n.cls.important, prevImportant) && n.cls.spacing == prevSpacing {
		return false
	}
	if t.restyle(n) {
		t.markLayout(n)
	}
	t.restyleGroup(n)
	return true
}

// syncContainers resolves again what reads each container whose content
// width, as just laid out, differs from the one its readers were resolved
// at, and reports whether any reader's resolved classes changed.
func (t *Tree) syncContainers() bool {
	any := false
	for n, c := range t.containers {
		if n.deleted || n.cls == nil || len(n.cls.list.containers) == 0 {
			// No longer a container: what read it reads the next one out.
			delete(t.containers, n)
			if !n.deleted && t.restyleContainerReaders(n) {
				any = true
			}
			continue
		}
		if n.hidden {
			continue
		}
		w := n.layoutContentBox().Size.Width
		if math.IsNaN(float64(w)) {
			continue
		}
		if c.known && c.width == w || c.isStuck && c.stuck == w {
			continue
		}
		if slices.Contains(c.seen, w) {
			c.stuck, c.isStuck = w, true
			continue
		}
		c.seen = append(c.seen, w)
		c.width, c.known, c.isStuck = w, true, false
		if t.restyleContainerReaders(n) {
			any = true
		}
	}
	return any
}

// restyleContainerReaders resolves again the container queries of the
// views under p and reports whether any changed.
func (t *Tree) restyleContainerReaders(p *node) bool {
	changed := false
	for _, n := range p.children {
		if n.deleted {
			continue
		}
		if t.restyleContainerReader(n) {
			changed = true
		}
		if t.restyleContainerReaders(n) {
			changed = true
		}
	}
	return changed
}

// layoutContainers lays the tree out again while containers' widths
// change what their readers' classes resolve to.
func (t *Tree) layoutContainers(lang string) {
	for range maxContainerPasses {
		if len(t.containers) == 0 || !t.syncContainers() {
			return
		}
		t.updatePeerStyles()
		t.updateClassKids()
		t.updateContainerReaders()
		t.resolve(t.view, textFields{Language: lang}, false)
		t.timeLayout()
	}
}

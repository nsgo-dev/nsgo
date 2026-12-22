package core

import "slices"

// directionWatch is what Scope.WatchDirection holds.
type directionWatch struct {
	owner  *Scope
	target func() *Ref
	fn     func(rtl bool)
	rtl    bool
	said   bool
}

// WatchDirection has fn hear whether the view target returns lays out right to left, by its own Style.LayoutDirection, else that of the views around it, else the app's (Env.RTL), once it is mounted and whenever that changes, as long as cx lives. target is read in each commit, so a ref bound later in the same render is found once it is mounted. Changes fn makes go into the same commit batch. base's sliders place and move their thumbs by it.
func (cx *Scope) WatchDirection(target func() *Ref, fn func(rtl bool)) {
	t := cx.tree()
	if t == nil || target == nil || fn == nil {
		return
	}
	w := &directionWatch{owner: cx, target: target, fn: fn}
	t.directionWatches = append(t.directionWatches, w)
	t.changed = true
	cx.Cleanup(func() {
		t.directionWatches = slices.DeleteFunc(t.directionWatches, func(o *directionWatch) bool { return o == w })
	})
}

// reportDirectionWatches runs the direction watches whose view turned.
func (t *Tree) reportDirectionWatches() {
	if len(t.directionWatches) == 0 {
		return
	}
	for _, w := range slices.Clone(t.directionWatches) {
		r := Untracked(w.owner, w.target)
		if r == nil || r.n == nil || r.n.deleted || t.detached(r.n) || w.said && w.rtl == r.n.rtl {
			continue
		}
		w.said, w.rtl = true, r.n.rtl
		t.within(w.owner, func() { w.fn(w.rtl) })
	}
}

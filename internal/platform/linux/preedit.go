package linux

// preeditAction is how the Linux backend responds to a GTK preedit-changed signal.
type preeditAction uint8

const (
	preeditNone   preeditAction = iota
	preeditUpdate               // report active preedit text
	preeditEnd                  // end composition immediately
	preeditAwait                // the preedit cleared in a focused editor; end once what the IME still sends is handled
	preeditDefer                // focus is leaving; hold end until leave runs
)

// preeditState tracks a GTK 4 editor's active IME preedit so that losing focus
// or becoming non-editable commits an uncommitted preedit before ending the
// composition and blurring, without duplicating text the IME already committed.
type preeditState struct {
	text      string
	active    bool
	leaving   bool
	forcing   bool
	ending    bool
	committed bool
}

// Active reports whether a preedit is currently active or waiting to end.
func (p *preeditState) Active() bool { return p.active || p.leaving || p.ending }

// BeginForceFinish marks an in-progress reset (the focus leaving, or an editor
// turning disabled or read-only) so a preedit-changed("") emitted during the reset
// defers to Finish instead of discarding the uncommitted preedit.
func (p *preeditState) BeginForceFinish() {
	if p.active {
		p.forcing = true
	}
}

// Changed handles GTK's preedit-changed signal with preedit text while
// focused reports whether the editor still owns keyboard focus.
func (p *preeditState) Changed(text string, focused bool) preeditAction {
	if text != "" {
		p.active = true
		p.text = text
		p.leaving, p.ending, p.committed = false, false, false
		return preeditUpdate
	}
	if !p.active {
		return preeditNone
	}
	if p.committed {
		*p = preeditState{}
		return preeditEnd
	}
	if focused && !p.forcing {
		// The user cancelled, or the IME cleared the preedit before it commits its text, as IBus does: nothing tells which until the commit comes.
		*p = preeditState{ending: true}
		return preeditAwait
	}
	// Focus is leaving (or a forced finish is underway) and the IME cleared
	// the preedit without a prior commit. Defer ending the composition until
	// Finish runs so a commit emitted right after preedit-changed("") is not
	// duplicated, and an uncommitted preedit is committed before the end and blur.
	p.active = false
	p.leaving = true
	return preeditDefer
}

// Edited records an actual user or IME edit to the editor's text.
func (p *preeditState) Edited() {
	if p.active || p.leaving {
		p.committed = true
	}
}

// EndAwaited ends the composition whose preedit cleared (preeditAwait), and reports false when a new preedit or Finish came first.
func (p *preeditState) EndAwaited() bool {
	if !p.ending {
		return false
	}
	*p = preeditState{}
	return true
}

// Finish concludes any active or deferred composition on blur or when the
// editor stops taking text. It returns the preedit text to commit when the
// IME did not already commit text, and whether a composition was in progress.
func (p *preeditState) Finish() (commit string, wasActive bool) {
	if !p.Active() {
		p.forcing = false
		return "", false
	}
	prev := p.text
	wasCommitted := p.committed
	*p = preeditState{}
	if !wasCommitted && prev != "" {
		return prev, true
	}
	return "", true
}

// Reset clears preedit tracking when an editor is dropped.
func (p *preeditState) Reset() { *p = preeditState{} }

// shouldShowHint reports whether a multiline text view's placeholder shows:
// only while it has one and both the committed text and any IME preedit are
// empty.
func shouldShowHint(placeholder, text string, preeditActive bool) bool {
	return placeholder != "" && text == "" && !preeditActive
}

// hintLines is how many lines of a multiline text view's placeholder fit in
// its content box height, each lineHeight tall: at least one, so a box
// shorter than a line still shows the first, ellipsized.
func hintLines(height, lineHeight float32) int32 {
	if lineHeight <= 0 {
		return 1
	}
	// A box sized to whole lines in fractional points still holds them all.
	return max(1, int32((height+0.5)/lineHeight))
}

package textview

import (
	"net/url"

	"github.com/nsgo-dev/nsgo/core"
)

// Headings are the headings of the TextView it is given to as TextView.Headings, for the outline an app shows beside a long document and for the links in it that lead to one of its headings.
type Headings struct {
	// all are the view's headings, nil while no view has them.
	all *core.Signal[*core.Memo[[]Heading]]
	// refs are the texts of the headings the view shows, by anchor.
	refs map[string]*core.Ref
}

// NewHeadings returns Headings of no view yet, owned by cx.
func NewHeadings(cx *core.Scope) *Headings {
	return &Headings{all: core.NewSignal[*core.Memo[[]Heading]](cx, nil), refs: map[string]*core.Ref{}}
}

// All returns, tracked, the document's headings in reading order, those in quotes, lists, details and custom containers too.
func (h *Headings) All() []Heading {
	if all := h.all.Get(); all != nil {
		return all.Get()
	}
	return nil
}

// Ref returns the view of the heading with anchor, for Ref.Reveal to scroll to it or Ref.Bounds to say where it is, and nil when the view shows none, as inside closed details. Links write an anchor as it is or percent-encoded; both find it.
func (h *Headings) Ref(anchor string) *core.Ref {
	if r := h.refs[anchor]; r != nil {
		return r
	}
	if plain, err := url.PathUnescape(anchor); err == nil {
		return h.refs[plain]
	}
	return nil
}

// follow makes h the headings of the document doc gives, until cx goes.
func (h *Headings) follow(cx *core.Scope, doc func() parsedDoc) {
	all := core.NewMemoFunc(cx, func() []Heading {
		var out []Heading
		for _, b := range doc().blocks {
			out = appendHeadings(out, b.block)
		}
		return out
	}, equal[[]Heading])
	h.all.Set(all)
	cx.Cleanup(func() {
		// Another view may have taken h over by now.
		if h.all.GetUntracked() == all {
			h.all.Set(nil)
		}
	})
}

// shows has h find ref under the anchor of the heading its text shows, which changes while the document is edited or streams in.
func (h *Headings) shows(cx *core.Scope, anchor func() string, ref *core.Ref) {
	at := ""
	drop := func() {
		if h.refs[at] == ref {
			delete(h.refs, at)
		}
	}
	cx.Effect(func() {
		a := anchor()
		drop()
		at = a
		h.refs[at] = ref
	})
	cx.Cleanup(drop)
}

func appendHeadings(out []Heading, blocks ...Block) []Heading {
	for _, b := range blocks {
		switch b := b.(type) {
		case Heading:
			out = append(out, b)
		case Blockquote:
			out = appendHeadings(out, b.Children...)
		case List:
			for _, it := range b.Items {
				out = appendHeadings(out, it.Children...)
			}
		case Details:
			out = appendHeadings(out, b.Children...)
		case Custom:
			out = appendHeadings(out, b.Children...)
		}
	}
	return out
}

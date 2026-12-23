package richeditor

import (
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// linkHintDelay is how long the pointer rests on a link before its hint
// shows, as core's tooltips wait.
const linkHintDelay = 500 * time.Millisecond

// linkAt is a link under the pointer: its href and title, and the box of
// its character there, in the content.
type linkAt struct {
	href, title string
	box         Rect2
}

// linkHover is the hint of the link the pointer rests on. The editor's
// texts take no pointer, the content hit-testing it, so the content follows
// the mouse over the link marks itself rather than their spans.
type linkHover struct {
	cx    *core.Scope
	at    *core.Signal[linkAt]
	shown *core.Signal[bool]
	stop  func() bool
}

// hide hides the hint until the pointer comes over a link again.
func (h *linkHover) hide() {
	if h.at == nil {
		return
	}
	if h.stop != nil {
		h.stop()
		h.stop = nil
	}
	h.shown.Set(false)
}

// leave forgets the link the pointer was on, hiding its hint.
func (h *linkHover) leave() {
	h.hide()
	if h.at != nil {
		h.at.Set(linkAt{})
	}
}

// hoverLink follows the pointer at pt in the content onto a link and off
// it: a hint shows once it has rested on one.
func (v *rv) hoverLink(pt core.Point) {
	h := &v.link
	if h.at == nil {
		return
	}
	var now linkAt
	if over := v.overAt(pt); over >= 0 {
		if after := v.s.State().Doc.Resolve(over).NodeAfter(); after != nil {
			for _, m := range after.Marks {
				if m.Type.Name == "link" {
					now.href, _ = m.Attrs["href"].(string)
					now.title, _ = m.Attrs["title"].(string)
					now.box, _ = v.CoordsAtPos(over, 1)
				}
			}
		}
	}
	if was := h.at.GetUntracked(); was.href == now.href && was.title == now.title && (now.href != "" || now.title != "") {
		return
	}
	h.leave()
	if now.href == "" && now.title == "" {
		return
	}
	h.at.Set(now)
	h.stop = h.cx.AfterFunc(linkHintDelay, func() { h.stop = nil; h.shown.Set(true) })
}

// linkHint is the hint of the link under the pointer, above its line.
func (v *rv) linkHint() core.Node {
	if v.p.LinkHint == nil || !core.Untracked(v.cx, v.cx.Env().Desktop) {
		return core.Group{}
	}
	v.link = linkHover{cx: v.cx, at: core.NewSignal(v.cx, linkAt{}), shown: core.NewSignal(v.cx, false)}
	return core.Show{When: v.link.shown.Get, Then: func(cx *core.Scope) core.Node {
		return core.Dynamic(func(*core.Scope) core.Node {
			at := v.link.at.Get()
			h, ok := base.LinkHintOf(at.href, at.title)
			if !ok {
				return nil
			}
			hint := v.p.LinkHint(h)
			if hint == nil {
				return nil
			}
			return core.Overlay{Placement: core.PlaceTop, Offset: 4, Margin: 4, PointerEvents: core.PointerEventsNone,
				AnchorBounds: func() core.Bounds {
					origin, ok := v.content.Bounds()
					if !ok {
						return core.Bounds{}
					}
					return core.Bounds{Origin: core.Point{X: origin.Origin.X + core.Points(at.box.X), Y: origin.Origin.Y + core.Points(at.box.Y)},
						Size: core.Size{Width: core.Points(at.box.Width), Height: core.Points(at.box.Height)}}
				},
				Children: []core.Node{hint}}
		})
	}}
}

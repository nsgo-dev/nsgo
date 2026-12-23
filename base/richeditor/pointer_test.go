package richeditor_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestViewKeepsAPressedNodeThroughAWobble drags a point or two from a press
// on a node, inline or a block: a click whose pointer wobbled.
func TestViewKeepsAPressedNodeThroughAWobble(t *testing.T) {
	chip := func(cx *core.Scope, p richeditor.NodeProps) core.Node {
		return core.View{TestID: "node", Style: core.Style{Width: core.Pt(60), Height: core.Pt(16)}}
	}
	for _, tc := range []struct {
		name, node string
		insert     func(s *richeditor.Session)
	}{
		{"inline", "mention", func(s *richeditor.Session) {
			st := s.State()
			s.Dispatch(st.Tr().SetSelection(richeditor.TextSelectionAt(st.Doc, 3, 3)))
			s.RunNamed("insertMention", richeditor.Attrs{"id": "1", "label": "Alice"})
		}},
		{"block", "image", func(s *richeditor.Session) {
			st := s.State()
			s.Dispatch(st.Tr().Insert(st.Doc.Content.Size, st.Schema.Nodes["image"].Create(richeditor.Attrs{"src": "a.png"}, nil, nil)))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, dx := range []core.Points{-2, 2, 12} {
				s := session(t, "abcdef\n")
				tc.insert(s)
				app := nsgotest.Start(t, view(s, func(v *richeditor.View) {
					v.NodeViews = map[string]richeditor.NodeView{tc.node: chip}
				}), desktop())
				// Twice: the node is not selected yet, then it is.
				for range 2 {
					app.Drag("id:node", core.Point{X: dx})
					sel, ok := s.State().Selection.(*richeditor.NodeSelection)
					if !ok || sel.Node.Type.Name != tc.node {
						t.Fatalf("wobble by %g: selection %T %d-%d", dx, s.State().Selection, s.State().Selection.From(), s.State().Selection.To())
					}
				}
			}
		})
	}
}

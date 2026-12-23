package richeditor

import (
	"encoding/json"
	"strings"

	nethtml "golang.org/x/net/html"
)

// sliceAttr is the attribute of the clipboard's HTML, on its first element,
// that holds the slice copied as JSON.
const sliceAttr = "data-richeditor-slice"

type sliceJSON struct {
	Content   []map[string]any `json:"content"`
	OpenStart int              `json:"openStart"`
	OpenEnd   int              `json:"openEnd"`
}

// clipboardHTML is slice as HTML for any app, and as it is for an editor.
func clipboardHTML(s *Schema, slice *Slice) string {
	slice = NewSlice(withoutScriptLinksIn(slice.Content), slice.OpenStart, slice.OpenEnd)
	out := WriteHTML(&Node{Type: s.TopNode, Content: slice.Content})
	if out == "" {
		return ""
	}
	slice, ok := closeFolds(s, slice)
	if !ok {
		return out
	}
	held := sliceJSON{OpenStart: slice.OpenStart, OpenEnd: slice.OpenEnd}
	for _, n := range slice.Content.Content {
		held.Content = append(held.Content, NodeJSON(n))
	}
	data, err := json.Marshal(held)
	if err != nil {
		// An app's attribute JSON cannot hold: the HTML alone.
		return out
	}
	// In single quotes, which JSON has few of to escape.
	attr := " " + sliceAttr + "='" + strings.NewReplacer("&", "&amp;", "'", "&#39;", "<", "&lt;").Replace(string(data)) + "'"
	if !strings.HasPrefix(out, "<") {
		return "<span" + attr + ">" + out + "</span>"
	}
	name := strings.IndexAny(out, " >")
	return out[:name] + attr + out[name:]
}

// closeFolds is slice with the folds it cuts into as HTML writes them: one
// with both its parts is whole, and half of one is the blocks it holds, the
// text of a summary line a paragraph. It says false where a fold cut open does
// not close.
func closeFolds(s *Schema, slice *Slice) (*Slice, bool) {
	ok := true
	var closed func(nodes []*Node, start, end int) ([]*Node, int, int)
	closed = func(nodes []*Node, start, end int) (out []*Node, openStart, openEnd int) {
		for i, n := range nodes {
			from, to := 0, 0
			if i == 0 {
				from = start
			}
			if i == len(nodes)-1 {
				to = end
			}
			now := []*Node{n}
			switch {
			case from == 0 && to == 0:
			case detailsRole(n.Type) != "details":
				var kids []*Node
				kids, from, to = closed(n.Content.Content, max(from-1, 0), max(to-1, 0))
				now[0] = n.Copy(FragmentFrom(kids...))
				if i == 0 && start > 0 {
					from++
				}
				if i == len(nodes)-1 && end > 0 {
					to++
				}
			case n.ChildCount() > 1:
				now[0], from, to = closeNodeStart(n, from, 0), 0, 0
				ok = ok && now[0].Check() == nil
			case n.ChildCount() == 1 && n.Child(0).IsTextblock():
				line := defaultBlockAt(s.TopNode.ContentMatch)
				if line == nil || !line.ValidContent(n.Child(0).Content) {
					ok = false
					return nil, 0, 0
				}
				now[0], from, to = line.Create(nil, n.Child(0).Content, nil), max(from-1, 0), max(to-1, 0)
			case n.ChildCount() == 1:
				now, from, to = closed(n.Child(0).Content.Content, max(from-2, 0), max(to-2, 0))
			default:
				now, from, to = nil, 0, 0
			}
			if i == 0 {
				openStart = from
			}
			openEnd = to
			out = append(out, now...)
		}
		return out, openStart, openEnd
	}
	nodes, openStart, openEnd := closed(slice.Content.Content, slice.OpenStart, slice.OpenEnd)
	return NewSlice(FragmentFrom(nodes...), openStart, openEnd), ok
}

// clipboardSlice is the slice clipboardHTML held in source, false when it
// holds none or one s does not take, such as another app's editor's.
func clipboardSlice(s *Schema, source string) (*Slice, bool) {
	if !strings.Contains(source, sliceAttr) {
		return nil, false
	}
	var held sliceJSON
	found := false
	for z := nethtml.NewTokenizer(strings.NewReader(source)); !found; {
		switch z.Next() {
		case nethtml.ErrorToken:
			return nil, false
		case nethtml.StartTagToken, nethtml.SelfClosingTagToken:
			for _, a := range z.Token().Attr {
				if a.Key == sliceAttr {
					if json.Unmarshal([]byte(a.Val), &held) != nil {
						return nil, false
					}
					found = true
				}
			}
		}
	}
	nodes := make([]*Node, 0, len(held.Content))
	for _, v := range held.Content {
		n, err := NodeFromJSON(s, v)
		if err != nil {
			return nil, false
		}
		nodes = append(nodes, n)
	}
	content := withoutScriptLinksIn(FragmentFrom(nodes...))
	if len(nodes) == 0 || !validOpen(content, held.OpenStart, held.OpenEnd) {
		return nil, false
	}
	return NewSlice(content, held.OpenStart, held.OpenEnd), true
}

// withoutScriptLinksIn is f without its script links, their text kept.
func withoutScriptLinksIn(f *Fragment) *Fragment {
	nodes := make([]*Node, len(f.Content))
	for i, n := range f.Content {
		nodes[i] = n.Copy(withoutScriptLinksIn(n.Content)).Mark(withoutScriptLinks(n.Marks))
	}
	return FragmentFrom(nodes...)
}

// validOpen reports whether the nodes of f are whole but for those open at
// its start and end, each of which is there to be open.
func validOpen(f *Fragment, openStart, openEnd int) bool {
	last := len(f.Content) - 1
	if openStart < 0 || openEnd < 0 || last < 0 && (openStart > 0 || openEnd > 0) {
		return false
	}
	for i, n := range f.Content {
		start, end := 0, 0
		if i == 0 {
			start = openStart
		}
		if i == last {
			end = openEnd
		}
		if start == 0 && end == 0 {
			if n.Check() != nil {
				return false
			}
		} else if n.IsText() || n.Type.IsLeaf() || !validOpen(n.Content, max(start-1, 0), max(end-1, 0)) {
			return false
		}
	}
	return true
}

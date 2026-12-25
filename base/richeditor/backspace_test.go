package richeditor

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestBackspaceTakesOneCodePointWhereKeysTypeOne holds every path that
// deletes backward to one code point in a script typed a code point per
// key, and to a cluster elsewhere.
func TestBackspaceTakesOneCodePointWhereKeysTypeOne(t *testing.T) {
	for _, tc := range []struct{ name, text, want string }{
		{"tamil vowel sign", "xநி", "xந"},
		{"devanagari conjunct", "xक्ष", "xक्"},
		{"devanagari virama", "xक्", "xक"},
		{"arabic haraka", "xبَ", "xب"},
		{"hebrew point", "xשָ", "xש"},
		{"thai tone mark", "xกี้", "xกี"},
		{"tibetan subjoined", "xརྒྱ", "xརྒ"},
		{"myanmar vowel sign", "xကို", "xကိ"},
		{"khmer vowel sign", "xកិ", "xក"},
		{"a letter alone", "xந", "x"},
		{"latin combining accent", "xe\u0301", "x"},
		{"family emoji", "x👨‍👩‍👧", "x"},
		{"skin tone", "x👍🏽", "x"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ref Ref
			s := testFullSession(t, tc.text+"\n")
			app := nsgotest.Start(t, func(*core.Scope) core.Node {
				return View{Editor: s, Ref: &ref, AutoFocus: true, Style: core.Style{Width: core.Pt(400), Height: core.Pt(300)}}
			}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
			reset := func() {
				t.Helper()
				app.Post(func() {
					doc, err := ParseMarkdown(s.State().Schema, tc.text+"\n")
					if err != nil {
						t.Error(err)
						return
					}
					s.SetContent(doc)
					s.Dispatch(s.State().Tr().SetSelection(SelectionAtEnd(s.State().Doc)))
				})
				app.Settle()
			}
			check := func(path, want string) {
				t.Helper()
				if got := s.Text(); got != want {
					t.Errorf("%s left %q, want %q", path, got, want)
				}
			}
			reset()
			app.TextCommand("role:textbox", "deleteBackward:")
			check("the Cocoa command", tc.want)

			reset()
			app.Post(func() { ref.v.backspace() })
			app.Settle()
			check("Backspace", tc.want)

			// A keyboard's own deletion takes what it took, the platform
			// having decided: here the last code point, then the rest.
			rs := []rune(tc.text)
			reset()
			app.Post(func() { ref.v.sinkChanged(string(rs[:len(rs)-1])) })
			app.Settle()
			check("the sink losing a code point", string(rs[:len(rs)-1]))
			reset()
			app.Post(func() { ref.v.sinkChanged("x") })
			app.Settle()
			check("the sink losing a cluster", "x")
			// The second comes before the sink follows the first's document.
			reset()
			app.Post(func() {
				ref.v.sinkChanged(tc.text + "y")
				ref.v.sinkChanged("x")
			})
			app.Settle()
			check("the sink losing a cluster the document already changed under", "x")
		})
	}
}

func TestBackspaceLeavesAReadOnlyDocument(t *testing.T) {
	var ref Ref
	s := testFullSession(t, "நி\n")
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return View{Editor: s, Ref: &ref, AutoFocus: true}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Post(func() { s.SetEditable(false); ref.v.backspace() })
	app.Settle()
	if got := s.Text(); got != "நி" {
		t.Fatalf("read-only text %q", got)
	}
}

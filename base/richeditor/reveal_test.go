package richeditor_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func longMarkdown(paragraphs int) string {
	var b strings.Builder
	for i := range paragraphs {
		if i > 0 {
			b.WriteString("\n\n")
		}
		if i%10 == 0 {
			fmt.Fprintf(&b, "## Heading %d", i)
		} else {
			fmt.Fprintf(&b, "Paragraph %02d body text", i)
		}
	}
	b.WriteByte('\n')
	return b.String()
}

// blockContentPos returns the first position inside top-level child idx,
// and blockStartPos returns the block's opening boundary position.
func blockPositions(doc *richeditor.Node, idx int) (start, inside int) {
	pos := 0
	for i := range idx {
		pos += doc.Child(i).NodeSize()
	}
	return pos, pos + 1
}

func pageBounds(app *nsgotest.App, ref *richeditor.Ref, pos int) core.Bounds {
	var b core.Bounds
	app.Post(func() { b = ref.PageBounds(pos) })
	app.Settle()
	return b
}

func pageCenterY(app *nsgotest.App, ref *richeditor.Ref, pos int) float64 {
	b := pageBounds(app, ref, pos)
	return float64(b.Origin.Y) + float64(b.Size.Height)/2
}

func coordsAt(app *nsgotest.App, s *richeditor.Session, pos int) richeditor.Rect2 {
	var r richeditor.Rect2
	app.Post(func() { r, _ = s.CoordsAtPos(pos, 1) })
	app.Settle()
	return r
}

func TestRevealPositionNilAndUnmounted(t *testing.T) {
	var nilRef *richeditor.Ref
	nilRef.RevealPosition(1, core.ScrollAlignCenter, false)
	nilRef.RevealPosition(-5, core.ScrollAlignNearest, false)

	var empty richeditor.Ref
	empty.RevealPosition(1, core.ScrollAlignCenter, false)
	empty.RevealPosition(999, core.ScrollAlignNearest, false)
}

func TestRevealPositionCenterAndClamping(t *testing.T) {
	s := session(t, longMarkdown(40))
	var ref richeditor.Ref
	app := nsgotest.Start(t, view(s, func(v *richeditor.View) {
		v.Ref = &ref
		v.Styles.Content = core.Style{Padding: core.Symmetric(12, 16), Gap: 8}
	}), desktop())
	app.Settle()

	scroll := app.Find("id:rich-editor-scroll")
	bounds := scroll.Bounds()
	vpTop := float64(bounds.Origin.Y)
	vpHeight := float64(bounds.Size.Height)
	vpCenter := vpTop + vpHeight/2

	// Find a paragraph already visible near the bottom of the initial viewport.
	var nearBottom int
	for i := range s.State().Doc.ChildCount() {
		_, inside := blockPositions(s.State().Doc, i)
		pb := pageBounds(app, &ref, inside)
		top := float64(pb.Origin.Y)
		bottom := top + float64(pb.Size.Height)
		if top > vpCenter+40 && bottom <= vpTop+vpHeight-4 {
			nearBottom = inside
			break
		}
	}
	if nearBottom == 0 {
		t.Fatal("failed to find a paragraph visible near the bottom of the viewport")
	}

	app.Post(func() { ref.RevealPosition(nearBottom, core.ScrollAlignCenter, false) })
	app.Settle()

	if y := app.Find("id:rich-editor-scroll").Offset.Y; y <= 0 {
		t.Fatalf("centering near-bottom paragraph did not scroll down: offset.Y=%v", y)
	}
	gotCenter := pageCenterY(app, &ref, nearBottom)
	if math.Abs(gotCenter-vpCenter) > 1.5 {
		t.Fatalf("after centering near-bottom pos, center=%v, want ~%v", gotCenter, vpCenter)
	}

	// Scroll farther down and pick a paragraph already visible near the top of the viewport.
	app.ScrollTo("id:rich-editor-scroll", core.Point{Y: 500})
	app.Settle()
	scrollBefore := app.Find("id:rich-editor-scroll").Offset.Y

	var nearTop int
	for i := range s.State().Doc.ChildCount() {
		_, inside := blockPositions(s.State().Doc, i)
		pb := pageBounds(app, &ref, inside)
		top := float64(pb.Origin.Y)
		bottom := top + float64(pb.Size.Height)
		if top >= vpTop+4 && bottom < vpCenter-40 {
			nearTop = inside
			break
		}
	}
	if nearTop == 0 {
		t.Fatal("failed to find a paragraph visible near the top of the viewport")
	}

	app.Post(func() { ref.RevealPosition(nearTop, core.ScrollAlignCenter, false) })
	app.Settle()

	if y := app.Find("id:rich-editor-scroll").Offset.Y; y >= scrollBefore {
		t.Fatalf("centering near-top paragraph did not scroll up: before=%v after=%v", scrollBefore, y)
	}
	gotCenter = pageCenterY(app, &ref, nearTop)
	if math.Abs(gotCenter-vpCenter) > 1.5 {
		t.Fatalf("after centering near-top pos, center=%v, want ~%v", gotCenter, vpCenter)
	}

	// Outline jump: passing a heading's block-start boundary position centers it.
	headingStart, headingInside := blockPositions(s.State().Doc, 20)
	app.Post(func() { ref.RevealPosition(headingStart, core.ScrollAlignCenter, false) })
	app.Settle()
	gotCenter = pageCenterY(app, &ref, headingInside)
	if math.Abs(gotCenter-vpCenter) > 1.5 {
		t.Fatalf("centering heading block boundary gave center=%v, want ~%v", gotCenter, vpCenter)
	}

	// Out-of-bounds negative position clamps cleanly to top scroll limit (0).
	app.Post(func() { ref.RevealPosition(-50, core.ScrollAlignCenter, false) })
	app.Settle()
	if y := app.Find("id:rich-editor-scroll").Offset.Y; y != 0 {
		t.Fatalf("negative pos clamped offset.Y=%v, want 0", y)
	}

	// Out-of-bounds large position clamps cleanly to bottom scroll limit.
	app.Post(func() { ref.RevealPosition(999999, core.ScrollAlignCenter, false) })
	app.Settle()
	sv := app.Find("id:rich-editor-scroll")
	maxY := max(sv.Content.Height-sv.Frame.Size.Height, 0)
	if math.Abs(float64(sv.Offset.Y-maxY)) > 1 {
		t.Fatalf("overflow pos clamped offset.Y=%v, want maxY=%v", sv.Offset.Y, maxY)
	}
}

func TestRevealPositionShortDocAndUnmount(t *testing.T) {
	s := session(t, "short line\n")
	var ref richeditor.Ref
	var show *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		show = core.NewSignal(cx, true)
		return core.Show{When: show.Get, Then: func(*core.Scope) core.Node {
			return richeditor.View{
				Editor: s,
				Ref:    &ref,
				TestID: "rich",
				Style:  core.Style{Width: core.Pt(400), Height: core.Pt(300)},
			}
		}}
	}, desktop())
	app.Settle()

	app.Post(func() { ref.RevealPosition(1, core.ScrollAlignCenter, false) })
	app.Settle()
	if y := app.Find("id:rich-editor-scroll").Offset.Y; y != 0 {
		t.Fatalf("short doc scrolled to offset.Y=%v, want 0", y)
	}

	// Unmounting the view turns subsequent RevealPosition calls into no-ops.
	app.Post(func() { show.Set(false) })
	app.Settle()
	app.Post(func() { ref.RevealPosition(1, core.ScrollAlignCenter, false) })
	app.Settle()
}

func TestRevealPositionNearestEdge(t *testing.T) {
	s := session(t, longMarkdown(40))
	var ref richeditor.Ref
	app := nsgotest.Start(t, view(s, func(v *richeditor.View) {
		v.Ref = &ref
		v.Styles.Content = core.Style{Padding: core.Symmetric(12, 16), Gap: 8}
	}), desktop())
	app.Settle()

	scroll := app.Find("id:rich-editor-scroll")
	bounds := scroll.Bounds()
	vpTop := float64(bounds.Origin.Y)
	vpHeight := float64(bounds.Size.Height)
	vpCenter := vpTop + vpHeight/2

	// Already visible near the bottom: center == false must not scroll unnecessarily.
	var visibleNearBottom int
	for i := range s.State().Doc.ChildCount() {
		_, inside := blockPositions(s.State().Doc, i)
		pb := pageBounds(app, &ref, inside)
		if float64(pb.Origin.Y) > vpCenter+30 && float64(pb.Origin.Y+pb.Size.Height) <= vpTop+vpHeight-8 {
			visibleNearBottom = inside
			break
		}
	}
	if visibleNearBottom == 0 {
		t.Fatal("failed to find visible near-bottom paragraph")
	}

	beforeOffset := app.Find("id:rich-editor-scroll").Offset.Y
	beforeCmds := len(app.Find("id:rich-editor-scroll").Scrolls)
	app.Post(func() { ref.RevealPosition(visibleNearBottom, core.ScrollAlignNearest, false) })
	app.Settle()
	afterView := app.Find("id:rich-editor-scroll")
	if afterView.Offset.Y != beforeOffset || len(afterView.Scrolls) != beforeCmds {
		t.Fatalf("nearest-edge scrolled an already-visible pos: offset %v->%v, cmds %d->%d",
			beforeOffset, afterView.Offset.Y, beforeCmds, len(afterView.Scrolls))
	}

	// Offscreen below: reveals at the bottom edge (not centered).
	_, farBelow := blockPositions(s.State().Doc, 28)
	app.Post(func() { ref.RevealPosition(farBelow, core.ScrollAlignNearest, false) })
	app.Settle()
	pb := pageBounds(app, &ref, farBelow)
	bottomGap := (vpTop + vpHeight) - float64(pb.Origin.Y+pb.Size.Height)
	if bottomGap < 0 || bottomGap > 8 {
		t.Fatalf("offscreen-below nearest-edge bottomGap=%v, want within [0, 8] (pb=%+v)", bottomGap, pb)
	}

	// Offscreen above: reveals at the top edge (not centered).
	_, farAbove := blockPositions(s.State().Doc, 3)
	app.Post(func() { ref.RevealPosition(farAbove, core.ScrollAlignNearest, false) })
	app.Settle()
	pb = pageBounds(app, &ref, farAbove)
	topGap := float64(pb.Origin.Y) - vpTop
	if topGap < 0 || topGap > 8 {
		t.Fatalf("offscreen-above nearest-edge topGap=%v, want within [0, 8] (pb=%+v)", topGap, pb)
	}
}

func TestRevealPositionAfterHeightChanges(t *testing.T) {
	t.Run("wrapped paragraph grows", func(t *testing.T) {
		s := session(t, longMarkdown(35))
		var ref richeditor.Ref
		app := nsgotest.Start(t, view(s, func(v *richeditor.View) {
			v.Ref = &ref
			v.Style = core.Style{Width: core.Pt(300), Height: core.Pt(300)}
			v.Styles.Content = core.Style{Padding: core.Symmetric(12, 16), Gap: 8}
		}), desktop())
		app.Settle()

		scroll := app.Find("id:rich-editor-scroll")
		vpCenter := float64(scroll.Bounds().Origin.Y) + float64(scroll.Bounds().Size.Height)/2

		_, p5 := blockPositions(s.State().Doc, 5)
		_, targetBefore := blockPositions(s.State().Doc, 15)
		oldCoords := coordsAt(app, s, targetBefore)

		longInsert := strings.Repeat("wrapping line content ", 25)
		var targetAfter int
		app.Post(func() {
			tr := s.State().Tr().InsertText(longInsert, p5, p5)
			s.Dispatch(tr)
			targetAfter = tr.Mapping.Map(targetBefore, 1)
			ref.RevealPosition(targetAfter, core.ScrollAlignCenter, false)
		})
		app.Settle()

		newCoords := coordsAt(app, s, targetAfter)
		gotCenter := pageCenterY(app, &ref, targetAfter)
		if newCoords.Y <= oldCoords.Y+40 {
			t.Fatalf("wrapped paragraph did not push target down enough: oldY=%v newY=%v", oldCoords.Y, newCoords.Y)
		}
		if math.Abs(gotCenter-vpCenter) > 1.5 {
			t.Fatalf("after wrapped paragraph growth, center=%v, want ~%v", gotCenter, vpCenter)
		}

		// Centering a position on a later wrapped line inside that same paragraph centers that line.
		wrappedEnd := p5 + len(longInsert)
		p5StartCoords := coordsAt(app, s, p5)
		wrappedEndCoords := coordsAt(app, s, wrappedEnd)
		if wrappedEndCoords.Y <= p5StartCoords.Y+20 {
			t.Fatalf("inserted text did not wrap onto later lines: startY=%v endY=%v", p5StartCoords.Y, wrappedEndCoords.Y)
		}
		app.Post(func() { ref.RevealPosition(wrappedEnd, core.ScrollAlignCenter, false) })
		app.Settle()
		gotCenter = pageCenterY(app, &ref, wrappedEnd)
		if math.Abs(gotCenter-vpCenter) > 1.5 {
			t.Fatalf("centering wrapped line inside paragraph gave center=%v, want ~%v", gotCenter, vpCenter)
		}
	})

	t.Run("image node view grows", func(t *testing.T) {
		md := longMarkdown(10) + "\n![hero](hero.png)\n\n" + longMarkdown(25)
		s := session(t, md)
		var ref richeditor.Ref
		var imgHeight *core.Signal[core.Points]
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			imgHeight = core.NewSignal(cx, core.Points(20))
			return richeditor.View{
				Editor: s,
				Ref:    &ref,
				TestID: "rich",
				Style:  core.Style{Width: core.Pt(400), Height: core.Pt(300)},
				Styles: richeditor.Styles{Content: core.Style{Padding: core.Symmetric(12, 16), Gap: 8}},
				NodeViews: map[string]richeditor.NodeView{
					"image": func(cx *core.Scope, props richeditor.NodeProps) core.Node {
						return core.View{StyleFunc: func() core.Style {
							return core.Style{Width: core.Pct(100), Height: core.Pt(imgHeight.Get())}
						}}
					},
				},
			}
		}, desktop())
		app.Settle()

		scroll := app.Find("id:rich-editor-scroll")
		vpCenter := float64(scroll.Bounds().Origin.Y) + float64(scroll.Bounds().Size.Height)/2

		// Target a paragraph after the image block.
		_, targetPos := blockPositions(s.State().Doc, 18)
		oldCoords := coordsAt(app, s, targetPos)

		app.Post(func() {
			imgHeight.Set(260)
			ref.RevealPosition(targetPos, core.ScrollAlignCenter, false)
		})
		app.Settle()

		newCoords := coordsAt(app, s, targetPos)
		gotCenter := pageCenterY(app, &ref, targetPos)
		if newCoords.Y < oldCoords.Y+200 {
			t.Fatalf("image height change did not shift target down: oldY=%v newY=%v", oldCoords.Y, newCoords.Y)
		}
		if math.Abs(gotCenter-vpCenter) > 1.5 {
			t.Fatalf("after image height change, center=%v, want ~%v", gotCenter, vpCenter)
		}
	})

	t.Run("onChange typewriter centering overrides ScrollIntoView", func(t *testing.T) {
		s := session(t, longMarkdown(35))
		var ref richeditor.Ref
		app := nsgotest.Start(t, view(s, func(v *richeditor.View) {
			v.Ref = &ref
			v.AutoFocus = true
			v.Styles.Content = core.Style{Padding: core.Symmetric(12, 16), Gap: 8}
			v.OnChange = func(int) {
				ref.RevealPosition(s.State().Selection.Head(), core.ScrollAlignCenter, false)
			}
		}), desktop())
		app.Settle()

		scroll := app.Find("id:rich-editor-scroll")
		vpCenter := float64(scroll.Bounds().Origin.Y) + float64(scroll.Bounds().Size.Height)/2

		// Move caret into a paragraph near the bottom of the viewport, then type.
		_, p8 := blockPositions(s.State().Doc, 8)
		app.Post(func() {
			st := s.State()
			s.Dispatch(st.Tr().SetSelection(richeditor.TextSelectionAt(st.Doc, p8, p8)))
		})
		app.Settle()

		app.Type("role:textbox", "hello")
		app.Settle()

		gotCenter := pageCenterY(app, &ref, s.State().Selection.Head())
		if math.Abs(gotCenter-vpCenter) > 1.5 {
			t.Fatalf("after typing with OnChange RevealPosition(head, core.ScrollAlignCenter, false), center=%v, want ~%v", gotCenter, vpCenter)
		}
	})
}

func TestRevealPositionPreservesSelectionFocusUndoAndComposition(t *testing.T) {
	s := session(t, longMarkdown(35))
	var ref richeditor.Ref
	app := nsgotest.Start(t, view(s, func(v *richeditor.View) {
		v.Ref = &ref
		v.Styles.Content = core.Style{Padding: core.Symmetric(12, 16), Gap: 8}
	}), desktop())
	app.Settle()

	// 1. Unfocused editor stays unfocused when revealing.
	if app.Find("role:textbox").Focused {
		t.Fatal("editor started focused unexpectedly")
	}
	_, farPos := blockPositions(s.State().Doc, 22)
	app.Post(func() { ref.RevealPosition(farPos, core.ScrollAlignCenter, false) })
	app.Settle()
	if app.Find("role:textbox").Focused {
		t.Fatal("RevealPosition focused an unfocused editor")
	}
	if app.Find("id:rich-editor-scroll").Offset.Y <= 0 {
		t.Fatal("RevealPosition did not scroll unfocused editor")
	}

	// 2. Focused editor keeps focus, selection range, and undo history intact.
	app.Press("id:rich-editor-content")
	app.Post(func() {
		st := s.State()
		s.Dispatch(st.Tr().InsertText("EDIT ", 1, 1))
	})
	app.Settle()

	var selFrom, selTo, revBefore int
	app.Post(func() {
		st := s.State()
		s.Dispatch(st.Tr().SetSelection(richeditor.TextSelectionAt(st.Doc, 1, 5)))
		selFrom, selTo = s.State().Selection.From(), s.State().Selection.To()
		revBefore = s.State().Revision
	})
	app.Settle()

	_, otherPos := blockPositions(s.State().Doc, 18)
	app.Post(func() { ref.RevealPosition(otherPos, core.ScrollAlignCenter, false) })
	app.Settle()

	if !app.Find("role:textbox").Focused {
		t.Fatal("RevealPosition blurred a focused editor")
	}
	app.Post(func() {
		st := s.State()
		if st.Selection.From() != selFrom || st.Selection.To() != selTo {
			t.Errorf("selection changed from [%d,%d] to [%d,%d]", selFrom, selTo, st.Selection.From(), st.Selection.To())
		}
		if st.Revision != revBefore {
			t.Errorf("state revision changed from %d to %d", revBefore, st.Revision)
		}
		if !s.Run(richeditor.Undo) {
			t.Error("undo stack was disturbed; Undo failed")
		}
		if strings.HasPrefix(s.Text(), "EDIT ") {
			t.Errorf("Undo did not revert the earlier edit: %q", s.Text()[:20])
		}
	})
	app.Settle()

	// 3. Active IME composition stays intact across RevealPosition.
	app.Post(func() {
		st := s.State()
		s.Dispatch(st.Tr().SetSelection(richeditor.TextSelectionAt(st.Doc, 1, 1)))
	})
	app.Settle()

	const field = "role:textbox"
	app.Compose(field, "ni")
	textDuringCompose := s.Text()

	_, composeJump := blockPositions(s.State().Doc, 25)
	app.Post(func() { ref.RevealPosition(composeJump, core.ScrollAlignCenter, false) })
	app.Settle()

	if got := s.Text(); got != textDuringCompose {
		t.Fatalf("RevealPosition committed or altered doc during composition: got %q", got[:min(30, len(got))])
	}
	if got := s.State().Selection.Head(); got != 1 {
		t.Fatalf("RevealPosition moved caret during composition: head=%d, want 1", got)
	}

	app.Commit(field, "你")
	app.Settle()
	if !strings.HasPrefix(s.Text(), "你") {
		t.Fatalf("committing IME composition after RevealPosition produced %q", s.Text()[:min(30, len(s.Text()))])
	}
}

func TestRevealPositionKeepsTheScrollMargin(t *testing.T) {
	const header = 80
	s := session(t, longMarkdown(40))
	var ref richeditor.Ref
	app := nsgotest.Start(t, view(s, func(v *richeditor.View) {
		v.Ref = &ref
		v.ScrollMargin = core.Edges{Top: header}
		v.Styles.Content = core.Style{Padding: core.Symmetric(12, 16), Gap: 8}
	}), desktop())
	app.Settle()
	app.ScrollTo("id:rich-editor-scroll", core.Point{Y: 500})
	app.Settle()
	vpTop := float64(app.Find("id:rich-editor-scroll").Bounds().Origin.Y)

	// A paragraph in view but under the header scrolls clear of it.
	var under int
	for i := range s.State().Doc.ChildCount() {
		_, inside := blockPositions(s.State().Doc, i)
		if top := float64(pageBounds(app, &ref, inside).Origin.Y); top >= vpTop+4 && top < vpTop+header/2 {
			under = inside
			break
		}
	}
	if under == 0 {
		t.Fatal("failed to find a paragraph under the header")
	}
	app.Post(func() { ref.RevealPosition(under, core.ScrollAlignNearest, false) })
	app.Settle()
	if top := float64(pageBounds(app, &ref, under).Origin.Y); math.Abs(top-(vpTop+header+4)) > 1.5 {
		t.Fatalf("revealed paragraph's top = %v, want %v, %d points below the viewport's top", top, vpTop+header+4, header+4)
	}
}

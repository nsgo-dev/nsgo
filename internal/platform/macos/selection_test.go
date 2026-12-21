//go:build darwin && !ios

package macos

import (
	"bytes"
	"image"
	"image/png"
	"math"
	"strings"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

type selectionHarness struct {
	window   objc.ID
	surface  *surface
	area     *view
	textView *view
	layout   *apple.Layout
	cleanup  func()
}

func newSelectionHarness(t *testing.T, text string) *selectionHarness {
	t.Helper()
	loadAppKit()
	_ = ffi.GetID(objc.ID(apple.Class("NSApplication")), sel("sharedApplication"))
	window := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(classWindow), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(0, 0, 400, 200), uint(0), uint(2), false)
	ffi.SendBool(window, sel("setReleasedWhenClosed:"), false)
	s := newSurface(Options{Width: 400, Height: 200}, false)
	s.window = window
	ffi.SendID(window, sel("setContentView:"), s.native)

	style := driver.TextStyle{Font: driver.Font{Size: 18}, Color: driver.RGB(0)}
	prepared := apple.TextEngine{}.Prepare(&driver.AttributedText{Text: text, Style: style})
	size := prepared.Measure(driver.Auto)
	layout := prepared.Layout(size).(*apple.Layout)
	prepared.Release()

	areaNative := ffi.GetID(objc.ID(classView), selNew)
	ffi.SendRect(areaNative, selSetFrame, apple.Rect(0, 0, 400, 200))
	ffi.SendID(s.native, selAddSubview, areaNative)
	area := &view{
		surface: s,
		id:      1,
		kind:    driver.KindView,
		native:  areaNative,
		content: areaNative,
		style:   &driver.DefaultViewStyle,
		area:    true,
	}
	views[areaNative] = area

	textNative := ffi.GetID(objc.ID(classView), selNew)
	ffi.SendRect(textNative, selSetFrame, apple.Rect(20, 20, float64(size.Width), float64(size.Height)))
	ffi.SendID(areaNative, selAddSubview, textNative)
	tv := &view{
		surface:    s,
		id:         2,
		kind:       driver.KindText,
		native:     textNative,
		content:    textNative,
		up:         area,
		style:      &driver.DefaultViewStyle,
		layout:     layout,
		box:        driver.Bounds{Size: size},
		plain:      text,
		selectable: driver.SelectableOn,
	}
	views[textNative] = tv
	s.views = []*view{nil, area, tv}

	return &selectionHarness{
		window:   window,
		surface:  s,
		area:     area,
		textView: tv,
		layout:   layout,
		cleanup: func() {
			s.clearSelection()
			s.close()
			delete(views, s.native)
			ffi.Send(s.native, selRelease)
			ffi.Send(window, sel("close"))
			ffi.Send(window, selRelease)
		},
	}
}

func (h *selectionHarness) selectAll() {
	sl := &selection{area: h.area}
	h.surface.selecting = sl
	sl.list()
	sl.model.SelectAll(sl)
	ffi.SendID(h.window, selMakeFirstResponer, h.surface.native)
}

func (h *selectionHarness) rightClickInSurface(p apple.CGPoint) objc.ID {
	loc := ffi.GetPointOfPointID(h.surface.native, sel("convertPoint:toView:"), p, objc.ID(0))
	return ffi.GetIDOfIntPointUintFloatIntIDIntIntFloat32(objc.ID(apple.Class("NSEvent")), sel("mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:"), evRightDown, loc, uint(0), 0.0, ffi.GetInt(h.window, sel("windowNumber")), objc.ID(0), 0, 1, float32(1))
}

func TestSelectionGeometryUsesAreaCoordinates(t *testing.T) {
	onMain(func() {
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))
		h := newSelectionHarness(t, "hello world")
		defer h.cleanup()
		h.selectAll()
		s := h.surface.selecting
		s.tell(s.model.Extent(s))
		before := s.toldGeometry
		ffi.SendSize(h.textView.native, sel("scaleUnitSquareToSize:"), apple.CGSize{Width: 2, Height: 2})
		s.list()
		s.tell(s.model.Extent(s))
		after := s.toldGeometry
		if before.Range.Size.Width <= 0 || after.Range.Size.Width != 2*before.Range.Size.Width ||
			before.Focus.Size.Height <= 0 || after.Focus.Size.Height != 2*before.Focus.Size.Height || after.Focus.Size.Width != 0 {
			t.Fatalf("selection geometry after scaling: %+v, before: %+v", after, before)
		}
	})
}

func TestSelectionMenuOffersTextServices(t *testing.T) {
	onMain(func() {
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))

		h := newSelectionHarness(t, "hello world")
		defer h.cleanup()
		h.selectAll()

		// Right-click over the selected text.
		ev := h.rightClickInSurface(apple.CGPoint{X: 30, Y: 28})
		menu := ffi.GetIDOfID(h.textView.native, sel("menuForEvent:"), ev)
		if menu == 0 {
			t.Fatal("menuForEvent: over an active selection returned nil")
		}
		if !ffi.GetBool(menu, sel("allowsContextMenuPlugIns")) {
			t.Error("selection menu disabled context menu plug-ins (macOS Services)")
		}

		var hasLookUp, hasTranslate, hasCopy, hasShare bool
		var prevSep bool
		count := ffi.GetInt(menu, sel("numberOfItems"))
		if count == 0 {
			t.Fatal("selection menu is empty")
		}
		for i := range count {
			item := ffi.GetIDOfInt(menu, sel("itemAtIndex:"), i)
			if ffi.GetBool(item, sel("isSeparatorItem")) {
				if i == 0 || i == count-1 || prevSep {
					t.Errorf("unexpected separator at index %d (count %d)", i, count)
				}
				prevSep = true
				continue
			}
			prevSep = false
			title := apple.GoString(ffi.GetID(item, sel("title")))
			action := ffi.GetSel(item, sel("action"))
			switch action {
			case sel("_rvMenuItemAction"):
				cls := apple.GoString(ffi.GetID(item, sel("className")))
				if strings.Contains(cls, "Translate") || strings.Contains(title, "Translate") {
					hasTranslate = true
				} else {
					hasLookUp = true
				}
			case sel("copy:"):
				hasCopy = true
				if got := ffi.GetID(item, sel("target")); got != h.surface.native {
					t.Errorf("Copy target = %v, want surface %v", got, h.surface.native)
				}
			case sel("_performStandardShareMenuItem:"):
				hasShare = true
			case sel("cut:"), sel("paste:"), sel("pasteAsPlainText:"), sel("showWritingTools:"):
				t.Errorf("editing item %q (%v) leaked into read-only selection menu", title, action)
			}
		}
		if !hasLookUp {
			t.Error("selection menu lacks Look Up item")
		}
		if !hasTranslate {
			t.Error("selection menu lacks Translate item")
		}
		if !hasCopy {
			t.Error("selection menu lacks Copy item")
		}
		if !hasShare {
			t.Error("selection menu lacks Share item")
		}

		// The hidden helper must not intercept hit tests, focus or VoiceOver.
		if h.surface.selHelper == 0 {
			t.Fatal("selection helper was not created")
		}
		if hit := ffi.GetIDOfPoint(h.surface.selHelper, sel("hitTest:"), apple.CGPoint{X: 1, Y: 1}); hit != 0 {
			t.Errorf("selection helper took hitTest: %v", hit)
		}
		if ffi.GetBool(h.surface.selHelper, sel("acceptsFirstResponder")) {
			t.Error("selection helper accepts first responder")
		}
		if ffi.GetBool(h.surface.selHelper, sel("isAccessibilityElement")) {
			t.Error("selection helper exposes an accessibility element")
		}

		// Right-click outside the selection highlight returns no selection menu.
		offEv := h.rightClickInSurface(apple.CGPoint{X: 350, Y: 180})
		if off := ffi.GetIDOfID(h.textView.native, sel("menuForEvent:"), offEv); off != 0 {
			t.Errorf("menuForEvent: outside selection returned %v, want nil", off)
		}
		if !h.surface.selectionMenuAt(ev) || h.surface.selectionMenuAt(offEv) {
			t.Error("selectionMenuAt did not distinguish points on and off the selection")
		}

		// An app's own OnContextMenu takes precedence over the selection menu.
		h.textView.events |= 1 << driver.EventContextMenu
		if appOwned := ffi.GetIDOfID(h.textView.native, sel("menuForEvent:"), ev); appOwned != 0 {
			t.Errorf("menuForEvent: with EventContextMenu returned %v, want nil", appOwned)
		}
		if h.surface.selectionMenuAt(ev) {
			t.Error("selectionMenuAt returned true when EventContextMenu is present")
		}
		h.textView.events &^= 1 << driver.EventContextMenu

		// Clearing the selection removes the selection menu.
		h.surface.clearSelection()
		if cleared := ffi.GetIDOfID(h.textView.native, sel("menuForEvent:"), ev); cleared != 0 {
			t.Errorf("menuForEvent: with empty selection returned %v, want nil", cleared)
		}
	})
}

func TestSelectionMenuWhitespaceFallback(t *testing.T) {
	onMain(func() {
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))

		h := newSelectionHarness(t, "   ")
		defer h.cleanup()
		h.selectAll()

		ev := h.rightClickInSurface(apple.CGPoint{X: 25, Y: 28})
		menu := ffi.GetIDOfID(h.textView.native, sel("menuForEvent:"), ev)
		if menu == 0 {
			t.Fatal("menuForEvent: over whitespace selection returned nil")
		}
		hasCopy := false
		count := ffi.GetInt(menu, sel("numberOfItems"))
		for i := range count {
			item := ffi.GetIDOfInt(menu, sel("itemAtIndex:"), i)
			if ffi.GetBool(item, sel("isSeparatorItem")) {
				if i == 0 || i == count-1 {
					t.Errorf("edge separator at index %d of %d", i, count)
				}
				continue
			}
			if ffi.GetSel(item, sel("action")) == sel("copy:") {
				hasCopy = true
			}
		}
		if !hasCopy {
			t.Error("whitespace selection menu lacks Copy")
		}
	})
}

func TestSelectionServicesRequestorAndPasteboard(t *testing.T) {
	onMain(func() {
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))

		h := newSelectionHarness(t, "Bonjour le monde")
		defer h.cleanup()

		// Without a selection, no requestor is offered and Copy is disabled.
		if req := ffi.GetIDOfIDID(h.surface.native, sel("validRequestorForSendType:returnType:"), apple.NSString(pasteboardText), objc.ID(0)); req != 0 {
			t.Fatalf("validRequestor without selection = %v, want nil", req)
		}
		copyItem := ffi.GetIDOfIDSelID(ffi.GetID(objc.ID(apple.Class("NSMenuItem")), selAlloc), sel("initWithTitle:action:keyEquivalent:"), apple.NSString("Copy"), sel("copy:"), apple.NSString(""))
		defer ffi.Send(copyItem, selRelease)
		if ffi.GetBoolOfID(h.surface.native, sel("validateMenuItem:"), copyItem) {
			t.Error("Copy validated true with no selection")
		}

		h.selectAll()
		if !ffi.GetBoolOfID(h.surface.native, sel("validateMenuItem:"), copyItem) {
			t.Error("Copy validated false with active selection")
		}

		// Both modern and legacy string pasteboard types resolve to the surface,
		// including when queried from a descendant view up the responder chain.
		for _, sendType := range []string{pasteboardText, pasteboardLegacyText} {
			if req := ffi.GetIDOfIDID(h.textView.native, sel("validRequestorForSendType:returnType:"), apple.NSString(sendType), objc.ID(0)); req != h.surface.native {
				t.Errorf("validRequestor(%q, nil) from child = %v, want surface %v", sendType, req, h.surface.native)
			}
			// A return type implies editing/replacing text, which a read-only selection refuses.
			if req := ffi.GetIDOfIDID(h.surface.native, sel("validRequestorForSendType:returnType:"), apple.NSString(sendType), apple.NSString(sendType)); req != 0 {
				t.Errorf("validRequestor(%q, %q) = %v, want nil", sendType, sendType, req)
			}
		}
		if req := ffi.GetIDOfIDID(h.surface.native, sel("validRequestorForSendType:returnType:"), apple.NSString("public.png"), objc.ID(0)); req != 0 {
			t.Errorf("validRequestor(public.png, nil) = %v, want nil", req)
		}

		// writeSelectionToPasteboard:types: writes the selection for both string types.
		for _, requested := range []string{pasteboardText, pasteboardLegacyText} {
			pb := ffi.GetID(objc.ID(apple.Class("NSPasteboard")), sel("pasteboardWithUniqueName"))
			types := ffi.GetIDOfID(objc.ID(apple.Class("NSArray")), sel("arrayWithObject:"), apple.NSString(requested))
			if !ffi.GetBoolOfIDID(h.surface.native, sel("writeSelectionToPasteboard:types:"), pb, types) {
				t.Errorf("writeSelectionToPasteboard for %q returned false", requested)
			}
			if got := apple.GoString(ffi.GetIDOfID(pb, sel("stringForType:"), apple.NSString(pasteboardText))); got != "Bonjour le monde" {
				t.Errorf("pasteboard (%q) UTF-8 string = %q, want %q", requested, got, "Bonjour le monde")
			}
			if got := apple.GoString(ffi.GetIDOfID(pb, sel("stringForType:"), apple.NSString(pasteboardLegacyText))); got != "Bonjour le monde" {
				t.Errorf("pasteboard (%q) legacy string = %q, want %q", requested, got, "Bonjour le monde")
			}
			ffi.Send(pb, sel("releaseGlobally"))
		}

		// Non-text types are rejected.
		pb := ffi.GetID(objc.ID(apple.Class("NSPasteboard")), sel("pasteboardWithUniqueName"))
		pngTypes := ffi.GetIDOfID(objc.ID(apple.Class("NSArray")), sel("arrayWithObject:"), apple.NSString("public.png"))
		if ffi.GetBoolOfIDID(h.surface.native, sel("writeSelectionToPasteboard:types:"), pb, pngTypes) {
			t.Error("writeSelectionToPasteboard accepted public.png")
		}
		ffi.Send(pb, sel("releaseGlobally"))
	})
}

func TestRefreshSelectionSkipsUnchangedRedraw(t *testing.T) {
	onMain(func() {
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))

		h := newSelectionHarness(t, "hello world")
		defer h.cleanup()
		h.surface.root = 1
		h.area.frame = driver.Bounds{Size: driver.Size{Width: 400, Height: 200}}
		h.textView.frame = driver.Bounds{Origin: driver.Point{X: 20, Y: 20}, Size: h.textView.box.Size}
		h.textView.display()
		layer := h.textView.contentLayer
		ffi.Send(layer, sel("displayIfNeeded"))

		h.selectAll()
		h.surface.selecting.show()
		ffi.Send(layer, sel("displayIfNeeded"))
		if ffi.GetBool(layer, sel("needsDisplay")) {
			t.Fatal("content layer remained dirty after displayIfNeeded")
		}

		// Repeated refreshSelection calls with unchanged texts and range must
		// not clear or mark the selected text dirty again.
		h.surface.refreshSelection()
		if h.textView.selStart != 0 || h.textView.selEnd != len("hello world") {
			t.Fatalf("selection range after refresh = (%d, %d), want (0, %d)", h.textView.selStart, h.textView.selEnd, len("hello world"))
		}
		if ffi.GetBool(layer, sel("needsDisplay")) {
			t.Fatal("refreshSelection dirtied unchanged selected text")
		}
	})
}

func TestSelectionUpdatesShapeLayerWithoutRedrawingContent(t *testing.T) {
	onMain(func() {
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))

		h := newSelectionHarness(t, "hello world selection layer")
		defer h.cleanup()
		h.surface.root = 1
		h.area.frame = driver.Bounds{Size: driver.Size{Width: 400, Height: 200}}
		h.textView.frame = driver.Bounds{Origin: driver.Point{X: 20, Y: 20}, Size: h.textView.box.Size}
		h.textView.display()
		content := h.textView.contentLayer
		ffi.Send(content, sel("displayIfNeeded"))
		if ffi.GetBool(content, sel("needsDisplay")) {
			t.Fatal("content layer remained dirty after initial display")
		}

		// Selecting and dragging through multiple ranges must update only the
		// dedicated CAShapeLayer behind contentLayer with zero contentLayer redraws.
		h.textView.setSelected(0, 5)
		selLayer := h.textView.selectionLayer
		if selLayer == 0 {
			t.Fatal("selectionLayer was not created")
		}
		if zSel, zContent := ffi.GetFloat(selLayer, sel("zPosition")), ffi.GetFloat(content, sel("zPosition")); zSel >= zContent {
			t.Fatalf("selectionLayer zPosition = %v, want < contentLayer zPosition %v", zSel, zContent)
		}
		if ffi.GetID(selLayer, sel("path")) == 0 {
			t.Fatal("selectionLayer path is nil")
		}
		if ffi.GetBool(content, sel("needsDisplay")) {
			t.Fatal("selecting text dirtied contentLayer")
		}

		frame1 := ffi.GetRect(selLayer, sel("frame"))
		h.textView.setSelected(0, 15)
		if h.textView.selectionLayer != selLayer {
			t.Fatal("selectionLayer was recreated instead of updated in place")
		}
		frame2 := ffi.GetRect(selLayer, sel("frame"))
		if frame2.Size.Width <= frame1.Size.Width {
			t.Fatalf("extended selection width = %v, want > %v", frame2.Size.Width, frame1.Size.Width)
		}
		if ffi.GetBool(content, sel("needsDisplay")) {
			t.Fatal("extending selection dirtied contentLayer")
		}

		h.textView.selColor = driver.RGBA(0x0066ff, 0.3)
		h.textView.updateSelectionLayer()
		if ffi.GetBool(content, sel("needsDisplay")) {
			t.Fatal("changing SelectionColor dirtied contentLayer")
		}

		h.textView.setSelected(0, 0)
		if h.textView.selectionLayer != 0 {
			t.Fatal("clearing selection did not remove selectionLayer")
		}
		if ffi.GetBool(content, sel("needsDisplay")) {
			t.Fatal("clearing selection dirtied contentLayer")
		}
	})
}

func TestSelectionShowsAboveOpaqueSpanBackground(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))
		_ = ffi.GetID(objc.ID(apple.Class("NSApplication")), sel("sharedApplication"))
		window := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(classWindow), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(0, 0, 400, 200), uint(0), uint(2), false)
		ffi.SendBool(window, sel("setReleasedWhenClosed:"), false)
		s := newSurface(Options{Width: 400, Height: 200}, false)
		s.env.PixelRatio = 2
		s.window = window
		ffi.SendID(window, sel("setContentView:"), s.native)
		defer func() {
			s.clearSelection()
			s.close()
			delete(views, s.native)
			ffi.Send(s.native, selRelease)
			ffi.Send(window, sel("close"))
			ffi.Send(window, selRelease)
		}()

		const text = "   MMMM   "
		baseStyle := driver.TextStyle{
			Font:  driver.Font{Family: driver.FontMonospace, Size: 18},
			Color: driver.RGB(0x000000),
		}
		pillColor := driver.RGB(0xF2F2F5)
		prepared := apple.TextEngine{}.Prepare(&driver.AttributedText{
			Text:  text,
			Style: baseStyle,
			Spans: []driver.TextSpan{{
				Start:      0,
				End:        len(text),
				Style:      baseStyle,
				Background: driver.TextBackground{Color: pillColor, Radius: 4},
			}},
		})
		size := prepared.Measure(driver.Auto)
		layout := prepared.Layout(size).(*apple.Layout)
		prepared.Release()

		v := s.create(driver.KindText, 1)
		s.views, s.root = []*view{nil, v}, 1
		defer s.delete(v, false)
		ffi.SendID(s.native, selAddSubview, v.native)
		v.frame = driver.Bounds{Size: size}
		v.box = driver.Bounds{Size: size}
		v.layout = layout
		v.plain = text
		v.selectable = driver.SelectableOn
		v.selColor = driver.RGB(0x3366FF)
		ffi.SendRect(v.native, selSetFrame, apple.Rect(0, 0, float64(size.Width), float64(size.Height)))
		ffi.Send(s.native, sel("layoutSubtreeIfNeeded"))
		v.updateTextBackgrounds()
		v.display()
		content := v.contentLayer
		ffi.Send(content, sel("displayIfNeeded"))

		if len(v.bgLayers) != 1 {
			t.Fatalf("bgLayers count = %d, want 1", len(v.bgLayers))
		}
		bgFrame := ffi.GetRect(v.bgLayers[0], sel("frame"))
		const scale = 2.0
		snapshot := func() image.Image {
			t.Helper()
			cgImg := apple.LayerImage(ffi.GetID(v.native, selLayer), float64(size.Width), float64(size.Height), scale)
			if cgImg == 0 {
				t.Fatal("LayerImage returned nil")
			}
			defer apple.Release(cgImg)
			data, err := apple.PNGImage(cgImg)
			if err != nil {
				t.Fatalf("PNGImage: %v", err)
			}
			img, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("png.Decode: %v", err)
			}
			return img
		}
		countInterior := func(img image.Image) (pillPx, selPx, blueShiftPx, glyphPx int) {
			b := img.Bounds()
			x0 := max(b.Min.X, int(math.Ceil((bgFrame.Origin.X+2)*scale)))
			x1 := min(b.Max.X, int(math.Floor((bgFrame.Origin.X+bgFrame.Size.Width-2)*scale)))
			y0 := max(b.Min.Y, int(math.Ceil((bgFrame.Origin.Y+3)*scale)))
			y1 := min(b.Max.Y, int(math.Floor((bgFrame.Origin.Y+bgFrame.Size.Height-3)*scale)))
			if x1 <= x0 || y1 <= y0 {
				t.Fatalf("degenerate pill interior [%d,%d)x[%d,%d) from bgFrame %+v", x0, x1, y0, y1, bgFrame)
			}
			absDiff := func(a, b int) int {
				if a < b {
					return b - a
				}
				return a - b
			}
			for y := y0; y < y1; y++ {
				for x := x0; x < x1; x++ {
					r16, g16, b16, a16 := img.At(x, y).RGBA()
					r, g, bl, a := int(r16>>8), int(g16>>8), int(b16>>8), int(a16>>8)
					if a < 200 {
						continue
					}
					if absDiff(r, 0xF2) <= 8 && absDiff(g, 0xF2) <= 8 && absDiff(bl, 0xF5) <= 8 {
						pillPx++
					}
					if absDiff(r, int(tintedSelection>>24)) <= 16 && absDiff(g, int(tintedSelection>>16&0xff)) <= 16 && absDiff(bl, int(tintedSelection>>8&0xff)) <= 16 {
						selPx++
					}
					if bl-r > 40 {
						blueShiftPx++
					}
					if r < 60 && g < 60 && bl < 60 {
						glyphPx++
					}
				}
			}
			return
		}

		// 1. Unselected: opaque #F2F2F5 pill and dark glyphs render; no selection.
		pillPx, selPx, _, glyphPx := countInterior(snapshot())
		if pillPx == 0 || selPx != 0 || glyphPx == 0 {
			t.Fatalf("unselected interior pixels: pill=%d sel=%d glyph=%d, want pill>0 sel=0 glyph>0", pillPx, selPx, glyphPx)
		}

		assertLayerOrder := func(hostLayer objc.ID) {
			t.Helper()
			bgZ := ffi.GetFloat(v.bgLayers[0], sel("zPosition"))
			selZ := ffi.GetFloat(v.selectionLayer, sel("zPosition"))
			contentZVal := ffi.GetFloat(content, sel("zPosition"))
			if !(bgZ < selZ && selZ < contentZVal) {
				t.Fatalf("layer z order = bg(%g) sel(%g) content(%g), want bg < sel < content", bgZ, selZ, contentZVal)
			}
			subs := ffi.GetID(hostLayer, sel("sublayers"))
			n := ffi.GetUint(subs, sel("count"))
			bgIdx, selIdx, contentIdx := -1, -1, -1
			for i := range n {
				sub := ffi.GetIDOfUint(subs, sel("objectAtIndex:"), i)
				switch sub {
				case v.bgLayers[0]:
					bgIdx = int(i)
				case v.selectionLayer:
					selIdx = int(i)
				case content:
					contentIdx = int(i)
				}
			}
			if !(0 <= bgIdx && bgIdx < selIdx && selIdx < contentIdx) {
				t.Fatalf("sublayers array order = bg(%d) sel(%d) content(%d) of %d, want 0 <= bg < sel < content",
					bgIdx, selIdx, contentIdx, n)
			}
		}

		// 2. Opaque selection: selection renders ABOVE opaque pill and BELOW glyphs,
		// with zero contentLayer redraws.
		v.setSelected(0, len(text))
		if ffi.GetBool(content, sel("needsDisplay")) {
			t.Fatal("selecting over opaque span background dirtied contentLayer")
		}
		assertLayerOrder(ffi.GetID(v.native, selLayer))
		pillPx, selPx, _, glyphPx = countInterior(snapshot())
		if selPx == 0 || pillPx != 0 || glyphPx == 0 {
			t.Fatalf("opaque-selected interior pixels: pill=%d sel=%d glyph=%d, want pill=0 sel>0 glyph>0", pillPx, selPx, glyphPx)
		}

		// 3. Translucent selection: blends visibly above opaque pill while glyphs stay dark.
		v.selColor = driver.RGBA(0x3366FF, 0.5)
		v.updateSelectionLayer()
		if ffi.GetBool(content, sel("needsDisplay")) {
			t.Fatal("updating SelectionColor over opaque span background dirtied contentLayer")
		}
		pillPx, _, blueShiftPx, glyphPx := countInterior(snapshot())
		if blueShiftPx == 0 || pillPx != 0 || glyphPx == 0 {
			t.Fatalf("translucent-selected interior pixels: pill=%d blueShift=%d glyph=%d, want pill=0 blueShift>0 glyph>0", pillPx, blueShiftPx, glyphPx)
		}

		// 4. Clearing selection restores the opaque pill with zero contentLayer redraws.
		v.setSelected(0, 0)
		if v.selectionLayer != 0 {
			t.Fatal("clearing selection left selectionLayer attached")
		}
		if ffi.GetBool(content, sel("needsDisplay")) {
			t.Fatal("clearing selection over opaque span background dirtied contentLayer")
		}
		pillPx, selPx, _, glyphPx = countInterior(snapshot())
		if pillPx == 0 || selPx != 0 || glyphPx == 0 {
			t.Fatalf("cleared interior pixels: pill=%d sel=%d glyph=%d, want pill>0 sel=0 glyph>0", pillPx, selPx, glyphPx)
		}

		// 5. Span backgrounds created AFTER both contentLayer and selectionLayer still
		// insert below selectionLayer in sublayers array order.
		apple.DropTextBackgroundLayers(&v.bgLayers)
		v.selColor = driver.RGB(0x3366FF)
		v.setSelected(0, len(text))
		v.updateTextBackgrounds()
		if len(v.bgLayers) != 1 {
			t.Fatalf("late bgLayers count = %d, want 1", len(v.bgLayers))
		}
		assertLayerOrder(ffi.GetID(v.native, selLayer))
		pillPx, selPx, _, glyphPx = countInterior(snapshot())
		if selPx == 0 || pillPx != 0 || glyphPx == 0 {
			t.Fatalf("late-bg selected interior pixels: pill=%d sel=%d glyph=%d, want pill=0 sel>0 glyph>0", pillPx, selPx, glyphPx)
		}

		// 6. Migrating into a clip holder preserves bg -> selection -> content order.
		holder := s.container(v)
		if holder == 0 || holder == v.native {
			t.Fatalf("container returned %#x (native=%#x), want dedicated holder", holder, v.native)
		}
		ffi.Send(s.native, sel("layoutSubtreeIfNeeded"))
		ffi.Send(window, sel("displayIfNeeded"))
		assertLayerOrder(ffi.GetID(holder, selLayer))
		pillPx, selPx, _, glyphPx = countInterior(snapshot())
		if selPx == 0 || pillPx != 0 || glyphPx == 0 {
			t.Fatalf("clip-holder selected interior pixels: pill=%d sel=%d glyph=%d, want pill=0 sel>0 glyph>0", pillPx, selPx, glyphPx)
		}
	})
}

func TestExitTransitionKeepsSpanBackgroundAndSelectionLayers(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))
		_ = ffi.GetID(objc.ID(apple.Class("NSApplication")), sel("sharedApplication"))
		window := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(classWindow), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(0, 0, 400, 200), uint(0), uint(2), false)
		ffi.SendBool(window, sel("setReleasedWhenClosed:"), false)
		s := newSurface(Options{Width: 400, Height: 200}, false)
		s.env.PixelRatio = 2
		s.window = window
		ffi.SendID(window, sel("setContentView:"), s.native)
		defer func() {
			s.clearSelection()
			s.close()
			delete(views, s.native)
			ffi.Send(s.native, selRelease)
			ffi.Send(window, sel("close"))
			ffi.Send(window, selRelease)
		}()

		s.views = make([]*view, 3)
		s.root = 1

		const text = "   MMMM   "
		baseStyle := driver.TextStyle{
			Font:  driver.Font{Family: driver.FontMonospace, Size: 18},
			Color: driver.RGB(0x000000),
		}
		pillColor := driver.RGB(0xF2F2F5)
		makeTextView := func(id driver.NodeID, selected bool) (*view, apple.CGRect, driver.Size) {
			prepared := apple.TextEngine{}.Prepare(&driver.AttributedText{
				Text:  text,
				Style: baseStyle,
				Spans: []driver.TextSpan{{
					Start:      0,
					End:        len(text),
					Style:      baseStyle,
					Background: driver.TextBackground{Color: pillColor, Radius: 4},
				}},
			})
			size := prepared.Measure(driver.Auto)
			layout := prepared.Layout(size).(*apple.Layout)
			prepared.Release()

			v := s.create(driver.KindText, id)
			s.views[id] = v
			ffi.SendID(s.native, selAddSubview, v.native)
			v.frame = driver.Bounds{Size: size}
			v.box = driver.Bounds{Size: size}
			v.layout = layout
			v.plain = text
			v.selectable = driver.SelectableOn
			v.selColor = driver.RGB(0x3366FF)
			ffi.SendRect(v.native, selSetFrame, apple.Rect(0, 0, float64(size.Width), float64(size.Height)))
			ffi.Send(s.native, sel("layoutSubtreeIfNeeded"))
			v.updateTextBackgrounds()
			v.display()
			ffi.Send(v.contentLayer, sel("displayIfNeeded"))
			if selected {
				v.setSelected(0, len(text))
				if v.selectionLayer == 0 {
					t.Fatal("selectionLayer was not created")
				}
			}
			if len(v.bgLayers) != 1 {
				t.Fatalf("bgLayers count = %d, want 1", len(v.bgLayers))
			}
			bgFrame := ffi.GetRect(v.bgLayers[0], sel("frame"))
			return v, bgFrame, size
		}

		snapshotAndCount := func(layer objc.ID, bgFrame apple.CGRect, size driver.Size) (pillPx, selPx, glyphPx int) {
			t.Helper()
			const scale = 2.0
			cgImg := apple.LayerImage(layer, float64(size.Width), float64(size.Height), scale)
			if cgImg == 0 {
				t.Fatal("LayerImage returned nil")
			}
			defer apple.Release(cgImg)
			data, err := apple.PNGImage(cgImg)
			if err != nil {
				t.Fatalf("PNGImage: %v", err)
			}
			img, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("png.Decode: %v", err)
			}
			b := img.Bounds()
			x0 := max(b.Min.X, int(math.Ceil((bgFrame.Origin.X+2)*scale)))
			x1 := min(b.Max.X, int(math.Floor((bgFrame.Origin.X+bgFrame.Size.Width-2)*scale)))
			y0 := max(b.Min.Y, int(math.Ceil((bgFrame.Origin.Y+3)*scale)))
			y1 := min(b.Max.Y, int(math.Floor((bgFrame.Origin.Y+bgFrame.Size.Height-3)*scale)))
			absDiff := func(a, b int) int {
				if a < b {
					return b - a
				}
				return a - b
			}
			for y := y0; y < y1; y++ {
				for x := x0; x < x1; x++ {
					r16, g16, b16, a16 := img.At(x, y).RGBA()
					r, g, bl, a := int(r16>>8), int(g16>>8), int(b16>>8), int(a16>>8)
					if a < 200 {
						continue
					}
					if absDiff(r, 0xF2) <= 8 && absDiff(g, 0xF2) <= 8 && absDiff(bl, 0xF5) <= 8 {
						pillPx++
					}
					if absDiff(r, int(tintedSelection>>24)) <= 16 && absDiff(g, int(tintedSelection>>16&0xff)) <= 16 && absDiff(bl, int(tintedSelection>>8&0xff)) <= 16 {
						selPx++
					}
					if r < 60 && g < 60 && bl < 60 {
						glyphPx++
					}
				}
			}
			return
		}

		// Case 1: Deleting a selected text with kept=true (fade-out ghost) clears Go
		// references but leaves bgLayers and selectionLayer attached to the native view.
		v1, bgFrame1, size1 := makeTextView(1, true)
		native1 := ffi.GetID(v1.native, sel("retain"))
		defer func() {
			ffi.Send(native1, selRemoveFromSuperview)
			ffi.Send(native1, selRelease)
		}()
		hostLayer1 := ffi.GetID(native1, selLayer)
		bgLayer1 := v1.bgLayers[0]
		selLayer1 := v1.selectionLayer

		s.delete(v1, true)
		if v1.selectionLayer != 0 || len(v1.bgLayers) != 0 || v1.contentLayer != 0 {
			t.Fatalf("forgetContent left Go references: sel=%#x bg=%d content=%#x", v1.selectionLayer, len(v1.bgLayers), v1.contentLayer)
		}
		if got := ffi.GetID(bgLayer1, sel("superlayer")); got != hostLayer1 {
			t.Fatalf("exiting bgLayer detached: superlayer=%#x, want %#x", got, hostLayer1)
		}
		if got := ffi.GetID(selLayer1, sel("superlayer")); got != hostLayer1 {
			t.Fatalf("exiting selectionLayer detached: superlayer=%#x, want %#x", got, hostLayer1)
		}
		if _, selPx, glyphPx := snapshotAndCount(hostLayer1, bgFrame1, size1); selPx == 0 || glyphPx == 0 {
			t.Fatalf("exiting selected snapshot lost selection or glyphs: sel=%d glyph=%d", selPx, glyphPx)
		}

		// Case 2: Deleting an unselected text with opaque span background (kept=true)
		// keeps the pill background painted on the exiting native view.
		v2, bgFrame2, size2 := makeTextView(2, false)
		native2 := ffi.GetID(v2.native, sel("retain"))
		defer func() {
			ffi.Send(native2, selRemoveFromSuperview)
			ffi.Send(native2, selRelease)
		}()
		hostLayer2 := ffi.GetID(native2, selLayer)
		bgLayer2 := v2.bgLayers[0]

		s.delete(v2, true)
		if got := ffi.GetID(bgLayer2, sel("superlayer")); got != hostLayer2 {
			t.Fatalf("exiting unselected bgLayer detached: superlayer=%#x, want %#x", got, hostLayer2)
		}
		if pillPx, _, glyphPx := snapshotAndCount(hostLayer2, bgFrame2, size2); pillPx == 0 || glyphPx == 0 {
			t.Fatalf("exiting unselected snapshot lost span background or glyphs: pill=%d glyph=%d", pillPx, glyphPx)
		}
	})
}

// tintedSelection is how an opaque #3366FF selection shows over the
// tests' #F2F2F5 pill: as a tint (driver.Color.SelectionHighlight).
var tintedSelection = driver.RGB(0x3366FF).SelectionHighlight(driver.HighlightTint).Over(driver.RGB(0xF2F2F5))

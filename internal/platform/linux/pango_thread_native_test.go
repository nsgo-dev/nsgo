//go:build linux && !android

package linux

import (
	"context"
	"fmt"
	"image"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/image/font/gofont/gobold"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// stressFontSpecs returns >25 distinct font family/weight/style combinations
// (Latin, Monospace, Serif, CJK, Arabic, Hebrew, Emoji) to exceed Cairo's
// MAX_OPEN_FACES=10 LRU FreeType face cache and force continuous FT_Face eviction.
func stressFontSpecs() []driver.Font {
	families := []string{
		"Sans",
		"Serif",
		"Monospace",
		"DejaVu Sans",
		"DejaVu Serif",
		"DejaVu Sans Mono",
		"Liberation Sans",
		"Liberation Serif",
		"Liberation Mono",
		"Liberation Sans Narrow",
		"Noto Sans",
		"Noto Mono",
		"Noto Color Emoji",
		"Nimbus Sans",
		"Nimbus Roman",
		"Nimbus Mono PS",
		"C059",
		"AR PL UMing CN",
		"AR PL UKai CN",
		"Noto Sans CJK SC",
		"Noto Sans Arabic",
		"Noto Naskh Arabic",
		"Noto Rashi Hebrew",
		"Noto Sans Thai",
		"Droid Sans Fallback",
	}
	weights := []driver.FontWeight{300, 400, 500, 700, 800}
	out := make([]driver.Font, 0, len(families)*2)
	for i, fam := range families {
		out = append(out, driver.Font{
			Family: fam,
			Size:   driver.Points(11 + i%10),
			Weight: weights[i%len(weights)],
			Italic: i%3 == 0,
		})
		out = append(out, driver.Font{
			Family: fam,
			Size:   driver.Points(13 + (i*3)%9),
			Weight: weights[(i+2)%len(weights)],
			Italic: i%2 == 1,
		})
	}
	return out
}

func fontStyleOf(italic bool) core.FontStyle {
	if italic {
		return core.FontStyleItalic
	}
	return core.FontStyleNormal
}

func stressSampleText(round, i int) string {
	samples := []string{
		"Chat message #%d-%d: Switching conversations rapidly with mixed ASCII & numbers 1234.56",
		"中文聊天记录 #%d-%d：从一个 ChatView 切换到另一个 ChatView 🚀✨🎉",
		"日本語テキスト #%d-%d：フォントキャッシュの競合を検証するテスト 💡🔥",
		"한국어 메시지 #%d-%d：다국어 텍스트 렌더링 안정성 테스트 🎯",
		"Mixed RTL/LTR #%d-%d: Hello שלום مرحبا world 2026 🌍",
		"Code block #%d-%d: func measure(w Points) Size { return pangoLayoutGetSize(l) } ⚡",
	}
	return fmt.Sprintf(samples[(round+i)%len(samples)], round, i)
}

// TestWindowedPangoStressChatSwitchInputsAndResize reproduces the concurrent
// Cairo/FreeType LRU face-eviction scenario: rapid multi-font (>25 faces,
// CJK/Emoji/weights/italics) chat-view switching on the engine goroutine while
// the GTK main thread renders frames, drives native GtkEntry/GtkTextView inputs,
// and synchronously resizes the surface without SIGSEGV, deadlock, or resize timeout.
func TestWindowedPangoStressChatSwitchInputsAndResize(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	fonts := stressFontSpecs()
	const rowsPerView = 24
	const rounds = 20

	type appCtrl struct {
		cx        *core.Scope
		conv      *core.Signal[int]
		entryText *core.Signal[string]
		notesText *core.Signal[string]
	}
	ctrlCh := make(chan appCtrl, 1)

	app := func(cx *core.Scope) core.Node {
		conv := core.NewSignal(cx, 0)
		entryText := core.NewSignal(cx, "hello")
		notesText := core.NewSignal(cx, "line 1\nline 2")
		ctrlCh <- appCtrl{cx: cx, conv: conv, entryText: entryText, notesText: notesText}
		return core.View{
			Style: core.Style{FlexGrow: 1, Direction: core.Column, Padding: driver.All(8), Gap: 4, Background: driver.RGB(0xffffff)},
			Children: []core.Node{
				core.Input{
					Value:    entryText.Get,
					OnChange: entryText.Set,
					Style:    core.Style{Width: driver.Pt(280), Height: driver.Pt(30), FontFamily: "DejaVu Sans", FontSize: 13},
				},
				core.Input{
					Value:     notesText.Get,
					OnChange:  notesText.Set,
					Multiline: true,
					Style:     core.Style{Width: driver.Pt(280), Height: driver.Pt(56), FontFamily: "Liberation Mono", FontSize: 12},
				},
				core.Dynamic(func(*core.Scope) core.Node {
					r := conv.Get()
					kids := make([]core.Node, rowsPerView)
					for i := range rowsPerView {
						f := fonts[(r*7+i)%len(fonts)]
						kids[i] = core.Text{
							Content: stressSampleText(r, i),
							Style: core.Style{
								FontFamily: f.Family,
								FontSize:   f.Size,
								FontWeight: f.Weight,
								FontStyle:  fontStyleOf(f.Italic),
								Color:      driver.RGB(uint32(0x111111 + (i*17)%0x777777)),
							},
						}
					}
					return core.View{Style: core.Style{FlexGrow: 1, Direction: core.Column, Gap: 2}, Children: kids}
				}),
			},
		}
	}

	w := startTestWindow(t, app, Options{Title: "nsgo-pango-stress", Width: 420, Height: 640})
	var ctrl appCtrl
	select {
	case ctrl = <-ctrlCh:
	case <-time.After(10 * time.Second):
		t.Fatal("stress app did not mount")
	}
	w.engine.Sync()

	// Verify GTK thread identity and direct main-thread PangoFont reuse.
	w.onLoop(t, func() {
		if !onGtkThread() {
			t.Fatal("onLoop did not run on recorded GTK thread")
		}
		foundDirectFont := false
		for _, v := range w.views {
			if v != nil && v.text != nil {
				if tl, ok := v.text.(*textLayout); ok && tl.runsBuilt && len(tl.runs) > 0 && tl.runs[0].font != 0 {
					foundDirectFont = true
					break
				}
			}
		}
		if !foundDirectFont {
			t.Error("windowed text layouts did not reuse main-thread PangoFont directly")
		}
	})

	// Drive rapid conversation switching, native input edits, snapshots, and synchronous resizes.
	for r := 1; r <= rounds; r++ {
		round := r
		ctrl.cx.Post(func() {
			ctrl.conv.Set(round)
			ctrl.entryText.Set(fmt.Sprintf("query-%d 中文 🚀", round))
			ctrl.notesText.Set(fmt.Sprintf("multiline draft %d\nsecond line 日本語 ✨", round))
		})
		// Interleave synchronous resize + real snapshot on GTK main thread.
		w.onLoop(t, func() {
			defer lengthenResizeWait()()
			wPx := int32(360 + (round%5)*30)
			hPx := int32(520 + (round%4)*40)
			// Clear any earlier default-16ms background allocation timeout before measuring our explicit resize.
			if w.resized != nil {
				pangoDispatcher.waitForEngine(engineWaitResize, &w.textGate, w.resized, 0)
				w.resized = nil
			}
			t0 := time.Now()
			gtkWidgetAllocate(w.surface, wPx, hPx, -1, 0)
			elapsed := time.Since(t0)
			if w.resized != nil {
				t.Errorf("round %d: resize timed out after %v while draining Pango requests", round, elapsed)
			}
			snap := gtkSnapshotNew()
			viewSnapshotCallback(w.surface, snap)
			if node := gtkSnapshotFreeToNode(snap); node != 0 {
				surface := cairoImageSurfaceCreate(0, 64, 64)
				cr := cairoCreate(surface)
				gskRenderNodeDraw(node, cr)
				cairoDestroy(cr)
				cairoSurfaceDestroy(surface)
				gskRenderNodeUnref(node)
			}
		})
	}
	w.engine.Sync()
}

// TestEmbeddedNewViewPangoDispatchAndResize verifies that embedded nsgo.NewView
// reliably processes Pango requests via G_PRIORITY_HIGH under the host's GTK
// main loop, including multi-font updates and synchronous resizes.
func TestEmbeddedNewViewPangoDispatchAndResize(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	host := startTestWindow(t, func(*core.Scope) core.Node { return core.View{} }, Options{Width: 320, Height: 320})
	fonts := stressFontSpecs()

	type embCtrl struct {
		cx   *core.Scope
		tick *core.Signal[int]
	}
	ctrlCh := make(chan embCtrl, 1)

	var embedded *View
	host.onLoop(t, func() {
		var err error
		embedded, err = NewView(func(cx *core.Scope) core.Node {
			tick := core.NewSignal(cx, 0)
			ctrlCh <- embCtrl{cx: cx, tick: tick}
			return core.Dynamic(func(*core.Scope) core.Node {
				n := tick.Get()
				kids := make([]core.Node, 12)
				for i := range kids {
					f := fonts[(n*5+i)%len(fonts)]
					kids[i] = core.Text{
						Content: stressSampleText(n, i),
						Style:   core.Style{FontFamily: f.Family, FontSize: f.Size, FontWeight: f.Weight, FontStyle: fontStyleOf(f.Italic)},
					}
				}
				return core.View{Style: core.Style{FlexGrow: 1, Direction: core.Column}, Children: kids}
			})
		}, Options{})
		if err != nil {
			t.Error(err)
			return
		}
		gtkWidgetSetSizeRequest(embedded.Handle(), 260, 220)
		gtkBoxAppend(host.box, embedded.Handle())
	})
	if embedded == nil {
		t.Fatal("embedded view did not open")
	}
	surface := embedded.Handle()
	t.Cleanup(func() {
		host.onLoop(t, func() {
			embedded.Close()
			if surface != 0 {
				gtkWidgetUnparent(surface)
			}
		})
	})

	var ctrl embCtrl
	select {
	case ctrl = <-ctrlCh:
	case <-time.After(10 * time.Second):
		t.Fatal("embedded app did not start")
	}

	// The embedded engine starts inside GTK's first allocation, and the app runs on the engine goroutine before startEngine assigns w.engine on GTK's thread, so receiving ctrl does not order this goroutine after that write. BindEngine stores the engine atomically before the engine goroutine starts, which the ctrl handoff does order us after.
	eng := embedded.w.surfaceEngine()
	if eng == nil {
		t.Fatal("embedded view has no engine after its app started")
	}
	for r := 1; r <= 10; r++ {
		round := r
		ctrl.cx.Post(func() { ctrl.tick.Set(round) })
		eng.Sync()
		host.onLoop(t, func() {
			defer lengthenResizeWait()()
			if embedded.w.resized != nil {
				pangoDispatcher.waitForEngine(engineWaitResize, &embedded.w.textGate, embedded.w.resized, 0)
				embedded.w.resized = nil
			}
			gtkWidgetAllocate(embedded.w.surface, int32(200+round*10), int32(180+round*5), -1, 0)
			if embedded.w.resized != nil {
				t.Errorf("embedded round %d: resize timed out", round)
			}
		})
	}
}

// TestWindowedRegisterFontAndCaretLinesCrossThread exercises dynamic RegisterFont
// from the engine goroutine and concurrent cross-thread caretLines hit-testing
// while the GTK main thread renders text.
func TestWindowedRegisterFontAndCaretLinesCrossThread(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	cxCh := make(chan *core.Scope, 1)
	app := func(cx *core.Scope) core.Node {
		cxCh <- cx
		return core.View{
			Style: core.Style{Width: driver.Pt(360), Height: driver.Pt(200), Direction: core.Column, Gap: 6},
			Children: []core.Node{
				core.Text{
					Content: "Hello world 中文 🚀\nSecond line for caret hit-test",
					Style:   core.Style{FontFamily: "Go Bold", FontSize: 16},
				},
				core.Text{
					Content: "RTL mixed: שלום مرحبا 1234",
					Style:   core.Style{FontFamily: "Sans", FontSize: 15, WritingDirection: core.WritingRTL},
				},
			},
		}
	}

	w := startTestWindow(t, app, Options{Title: "nsgo-regfont-caret", Width: 360, Height: 200})
	cx := <-cxCh
	w.engine.Sync()

	// Dynamically register a font from the engine goroutine via Scope.RegisterFont.
	regDone := make(chan error, 1)
	cx.Post(func() {
		regDone <- cx.RegisterFont(gobold.TTF)
	})
	select {
	case err := <-regDone:
		if err != nil {
			t.Fatalf("Scope.RegisterFont failed: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Scope.RegisterFont timed out")
	}
	w.engine.Sync()

	// Collect mounted text layouts and hit-test them concurrently from multiple
	// non-GTK goroutines AND from the GTK main thread.
	var layouts []*textLayout
	w.onLoop(t, func() {
		for _, v := range w.views {
			if v != nil && v.text != nil {
				if tl, ok := v.text.(*textLayout); ok {
					layouts = append(layouts, tl)
				}
			}
		}
	})
	if len(layouts) < 2 {
		t.Fatalf("got %d mounted text layouts, want >= 2", len(layouts))
	}

	// Build fresh layouts on non-GTK goroutines so their LazyCarets are unpopulated,
	// then trigger caretLines from both off-thread goroutines and the GTK main thread.
	var wg sync.WaitGroup
	for g := range 6 {
		wg.Go(func() {
			for i := range 20 {
				p := w.Prepare(&driver.AttributedText{
					Text:  stressSampleText(g, i),
					Style: driver.TextStyle{Font: driver.Font{Family: "Go Bold", Size: 15}, Color: driver.RGB(0), RTL: i%2 == 1},
				})
				sz := p.Measure(240)
				tl := p.Layout(sz).(*textLayout)
				c := tl.HitTest(driver.Point{X: 30, Y: 6})
				if _, ok := tl.CaretRect(c); !ok && tl.text != "" {
					t.Errorf("goroutine %d iter %d: CaretRect returned !ok", g, i)
				}
				_ = tl.RangeRects(0, min(5, len(tl.text)), nil)
				tl.Release()
				p.Release()
			}
		})
	}
	// Simultaneously query mounted layouts on the GTK main thread.
	w.onLoop(t, func() {
		for _, tl := range layouts {
			c := tl.HitTest(driver.Point{X: 20, Y: 5})
			if _, ok := tl.CaretRect(c); !ok {
				t.Errorf("main-thread CaretRect returned !ok for %q", tl.text)
			}
		}
	})
	wg.Wait()
}

// TestKeyDownWithPangoMeasureDoesNotDeadlock verifies that synchronous
// DispatchKeyDown on the GTK main thread drains engine Pango requests instead
// of deadlocking when an OnKeyDown handler measures text.
func TestKeyDownWithPangoMeasureDoesNotDeadlock(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	var measured atomic.Int64
	app := func(cx *core.Scope) core.Node {
		ref := &core.Ref{}
		cx.Effect(func() { ref.Focus() })
		return core.View{
			Ref:       ref,
			Focusable: func() bool { return true },
			Style:     core.Style{Width: driver.Pt(200), Height: driver.Pt(100)},
			OnKeyDown: func(ev core.KeyEvent) bool {
				m := cx.MeasureText("KeyDown Pango measure test 🚀", driver.Font{Family: "DejaVu Sans", Size: 16})
				if m.Width > 0 && m.LineHeight > 0 {
					measured.Add(1)
				}
				return true
			},
		}
	}
	w := startTestWindow(t, app, Options{Title: "nsgo-keydown-pango", Width: 200, Height: 100})
	w.engine.Sync()

	done := make(chan bool, 1)
	go func() {
		var consumed bool
		w.onLoop(t, func() {
			consumed = keyPressedCallback(0, 'a', 38, 0, w.handle) != 0
		})
		done <- consumed
	}()
	select {
	case consumed := <-done:
		if !consumed {
			t.Fatal("OnKeyDown did not consume the key event")
		}
		if measured.Load() == 0 {
			t.Fatal("OnKeyDown did not measure text")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("DispatchKeyDown deadlocked waiting for Pango measure on GTK main thread")
	}
}

// TestWindowCloseRaceWithActivePangoWork verifies that closing a window while
// the engine is actively issuing Pango requests (and calling text methods after
// close) neither deadlocks nor crashes.
func TestWindowCloseRaceWithActivePangoWork(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	fonts := stressFontSpecs()
	cxCh := make(chan *core.Scope, 1)
	stopSpam := make(chan struct{})

	app := func(cx *core.Scope) core.Node {
		sig := core.NewSignal(cx, 0)
		cxCh <- cx
		cx.OnQuit(func(context.Context) {
			// Exercise MeasureText during OnQuit while closeEngine drains Pango.
			_ = cx.MeasureText("Goodbye 中文 🚀", driver.Font{Family: "DejaVu Serif", Size: 14})
		})
		go func() {
			for i := 1; ; i++ {
				select {
				case <-stopSpam:
					return
				default:
					n := i
					cx.Post(func() { sig.Set(n) })
					time.Sleep(time.Millisecond)
				}
			}
		}()
		return core.Dynamic(func(*core.Scope) core.Node {
			n := sig.Get()
			kids := make([]core.Node, 16)
			for i := range kids {
				f := fonts[(n+i)%len(fonts)]
				kids[i] = core.Text{
					Content: stressSampleText(n, i),
					Style:   core.Style{FontFamily: f.Family, FontSize: f.Size, FontWeight: f.Weight, FontStyle: fontStyleOf(f.Italic)},
				}
			}
			return core.View{Style: core.Style{Width: driver.Pt(320), Height: driver.Pt(240)}, Children: kids}
		})
	}

	w := startTestWindow(t, app, Options{Title: "nsgo-close-race", Width: 320, Height: 240})
	<-cxCh
	time.Sleep(40 * time.Millisecond)

	// Keep a layout to exercise post-close hit-test.
	pBefore := w.Prepare(&driver.AttributedText{
		Text:  "Post-close caret test",
		Style: driver.TextStyle{Font: driver.Font{Family: "Sans", Size: 14}, Color: driver.RGB(0)},
	})
	lBefore := pBefore.Layout(driver.Size{Width: 200}).(*textLayout)

	// Close while engine is under heavy Pango load.
	closeDone := make(chan struct{})
	go func() {
		w.onLoop(t, w.close)
		close(closeDone)
	}()
	select {
	case <-closeDone:
	case <-time.After(5 * time.Second):
		close(stopSpam)
		t.Fatal("window close deadlocked under active Pango load")
	}
	close(stopSpam)

	// Post-close calls from non-GTK goroutines must return cleanly without blocking.
	postDone := make(chan struct{})
	go func() {
		defer close(postDone)
		p := w.Prepare(&driver.AttributedText{
			Text:        "After close " + string(driver.AttachmentRune),
			Style:       driver.TextStyle{Font: driver.Font{Family: "Sans", Size: 14}},
			Attachments: []driver.TextAttachment{{Offset: 12, Size: driver.Size{Width: 10, Height: 10}}},
		})
		_ = p.Measure(100)
		l := p.Layout(driver.Size{Width: 100})
		_ = lBefore.HitTest(driver.Point{X: 5, Y: 5})
		_ = w.RegisterFont(gobold.TTF)
		l.Release()
		p.Release()
		lBefore.Release()
		pBefore.Release()
	}()
	select {
	case <-postDone:
	case <-time.After(3 * time.Second):
		t.Fatal("post-close text engine call blocked after window closed")
	}
}

// TestWindowlessConcurrentTextEngineAndRenderDrawing verifies that concurrent
// goroutines calling PlatformTextEngine and RenderDrawing across >25 fonts
// never race on Cairo's global FreeType face pool.
func TestWindowlessConcurrentTextEngineAndRenderDrawing(t *testing.T) {
	if err := openCanvasLibs(); err != nil {
		t.Skip(err)
	}
	fonts := stressFontSpecs()
	const workers = 8
	const iters = 30

	var wg sync.WaitGroup
	errCh := make(chan error, workers)

	// Half the workers drive separate PlatformTextEngine instances concurrently.
	for g := range workers / 2 {
		wg.Go(func() {
			te := PlatformTextEngine()
			if te == nil {
				errCh <- fmt.Errorf("worker %d: PlatformTextEngine returned nil", g)
				return
			}
			for i := range iters {
				f := fonts[(g*11+i)%len(fonts)]
				at := &driver.AttributedText{
					Text:  stressSampleText(g, i),
					Style: driver.TextStyle{Font: f, Color: driver.RGB(0x222222)},
				}
				p := te.Prepare(at)
				sz := p.Measure(220)
				if sz.Width <= 0 || sz.Height <= 0 {
					errCh <- fmt.Errorf("worker %d iter %d: invalid measured size %v", g, i, sz)
					p.Release()
					return
				}
				l := p.Layout(sz)
				if ht, ok := l.(driver.TextHitTester); ok {
					_ = ht.HitTest(driver.Point{X: 10, Y: 5})
				}
				l.Release()
				p.Release()
			}
		})
	}

	// The other half call RenderDrawing concurrently with multi-font text ops.
	for g := range workers / 2 {
		wg.Go(func() {
			for i := range iters {
				f := fonts[(g*13+i)%len(fonts)]
				d := &driver.Drawing{}
				d.SetFillColor(driver.RGB(0xffffff))
				d.FillRect(0, 0, 160, 40)
				d.SetFillColor(driver.RGB(0x111111))
				d.FillText(stressSampleText(g, i), 4, 24, f)
				img, err := RenderDrawing(d, driver.Size{Width: 160, Height: 40}, 1)
				if err != nil {
					errCh <- fmt.Errorf("render worker %d iter %d: %w", g, i, err)
					return
				}
				if img == nil || img.Bounds().Dx() != 160 || img.Bounds().Dy() != 40 {
					errCh <- fmt.Errorf("render worker %d iter %d: unexpected bounds %v", g, i, img)
					return
				}
			}
		})
	}

	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Error(err)
	}
}

// TestWindowedTextBatchParityWithIndividual verifies that MeasureBatch and
// LayoutBatch produce identical measured sizes, layout heights, shaped glyph
// runs, line boxes, backgrounds, custom decorations, attachment frames, caret
// hit tests, and Release() behavior compared against individual Measure/Layout
// calls across multi-font, CJK, RTL, emoji, span, attachment, and ellipsis cases.
func TestWindowedTextBatchParityWithIndividual(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	w := startTestWindow(t, func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Width: driver.Pt(480), Height: driver.Pt(320)}}
	}, Options{Title: "nsgo-batch-parity", Width: 480, Height: 320})
	w.engine.Sync()

	fonts := stressFontSpecs()
	placeholder := string(driver.AttachmentRune)
	decoStyle := textStyle
	decoStyle.Decoration = driver.TextDecorationUnderline
	decoStyle.DecorationColor = driver.RGB(0xff0000)
	decoStyle.DecorationThickness = 2
	decoStyle.UnderlineOffset = driver.Pt(3)

	type textCase struct {
		name  string
		at    driver.AttributedText
		width driver.Points
	}
	cases := []textCase{
		{
			name:  "plain-ascii-auto",
			at:    driver.AttributedText{Text: "Hello batched GTK Pango text 1234.56", Style: textStyle},
			width: driver.Auto,
		},
		{
			name: "multi-span-bg",
			at: driver.AttributedText{
				Text:  "Red highlight and Blue link",
				Style: textStyle,
				Spans: []driver.TextSpan{
					{
						Start:      0,
						End:        13,
						Style:      driver.TextStyle{Font: textStyle.Font, Color: driver.RGB(0xcc0000)},
						Background: driver.TextBackground{Color: driver.RGBA(0xffee00, 0.5), Radius: 3},
					},
					{
						Start: 18,
						End:   27,
						Style: driver.TextStyle{Font: textStyle.Font, Color: driver.RGB(0x0000cc)},
					},
				},
			},
			width: 140,
		},
		{
			name: "attachment",
			at: driver.AttributedText{
				Text:        "Icon " + placeholder + " inline",
				Style:       textStyle,
				Attachments: []driver.TextAttachment{{Offset: 5, Size: driver.Size{Width: 20, Height: 16}}},
			},
			width: 160,
		},
		{
			name:  "custom-decoration",
			at:    driver.AttributedText{Text: "Custom underlined text", Style: decoStyle},
			width: 180,
		},
		{
			name: "tail-ellipsis",
			at: driver.AttributedText{
				Text:      "Long message truncated with an ellipsis when exceeding two lines in a narrow bubble.",
				Style:     textStyle,
				MaxLines:  2,
				Ellipsize: driver.EllipsizeTail,
			},
			width: 120,
		},
	}
	for i := range 30 {
		f := fonts[i%len(fonts)]
		cases = append(cases, textCase{
			name: fmt.Sprintf("stress-%02d", i),
			at: driver.AttributedText{
				Text:  stressSampleText(1, i),
				Style: driver.TextStyle{Font: f, Color: driver.RGB(uint32(0x111111 + i*0x1111)), RTL: i%5 == 0},
			},
			width: driver.Points(180 + (i%4)*75),
		})
	}

	// 1. Individual path.
	indivPrepared := make([]driver.PreparedText, len(cases))
	indivSizes := make([]driver.Size, len(cases))
	indivLayouts := make([]*textLayout, len(cases))
	for i := range cases {
		indivPrepared[i] = w.Prepare(&cases[i].at)
		indivSizes[i] = indivPrepared[i].Measure(cases[i].width)
		indivLayouts[i] = indivPrepared[i].Layout(indivSizes[i]).(*textLayout)
	}

	// 2. Batched path.
	batchPrepared := make([]driver.PreparedText, len(cases))
	mReqs := make([]driver.TextMeasureRequest, len(cases))
	for i := range cases {
		batchPrepared[i] = w.Prepare(&cases[i].at)
		mReqs[i] = driver.TextMeasureRequest{Prepared: batchPrepared[i], MaxWidth: cases[i].width}
	}
	beforeCT := pangoDispatcher.stats().CrossThread
	batchSizes, completed := w.MeasureBatch(mReqs)
	measureHandoffs := pangoDispatcher.stats().CrossThread - beforeCT
	if completed != len(cases) {
		t.Fatalf("MeasureBatch completed = %d, want %d", completed, len(cases))
	}
	if measureHandoffs >= uint64(len(cases)) {
		t.Fatalf("MeasureBatch used %d cross-thread handoffs for %d items, expected coalescing", measureHandoffs, len(cases))
	}

	lReqs := make([]driver.TextLayoutRequest, len(cases))
	for i := range cases {
		lReqs[i] = driver.TextLayoutRequest{Prepared: batchPrepared[i], Size: batchSizes[i]}
	}
	beforeCT = pangoDispatcher.stats().CrossThread
	batchRawLayouts := w.LayoutBatch(lReqs)
	layoutHandoffs := pangoDispatcher.stats().CrossThread - beforeCT
	if layoutHandoffs >= uint64(len(cases)) {
		t.Fatalf("LayoutBatch used %d cross-thread handoffs for %d items, expected coalescing", layoutHandoffs, len(cases))
	}

	for i, tc := range cases {
		if batchSizes[i] != indivSizes[i] {
			t.Fatalf("%s: MeasureBatch size = %v, want %v", tc.name, batchSizes[i], indivSizes[i])
		}
		got := batchRawLayouts[i].(*textLayout)
		want := indivLayouts[i]
		if got.height != want.height || got.width != want.width {
			t.Fatalf("%s: layout size = (%v,%v), want (%v,%v)", tc.name, got.width, got.height, want.width, want.height)
		}
		if got.runsBuilt != want.runsBuilt || len(got.runs) != len(want.runs) {
			t.Fatalf("%s: runsBuilt=(%v vs %v) len(runs)=(%d vs %d)", tc.name, got.runsBuilt, want.runsBuilt, len(got.runs), len(want.runs))
		}
		for r := range want.runs {
			gr, wr := got.runs[r], want.runs[r]
			if gr.x != wr.x || gr.baseline != wr.baseline || gr.endUnits != wr.endUnits || gr.color != wr.color || len(gr.glyphs) != len(wr.glyphs) {
				t.Fatalf("%s run %d mismatch: got=%+v want=%+v", tc.name, r, gr, wr)
			}
			for g := range wr.glyphs {
				if gr.glyphs[g] != wr.glyphs[g] {
					t.Fatalf("%s run %d glyph %d mismatch: got=%+v want=%+v", tc.name, r, g, gr.glyphs[g], wr.glyphs[g])
				}
			}
		}
		if len(got.lines) != len(want.lines) {
			t.Fatalf("%s: len(lines) = %d, want %d", tc.name, len(got.lines), len(want.lines))
		}
		for li := range want.lines {
			if got.lines[li] != want.lines[li] {
				t.Fatalf("%s line %d: got=%+v want=%+v", tc.name, li, got.lines[li], want.lines[li])
			}
		}
		if len(got.under) != len(want.under) || len(got.over) != len(want.over) || len(got.attachments) != len(want.attachments) {
			t.Fatalf("%s: decoration/attachment counts differ", tc.name)
		}
		for ai := range want.attachments {
			if got.attachments[ai] != want.attachments[ai] {
				t.Fatalf("%s attachment %d: got=%+v want=%+v", tc.name, ai, got.attachments[ai], want.attachments[ai])
			}
		}
		// Verify caret hit testing parity.
		pt := driver.Point{X: 24, Y: 6}
		gc, wc := got.HitTest(pt), want.HitTest(pt)
		if gc != wc {
			t.Fatalf("%s: HitTest(%v) = %+v, want %+v", tc.name, pt, gc, wc)
		}
		gr, gok := got.CaretRect(gc)
		wr, wok := want.CaretRect(wc)
		if gok != wok || gr != wr {
			t.Fatalf("%s: CaretRect = (%+v, %v), want (%+v, %v)", tc.name, gr, gok, wr, wok)
		}
		gBoxes := got.RangeRects(0, min(6, len(got.text)), nil)
		wBoxes := want.RangeRects(0, min(6, len(want.text)), nil)
		if len(gBoxes) != len(wBoxes) {
			t.Fatalf("%s: RangeRects count = %d, want %d", tc.name, len(gBoxes), len(wBoxes))
		}
		for bi := range wBoxes {
			if gBoxes[bi] != wBoxes[bi] {
				t.Fatalf("%s: RangeRects[%d] = %+v, want %+v", tc.name, bi, gBoxes[bi], wBoxes[bi])
			}
		}
	}

	// Verify off-thread Release() of batched layouts and prepared texts drains cleanly.
	for i := range cases {
		batchRawLayouts[i].Release()
		batchPrepared[i].Release()
		indivLayouts[i].Release()
		indivPrepared[i].Release()
	}
	w.onLoop(t, func() { drainPangoWork(false) })
}

// TestWindowedChatSwitchLatency measures cross-thread GTK requests, callback
// execution time, caller wait time, Post-to-Sync latency, and Post-to-Presented
// latency for switching a 100-message multi-font chat view, asserting that
// handoffs stay well below the unbatched 200-handoff baseline.
func TestWindowedChatSwitchLatency(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	fonts := stressFontSpecs()
	const msgCount = 100

	type ctrl struct {
		cx   *core.Scope
		conv *core.Signal[int]
	}
	ctrlCh := make(chan ctrl, 1)

	app := func(cx *core.Scope) core.Node {
		conv := core.NewSignal(cx, 0)
		ctrlCh <- ctrl{cx: cx, conv: conv}
		return core.Dynamic(func(*core.Scope) core.Node {
			c := conv.Get()
			kids := make([]core.Node, msgCount)
			for i := range msgCount {
				f := fonts[(c*3+i)%len(fonts)]
				kids[i] = core.Text{
					Content: fmt.Sprintf("[%d-%03d] %s", c, i, strings.Repeat("hello 世界 ", 3)),
					Style:   core.Style{FontFamily: f.Family, FontSize: f.Size, FontWeight: f.Weight},
				}
			}
			return core.View{Style: core.Style{Width: driver.Pt(480), Direction: core.Column, Gap: 4}, Children: kids}
		})
	}

	w := startTestWindow(t, app, Options{Title: "nsgo-chat-latency", Width: 480, Height: 720, Perf: true})
	c := <-ctrlCh
	w.engine.Sync()

	pangoDispatcher.setTraceTiming(true)
	defer pangoDispatcher.setTraceTiming(false)

	var totalSync, totalPres, totalCB, totalWait time.Duration
	var totalCT uint64
	const switches = 5
	for s := 1; s <= switches; s++ {
		before := pangoDispatcher.stats()
		start := time.Now()
		n := s
		c.cx.Post(func() { c.conv.Set(n) })
		w.engine.Sync()
		syncDur := time.Since(start)
		after := pangoDispatcher.stats()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := w.engine.WaitPresented(ctx, w.surfaceID); err != nil {
			cancel()
			t.Fatalf("switch %d: WaitPresented failed: %v", s, err)
		}
		cancel()
		presDur := time.Since(start)

		ct := after.CrossThread - before.CrossThread
		ops := after.BatchedOps - before.BatchedOps
		cbDur := time.Duration(after.CallbackNanos - before.CallbackNanos)
		wallDur := time.Duration(after.CallerWallNanos - before.CallerWallNanos)
		waitDur := max(wallDur-cbDur, 0)

		totalSync += syncDur
		totalPres += presDur
		totalCB += cbDur
		totalWait += waitDur
		totalCT += ct

		t.Logf("chat switch %d (%d multi-font messages): crossThread=%d batchedOps=%d cb=%v wait=%v sync=%v present=%v",
			s, msgCount, ct, ops, cbDur, waitDur, syncDur, presDur)
		// Unbatched serialized 200 synchronous GTK handoffs (100 Measure + 100 Layout).
		// Bounded batching must cut cross-thread handoffs by at least 5x.
		if ct > 40 {
			t.Fatalf("switch %d: crossThread = %d, want <= 40 (batched)", s, ct)
		}
		if ops < 2*msgCount {
			t.Fatalf("switch %d: batchedOps = %d, want >= %d", s, ops, 2*msgCount)
		}
	}
	t.Logf("average chat switch (%d messages): crossThread=%.1f cb=%v wait=%v sync=%v present=%v",
		msgCount, float64(totalCT)/switches, totalCB/switches, totalWait/switches, totalSync/switches, totalPres/switches)
}

// TestWindowedChatSwitchInteractiveKeyDownResponsiveness verifies that
// interactive DispatchKeyDown remains responsive and deadlock-free while rapid
// 100-message batched chat switches execute on the engine goroutine.
func TestWindowedChatSwitchInteractiveKeyDownResponsiveness(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	fonts := stressFontSpecs()
	const msgCount = 100

	type ctrl struct {
		cx   *core.Scope
		conv *core.Signal[int]
	}
	ctrlCh := make(chan ctrl, 1)
	var keysHandled atomic.Int64

	app := func(cx *core.Scope) core.Node {
		conv := core.NewSignal(cx, 0)
		ref := &core.Ref{}
		cx.Effect(func() { ref.Focus() })
		ctrlCh <- ctrl{cx: cx, conv: conv}
		return core.View{
			Ref:       ref,
			Focusable: func() bool { return true },
			Style:     core.Style{Width: driver.Pt(480), Height: driver.Pt(720), Direction: core.Column},
			OnKeyDown: func(ev core.KeyEvent) bool {
				keysHandled.Add(1)
				return true
			},
			Children: []core.Node{
				core.Dynamic(func(*core.Scope) core.Node {
					c := conv.Get()
					kids := make([]core.Node, msgCount)
					for i := range msgCount {
						f := fonts[(c*3+i)%len(fonts)]
						kids[i] = core.Text{
							Content: fmt.Sprintf("[%d-%03d] %s", c, i, strings.Repeat("hello 世界 ", 3)),
							Style:   core.Style{FontFamily: f.Family, FontSize: f.Size, FontWeight: f.Weight},
						}
					}
					return core.View{Style: core.Style{Width: driver.Pt(480), Direction: core.Column, Gap: 4}, Children: kids}
				}),
			},
		}
	}

	w := startTestWindow(t, app, Options{Title: "nsgo-chat-keydown", Width: 480, Height: 720})
	c := <-ctrlCh
	w.engine.Sync()

	stop := make(chan struct{})
	var switchWG sync.WaitGroup
	switchWG.Go(func() {
		for i := 1; ; i++ {
			select {
			case <-stop:
				return
			default:
				n := i
				c.cx.Post(func() { c.conv.Set(n) })
				w.engine.Sync()
			}
		}
	})

	var maxKey time.Duration
	const probes = 8
	for i := range probes {
		t0 := time.Now()
		var consumed bool
		w.onLoop(t, func() {
			consumed = keyPressedCallback(0, 'a', 38, 0, w.handle) != 0
		})
		dt := time.Since(t0)
		if dt > maxKey {
			maxKey = dt
		}
		if !consumed {
			close(stop)
			switchWG.Wait()
			t.Fatalf("probe %d: key event was not consumed", i)
		}
		time.Sleep(5 * time.Millisecond)
	}
	close(stop)
	switchWG.Wait()
	if keysHandled.Load() < probes {
		t.Fatalf("keysHandled = %d, want >= %d", keysHandled.Load(), probes)
	}
	t.Logf("interactive keyDown during 100-msg chat switches: probes=%d max=%v", probes, maxKey)
}

// BenchmarkWindowedChatSwitch100Messages measures end-to-end commit time for
// switching a 100-message chat view through the GTK main-thread Pango scheduler.
func BenchmarkWindowedChatSwitch100Messages(b *testing.B) {
	fonts := stressFontSpecs()
	const msgCount = 100

	for _, tc := range []struct {
		name      string
		multiFont bool
	}{
		{"common-fonts", false},
		{"25-plus-fonts", true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			type ctrl struct {
				cx   *core.Scope
				conv *core.Signal[int]
			}
			ctrlCh := make(chan ctrl, 1)
			app := func(cx *core.Scope) core.Node {
				conv := core.NewSignal(cx, 0)
				ctrlCh <- ctrl{cx: cx, conv: conv}
				return core.Dynamic(func(*core.Scope) core.Node {
					c := conv.Get()
					kids := make([]core.Node, msgCount)
					for i := range msgCount {
						f := driver.Font{Family: "Sans", Size: 14, Weight: 400}
						if tc.multiFont {
							f = fonts[(c*3+i)%len(fonts)]
						}
						kids[i] = core.Text{
							Content: fmt.Sprintf("[%d-%03d] %s", c, i, strings.Repeat("hello 世界 ", 3)),
							Style:   core.Style{FontFamily: f.Family, FontSize: f.Size, FontWeight: f.Weight},
						}
					}
					return core.View{Style: core.Style{Width: driver.Pt(480), Direction: core.Column, Gap: 4}, Children: kids}
				})
			}

			ready := make(chan struct {
				w   *window
				err error
			}, 1)
			done := make(chan struct{})
			testWindowCalls() <- func() {
				defer close(done)
				w, err := start(app, Options{Title: "nsgo-bench-chat", Width: 480, Height: 720})
				ready <- struct {
					w   *window
					err error
				}{w, err}
				if err != nil {
					return
				}
				defer func() {
					w.stop()
					gtkWindowDestroy(w.win)
					for gMainContextIteration(0, 0) != 0 {
					}
				}()
				w.run()
			}
			r := <-ready
			if r.err != nil {
				<-done
				b.Skip(r.err)
			}
			defer func() {
				runOnThread(postLoopCall, 10*time.Second, "bench close", r.w.requestClose)
				<-done
			}()

			c := <-ctrlCh
			r.w.engine.Sync()

			b.ResetTimer()
			for i := 1; i <= b.N; i++ {
				n := i
				c.cx.Post(func() { c.conv.Set(n) })
				r.w.engine.Sync()
			}
			b.StopTimer()
		})
	}
}

// TestWindowedRenderDrawingRunsOnGTKThread verifies that window.renderDrawing
// executes Cairo/Pango on the GTK main thread concurrently with active text
// layout and returns valid pixels.
func TestWindowedRenderDrawingRunsOnGTKThread(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	cxCh := make(chan *core.Scope, 1)
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		cxCh <- cx
		return core.Text{Content: "RenderDrawing host 🚀", Style: core.Style{FontSize: 16}}
	}, Options{Title: "nsgo-render-drawing", Width: 240, Height: 120})
	cx := <-cxCh
	w.engine.Sync()

	done := make(chan error, 1)
	cx.Post(func() {
		d := &core.Drawing{}
		d.SetFillColor(core.RGB(0x112233)).FillRect(0, 0, 120, 40)
		d.SetFillColor(core.RGB(0xffffff)).FillText("Offscreen 中文 🚀", 6, 24, core.Font{Family: "DejaVu Sans", Size: 14})
		cx.RenderDrawing(d, core.Size{Width: 120, Height: 40}, 1, func(img image.Image, err error) {
			if err != nil {
				done <- err
				return
			}
			if img == nil || img.Bounds().Dx() != 120 || img.Bounds().Dy() != 40 {
				done <- fmt.Errorf("unexpected rendered image: %v", img)
				return
			}
			done <- nil
		})
	})
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("RenderDrawing failed: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("RenderDrawing timed out")
	}
}

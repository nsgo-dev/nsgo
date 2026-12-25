package main

import (
	"fmt"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"math"
	"net/url"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/nsgo-dev/nsgo/examples/gallery/locales"
	"github.com/nsgo-dev/nsgo/ui"
)

// dots is a dot matrix behind a stage, drawn once.
func dots(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	c := colors.Line
	return core.Canvas{Style: core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0)},
		Draw: func(d *core.Drawing, size core.Size) {
			d.SetFillColor(c())
			for x := float32(8); x < float32(size.Width); x += 14 {
				for y := float32(8); y < float32(size.Height); y += 14 {
					d.FillRect(x, y, 1.5, 1.5)
				}
			}
		}}
}

// stage is the darker surface a demo plays on, for a StyleFunc.
func stage(cx *core.Scope, height core.Points) core.Style {
	return core.Style{Height: core.Pt(height), CornerRadius: ui.RadiusControl, BorderCurve: core.BorderCurveContinuous, Overflow: core.Hidden,
		Shadows: ui.FinOf(cx).Track().Shadows, Background: core.ColorBackground, BorderWidth: 1, BorderColor: ui.ColorLine}
}

// centered is a stage with its content centered, for a StyleFunc.
func centered(cx *core.Scope, height core.Points) func() core.Style {
	return func() core.Style {
		return stage(cx, height).Merge(core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter})
	}
}

// knobShadows are the highlight and shadow of a small colored knob, read
// in a StyleFunc.
func knobShadows(cx *core.Scope) []core.BoxShadow {
	if cx.Dark() {
		return []core.BoxShadow{ui.Inner(0, 1, 0, ui.White(0.35)), ui.Shadow(0, 3, 10, 0, ui.Black(0.45))}
	}
	return ui.FinOf(cx).Knob().Shadows
}

// transformable is one photo dragged, pinched and rotated at the same
// time, all on the platform's main thread.
func transformable(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	x, y := core.NewAnimatedValue(cx, 0), core.NewAnimatedValue(cx, 0)
	scale, angle := core.NewAnimatedValue(cx, 1), core.NewAnimatedValue(cx, 0)
	type result struct {
		scale, angle float32
		drag         int
	}
	last := core.NewSignal(cx, result{scale: 1})
	reset := func() {
		cx.StartAnimation(core.Parallel(core.Spring(x, 0, core.SpringConfig{}), core.Spring(y, 0, core.SpringConfig{}),
			core.Spring(scale, 1, core.SpringConfig{}), core.Spring(angle, 0, core.SpringConfig{})), nil)
		last.Set(result{scale: 1})
	}
	degrees := core.Mul(angle, core.Constant(180/math.Pi))
	outline := core.View{Style: core.Style{Width: core.Pt(200), Height: core.Pt(150), CornerRadius: 18, Position: core.Absolute, BorderStyle: core.BorderDashed, BorderWidth: 1, BorderColor: ui.ColorFaint}}
	outline.PointerEvents = core.PointerEventsNone
	return Card{Title: tr.GestPanPinchAndRotation(), Description: tr.GestThreeRecognizersOnOneView(), Children: []core.Node{
		core.View{
			StyleFunc: centered(cx, 260),
			Children: []core.Node{
				dots(cx),
				outline,
				core.View{
					TestID:        "photo",
					PanValues:     core.AnimatedXY{X: x, Y: y},
					PinchValue:    scale,
					RotationValue: angle,
					OnPan: func(e core.PanEvent) {
						if e.Phase == core.GestureEnded {
							r := last.GetUntracked()
							r.drag = int(math.Round(math.Hypot(float64(e.Translation.X), float64(e.Translation.Y))))
							last.Set(r)
						}
					},
					OnPinch: func(e core.GestureEvent) {
						if e.Phase == core.GestureEnded {
							r := last.GetUntracked()
							r.scale = e.Value
							last.Set(r)
						}
					},
					OnRotation: func(e core.GestureEvent) {
						if e.Phase == core.GestureEnded {
							r := last.GetUntracked()
							r.angle = e.Value * 180 / math.Pi
							last.Set(r)
						}
					},
					Style: core.Style{Width: core.Pt(200), Height: core.Pt(150), CornerRadius: 18, BorderCurve: core.BorderCurveContinuous, Overflow: core.Hidden,
						Animated: &core.AnimatedStyle{TranslateX: x, TranslateY: y, Scale: scale, Rotate: degrees}, BorderWidth: 1, BorderColor: core.ColorBorder, Background: ui.ColorRaised},
					Children: []core.Node{core.Image{Source: core.Src("https://picsum.photos/seed/nsh-card/400/300"), Style: core.Style{FlexGrow: 1}}},
				},
			},
		},
		core.HStack(
			core.Style{AlignItems: core.AlignStretch},
			Stat{Label: tr.GestDrag(), Value: func() string { return fmt.Sprintf("%d pt", last.Get().drag) }, Width: core.Pct(33)},
			Stat{Label: tr.GestScale(), Value: func() string { return fmt.Sprintf("%.2f×", last.Get().scale) }, Tone: ToneAccent, Width: core.Pct(33)},
			Stat{Label: tr.GestAngle(), Value: func() string { return fmt.Sprintf("%d°", int(math.Round(float64(last.Get().angle)))) }, Tone: ToneInfo, Width: core.Pct(34)},
		),
		Note{Text: Hint(cx, tr.GestPinchAndRotateWithTwo(), tr.GestDragWithTheMousePinch())},
		ui.Button{Text: tr.GestReset(), Variant: ui.ButtonSecondary, OnPress: reset},
	}}
}

// ball is a ball dragged as the touch responder (positions go through the
// engine). Its responder keeps the page from scrolling while it is
// dragged.
func ball(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	pos := core.NewSignal(cx, core.Point{})
	type state struct {
		label string
		tone  Tone
	}
	st := core.NewSignal(cx, state{tr.GestIdle(), ToneNeutral})
	grab := core.NewAnimatedValue(cx, 0)
	var start core.Point
	return Card{Title: tr.GestTouchResponder(), Description: tr.GestPositionsGoThroughTheEngine(), Actions: []core.Node{
		core.Dynamic(func(*core.Scope) core.Node { s := st.Get(); return ui.Badge{Text: s.label, Variant: s.tone.Badge()} }),
	}, Children: []core.Node{
		core.View{
			StyleFunc: func() core.Style { return stage(cx, 200) },
			Children: []core.Node{
				dots(cx),
				core.View{
					TestID: "ball",
					Responder: &core.Responder{
						Claims: []core.TouchClaim{{}},
						OnGrant: func(core.ResponderEvent) {
							start = pos.GetUntracked()
							ui.Spring(cx, grab, 1, core.SpringConfig{Stiffness: 420, Damping: 24})
							st.Set(state{tr.GestDragging(), ToneAccent})
						},
						OnMove: func(e core.ResponderEvent) {
							pos.Set(core.Point{X: start.X + e.Gesture.Delta.X, Y: start.Y + e.Gesture.Delta.Y})
						},
						OnRelease: func(e core.ResponderEvent) {
							ui.Spring(cx, grab, 0, core.SpringConfig{Stiffness: 300, Damping: 20})
							v := e.Gesture.Velocity
							st.Set(state{fmt.Sprintf("%.2f, %.2f pt/ms", v.X/1000, v.Y/1000), ToneInfo})
						},
						OnTerminate: func(core.ResponderEvent) {
							ui.Spring(cx, grab, 0, core.SpringConfig{})
							st.Set(state{tr.GestTakenOver(), ToneWarn})
						},
					},
					StyleFunc: func() core.Style {
						p := pos.Get()
						return core.Style{Position: core.Absolute, Left: core.Pct(50), Top: core.Pt(70), Margin: core.Edges{Left: -30}, Width: core.Pt(60), Height: core.Pt(60),
							CornerRadius: 30, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Background: colors.Info(), Shadows: knobShadows(cx),
							Transform: core.Transform{TranslateX: p.X, TranslateY: p.Y},
							Animated: &core.AnimatedStyle{
								Background: core.Interpolate(grab, core.Interpolation{Input: []float64{0, 1}, Colors: []core.Color{colors.Info(), colors.AccentFill()}}),
								Scale:      ui.Lerp(grab, 1, 1.15),
							}}
					},
					Children: []core.Node{
						core.View{Style: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9, Background: core.RGBA(0x1e1408, 0.35)}},
					},
				},
			},
		},
		Caption{Label: tr.GestPosition(), Note: func() string { p := pos.Get(); return fmt.Sprintf("%.0f, %.0f", p.X, p.Y) }},
		ui.Button{Text: tr.GestCenter(), Variant: ui.ButtonSecondary, OnPress: func() { pos.Set(core.Point{}) }},
	}}
}

type finger struct {
	id   int
	x, y core.Points
}

// touchPad is the raw touch events, every finger drawn where it is.
func touchPad(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	type entry struct{ name, text string }
	log := core.NewSignalFunc(cx, []entry(nil), slices.Equal)
	fingers := core.NewSignalFunc(cx, []finger(nil), slices.Equal)
	names := map[core.TouchPhase]string{core.TouchStart: "start", core.TouchMove: "move", core.TouchEnd: "end", core.TouchCancel: "cancel"}
	return Card{Title: tr.GestTouchEvents(), Description: Hint(cx, tr.GestStartMoveEndAndCancel(), tr.GestStartMoveEndAndCancel2()), Actions: []core.Node{
		core.Dynamic(func(*core.Scope) core.Node {
			n := len(fingers.Get())
			t := ToneNeutral
			if n > 0 {
				t = ToneAccent
			}
			return ui.Badge{Text: tr.GestDown(n), Variant: t.Badge()}
		}),
	}, Children: []core.Node{
		core.View{
			TestID: "touch-pad",
			OnTouch: func(e core.TouchEvent) {
				var down []finger
				var at core.Touch
				for _, t := range e.Touches {
					if t.Changed {
						at = t
					}
					if e.Phase == core.TouchCancel || (e.Phase == core.TouchEnd && t.Changed) {
						continue
					}
					down = append(down, finger{t.ID, t.Position.X, t.Position.Y})
				}
				fingers.Set(down)
				log.Update(func(l []entry) []entry {
					out := append([]entry{{names[e.Phase], tr.GestTouchLine(fmt.Sprintf("%.0f, %.0f", at.Position.X, at.Position.Y), fmt.Sprintf("%.0f, %.0f", at.PagePosition.X, at.PagePosition.Y), len(down))}}, l...)
					return out[:min(len(out), 4)]
				})
			},
			StyleFunc: centered(cx, 150),
			Children: []core.Node{
				dots(cx),
				core.Show{When: func() bool { return len(fingers.Get()) == 0 }, Then: func(*core.Scope) core.Node {
					return core.Text{Content: Hint(cx, tr.GestTouchHereTryTwoFingers(), tr.GestPressAndDragHereWith()), Style: core.Style{FontSize: 13, Color: core.ColorTextMuted}}
				}},
				core.Each(fingers.Get, func(f finger) int { return f.id }, func(cx *core.Scope, f func() finger, _ func() int) core.Node {
					tints := ui.TintsOf(cx)
					v := core.View{
						Style: core.Style{Width: core.Pt(52), Height: core.Pt(52), CornerRadius: 26, BorderWidth: 2, BorderColor: core.ColorAccent},
						StyleFunc: func() core.Style {
							return core.Style{Position: core.Absolute, Left: core.Pt(f().x - 26), Top: core.Pt(f().y - 26), Background: tints.Accent()}
						},
					}
					v.PointerEvents = core.PointerEventsNone
					return v
				}),
			},
		},
		core.VStack(
			core.Style{Gap: 4, MinHeight: core.Pt(72)},
			core.Dynamic(func(*core.Scope) core.Node {
				l := log.Get()
				if len(l) == 0 {
					return core.Text{Content: tr.GestNoTouchesYet(), Style: core.Style{FontSize: 13, Color: ui.ColorFaint}}
				}
				var rows []core.Node
				for i, e := range l {
					var c, n core.Color = ui.ColorFaint, ui.ColorFaint
					if i == 0 {
						c, n = core.ColorText, core.ColorAccent
					}
					rows = append(rows, core.HStack(
						core.Style{AlignItems: core.AlignBaseline, Gap: 8},
						core.Text{Content: e.name, Style: core.Style{Width: core.Pt(52), FontSize: 12, FontFamily: ui.Mono, Color: n}},
						core.Text{Content: e.text, MaxLines: 1, Style: core.Style{FlexGrow: 1, FontSize: 13, Color: c}},
					))
				}
				return core.Group(rows)
			}),
		),
	}}
}

// pressEvents lights each press event's chip as it arrives.
func pressEvents(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	fin := ui.FinOf(cx)
	names := []string{"pressIn", "press", "longPress", "pressOut"}
	flashes := make([]*core.AnimatedValue, len(names))
	for i := range flashes {
		flashes[i] = core.NewAnimatedValue(cx, 0)
	}
	n := core.NewSignal(cx, 0)
	log := core.NewSignalFunc(cx, []string(nil), slices.Equal)
	fire := func(name string) {
		n.Update(func(c int) int { return c + 1 })
		log.Update(func(l []string) []string {
			out := append([]string{name}, l...)
			return out[:min(len(out), 6)]
		})
		if i := slices.Index(names, name); i >= 0 {
			flashes[i].Set(1)
			ui.Timing(cx, flashes[i], 0, core.TimingConfig{Duration: 700 * time.Millisecond, Easing: core.Easing{Kind: core.EasingQuad, Mode: core.EaseModeOut}})
		}
	}
	var chips []core.Node
	for i, name := range names {
		chips = append(chips, core.View{
			Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), FlexBasis: core.Pt(0), Height: core.Pt(30), CornerRadius: 15, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, BorderWidth: 1, BorderColor: core.ColorBorder, Background: ui.ColorRaised},
			StyleFunc: func() core.Style {
				return core.Style{Shadows: fin.Raised().Shadows,
					Animated: &core.AnimatedStyle{Background: core.Interpolate(flashes[i], core.Interpolation{Input: []float64{0, 1}, Colors: []core.Color{colors.Raised(), colors.AccentFill()}})}}
			},
			Children: []core.Node{core.Text{Content: name, Style: core.Style{FontSize: 11, FontFamily: ui.Mono, Color: core.ColorText}}},
		})
	}
	activeBorder := core.Style{Background: core.ColorBorder}
	return Card{Title: tr.GestPressEvents(), Description: tr.GestInPressLongPressAnd(), Actions: []core.Node{ui.Badge{TextFunc: func() string { return itoa(n.Get()) }}}, Children: []core.Node{
		core.View{
			Role:        core.RoleButton,
			Label:       tr.GestPressEvents(),
			TestID:      "press-pad",
			OnPressDown: func(core.PressEvent) { fire("pressIn") },
			OnPressUp:   func(core.PressEvent) { fire("pressOut") },
			OnPress:     func(core.PressEvent) { fire("press") },
			OnLongPress: func(core.PressEvent) { fire("longPress") },
			Style: core.Style{Height: core.Pt(64), CornerRadius: ui.RadiusControl, BorderCurve: core.BorderCurveContinuous,
				AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Active: &core.Style{Opacity: core.Alpha(0.55)}, Background: ui.ColorLight},
			StyleFunc: func() core.Style { return fin.Light().Style() },
			Children: []core.Node{
				core.Text{Content: Hint(cx, tr.GestTapHoldOrSlideOff(), tr.GestClickHoldOrSlideOff()), Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold, Color: ui.ColorOnLight}},
			},
		},
		core.HStack(core.Style{AlignItems: core.AlignStretch, Gap: 6}, chips...),
		core.Text{ContentFunc: func() string {
			if l := log.Get(); len(l) > 0 {
				return strings.Join(l, " · ")
			}
			return tr.GestNoEventsYet()
		}, MaxLines: 1, Style: core.Style{FontSize: 12, FontFamily: ui.Mono, Color: ui.ColorFaint}},
		core.HStack(
			core.Style{AlignItems: core.AlignStretch, Gap: 10},
			core.View{
				Role:           core.RoleButton,
				Label:          tr.GestRipple(),
				OnPress:        func(core.PressEvent) { fire("ripple") },
				OnLongPress:    func(core.PressEvent) { fire(tr.GestFastLongPress()) },
				DelayLongPress: 250 * time.Millisecond,
				Android:        core.AndroidViewProps{Ripple: &core.Ripple{Color: ui.Alpha(colors.AccentFill(), 0.25)}},
				Style: core.Style{FlexGrow: 1, Height: core.Pt(56), CornerRadius: ui.RadiusControl, BorderCurve: core.BorderCurveContinuous,
					AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 2, Active: &activeBorder, Background: ui.ColorRaised, BorderWidth: 1, BorderColor: core.ColorBorder},
				StyleFunc: func() core.Style { return fin.Raised().Style() },
				Children: []core.Node{
					core.Text{Content: tr.GestRipple(), Style: core.Style{FontSize: 13, Color: core.ColorText}},
					core.Text{Content: tr.GestLongPressAfter250Ms(), Style: core.Style{FontSize: 12, Color: ui.ColorFaint}},
				},
			},
			core.View{
				Role:    core.RoleButton,
				Label:   tr.GestStar(),
				OnPress: func(core.PressEvent) { fire("borderless") },
				Android: core.AndroidViewProps{Ripple: &core.Ripple{Borderless: true, Radius: 40}},
				Style:   core.Style{Width: core.Pt(56), Height: core.Pt(56), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Active: &core.Style{Opacity: core.Alpha(0.4)}},
				Children: []core.Node{
					core.Icon{SVGFunc: lucide.Star, Style: core.Style{Width: core.Pt(24), Height: core.Pt(24), Color: core.ColorWarning}},
				},
			},
		),
		core.Text{Content: tr.GestPressableTextDimmedWhilePressed(), OnPress: func(core.PressEvent) { fire("text") }, Role: core.RoleLink, Style: core.Style{FontSize: 13, Padding: core.Symmetric(12, 0), AlignSelf: core.AlignStart, Color: core.ColorAccent}},
	}}
}

// hitSlop is a tiny dot with a ring showing the 30 pt around it that
// also takes taps.
func hitSlop(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	tints := ui.TintsOf(cx)
	taps := core.NewSignal(cx, 0)
	ring := core.NewAnimatedValue(cx, 0)
	sine := core.Easing{Kind: core.EasingSin, Mode: core.EaseModeInOut}
	run := cx.StartAnimation(core.Loop(core.Sequence(
		core.Timing(ring, 1, core.TimingConfig{Duration: 1400 * time.Millisecond, Easing: sine}),
		core.Timing(ring, 0, core.TimingConfig{Duration: 1400 * time.Millisecond, Easing: sine}),
	), 0), nil)
	cx.Cleanup(run.Stop)
	ringView := core.View{
		Style:     core.Style{Width: core.Pt(72), Height: core.Pt(72), CornerRadius: 36, Position: core.Absolute, BorderStyle: core.BorderDashed, Animated: &core.AnimatedStyle{Opacity: ui.Lerp(ring, 0.45, 1), Scale: ui.Lerp(ring, 0.96, 1.04)}, BorderWidth: 1, BorderColor: core.ColorDanger},
		StyleFunc: func() core.Style { return core.Style{Background: tints.Danger()} },
	}
	ringView.PointerEvents = core.PointerEventsNone
	return Card{Title: tr.GestHitSlop(), Description: Hint(cx, tr.GestA12PtDotThat(), tr.GestA12PtDotThat2()), Actions: []core.Node{
		core.Dynamic(func(*core.Scope) core.Node {
			t := ToneNeutral
			if taps.Get() > 0 {
				t = ToneAccent
			}
			return ui.Badge{Text: tr.GestTaps(taps.Get()), Variant: t.Badge()}
		}),
	}, Children: []core.Node{
		core.View{
			StyleFunc: centered(cx, 140),
			Children: []core.Node{
				dots(cx),
				ringView,
				ui.Press{HitSlop: 30, Scale: 0.8, OnPress: func() { taps.Update(func(n int) int { return n + 1 }) }, Label: tr.GestTinyDot(), Children: []core.Node{
					core.View{
						Style:     core.Style{Width: core.Pt(12), Height: core.Pt(12), CornerRadius: 6, Background: core.ColorDanger},
						StyleFunc: func() core.Style { return core.Style{Shadows: knobShadows(cx)} },
					},
				}},
			},
		},
		APILine{Label: Hint(cx, tr.GestTheDashedRingIsThe(), tr.GestTheDashedRingIsThe2()), Names: "HitSlop: All(30)"},
	}}
}

// pointerEventsCard is an overlay that lets taps through to the button
// under it.
func pointerEventsCard(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	tints := ui.TintsOf(cx)
	through := core.NewSignal(cx, 0)
	warn := colors.Warn
	hatch := func() core.Color { return ui.Alpha(warn(), 0.28) }
	band := core.VStack(
		core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0)},
		core.Canvas{Style: core.Style{FlexGrow: 1}, Draw: func(d *core.Drawing, size core.Size) {
			w, h := float32(size.Width), float32(size.Height)
			// A hatched band across the middle, framed with dashes.
			d.Save().BeginPath().Rect(w*0.18, 0, w*0.64, h).Clip()
			d.SetStrokeColor(hatch()).SetLineWidth(1).BeginPath()
			for i := -h; i < w; i += 8 {
				d.MoveTo(i, h).LineTo(i+h, 0)
			}
			d.Stroke().Restore()
			d.SetLineDash(4, 4).SetStrokeColor(warn()).BeginPath().RoundRect(w*0.18+0.5, 0.5, w*0.64-1, h-1, 10).Stroke()
		}},
	)
	band.PointerEvents = core.PointerEventsNone
	return Card{Title: tr.GestPointerEvents(), Description: Hint(cx, tr.GestAnOverlayThatLetsTaps(), tr.GestAnOverlayThatLetsClicks()), Actions: []core.Node{ui.Badge{TextFunc: func() string { return itoa(through.Get()) }, Variant: ui.BadgeSuccess}}, Children: []core.Node{
		core.VStack(
			core.Style{Height: core.Pt(88)},
			ui.Press{OnPress: func() { through.Update(func(n int) int { return n + 1 }) }, Scale: 0.98, Label: tr.GestButtonUnderAnOverlay(), Style: core.Style{FlexGrow: 1}, Children: []core.Node{
				core.View{
					Style:     core.Style{FlexGrow: 1, CornerRadius: ui.RadiusControl, BorderCurve: core.BorderCurveContinuous, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, BorderWidth: 1, BorderColor: core.ColorSuccess},
					StyleFunc: func() core.Style { return core.Style{Background: tints.Up()} },
					Children: []core.Node{
						core.Text{Content: tr.GestButtonUnderAnOverlay(), Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold, Color: core.ColorSuccess}},
					},
				},
			}},
			band,
		),
		APILine{Label: Hint(cx, tr.GestTapsOnTheHatchedBand(), tr.GestClicksOnTheHatchedBand()), Names: "PointerEventsNone"},
	}}
}

// hover is the mouse over a view: it comes in, moves and leaves.
func hover(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	over := core.NewSignal(cx, false)
	at := core.NewSignal(cx, core.Point{})
	hoverBg := core.Style{Background: core.ColorSurface}
	return Card{Title: tr.GestHover(), Description: Hint(cx, tr.GestAPointerOverAView(), tr.GestTheMouseOverAView()), Actions: []core.Node{
		core.Dynamic(func(*core.Scope) core.Node {
			if over.Get() {
				return ui.Badge{Text: tr.GestOver(), Variant: ui.BadgeAccent}
			}
			return ui.Badge{Text: tr.GestAway()}
		}),
	}, Children: []core.Node{
		core.View{
			TestID:       "hover-pad",
			OnMouseEnter: func(core.MouseEvent) { over.Set(true) },
			OnMouseLeave: func(core.MouseEvent) { over.Set(false) },
			OnMouseMove:  func(e core.MouseEvent) { at.Set(e.Position) },
			StyleFunc: func() core.Style {
				return stage(cx, 100).Merge(core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Hover: &hoverBg})
			},
			Children: []core.Node{
				core.Text{ContentFunc: func() string {
					if !over.Get() {
						return tr.GestPointerAway()
					}
					p := at.Get()
					return tr.GestPointerAt(fmt.Sprintf("%.0f, %.0f", p.X, p.Y))
				}, Style: core.Style{FontSize: 13, Color: core.ColorTextMuted}},
			},
		},
		APILine{Label: tr.GestInMoveAndOut(), Names: "OnMouseEnter · OnMouseMove · OnMouseLeave"},
	}}
}

// fileDrop is files dragged in from other apps, on desktops and the web.
func fileDrop(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	tints := ui.TintsOf(cx)
	over := core.NewSignal(cx, false)
	dropped := core.NewSignalFunc(cx, []string(nil), slices.Equal)
	return Card{Title: tr.GestDroppedFiles(), Description: tr.GestFilesDraggedInFromOther(), Actions: []core.Node{ui.Badge{TextFunc: func() string { return tr.GestFiles(len(dropped.Get())) }}}, Children: []core.Node{
		core.View{
			TestID:          "drop-zone",
			Label:           tr.GestDropFilesHere(),
			OnFileDragEnter: func() { over.Set(true) },
			OnFileDragLeave: func() { over.Set(false) },
			OnFileDrop:      func(uris []string) { over.Set(false); dropped.Set(uris) },
			StyleFunc: func() core.Style {
				s := stage(cx, 120).Merge(core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, BorderWidth: 2, BorderStyle: core.BorderDashed})
				if over.Get() {
					s.BorderColor = core.ColorAccent
					s.Background = tints.Accent()
				}
				return s
			},
			Children: []core.Node{
				core.Text{ContentFunc: func() string {
					if over.Get() {
						return tr.GestReleaseToDrop()
					}
					return Hint(cx, tr.GestDesktopsAndTheWebTake(), tr.GestDropFilesHere())
				}, Style: core.Style{FontSize: 13, Color: core.ColorTextMuted}},
			},
		},
		core.Text{ContentFunc: func() string {
			uris := dropped.Get()
			if len(uris) == 0 {
				return tr.GestNothingDroppedYet()
			}
			names := make([]string, len(uris))
			for i, u := range uris {
				names[i] = fileName(u)
			}
			return strings.Join(names, ", ")
		}, TestID: "dropped", Style: core.Style{FontSize: 13, Color: core.ColorTextMuted}},
		APILine{Label: tr.GestOnTheWebBlobUrls(), Names: "OnFileDrop"},
	}}
}

// fileName is the name a dropped file's URL gives it.
func fileName(uri string) string {
	u, err := url.Parse(uri)
	if err != nil {
		return uri
	}
	if u.Fragment != "" {
		return u.Fragment
	}
	return path.Base(u.Path)
}

// accessibleRows are elements labelled for VoiceOver and TalkBack.
func accessibleRows(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	fin := ui.FinOf(cx)
	last := core.NewSignal(cx, "")
	items := []struct {
		label, hint string
		icon        func() *core.SVG
	}{{tr.GestPlay(), tr.GestStartsTheSong(), lucide.Play}, {tr.GestLike(), tr.GestAddsToFavorites(), lucide.Star}, {tr.GestNotify(), tr.GestTurnsOnAlerts(), lucide.Bell}}
	var rows []core.Node
	for i, it := range items {
		row := core.View{
			Role:    core.RoleButton,
			Label:   it.label,
			OnPress: func(core.PressEvent) { last.Set(it.label) },
			Children: []core.Node{
				Row{First: i == 0, Children: []core.Node{
					core.Dynamic(func(*core.Scope) core.Node {
						if last.Get() == it.label {
							return core.View{
								Style:     core.Style{Width: core.Pt(34), Height: core.Pt(34), CornerRadius: 10, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, BorderWidth: 1, BorderColor: core.ColorBorder, Background: ui.ColorRaised},
								StyleFunc: func() core.Style { return fin.Raised().Style() },
								Children: []core.Node{
									core.Icon{SVGFunc: it.icon, Style: core.Style{Width: core.Pt(17), Height: core.Pt(17), Color: core.ColorAccent}},
								},
							}
						}
						return IconTile{Icon: it.icon, Size: 34}
					}),
					core.VStack(
						core.Style{FlexGrow: 1, Gap: 1},
						core.Text{Content: it.label, Style: core.Style{FontSize: 13, Color: core.ColorText}},
						core.Text{Content: it.hint, Style: core.Style{FontSize: 12, Color: core.ColorTextMuted}},
					),
					core.Text{Content: "button", Style: core.Style{FontSize: 11, FontFamily: ui.Mono, Color: ui.ColorFaint}},
				}},
			},
		}
		row.Accessible = true
		row.Hint = it.hint
		rows = append(rows, row)
	}
	return Card{Title: tr.GestAccessibility(), Description: tr.GestRolesLabelsAndHintsFor(), Actions: []core.Node{
		core.Dynamic(func(*core.Scope) core.Node {
			if l := last.Get(); l != "" {
				return ui.Badge{Text: l, Variant: ui.BadgeAccent}
			}
			return core.Group{}
		}),
	}, Children: rows}
}

// gesturesDemo is the platform's gestures: pans, pinches and rotations
// moving values on its main thread, the touch responder, raw touches,
// press events, hit slop, pointer events, hover and dropped files.
func gesturesDemo(cx *core.Scope) core.Node {
	return demoPage(cx, pageProps{}, transformable, ball, hover, touchPad, pressEvents, hitSlop, pointerEventsCard, fileDrop, accessibleRows)
}

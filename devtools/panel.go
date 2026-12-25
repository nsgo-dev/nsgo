//go:build !nsgo_release || nsgodev || nsgoautomation || nsgotest || nsgodevtools

package devtools

import (
	"fmt"
	"runtime"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/devtools/locales"
	idev "github.com/nsgo-dev/nsgo/internal/devtools"
)

const (
	dockElements = "elements"
	dockState    = "state"
	dockProfiler = "profiler"
	dockCausal   = "causal"
	dockLogs     = "logs"

	cmdTogglePick      = "devtools:toggle-pick"
	cmdToggleHighlight = "devtools:toggle-highlight"
	cmdToggleLayout    = "devtools:toggle-layout"
	cmdClearLogs       = "devtools:clear-logs"
	cmdClearCommits    = "devtools:clear-commits"
	cmdToggleDock      = "devtools:toggle-dock"
)

type panelPalette struct {
	bg           core.Color
	rail         core.Color
	surface      core.Color
	surfaceHover core.Color
	surfacePress core.Color
	border       core.Color
	borderStrong core.Color
	text         core.Color
	textSub      core.Color
	muted        core.Color
	faint        core.Color
	accent       core.Color
	accentSoft   core.Color
	accentText   core.Color
	syntaxTag    core.Color
	syntaxID     core.Color
	syntaxStr    core.Color
	syntaxNum    core.Color
	warn         core.Color
	warnSoft     core.Color
	danger       core.Color
	dangerSoft   core.Color
	success      core.Color
	successSoft  core.Color
	kbdBg        core.Color
	kbdBorder    core.Color
	pillBg       core.Color
	pillBorder   core.Color
	pillHover    core.Color
	pillText     core.Color
	pillMuted    core.Color
}

func paletteFor(dark bool) panelPalette {
	if dark {
		return panelPalette{
			bg:           core.RGB(0x111214),
			rail:         core.RGB(0x0c0d0f),
			surface:      core.RGB(0x18191c),
			surfaceHover: core.RGBA(0xffffff, 0.06),
			surfacePress: core.RGBA(0xffffff, 0.10),
			border:       core.RGBA(0xffffff, 0.08),
			borderStrong: core.RGBA(0xffffff, 0.14),
			text:         core.RGB(0xf4f4f5),
			textSub:      core.RGB(0xa1a1aa),
			muted:        core.RGB(0x71717a),
			faint:        core.RGB(0x52525b),
			accent:       core.RGB(0x7c86f5),
			accentSoft:   core.RGBA(0x7c86f5, 0.16),
			accentText:   core.RGB(0xa5b4fc),
			syntaxTag:    core.RGB(0xc084fc),
			syntaxID:     core.RGB(0x38bdf8),
			syntaxStr:    core.RGB(0x34d399),
			syntaxNum:    core.RGB(0xfbbf24),
			warn:         core.RGB(0xf59e0b),
			warnSoft:     core.RGBA(0xf59e0b, 0.14),
			danger:       core.RGB(0xf87171),
			dangerSoft:   core.RGBA(0xf87171, 0.14),
			success:      core.RGB(0x34d399),
			successSoft:  core.RGBA(0x34d399, 0.14),
			kbdBg:        core.RGB(0x1c1d21),
			kbdBorder:    core.RGBA(0xffffff, 0.14),
			pillBg:       core.RGBA(0x16171b, 0.96),
			pillBorder:   core.RGBA(0xffffff, 0.14),
			pillHover:    core.RGBA(0xffffff, 0.10),
			pillText:     core.RGB(0xf4f4f5),
			pillMuted:    core.RGB(0xa1a1aa),
		}
	}
	return panelPalette{
		bg:           core.RGB(0xffffff),
		rail:         core.RGB(0xfafafa),
		surface:      core.RGB(0xf4f4f5),
		surfaceHover: core.RGBA(0x09090b, 0.045),
		surfacePress: core.RGBA(0x09090b, 0.08),
		border:       core.RGBA(0x09090b, 0.075),
		borderStrong: core.RGBA(0x09090b, 0.13),
		text:         core.RGB(0x09090b),
		textSub:      core.RGB(0x52525b),
		muted:        core.RGB(0x71717a),
		faint:        core.RGB(0xa1a1aa),
		accent:       core.RGB(0x5e6ad2),
		accentSoft:   core.RGBA(0x5e6ad2, 0.11),
		accentText:   core.RGB(0x434ec0),
		syntaxTag:    core.RGB(0x7c3aed),
		syntaxID:     core.RGB(0x0284c7),
		syntaxStr:    core.RGB(0x047857),
		syntaxNum:    core.RGB(0xb45309),
		warn:         core.RGB(0xd97706),
		warnSoft:     core.RGBA(0xd97706, 0.11),
		danger:       core.RGB(0xdc2626),
		dangerSoft:   core.RGBA(0xdc2626, 0.10),
		success:      core.RGB(0x059669),
		successSoft:  core.RGBA(0x059669, 0.10),
		kbdBg:        core.RGB(0xf4f4f5),
		kbdBorder:    core.RGBA(0x09090b, 0.12),
		pillBg:       core.RGBA(0x111215, 0.95),
		pillBorder:   core.RGBA(0xffffff, 0.12),
		pillHover:    core.RGBA(0xffffff, 0.10),
		pillText:     core.RGB(0xf4f4f5),
		pillMuted:    core.RGB(0xa1a1aa),
	}
}

func panelShadows(dark bool) []core.BoxShadow {
	if dark {
		return []core.BoxShadow{
			{Offset: core.Point{Y: 16}, Blur: 40, Color: core.RGBA(0x000000, 0.55)},
			{Offset: core.Point{Y: 2}, Blur: 8, Color: core.RGBA(0x000000, 0.35)},
		}
	}
	return []core.BoxShadow{
		{Offset: core.Point{Y: 12}, Blur: 32, Color: core.RGBA(0x09090b, 0.12)},
		{Offset: core.Point{Y: 2}, Blur: 6, Color: core.RGBA(0x09090b, 0.06)},
	}
}

func pillShadows() []core.BoxShadow {
	return []core.BoxShadow{
		{Offset: core.Point{Y: 8}, Blur: 24, Color: core.RGBA(0x000000, 0.28)},
		{Offset: core.Point{Y: 1}, Blur: 4, Color: core.RGBA(0x000000, 0.16)},
	}
}

type panelState struct {
	self idev.Surface

	snap            *core.Signal[storeSnapshot]
	logs            *core.Signal[[]logEntry]
	commits         *core.Signal[[]commitEntry]
	shortcuts       *core.Signal[shortcutBindings]
	activeDock      *core.Signal[string]
	targetSurf      *core.Signal[idev.Surface]
	paletteQuery    *core.Signal[string]
	elements        *core.Signal[*idev.Node]
	selectedID      *core.Signal[uint32]
	elemFilter      *core.Signal[string]
	owners          *core.Signal[*idev.Owner]
	stateFilter     *core.Signal[string]
	editSigID       *core.Signal[uint64]
	editDraft       *core.Signal[string]
	editErr         *core.Signal[string]
	hot             *core.Signal[[]idev.Computation]
	profilerCurrent *core.Signal[bool]
	causalAvail     *core.Signal[bool]
	triggers        *core.Signal[[]indexedTrigger]
	disposals       *core.Signal[[]idev.DisposalRecord]
	logLevel        *core.Signal[int]
	logFilter       *core.Signal[string]
}

func (ps *panelState) target() idev.Surface {
	if s := ps.targetSurf.GetUntracked(); s != nil {
		snap := ps.snap.GetUntracked()
		if slices.Contains(snap.surfaces, s) {
			return s
		}
	}
	return ps.self
}

func (ps *panelState) currentTarget() idev.Surface {
	if s := ps.targetSurf.Get(); s != nil {
		snap := ps.snap.Get()
		if slices.Contains(snap.surfaces, s) {
			return s
		}
	}
	return ps.self
}

func (ps *panelState) runOnTarget(fn func(target idev.Surface)) {
	t := ps.target()
	if t == nil {
		return
	}
	if t == ps.self {
		fn(t)
		return
	}
	t.Post(func() { fn(t) })
}

func (ps *panelState) postSelf(fn func()) {
	ps.self.Post(fn)
}

func (ps *panelState) refreshActive() {
	dock := ps.snap.GetUntracked().activeDock
	switch dock {
	case dockElements:
		ps.refreshElements()
	case dockState:
		ps.refreshState()
	case dockProfiler:
		ps.refreshProfiler()
	case dockCausal:
		ps.refreshCausal()
	}
}

func (ps *panelState) refreshElements() {
	ps.runOnTarget(func(t idev.Surface) {
		tree := t.Elements()
		if t == ps.self {
			ps.elements.Set(&tree)
			return
		}
		ps.postSelf(func() { ps.elements.Set(&tree) })
	})
}

func (ps *panelState) refreshState() {
	ps.runOnTarget(func(t idev.Surface) {
		tree := t.Owners()
		if t == ps.self {
			ps.owners.Set(&tree)
			return
		}
		ps.postSelf(func() { ps.owners.Set(&tree) })
	})
}

func (ps *panelState) refreshProfiler() {
	ps.runOnTarget(func(t idev.Surface) {
		hot := t.Hot(20)
		if t == ps.self {
			ps.hot.Set(hot)
			return
		}
		ps.postSelf(func() { ps.hot.Set(hot) })
	})
}

func (ps *panelState) refreshCausal() {
	ps.runOnTarget(func(t idev.Surface) {
		cs, ok := t.(idev.CausalSurface)
		if !ok {
			if t == ps.self {
				ps.causalAvail.Set(false)
				return
			}
			ps.postSelf(func() { ps.causalAvail.Set(false) })
			return
		}
		tr := cs.Triggers(60)
		indexed := make([]indexedTrigger, len(tr))
		for i, r := range tr {
			indexed[i] = indexedTrigger{idx: i, run: r}
		}
		disp := cs.Disposals(60)
		apply := func() {
			ps.causalAvail.Set(true)
			ps.triggers.Set(indexed)
			ps.disposals.Set(disp)
		}
		if t == ps.self {
			apply()
			return
		}
		ps.postSelf(apply)
	})
}

func (ps *panelState) selectNode(id uint32) {
	ps.selectedID.Set(id)
	store.inspect(ps.target(), id)
}

func (ps *panelState) startPick() {
	store.setPick(!ps.snap.GetUntracked().picking)
}

func (ps *panelState) applySignalEdit(id uint64, val string) {
	ps.runOnTarget(func(t idev.Surface) {
		err := t.Set(id, val)
		var owners idev.Owner
		if err == nil {
			owners = t.Owners()
		}
		finish := func() {
			if err != nil {
				ps.editErr.Set(err.Error())
				return
			}
			ps.editErr.Set("")
			ps.editSigID.Set(0)
			ps.owners.Set(&owners)
		}
		if t == ps.self {
			finish()
			return
		}
		ps.postSelf(finish)
	})
}

func renderPanelRoot(cx *core.Scope, surf idev.Surface) core.Node {
	store.registerSurface(surf)

	initial := store.snapshot()
	ps := &panelState{
		self:            surf,
		snap:            core.NewSignalFunc(cx, initial, nil),
		logs:            core.NewSignalFunc(cx, store.logsSnapshot(), nil),
		commits:         core.NewSignalFunc(cx, store.commitsSnapshot(), nil),
		shortcuts:       core.NewSignalFunc(cx, extractShortcuts(initial), equalShortcuts),
		activeDock:      core.NewSignal(cx, initial.activeDock),
		targetSurf:      core.NewSignal(cx, surf),
		paletteQuery:    core.NewSignal(cx, ""),
		elements:        core.NewSignalFunc[*idev.Node](cx, nil, nil),
		selectedID:      core.NewSignal(cx, uint32(0)),
		elemFilter:      core.NewSignal(cx, ""),
		owners:          core.NewSignalFunc[*idev.Owner](cx, nil, nil),
		stateFilter:     core.NewSignal(cx, ""),
		editSigID:       core.NewSignal(cx, uint64(0)),
		editDraft:       core.NewSignal(cx, ""),
		editErr:         core.NewSignal(cx, ""),
		hot:             core.NewSignalFunc[[]idev.Computation](cx, nil, nil),
		profilerCurrent: core.NewSignal(cx, false),
		causalAvail:     core.NewSignal(cx, true),
		triggers:        core.NewSignalFunc[[]indexedTrigger](cx, nil, nil),
		disposals:       core.NewSignalFunc[[]idev.DisposalRecord](cx, nil, nil),
		logLevel:        core.NewSignal(cx, -1),
		logFilter:       core.NewSignal(cx, ""),
	}

	unsub := store.subscribe(surf,
		func() {
			prev := ps.snap.GetUntracked()
			next := store.snapshot()
			ps.snap.Set(next)
			ps.shortcuts.Set(extractShortcuts(next))
			if ps.activeDock.GetUntracked() != next.activeDock {
				ps.activeDock.Set(next.activeDock)
			}
			if next.pickSeq != prev.pickSeq && next.pickedSurface != nil {
				ps.targetSurf.Set(next.pickedSurface)
				ps.selectedID.Set(next.pickedNodeID)
				ps.refreshElements()
			} else if next.open && (!prev.open || prev.activeDock != next.activeDock) {
				ps.refreshActive()
			}
			if next.open && !prev.open {
				ps.commits.Set(store.commitsSnapshot())
			}
			if !next.open && prev.open {
				ps.selectNode(0)
			}
		},
		func() {
			ps.logs.Set(store.logsSnapshot())
		},
		func() {
			ps.commits.Set(store.commitsSnapshot())
		},
	)
	cx.Cleanup(unsub)

	// Defer the initial snapshot until after the app's own root view finishes mounting.
	if ps.snap.GetUntracked().open {
		ps.postSelf(ps.refreshActive)
	}

	return core.View{
		PointerEvents: core.PointerEventsBoxNone,
		Style: core.Style{
			Position: core.Absolute,
			Left:     core.Pt(0),
			Top:      core.Pt(0),
			Width:    core.Pct(100),
			Height:   core.Pct(100),
		},
		Children: []core.Node{
			bindShortcutsNode(ps),
			core.Show{
				When: func() bool { return ps.snap.Get().picking },
				Then: func(cx *core.Scope) core.Node {
					cx.OnKeyWith("escape", core.KeyOptions{OverModals: true}, func() {
						store.setPick(false)
					})
					return core.Group{}
				},
			},
			core.Show{
				When: func() bool {
					s := ps.snap.Get()
					return s.open && !s.picking
				},
				Then: func(cx *core.Scope) core.Node {
					return renderDebugPanel(cx, ps)
				},
			},
			core.Show{
				When: func() bool {
					s := ps.snap.Get()
					if s.picking {
						return true
					}
					if s.open {
						return false
					}
					return s.cfg.visibility == VisibilityNormal || s.revealed
				},
				Then: func(cx *core.Scope) core.Node {
					return renderFloatingDockPill(cx, ps)
				},
			},
		},
	}
}

type cmdBinding struct {
	id       string
	shortcut string
}

type shortcutBindings struct {
	panel   string
	palette string
	cmds    []cmdBinding
}

func extractShortcuts(s storeSnapshot) shortcutBindings {
	b := shortcutBindings{
		panel:   s.cfg.shortcut,
		palette: s.cfg.paletteShortcut,
	}
	var walk func(cmds []Command)
	walk = func(cmds []Command) {
		for _, c := range cmds {
			if c.Shortcut != "" && c.Run != nil {
				b.cmds = append(b.cmds, cmdBinding{id: c.ID, shortcut: c.Shortcut})
			}
			if len(c.Children) > 0 {
				walk(c.Children)
			}
		}
	}
	walk(s.commands)
	return b
}

func equalShortcuts(a, b shortcutBindings) bool {
	if a.panel != b.panel || a.palette != b.palette || len(a.cmds) != len(b.cmds) {
		return false
	}
	for i := range a.cmds {
		if a.cmds[i] != b.cmds[i] {
			return false
		}
	}
	return true
}

func bindShortcutsNode(ps *panelState) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		b := ps.shortcuts.Get()
		if b.panel != "" {
			cx.OnKeyWith(b.panel, core.KeyOptions{OverModals: true}, func() {
				Toggle()
			})
		}
		if b.palette != "" {
			cx.OnKeyWith(b.palette, core.KeyOptions{OverModals: true}, func() {
				OpenCommandPalette()
			})
		}
		for _, c := range b.cmds {
			id := c.id
			cx.OnKeyWith(c.shortcut, core.KeyOptions{OverModals: true, YieldsToMenu: true}, func() {
				ExecuteCommand(id)
			})
		}
		return core.Group{}
	})
}

// renderFloatingDockPill renders the collapsed Devframe-style floating pill at
// the bottom edge with quick toggles for opening the panel, Pick, Layout and
// the command palette.
func renderFloatingDockPill(cx *core.Scope, ps *panelState) core.Node {
	return core.View{
		PointerEvents: core.PointerEventsBoxNone,
		StyleFunc: func() core.Style {
			safe := cx.Env().SafeArea()
			return core.Style{
				Position:       core.Absolute,
				Left:           core.Pt(safe.Left + 8),
				Right:          core.Pt(safe.Right + 8),
				Bottom:         core.Pt(safe.Bottom + 14),
				Direction:      core.Row,
				JustifyContent: core.JustifyCenter,
			}
		},
		Children: []core.Node{
			core.View{
				TestID: "nsgo-devtools-pill",
				StyleFunc: func() core.Style {
					pal := paletteFor(cx.Env().Dark())
					return core.Style{
						Direction:    core.Row,
						AlignItems:   core.AlignCenter,
						Gap:          2,
						Padding:      core.Edges{Top: 4, Bottom: 4, Left: 6, Right: 6},
						CornerRadius: 999,
						BorderCurve:  core.BorderCurveContinuous,
						Background:   pal.pillBg,
						BorderWidth:  1,
						BorderColor:  pal.pillBorder,
						Shadows:      pillShadows(),
					}
				},
				Children: []core.Node{
					core.View{
						TestID: "nsgo-devtools-fab",
						Role:   core.RoleButton,
						StyleFunc: func() core.Style {
							pal := paletteFor(cx.Env().Dark())
							picking := ps.snap.Get().picking
							bg := core.Color(0)
							if picking {
								bg = pal.accent
							}
							return core.Style{
								Direction:    core.Row,
								AlignItems:   core.AlignCenter,
								Gap:          6,
								Padding:      core.Edges{Top: 5, Bottom: 5, Left: 9, Right: 9},
								CornerRadius: 999,
								Background:   bg,
								Hover:        &core.Style{Background: pal.pillHover},
							}
						},
						OnPress: func(core.PressEvent) {
							if ps.snap.GetUntracked().picking {
								store.setPick(false)
								return
							}
							Toggle()
						},
						Children: []core.Node{
							smallIcon(icoTerminal.get(), 13, func() core.Color {
								if ps.snap.Get().picking {
									return core.RGB(0xffffff)
								}
								return core.RGB(0x8b95ff)
							}),
							core.Text{
								ContentFunc: func() string {
									m := locales.For(cx)
									if ps.snap.Get().picking {
										return m.Picking()
									}
									return m.ButtonLabel()
								},
								StyleFunc: func() core.Style {
									pal := paletteFor(cx.Env().Dark())
									return core.Style{
										Color:      pal.pillText,
										FontSize:   12,
										FontWeight: core.FontWeightMedium,
									}
								},
							},
							core.Show{
								When: func() bool {
									s := ps.snap.Get()
									return !s.picking && s.errorCount > 0
								},
								Then: func(cx *core.Scope) core.Node {
									return core.View{
										Style: core.Style{
											Padding:      core.Edges{Top: 1, Bottom: 1, Left: 5, Right: 5},
											CornerRadius: 999,
											Background:   core.RGB(0xef4444),
										},
										Children: []core.Node{
											core.Text{
												ContentFunc: func() string {
													return fmt.Sprintf("%d", ps.snap.Get().errorCount)
												},
												Style: core.Style{
													Color:       core.RGB(0xffffff),
													FontSize:    10,
													FontWeight:  core.FontWeightSemibold,
													FontVariant: core.FontTabularNums,
												},
											},
										},
									}
								},
							},
						},
					},
					core.Show{
						When: func() bool { return !ps.snap.Get().picking },
						Then: func(cx *core.Scope) core.Node {
							return core.Group{
								core.View{
									Style: core.Style{
										Width:      core.Pt(1),
										Height:     core.Pt(14),
										Margin:     core.Edges{Left: 2, Right: 2},
										Background: core.RGBA(0xffffff, 0.14),
									},
								},
								pillAction(cx, "nsgo-devtools-pill-pick", icoPick.get(), func() string { return locales.For(cx).Pick() }, func() bool { return ps.snap.Get().picking }, ps.startPick),
								pillAction(cx, "nsgo-devtools-pill-layout", icoLayout.get(), func() string { return locales.For(cx).Layout() }, func() bool { return ps.snap.Get().layout }, func() {
									store.setLayout(!ps.snap.GetUntracked().layout)
								}),
								pillAction(cx, "nsgo-devtools-pill-palette", nil, func() string { return "⌘K" }, func() bool { return false }, OpenCommandPalette),
							}
						},
					},
				},
			},
		},
	}
}

func pillAction(cx *core.Scope, testID string, icon *core.SVG, label func() string, active func() bool, onPress func()) core.Node {
	return core.View{
		TestID: testID,
		Role:   core.RoleButton,
		StyleFunc: func() core.Style {
			pal := paletteFor(cx.Env().Dark())
			bg := core.Color(0)
			if active != nil && active() {
				bg = pal.accent
			}
			return core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Gap:          5,
				Padding:      core.Edges{Top: 5, Bottom: 5, Left: 9, Right: 9},
				CornerRadius: 999,
				Background:   bg,
				Hover:        &core.Style{Background: pal.pillHover},
			}
		},
		OnPress: func(core.PressEvent) {
			if onPress != nil {
				onPress()
			}
		},
		Children: []core.Node{
			core.Show{
				When: func() bool { return icon != nil },
				Then: func(cx *core.Scope) core.Node {
					return smallIcon(icon, 12, func() core.Color {
						pal := paletteFor(cx.Env().Dark())
						if active != nil && active() {
							return core.RGB(0xffffff)
						}
						return pal.pillMuted
					})
				},
			},
			core.Text{
				ContentFunc: label,
				StyleFunc: func() core.Style {
					pal := paletteFor(cx.Env().Dark())
					col := pal.pillMuted
					if active != nil && active() {
						col = core.RGB(0xffffff)
					}
					return core.Style{Color: col, FontSize: 11.5, FontWeight: core.FontWeightMedium}
				},
			},
		},
	}
}

func renderDebugPanel(cx *core.Scope, ps *panelState) core.Node {
	return core.View{
		TestID: "nsgo-devtools-panel",
		StyleFunc: func() core.Style {
			dark := cx.Env().Dark()
			pal := paletteFor(dark)
			win := cx.Env().Window()
			safe := cx.Env().SafeArea()
			s := ps.snap.Get()
			wide := win.Width >= 680
			bottom := !wide || s.dockBottom

			base := core.Style{
				Position:     core.Absolute,
				Direction:    core.Column,
				Background:   pal.bg,
				BorderWidth:  1,
				BorderColor:  pal.borderStrong,
				CornerRadius: 12,
				BorderCurve:  core.BorderCurveContinuous,
				Shadows:      panelShadows(dark),
			}
			if bottom {
				base.Left = core.Pt(safe.Left + 10)
				base.Right = core.Pt(safe.Right + 10)
				base.Bottom = core.Pt(safe.Bottom + 10)
				h := win.Height * 0.56
				if h < 260 {
					h = 260
				}
				if win.Height > 0 && h > win.Height-safe.Top-safe.Bottom-24 {
					h = max(win.Height-safe.Top-safe.Bottom-24, 160)
				}
				base.Height = core.Pt(h)
			} else {
				w := min(max(win.Width*0.50, 484), 660)
				base.Top = core.Pt(safe.Top + 10)
				base.Right = core.Pt(safe.Right + 10)
				base.Bottom = core.Pt(safe.Bottom + 10)
				base.Width = core.Pt(w)
			}
			return base
		},
		Children: []core.Node{
			// Inner rounded clip wrapper keeps outer drop shadow unclipped while clipping header & rail corners.
			core.View{
				Style: core.Style{
					FlexGrow:     1,
					MinHeight:    core.Pt(0),
					Direction:    core.Column,
					CornerRadius: 11,
					BorderCurve:  core.BorderCurveContinuous,
					Overflow:     core.Hidden,
				},
				Children: []core.Node{
					renderPanelHeader(cx, ps),
					renderMessageFeed(cx, ps),
					core.Show{
						When: func() bool { return ps.snap.Get().paletteOpen },
						Then: func(cx *core.Scope) core.Node {
							return renderCommandPalette(cx, ps)
						},
						Else: func(cx *core.Scope) core.Node {
							return renderHubBody(cx, ps)
						},
					},
				},
			},
		},
	}
}

func renderHubBody(cx *core.Scope, ps *panelState) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		wide := cx.Env().Window().Width >= 680
		if wide {
			return core.View{
				Style: core.Style{
					FlexGrow:  1,
					MinHeight: core.Pt(0),
					Direction: core.Row,
				},
				Children: []core.Node{
					renderDockRail(cx, ps),
					core.View{
						Style: core.Style{
							FlexGrow:  1,
							MinWidth:  core.Pt(0),
							MinHeight: core.Pt(0),
							Direction: core.Column,
						},
						Children: []core.Node{renderActiveDock(cx, ps)},
					},
				},
			}
		}
		return core.View{
			Style: core.Style{
				FlexGrow:  1,
				MinHeight: core.Pt(0),
				Direction: core.Column,
			},
			Children: []core.Node{
				renderDockStrip(cx, ps),
				core.View{
					Style: core.Style{
						FlexGrow:  1,
						MinHeight: core.Pt(0),
						Direction: core.Column,
					},
					Children: []core.Node{renderActiveDock(cx, ps)},
				},
			},
		}
	})
}

func renderPanelHeader(cx *core.Scope, ps *panelState) core.Node {
	return core.View{
		StyleFunc: func() core.Style {
			pal := paletteFor(cx.Env().Dark())
			return core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Height:         core.Pt(40),
				FlexShrink:     core.NoShrink,
				Padding:        core.Edges{Left: 12, Right: 8},
				Background:     pal.rail,
				BorderColors:   core.EdgeColors{Bottom: pal.border},
				Borders:        core.Edges{Bottom: 1},
			}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 7},
				Children: []core.Node{
					smallIcon(icoTerminal.get(), 14, func() core.Color { return paletteFor(cx.Env().Dark()).accent }),
					core.Text{
						ContentFunc: func() string { return locales.For(cx).Title() },
						StyleFunc: func() core.Style {
							pal := paletteFor(cx.Env().Dark())
							return core.Style{
								Color:         pal.text,
								FontSize:      12.5,
								FontWeight:    core.FontWeightSemibold,
								LetterSpacing: -0.2,
							}
						},
					},
					core.Show{
						When: func() bool { return len(ps.snap.Get().surfaces) > 1 },
						Then: func(cx *core.Scope) core.Node {
							return chipButton(cx, "nsgo-devtools-window", func() string {
								s := ps.snap.Get()
								cur := ps.currentTarget()
								idx := max(slices.Index(s.surfaces, cur), 0)
								return locales.For(cx).WindowLabel(idx + 1)
							}, func() bool { return false }, func() {
								s := ps.snap.GetUntracked()
								if len(s.surfaces) < 2 {
									return
								}
								cur := ps.target()
								idx := slices.Index(s.surfaces, cur)
								next := s.surfaces[(idx+1)%len(s.surfaces)]
								ps.selectNode(0)
								ps.targetSurf.Set(next)
								ps.refreshActive()
							})
						},
					},
				},
			},
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 2},
				Children: []core.Node{
					iconButton(cx, "nsgo-devtools-pick", icoPick.get(), func() string {
						m := locales.For(cx)
						if ps.snap.Get().picking {
							return m.Picking()
						}
						return m.Pick()
					}, func() bool { return ps.snap.Get().picking }, ps.startPick),
					iconButton(cx, "nsgo-devtools-highlight", icoHighlight.get(), func() string {
						return locales.For(cx).Highlight()
					}, func() bool { return ps.snap.Get().highlight }, func() {
						store.setHighlight(!ps.snap.GetUntracked().highlight)
					}),
					iconButton(cx, "nsgo-devtools-layout", icoLayout.get(), func() string {
						return locales.For(cx).Layout()
					}, func() bool { return ps.snap.Get().layout }, func() {
						store.setLayout(!ps.snap.GetUntracked().layout)
					}),
					headerDivider(cx),
					paletteTriggerButton(cx, ps),
					core.Show{
						When: func() bool { return cx.Env().Window().Width >= 680 },
						Then: func(cx *core.Scope) core.Node {
							return iconButtonFunc(cx, "nsgo-devtools-dock", func() *core.SVG {
								if ps.snap.Get().dockBottom {
									return icoDockRight.get()
								}
								return icoDockBottom.get()
							}, func() string {
								m := locales.For(cx)
								if ps.snap.Get().dockBottom {
									return m.DockRight()
								}
								return m.DockBottom()
							}, nil, store.toggleDockBottom)
						},
					},
					iconButton(cx, "nsgo-devtools-close", icoClose.get(), func() string {
						return locales.For(cx).Close()
					}, nil, Close),
				},
			},
		},
	}
}

func headerDivider(cx *core.Scope) core.Node {
	return core.View{
		StyleFunc: func() core.Style {
			return core.Style{
				Width:      core.Pt(1),
				Height:     core.Pt(14),
				Margin:     core.Edges{Left: 3, Right: 3},
				Background: paletteFor(cx.Env().Dark()).borderStrong,
			}
		},
	}
}

func paletteTriggerButton(cx *core.Scope, ps *panelState) core.Node {
	return core.View{
		TestID:    "nsgo-devtools-palette-btn",
		Role:      core.RoleButton,
		LabelFunc: func() string { return locales.For(cx).Commands() },
		StyleFunc: func() core.Style {
			pal := paletteFor(cx.Env().Dark())
			active := ps.snap.Get().paletteOpen
			bg := pal.surface
			border := pal.border
			if active {
				bg = pal.accentSoft
				border = pal.accent
			}
			return core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Gap:          4,
				Height:       core.Pt(24),
				Padding:      core.Edges{Left: 7, Right: 7},
				Margin:       core.Edges{Right: 2},
				CornerRadius: 6,
				BorderCurve:  core.BorderCurveContinuous,
				Background:   bg,
				BorderWidth:  1,
				BorderColor:  border,
				Hover:        &core.Style{Background: pal.surfaceHover, BorderColor: pal.borderStrong},
			}
		},
		OnPress: func(core.PressEvent) {
			store.setPaletteOpen(!ps.snap.GetUntracked().paletteOpen)
		},
		Children: []core.Node{
			smallIcon(icoCommand.get(), 11, func() core.Color {
				pal := paletteFor(cx.Env().Dark())
				if ps.snap.Get().paletteOpen {
					return pal.accentText
				}
				return pal.muted
			}),
			core.Text{
				Content: "K",
				StyleFunc: func() core.Style {
					pal := paletteFor(cx.Env().Dark())
					col := pal.muted
					if ps.snap.Get().paletteOpen {
						col = pal.accentText
					}
					return core.Style{
						Color:      col,
						FontSize:   10.5,
						FontFamily: core.FontMonospace,
						FontWeight: core.FontWeightMedium,
					}
				},
			},
		},
	}
}

func renderMessageFeed(cx *core.Scope, ps *panelState) core.Node {
	return core.Show{
		When: func() bool { return len(ps.snap.Get().messages) > 0 },
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID: "nsgo-devtools-messages",
				StyleFunc: func() core.Style {
					pal := paletteFor(cx.Env().Dark())
					return core.Style{
						Direction:    core.Column,
						Gap:          4,
						Padding:      core.Edges{Top: 6, Bottom: 6, Left: 10, Right: 10},
						Background:   pal.rail,
						BorderColors: core.EdgeColors{Bottom: pal.border},
						Borders:      core.Edges{Bottom: 1},
					}
				},
				Children: []core.Node{
					core.Each(func() []messageEntry { return ps.snap.Get().messages }, func(m messageEntry) uint64 { return m.id }, func(cx *core.Scope, item func() messageEntry, _ func() int) core.Node {
						id := item().id
						return core.View{
							TestID: fmt.Sprintf("nsgo-devtools-message-%d", id),
							StyleFunc: func() core.Style {
								pal := paletteFor(cx.Env().Dark())
								bg := pal.accentSoft
								switch item().msg.Level {
								case LogWarn:
									bg = pal.warnSoft
								case LogError:
									bg = pal.dangerSoft
								}
								return core.Style{
									Direction:      core.Row,
									JustifyContent: core.JustifySpaceBetween,
									AlignItems:     core.AlignCenter,
									Gap:            8,
									Padding:        core.Edges{Top: 5, Bottom: 5, Left: 10, Right: 6},
									CornerRadius:   7,
									BorderCurve:    core.BorderCurveContinuous,
									Background:     bg,
								}
							},
							Children: []core.Node{
								core.Text{
									ContentFunc: func() string {
										m := item().msg
										if m.Title != "" && m.Text != "" {
											return m.Title + ": " + m.Text
										}
										if m.Title != "" {
											return m.Title
										}
										return m.Text
									},
									StyleFunc: func() core.Style {
										pal := paletteFor(cx.Env().Dark())
										return core.Style{Color: pal.text, FontSize: 11.5, FlexGrow: 1, FlexShrink: core.Shrink(1)}
									},
								},
								iconButton(cx, fmt.Sprintf("nsgo-devtools-message-dismiss-%d", id), icoClose.get(), func() string { return locales.For(cx).Close() }, nil, func() {
									store.dismissMessage(id)
								}),
							},
						}
					}),
				},
			}
		},
	}
}

type dockDescriptor struct {
	id       string
	title    string
	category DockCategory
	badge    string
}

func currentLanguage(cx *core.Scope) string {
	if lang := cx.Env().Language(); lang != "" {
		return lang
	}
	return cx.Env().Locale()
}

func allDocks(cx *core.Scope, s storeSnapshot) []dockDescriptor {
	m := locales.For(cx)
	lang := currentLanguage(cx)
	errBadge := ""
	if s.errorCount > 0 {
		errBadge = fmt.Sprintf("%d", s.errorCount)
	}
	list := []dockDescriptor{
		{id: dockElements, title: m.TabElements(), category: CategoryInspect},
		{id: dockState, title: m.TabState(), category: CategoryInspect},
		{id: dockProfiler, title: m.TabProfiler(), category: CategoryDebug},
		{id: dockCausal, title: m.TabCausal(), category: CategoryDebug},
		{id: dockLogs, title: m.TabLogs(), category: CategoryDebug, badge: errBadge},
	}
	for _, d := range s.docks {
		badge := ""
		if d.Badge != nil {
			badge = d.Badge()
		}
		cat := d.Category
		if cat == "" {
			cat = CategoryCustom
		}
		list = append(list, dockDescriptor{
			id:       d.ID,
			title:    resolveLocalizedTitle(d.Title, d.TitleLocales, lang),
			category: cat,
			badge:    badge,
		})
	}
	return list
}

func categoryLabel(cx *core.Scope, c DockCategory) string {
	m := locales.For(cx)
	switch c {
	case CategoryInspect:
		return m.CategoryInspect()
	case CategoryDebug:
		return m.CategoryDebug()
	case CategoryApp:
		return m.CategoryApp()
	default:
		return m.CategoryCustom()
	}
}

// renderDockRail renders the Devframe-style vertical grouped dock rail for wide viewports.
func renderDockRail(cx *core.Scope, ps *panelState) core.Node {
	categories := []DockCategory{CategoryInspect, CategoryDebug, CategoryApp, CategoryCustom}
	return core.Scroll{
		HideIndicator: true,
		StyleFunc: func() core.Style {
			pal := paletteFor(cx.Env().Dark())
			return core.Style{
				Width:        core.Pt(168),
				FlexShrink:   core.NoShrink,
				Background:   pal.rail,
				BorderColors: core.EdgeColors{Right: pal.border},
				Borders:      core.Edges{Right: 1},
			}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction: core.Column,
					Padding:   core.Edges{Top: 10, Bottom: 10, Left: 8, Right: 8},
					Gap:       14,
				},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						s := ps.snap.Get()
						docks := allDocks(cx, s)
						var groups []core.Node
						for _, cat := range categories {
							var inCat []dockDescriptor
							for _, d := range docks {
								if d.category == cat {
									inCat = append(inCat, d)
								}
							}
							if len(inCat) == 0 {
								continue
							}
							var rows []core.Node
							rows = append(rows, core.Text{
								Content: categoryLabel(cx, cat),
								StyleFunc: func() core.Style {
									pal := paletteFor(cx.Env().Dark())
									return core.Style{
										Color:         pal.faint,
										FontSize:      9.5,
										FontWeight:    core.FontWeightSemibold,
										LetterSpacing: 0.7,
										TextTransform: core.TextTransformUppercase,
										Padding:       core.Edges{Left: 8, Bottom: 3},
									}
								},
							})
							for _, d := range inCat {
								rows = append(rows, dockButton(cx, ps, d))
							}
							groups = append(groups, core.View{
								Style:    core.Style{Direction: core.Column, Gap: 2},
								Children: rows,
							})
						}
						return core.Group(groups)
					}),
				},
			},
		},
	}
}

// renderDockStrip renders a horizontal scrollable dock strip for narrow viewports.
func renderDockStrip(cx *core.Scope, ps *panelState) core.Node {
	return core.Scroll{
		Horizontal:    true,
		HideIndicator: true,
		StyleFunc: func() core.Style {
			pal := paletteFor(cx.Env().Dark())
			return core.Style{
				FlexShrink:   core.NoShrink,
				Background:   pal.rail,
				BorderColors: core.EdgeColors{Bottom: pal.border},
				Borders:      core.Edges{Bottom: 1},
			}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction: core.Row,
					Gap:       4,
					Padding:   core.Edges{Top: 6, Bottom: 6, Left: 8, Right: 8},
				},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						docks := allDocks(cx, ps.snap.Get())
						nodes := make([]core.Node, 0, len(docks))
						for _, d := range docks {
							nodes = append(nodes, dockButton(cx, ps, d))
						}
						return core.Group(nodes)
					}),
				},
			},
		},
	}
}

func dockButton(cx *core.Scope, ps *panelState, d dockDescriptor) core.Node {
	id := d.id
	isErrBadge := id == dockLogs
	return core.View{
		TestID: "nsgo-devtools-tab-" + id,
		Role:   core.RoleTab,
		StyleFunc: func() core.Style {
			pal := paletteFor(cx.Env().Dark())
			active := ps.snap.Get().activeDock == id
			bg := core.Color(0)
			hover := &core.Style{Background: pal.surfaceHover}
			if active {
				bg = pal.accentSoft
				hover = nil
			}
			return core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Gap:            6,
				Height:         core.Pt(28),
				Padding:        core.Edges{Left: 8, Right: 7},
				CornerRadius:   7,
				BorderCurve:    core.BorderCurveContinuous,
				Background:     bg,
				Hover:          hover,
			}
		},
		OnPress: func(core.PressEvent) {
			store.setActiveDock(id)
			ps.refreshActive()
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 7, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				Children: []core.Node{
					smallIcon(dockIconSVG(id), 13.5, func() core.Color {
						pal := paletteFor(cx.Env().Dark())
						if ps.snap.Get().activeDock == id {
							return pal.accent
						}
						return pal.muted
					}),
					core.Text{
						MaxLines: 1,
						Content:  d.title,
						StyleFunc: func() core.Style {
							pal := paletteFor(cx.Env().Dark())
							active := ps.snap.Get().activeDock == id
							col := pal.textSub
							w := core.FontWeightNormal
							if active {
								col = pal.accentText
								w = core.FontWeightMedium
							}
							return core.Style{Color: col, FontSize: 12, FontWeight: w, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}
						},
					},
				},
			},
			core.Show{
				When: func() bool { return d.badge != "" },
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						StyleFunc: func() core.Style {
							pal := paletteFor(cx.Env().Dark())
							bg := pal.surface
							bw := core.Points(1)
							border := pal.border
							if isErrBadge {
								bg = pal.dangerSoft
								bw = 0
								border = core.Transparent
							}
							return core.Style{
								Padding:      core.Edges{Top: 1, Bottom: 1, Left: 5, Right: 5},
								CornerRadius: 5,
								BorderCurve:  core.BorderCurveContinuous,
								Background:   bg,
								BorderWidth:  bw,
								BorderColor:  border,
								FlexShrink:   core.NoShrink,
							}
						},
						Children: []core.Node{
							core.Text{
								Content: d.badge,
								StyleFunc: func() core.Style {
									pal := paletteFor(cx.Env().Dark())
									col := pal.textSub
									if isErrBadge {
										col = pal.danger
									}
									return core.Style{
										Color:       col,
										FontSize:    9.5,
										FontWeight:  core.FontWeightSemibold,
										FontVariant: core.FontTabularNums,
									}
								},
							},
						},
					}
				},
			},
		},
	}
}

type flatCommand struct {
	id          string
	group       string
	title       string
	description string
	shortcut    string
	icon        *core.SVG
	run         func()
}

func flattenCommands(cx *core.Scope, ps *panelState, s storeSnapshot) []flatCommand {
	m := locales.For(cx)
	lang := currentLanguage(cx)
	list := []flatCommand{
		{id: cmdTogglePick, title: m.CmdTogglePick(), icon: icoPick.get(), run: ps.startPick},
		{id: cmdToggleHighlight, title: m.CmdToggleHighlight(), icon: icoHighlight.get(), run: func() { store.setHighlight(!store.snapshot().highlight) }},
		{id: cmdToggleLayout, title: m.CmdToggleLayout(), shortcut: "mod+alt+shift+l", icon: icoLayout.get(), run: func() { store.setLayout(!store.snapshot().layout) }},
		{id: cmdClearLogs, title: m.CmdClearLogs(), icon: icoTrash.get(), run: ClearLogs},
		{id: cmdClearCommits, title: m.CmdClearCommits(), icon: icoActivity.get(), run: store.clearCommits},
		{id: cmdToggleDock, title: m.CmdToggleDock(), icon: icoDockBottom.get(), run: store.toggleDockBottom},
	}
	var walk func(prefix string, cmds []Command)
	walk = func(prefix string, cmds []Command) {
		for _, c := range cmds {
			local := resolveLocalizedTitle(c.Title, c.TitleLocales, lang)
			fullPrefix := local
			if prefix != "" {
				fullPrefix = prefix + " › " + local
			}
			if c.Run != nil {
				list = append(list, flatCommand{
					id:          c.ID,
					group:       prefix,
					title:       local,
					description: c.Description,
					shortcut:    c.Shortcut,
					icon:        icoCommand.get(),
					run:         c.Run,
				})
			}
			if len(c.Children) > 0 {
				walk(fullPrefix, c.Children)
			}
		}
	}
	walk("", s.commands)
	return list
}

func formatShortcutKeys(shortcut string) []string {
	if shortcut == "" {
		return nil
	}
	apple := runtime.GOOS == "darwin" || runtime.GOOS == "ios"
	parts := strings.Split(shortcut, "+")
	keys := make([]string, 0, len(parts))
	for _, raw := range parts {
		p := strings.ToLower(strings.TrimSpace(raw))
		if p == "" {
			continue
		}
		switch p {
		case "mod", "cmd", "meta":
			if apple {
				keys = append(keys, "⌘")
			} else {
				keys = append(keys, "Ctrl")
			}
		case "ctrl", "control":
			if apple {
				keys = append(keys, "⌃")
			} else {
				keys = append(keys, "Ctrl")
			}
		case "alt", "opt", "option":
			if apple {
				keys = append(keys, "⌥")
			} else {
				keys = append(keys, "Alt")
			}
		case "shift":
			if apple {
				keys = append(keys, "⇧")
			} else {
				keys = append(keys, "Shift")
			}
		case "escape", "esc":
			keys = append(keys, "ESC")
		default:
			keys = append(keys, strings.ToUpper(p))
		}
	}
	return keys
}

func kbdCap(cx *core.Scope, key string) core.Node {
	return core.View{
		StyleFunc: func() core.Style {
			pal := paletteFor(cx.Env().Dark())
			return core.Style{
				MinWidth:       core.Pt(19),
				Height:         core.Pt(19),
				Padding:        core.Edges{Left: 4, Right: 4},
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				CornerRadius:   4.5,
				BorderCurve:    core.BorderCurveContinuous,
				Background:     pal.kbdBg,
				BorderWidth:    1,
				BorderColor:    pal.kbdBorder,
			}
		},
		Children: []core.Node{
			core.Text{
				Content: key,
				StyleFunc: func() core.Style {
					pal := paletteFor(cx.Env().Dark())
					return core.Style{
						Color:      pal.textSub,
						FontSize:   10,
						FontFamily: core.FontMonospace,
						FontWeight: core.FontWeightMedium,
					}
				},
			},
		},
	}
}

func renderCommandPalette(cx *core.Scope, ps *panelState) core.Node {
	cx.OnKeyWith("escape", core.KeyOptions{OverModals: true}, func() {
		ps.paletteQuery.Set("")
		store.setPaletteOpen(false)
	})
	filtered := func() []flatCommand {
		all := flattenCommands(cx, ps, ps.snap.Get())
		q := strings.ToLower(strings.TrimSpace(ps.paletteQuery.Get()))
		if q == "" {
			return all
		}
		var out []flatCommand
		for _, c := range all {
			full := c.title
			if c.group != "" {
				full = c.group + " " + c.title
			}
			if strings.Contains(strings.ToLower(full), q) ||
				strings.Contains(strings.ToLower(c.id), q) ||
				strings.Contains(strings.ToLower(c.description), q) {
				out = append(out, c)
			}
		}
		return out
	}

	return core.View{
		TestID: "nsgo-devtools-palette",
		Style:  core.Style{FlexGrow: 1, MinHeight: core.Pt(0), Direction: core.Column},
		Children: []core.Node{
			core.View{
				StyleFunc: func() core.Style {
					pal := paletteFor(cx.Env().Dark())
					return core.Style{
						Direction:    core.Row,
						AlignItems:   core.AlignCenter,
						Gap:          8,
						Height:       core.Pt(44),
						FlexShrink:   core.NoShrink,
						Padding:      core.Edges{Left: 14, Right: 12},
						Background:   pal.bg,
						BorderColors: core.EdgeColors{Bottom: pal.border},
						Borders:      core.Edges{Bottom: 1},
					}
				},
				Children: []core.Node{
					smallIcon(icoSearch.get(), 15, func() core.Color { return paletteFor(cx.Env().Dark()).muted }),
					core.Input{
						TestID:          "nsgo-devtools-palette-input",
						Value:           ps.paletteQuery.Get,
						PlaceholderFunc: func() string { return locales.For(cx).CommandSearchPlaceholder() },
						OnChange:        ps.paletteQuery.Set,
						OnSubmit: func(string) {
							items := filtered()
							if len(items) > 0 && items[0].run != nil {
								ps.paletteQuery.Set("")
								store.setPaletteOpen(false)
								items[0].run()
							}
						},
						StyleFunc: func() core.Style {
							pal := paletteFor(cx.Env().Dark())
							return core.Style{
								FlexGrow:         1,
								FlexBasis:        core.Pt(0),
								MinWidth:         core.Pt(0),
								Background:       core.Color(0),
								Color:            pal.text,
								PlaceholderColor: pal.faint,
								FontSize:         13,
							}
						},
					},
					kbdCap(cx, "ESC"),
				},
			},
			core.Scroll{
				Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0)},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Column, Padding: core.Edges{Top: 6, Bottom: 8, Left: 6, Right: 6}, Gap: 1},
						Children: []core.Node{
							core.Show{
								When: func() bool { return len(filtered()) == 0 },
								Then: func(cx *core.Scope) core.Node {
									return emptyText(cx, func() string { return locales.For(cx).NoCommands() })
								},
							},
							core.Each(filtered, func(c flatCommand) string { return c.id }, func(cx *core.Scope, item func() flatCommand, _ func() int) core.Node {
								id := item().id
								return core.View{
									TestID: "nsgo-devtools-cmd-" + id,
									Role:   core.RoleButton,
									StyleFunc: func() core.Style {
										pal := paletteFor(cx.Env().Dark())
										return core.Style{
											Direction:      core.Row,
											JustifyContent: core.JustifySpaceBetween,
											AlignItems:     core.AlignCenter,
											Gap:            10,
											Padding:        core.Edges{Top: 8, Bottom: 8, Left: 10, Right: 10},
											CornerRadius:   7,
											BorderCurve:    core.BorderCurveContinuous,
											Hover:          &core.Style{Background: pal.surfaceHover},
											Pressed:        &core.Style{Background: pal.surfacePress},
										}
									},
									OnPress: func(core.PressEvent) {
										c := item()
										ps.paletteQuery.Set("")
										store.setPaletteOpen(false)
										if c.run != nil {
											c.run()
										}
									},
									Children: []core.Node{
										core.View{
											Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
											Children: []core.Node{
												smallIcon(item().icon, 14, func() core.Color { return paletteFor(cx.Env().Dark()).muted }),
												core.View{
													Style: core.Style{Direction: core.Column, Gap: 2, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
													Children: []core.Node{
														core.Text{
															SpansFunc: func() []core.Span {
																pal := paletteFor(cx.Env().Dark())
																c := item()
																if c.group == "" {
																	return []core.Span{{
																		Content: c.title,
																		Style:   core.Style{Color: pal.text, FontSize: 12.5, FontWeight: core.FontWeightMedium},
																	}}
																}
																return []core.Span{
																	{Content: c.group + " › ", Style: core.Style{Color: pal.muted, FontSize: 12.5}},
																	{Content: c.title, Style: core.Style{Color: pal.text, FontSize: 12.5, FontWeight: core.FontWeightMedium}},
																}
															},
														},
														core.Show{
															When: func() bool { return item().description != "" },
															Then: func(cx *core.Scope) core.Node {
																return core.Text{
																	ContentFunc: func() string { return item().description },
																	StyleFunc: func() core.Style {
																		pal := paletteFor(cx.Env().Dark())
																		return core.Style{Color: pal.muted, FontSize: 11}
																	},
																}
															},
														},
													},
												},
											},
										},
										core.Show{
											When: func() bool { return item().shortcut != "" },
											Then: func(cx *core.Scope) core.Node {
												return core.View{
													Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 3, FlexShrink: core.NoShrink},
													Children: []core.Node{
														core.Dynamic(func(cx *core.Scope) core.Node {
															keys := formatShortcutKeys(item().shortcut)
															caps := make([]core.Node, 0, len(keys))
															for _, k := range keys {
																caps = append(caps, kbdCap(cx, k))
															}
															return core.Group(caps)
														}),
													},
												}
											},
										},
									},
								}
							}),
						},
					},
				},
			},
		},
	}
}

func iconButton(cx *core.Scope, testID string, svg *core.SVG, label func() string, active func() bool, onPress func()) core.Node {
	return iconButtonFunc(cx, testID, func() *core.SVG { return svg }, label, active, onPress)
}

func iconButtonFunc(cx *core.Scope, testID string, svg func() *core.SVG, label func() string, active func() bool, onPress func()) core.Node {
	return core.View{
		TestID:    testID,
		Role:      core.RoleButton,
		LabelFunc: label,
		StyleFunc: func() core.Style {
			pal := paletteFor(cx.Env().Dark())
			isActive := active != nil && active()
			bg := core.Color(0)
			if isActive {
				bg = pal.accentSoft
			}
			return core.Style{
				Width:          core.Pt(26),
				Height:         core.Pt(26),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				CornerRadius:   6,
				BorderCurve:    core.BorderCurveContinuous,
				Background:     bg,
				FlexShrink:     core.NoShrink,
				Hover:          &core.Style{Background: pal.surfaceHover},
				Pressed:        &core.Style{Background: pal.surfacePress},
			}
		},
		OnPress: func(core.PressEvent) {
			if onPress != nil {
				onPress()
			}
		},
		Children: []core.Node{
			core.Icon{
				SVGFunc: svg,
				StyleFunc: func() core.Style {
					pal := paletteFor(cx.Env().Dark())
					col := pal.muted
					if active != nil && active() {
						col = pal.accent
					}
					return core.Style{Width: core.Pt(14), Height: core.Pt(14), Color: col}
				},
			},
		},
	}
}

func chipButton(cx *core.Scope, testID string, label func() string, active func() bool, onPress func()) core.Node {
	return core.View{
		TestID: testID,
		Role:   core.RoleButton,
		StyleFunc: func() core.Style {
			pal := paletteFor(cx.Env().Dark())
			isActive := active != nil && active()
			bg := core.Color(0)
			if isActive {
				bg = pal.accentSoft
			}
			return core.Style{
				Height:         core.Pt(24),
				Padding:        core.Edges{Left: 8, Right: 8},
				CornerRadius:   6,
				BorderCurve:    core.BorderCurveContinuous,
				Background:     bg,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				FlexShrink:     core.NoShrink,
				Hover:          &core.Style{Background: pal.surfaceHover},
				Pressed:        &core.Style{Background: pal.surfacePress},
			}
		},
		OnPress: func(core.PressEvent) {
			if onPress != nil {
				onPress()
			}
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: label,
				StyleFunc: func() core.Style {
					pal := paletteFor(cx.Env().Dark())
					col := pal.textSub
					if active != nil && active() {
						col = pal.accentText
					}
					return core.Style{Color: col, FontSize: 11.5, FontWeight: core.FontWeightMedium}
				},
			},
		},
	}
}

func primaryButton(cx *core.Scope, testID string, label func() string, onPress func()) core.Node {
	return core.View{
		TestID: testID,
		Role:   core.RoleButton,
		StyleFunc: func() core.Style {
			pal := paletteFor(cx.Env().Dark())
			return core.Style{
				Height:         core.Pt(26),
				Padding:        core.Edges{Left: 10, Right: 10},
				CornerRadius:   6,
				BorderCurve:    core.BorderCurveContinuous,
				Background:     pal.accent,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				FlexShrink:     core.NoShrink,
			}
		},
		OnPress: func(core.PressEvent) {
			if onPress != nil {
				onPress()
			}
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: label,
				Style:       core.Style{Color: core.RGB(0xffffff), FontSize: 11.5, FontWeight: core.FontWeightMedium},
			},
		},
	}
}

// resolveLocalizedTitle picks the closest deterministic BCP 47 translation in
// translations for lang, falling back to title.
func resolveLocalizedTitle(title string, translations map[string]string, lang string) string {
	if len(translations) == 0 || lang == "" {
		return title
	}
	keys := make([]string, 0, len(translations))
	for k := range translations {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	norm := func(s string) string {
		return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(s), "_", "-"))
	}
	lookup := func(want string) (string, bool) {
		for _, k := range keys {
			if norm(k) == want && translations[k] != "" {
				return translations[k], true
			}
		}
		return "", false
	}

	target := norm(lang)
	if v, ok := lookup(target); ok {
		return v
	}
	// Map common Chinese regional tags to their script equivalents before generic prefix fallback.
	switch target {
	case "zh-cn", "zh-sg":
		if v, ok := lookup("zh-hans"); ok {
			return v
		}
	case "zh-tw", "zh-hk", "zh-mo":
		if v, ok := lookup("zh-hant"); ok {
			return v
		}
	}
	// Strip region/script subtags progressively (e.g. en-GB -> en, zh-Hans-CN -> zh-Hans -> zh).
	for prefix := target; strings.Contains(prefix, "-"); {
		prefix = prefix[:strings.LastIndex(prefix, "-")]
		if v, ok := lookup(prefix); ok {
			return v
		}
		for _, k := range keys {
			kn := norm(k)
			if strings.HasPrefix(kn, prefix+"-") && translations[k] != "" {
				return translations[k]
			}
		}
	}
	return title
}

func formatSite(site string) string {
	if site == "" {
		return ""
	}
	parts := splitSlash(site)
	if len(parts) >= 2 {
		return parts[len(parts)-2] + "/" + parts[len(parts)-1]
	}
	return site
}

func splitSlash(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '/' || s[i] == '\\' {
			if i > start {
				out = append(out, s[start:i])
			}
			start = i + 1
		}
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}

func formatFloat(v float32) string {
	if v == float32(int(v)) {
		return fmt.Sprintf("%d", int(v))
	}
	return fmt.Sprintf("%.1f", v)
}

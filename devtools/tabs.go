//go:build !nsgo_release || nsgodev || nsgoautomation || nsgotest || nsgodevtools

package devtools

import (
	"fmt"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/devtools/locales"
	idev "github.com/nsgo-dev/nsgo/internal/devtools"
)

type indexedTrigger struct {
	idx int
	run idev.TriggerRun
}

func renderActiveDock(cx *core.Scope, ps *panelState) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		dockID := ps.activeDock.Get()
		switch dockID {
		case dockElements:
			return renderElementsTab(cx, ps)
		case dockState:
			return renderStateTab(cx, ps)
		case dockProfiler:
			return renderProfilerTab(cx, ps)
		case dockCausal:
			return renderCausalTab(cx, ps)
		case dockLogs:
			return renderLogsTab(cx, ps)
		default:
			snap := ps.snap.GetUntracked()
			for _, custom := range snap.docks {
				if custom.ID == dockID && custom.Render != nil {
					return core.Scroll{
						Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0)},
						Children: []core.Node{
							core.View{
								Style:    core.Style{Direction: core.Column, Padding: core.Edges{Top: 10, Bottom: 10, Left: 10, Right: 10}, Gap: 8},
								Children: []core.Node{custom.Render(cx)},
							},
						},
					}
				}
			}
			return renderElementsTab(cx, ps)
		}
	})
}

func renderToolbar(cx *core.Scope, children ...core.Node) core.Node {
	return core.View{
		StyleFunc: func() core.Style {
			pal := paletteFor(cx.Env().Dark())
			return core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Wrap:         core.Wrap,
				Gap:          6,
				Padding:      core.Edges{Top: 6, Bottom: 6, Left: 10, Right: 10},
				BorderColors: core.EdgeColors{Bottom: pal.border},
				Borders:      core.Edges{Bottom: 1},
			}
		},
		Children: children,
	}
}

func filterInput(cx *core.Scope, testID string, sig *core.Signal[string]) core.Node {
	return core.Input{
		TestID:          testID,
		Value:           sig.Get,
		PlaceholderFunc: func() string { return locales.For(cx).FilterPlaceholder() },
		OnChange:        sig.Set,
		StyleFunc: func() core.Style {
			pal := paletteFor(cx.Env().Dark())
			return core.Style{
				FlexGrow:     1,
				FlexShrink:   core.Shrink(1),
				FlexBasis:    core.Pt(80),
				MinWidth:     core.Pt(80),
				Padding:      core.Edges{Top: 4, Bottom: 4, Left: 8, Right: 8},
				CornerRadius: 6,
				Background:   pal.surface,
				BorderWidth:  1,
				BorderColor:  pal.border,
				Color:        pal.text,
				FontSize:     12,
			}
		},
	}
}

type flatElement struct {
	node  idev.Node
	depth int
}

func flattenElements(root *idev.Node, query string) []flatElement {
	if root == nil {
		return nil
	}
	q := strings.ToLower(strings.TrimSpace(query))
	var out []flatElement
	var walk func(n idev.Node, depth int) bool
	walk = func(n idev.Node, depth int) bool {
		if len(out) >= 400 {
			return false
		}
		selfMatch := q == "" || elementMatches(n, q)
		idx := len(out)
		out = append(out, flatElement{node: n, depth: depth})
		childMatch := false
		for _, c := range n.Children {
			if walk(c, depth+1) {
				childMatch = true
			}
		}
		if !selfMatch && !childMatch {
			out = out[:idx]
			return false
		}
		return true
	}
	walk(*root, 0)
	return out
}

func elementMatches(n idev.Node, q string) bool {
	for _, field := range []string{n.Kind, n.TestID, n.Component, n.Text, n.Label, n.Role, n.Classes} {
		if field != "" && strings.Contains(strings.ToLower(field), q) {
			return true
		}
	}
	return false
}

func findElement(root *idev.Node, id uint32) *idev.Node {
	if root == nil || id == 0 {
		return nil
	}
	if root.ID == id {
		return root
	}
	for i := range root.Children {
		if found := findElement(&root.Children[i], id); found != nil {
			return found
		}
	}
	return nil
}

func elementSummary(n idev.Node) string {
	var b strings.Builder
	b.WriteString(n.Kind)
	if n.TestID != "" {
		b.WriteString(" #")
		b.WriteString(n.TestID)
	}
	if n.Component != "" && n.Component != "func" {
		b.WriteString(" [")
		b.WriteString(n.Component)
		b.WriteByte(']')
	}
	text := n.Text
	if text == "" {
		text = n.Label
	}
	if text != "" {
		if runes := []rune(text); len(runes) > 32 {
			text = string(runes[:32]) + "…"
		}
		fmt.Fprintf(&b, " %q", text)
	}
	return b.String()
}

func renderElementsTab(cx *core.Scope, ps *panelState) core.Node {
	rows := func() []flatElement {
		return flattenElements(ps.elements.Get(), ps.elemFilter.Get())
	}

	return core.View{
		Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0), Direction: core.Column},
		Children: []core.Node{
			renderToolbar(cx,
				filterInput(cx, "nsgo-devtools-elements-filter", ps.elemFilter),
				chipButton(cx, "nsgo-devtools-refresh", func() string { return locales.For(cx).Refresh() }, nil, ps.refreshElements),
				core.Show{
					When: func() bool { return ps.selectedID.Get() != 0 },
					Then: func(cx *core.Scope) core.Node {
						return chipButton(cx, "nsgo-devtools-clear-inspect", func() string { return locales.For(cx).ClearInspect() }, nil, func() {
							ps.selectNode(0)
						})
					},
				},
			),
			core.Scroll{
				Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0)},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Column, Padding: core.Edges{Top: 6, Bottom: 6, Left: 6, Right: 6}, Gap: 2},
						Children: []core.Node{
							core.Show{
								When: func() bool { return len(rows()) == 0 },
								Then: func(cx *core.Scope) core.Node {
									return emptyText(cx, func() string { return locales.For(cx).NoElements() })
								},
							},
							core.Each(rows, func(f flatElement) uint32 { return f.node.ID }, func(cx *core.Scope, item func() flatElement, _ func() int) core.Node {
								id := item().node.ID
								return core.View{
									TestID: fmt.Sprintf("nsgo-devtools-node-%d", id),
									StyleFunc: func() core.Style {
										pal := paletteFor(cx.Env().Dark())
										f := item()
										indent := core.Points(min(f.depth, 12)*12 + 6)
										bg := core.Color(0)
										if ps.selectedID.Get() == id {
											bg = pal.accentSoft
										}
										return core.Style{
											Direction:    core.Row,
											AlignItems:   core.AlignCenter,
											Overflow:     core.Hidden,
											Padding:      core.Edges{Top: 4, Bottom: 4, Left: indent, Right: 6},
											CornerRadius: 5,
											Background:   bg,
										}
									},
									OnPress: func(core.PressEvent) {
										ps.selectNode(id)
									},
									Children: []core.Node{
										core.Text{
											MaxLines: 1,
											ContentFunc: func() string {
												return elementSummary(item().node)
											},
											StyleFunc: func() core.Style {
												pal := paletteFor(cx.Env().Dark())
												col := pal.text
												if item().node.Hidden {
													col = pal.muted
												}
												if ps.selectedID.Get() == id {
													col = pal.accentText
												}
												return core.Style{
													FlexShrink: core.Shrink(1),
													MinWidth:   core.Pt(0),
													FontFamily: "monospace",
													FontSize:   11,
													Color:      col,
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
			renderElementDetails(cx, ps),
		},
	}
}

func renderElementDetails(cx *core.Scope, ps *panelState) core.Node {
	return core.View{
		StyleFunc: func() core.Style {
			pal := paletteFor(cx.Env().Dark())
			return core.Style{
				MaxHeight:    core.Pt(180),
				Background:   pal.surface,
				BorderColors: core.EdgeColors{Top: pal.border},
				Borders:      core.Edges{Top: 1},
				Direction:    core.Column,
			}
		},
		Children: []core.Node{
			core.Scroll{
				Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0)},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Column, Padding: core.Edges{Top: 8, Bottom: 8, Left: 10, Right: 10}, Gap: 4},
						Children: []core.Node{
							core.Dynamic(func(cx *core.Scope) core.Node {
								n := findElement(ps.elements.Get(), ps.selectedID.Get())
								m := locales.For(cx)
								if n == nil {
									return emptyText(cx, func() string { return m.SelectElement() })
								}
								lines := []core.Node{
									detailRow(cx, m.BoundsLabel(), fmt.Sprintf("(%s, %s) %s × %s",
										formatFloat(n.Bounds[0]), formatFloat(n.Bounds[1]),
										formatFloat(n.Bounds[2]), formatFloat(n.Bounds[3]))),
									detailRow(cx, m.BoxLabel(), fmt.Sprintf("M[%s %s %s %s] B[%s %s %s %s] P[%s %s %s %s]",
										formatFloat(n.Box.Margin[0]), formatFloat(n.Box.Margin[1]), formatFloat(n.Box.Margin[2]), formatFloat(n.Box.Margin[3]),
										formatFloat(n.Box.Border[0]), formatFloat(n.Box.Border[1]), formatFloat(n.Box.Border[2]), formatFloat(n.Box.Border[3]),
										formatFloat(n.Box.Padding[0]), formatFloat(n.Box.Padding[1]), formatFloat(n.Box.Padding[2]), formatFloat(n.Box.Padding[3]))),
								}
								if n.Selector != "" {
									lines = append(lines, detailRow(cx, m.SelectorLabel(), n.Selector))
								}
								if n.Site != "" {
									lines = append(lines, detailRow(cx, m.SourceLabel(), formatSite(n.Site)))
								}
								if n.Classes != "" {
									lines = append(lines, detailRow(cx, m.ClassesLabel(), n.Classes))
								}
								if len(n.Style) > 0 {
									var styleParts []string
									for _, prop := range n.Style {
										styleParts = append(styleParts, prop.Name+"="+prop.Value)
									}
									lines = append(lines, detailRow(cx, m.StylesLabel(), strings.Join(styleParts, ", ")))
								}
								return core.Group(lines)
							}),
						},
					},
				},
			},
		},
	}
}

func detailRow(cx *core.Scope, key, value string) core.Node {
	return core.View{
		Style: core.Style{Direction: core.Row, Gap: 6, AlignItems: core.AlignStart},
		Children: []core.Node{
			core.Text{
				Content: key + ":",
				StyleFunc: func() core.Style {
					pal := paletteFor(cx.Env().Dark())
					return core.Style{Color: pal.muted, FontSize: 11, FontWeight: core.FontWeightSemibold, FlexShrink: core.NoShrink}
				},
			},
			core.Text{
				Content: value,
				StyleFunc: func() core.Style {
					pal := paletteFor(cx.Env().Dark())
					return core.Style{Color: pal.text, FontSize: 11, FontFamily: "monospace", FlexGrow: 1, FlexShrink: core.Shrink(1)}
				},
			},
		},
	}
}

type flatSignal struct {
	ownerName string
	ownerSite string
	val       idev.Value
}

// isAppSignalSite reports whether a signal site points to source code (file:line)
// rather than an internal core framework symbol (such as core.newEnv or core.NewRoot).
func isAppSignalSite(site string) bool {
	return strings.Contains(site, ":")
}

func flattenSignals(root *idev.Owner, query string) []flatSignal {
	if root == nil {
		return nil
	}
	q := strings.ToLower(strings.TrimSpace(query))
	var out []flatSignal
	var walk func(o idev.Owner)
	walk = func(o idev.Owner) {
		for _, v := range o.Values {
			if len(out) >= 300 {
				return
			}
			if q == "" && !isAppSignalSite(v.Site) {
				continue
			}
			if q == "" || signalMatches(o, v, q) {
				out = append(out, flatSignal{ownerName: o.Name, ownerSite: o.Site, val: v})
			}
		}
		for _, child := range o.Children {
			walk(child)
		}
	}
	walk(*root)
	return out
}

func signalMatches(o idev.Owner, v idev.Value, q string) bool {
	for _, field := range []string{o.Name, o.Site, v.Site, v.Type, v.Text} {
		if field != "" && strings.Contains(strings.ToLower(field), q) {
			return true
		}
	}
	return false
}

func renderStateTab(cx *core.Scope, ps *panelState) core.Node {
	signals := func() []flatSignal {
		return flattenSignals(ps.owners.Get(), ps.stateFilter.Get())
	}

	return core.View{
		Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0), Direction: core.Column},
		Children: []core.Node{
			renderToolbar(cx,
				filterInput(cx, "nsgo-devtools-state-filter", ps.stateFilter),
				chipButton(cx, "nsgo-devtools-refresh", func() string { return locales.For(cx).Refresh() }, nil, ps.refreshState),
			),
			core.Show{
				When: func() bool { return ps.editErr.Get() != "" },
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						StyleFunc: func() core.Style {
							pal := paletteFor(cx.Env().Dark())
							return core.Style{
								Padding:      core.Edges{Top: 6, Bottom: 6, Left: 10, Right: 10},
								Background:   core.RGBA(0xef4444, 0.16),
								Borders:      core.Edges{Bottom: 1},
								BorderColors: core.EdgeColors{Bottom: pal.danger},
							}
						},
						Children: []core.Node{
							core.Text{
								ContentFunc: ps.editErr.Get,
								StyleFunc: func() core.Style {
									return core.Style{Color: paletteFor(cx.Env().Dark()).danger, FontSize: 11}
								},
							},
						},
					}
				},
			},
			core.Scroll{
				Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0)},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Column, Padding: core.Edges{Top: 8, Bottom: 8, Left: 10, Right: 10}, Gap: 6},
						Children: []core.Node{
							core.Show{
								When: func() bool { return len(signals()) == 0 },
								Then: func(cx *core.Scope) core.Node {
									return emptyText(cx, func() string { return locales.For(cx).NoState() })
								},
							},
							core.Each(signals, func(f flatSignal) uint64 { return f.val.ID }, func(cx *core.Scope, item func() flatSignal, _ func() int) core.Node {
								sigID := item().val.ID
								return core.View{
									TestID: fmt.Sprintf("nsgo-devtools-signal-%d", sigID),
									StyleFunc: func() core.Style {
										pal := paletteFor(cx.Env().Dark())
										return core.Style{
											Direction:    core.Column,
											Gap:          4,
											Padding:      core.Edges{Top: 6, Bottom: 6, Left: 8, Right: 8},
											CornerRadius: 6,
											Background:   pal.surface,
											BorderWidth:  1,
											BorderColor:  pal.border,
										}
									},
									Children: []core.Node{
										core.View{
											Style: core.Style{Direction: core.Row, JustifyContent: core.JustifySpaceBetween, AlignItems: core.AlignCenter, Gap: 6},
											Children: []core.Node{
												core.Text{
													MaxLines: 1,
													ContentFunc: func() string {
														f := item()
														site := formatSite(f.val.Site)
														if site == "" {
															site = f.ownerName
														}
														return fmt.Sprintf("%s (%s)", site, f.val.Type)
													},
													StyleFunc: func() core.Style {
														pal := paletteFor(cx.Env().Dark())
														return core.Style{Color: pal.muted, FontSize: 11, FontFamily: "monospace", FlexShrink: core.Shrink(1)}
													},
												},
												core.Text{
													ContentFunc: func() string {
														return fmt.Sprintf("r:%d", item().val.Readers)
													},
													StyleFunc: func() core.Style {
														pal := paletteFor(cx.Env().Dark())
														return core.Style{Color: pal.muted, FontSize: 10, FontFamily: "monospace", FlexShrink: core.NoShrink}
													},
												},
											},
										},
										core.Show{
											When: func() bool { return ps.editSigID.Get() == sigID },
											Then: func(cx *core.Scope) core.Node {
												return core.View{
													Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6},
													Children: []core.Node{
														core.Input{
															TestID:   "nsgo-devtools-signal-editor",
															Value:    ps.editDraft.Get,
															OnChange: ps.editDraft.Set,
															OnSubmit: func(text string) { ps.applySignalEdit(sigID, text) },
															StyleFunc: func() core.Style {
																pal := paletteFor(cx.Env().Dark())
																return core.Style{
																	FlexGrow:     1,
																	Padding:      core.Edges{Top: 4, Bottom: 4, Left: 6, Right: 6},
																	CornerRadius: 5,
																	Background:   pal.bg,
																	BorderWidth:  1,
																	BorderColor:  pal.accent,
																	Color:        pal.text,
																	FontFamily:   "monospace",
																	FontSize:     11,
																}
															},
														},
														chipButton(cx, "nsgo-devtools-signal-apply", func() string {
															return locales.For(cx).Apply()
														}, func() bool { return true }, func() {
															ps.applySignalEdit(sigID, ps.editDraft.GetUntracked())
														}),
													},
												}
											},
											Else: func(cx *core.Scope) core.Node {
												return core.View{
													TestID: fmt.Sprintf("nsgo-devtools-signal-val-%d", sigID),
													OnPress: func(core.PressEvent) {
														v := item().val
														if !v.Editable {
															return
														}
														ps.editErr.Set("")
														ps.editDraft.Set(v.Text)
														ps.editSigID.Set(sigID)
													},
													Children: []core.Node{
														core.Text{
															ContentFunc: func() string { return item().val.Text },
															StyleFunc: func() core.Style {
																pal := paletteFor(cx.Env().Dark())
																col := pal.text
																if item().val.Editable {
																	col = pal.accentText
																}
																return core.Style{Color: col, FontSize: 12, FontFamily: "monospace"}
															},
														},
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

func renderProfilerTab(cx *core.Scope, ps *panelState) core.Node {
	commits := func() []commitEntry {
		raw := ps.commits.Get()
		out := slices.Clone(raw)
		slices.Reverse(out)
		return out
	}

	return core.View{
		Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0), Direction: core.Column},
		Children: []core.Node{
			renderToolbar(cx,
				chipButton(cx, "nsgo-devtools-profiler-pause", func() string {
					m := locales.For(cx)
					if ps.snap.Get().profilerPaused {
						return m.Resume()
					}
					return m.Pause()
				}, func() bool { return ps.snap.Get().profilerPaused }, store.toggleProfilerPaused),
				chipButton(cx, "nsgo-devtools-clear", func() string { return locales.For(cx).Clear() }, nil, store.clearCommits),
				chipButton(cx, "nsgo-devtools-refresh", func() string { return locales.For(cx).Refresh() }, nil, ps.refreshProfiler),
			),
			core.Scroll{
				Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0)},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Column, Padding: core.Edges{Top: 8, Bottom: 8, Left: 10, Right: 10}, Gap: 8},
						Children: []core.Node{
							sectionHeading(cx, func() string { return locales.For(cx).CommitsHeading() }),
							core.Show{
								When: func() bool { return len(commits()) == 0 },
								Then: func(cx *core.Scope) core.Node {
									return emptyText(cx, func() string { return locales.For(cx).NoCommits() })
								},
							},
							core.Each(commits, func(c commitEntry) uint64 { return c.id }, func(cx *core.Scope, item func() commitEntry, _ func() int) core.Node {
								return core.View{
									StyleFunc: func() core.Style {
										pal := paletteFor(cx.Env().Dark())
										return core.Style{
											Direction:    core.Column,
											Gap:          2,
											Padding:      core.Edges{Top: 5, Bottom: 5, Left: 8, Right: 8},
											CornerRadius: 6,
											Background:   pal.surface,
											BorderWidth:  1,
											BorderColor:  pal.border,
										}
									},
									Children: []core.Node{
										core.Text{
											ContentFunc: func() string {
												c := item()
												ms := float64(c.took.Microseconds()) / 1000
												return fmt.Sprintf("#%d · %d items · %.2f ms", c.id, c.items, ms)
											},
											StyleFunc: func() core.Style {
												pal := paletteFor(cx.Env().Dark())
												return core.Style{Color: pal.text, FontSize: 11, FontFamily: "monospace", FontWeight: core.FontWeightMedium}
											},
										},
										core.Show{
											When: func() bool {
												c := item()
												return c.causes != nil && (len(c.causes.Writes) > 0 || len(c.causes.Ran) > 0)
											},
											Then: func(cx *core.Scope) core.Node {
												return core.Text{
													MaxLines: 2,
													ContentFunc: func() string {
														c := item()
														if c.causes == nil {
															return ""
														}
														var parts []string
														for _, w := range c.causes.Writes {
															parts = append(parts, formatSite(w.Site))
															if len(parts) >= 3 {
																break
															}
														}
														if len(parts) == 0 && len(c.causes.Ran) > 0 {
															parts = append(parts, fmt.Sprintf("%d ran", len(c.causes.Ran)))
														}
														return strings.Join(parts, ", ")
													},
													StyleFunc: func() core.Style {
														pal := paletteFor(cx.Env().Dark())
														return core.Style{Color: pal.muted, FontSize: 10, FontFamily: "monospace"}
													},
												}
											},
										},
									},
								}
							}),
							sectionHeading(cx, func() string { return locales.For(cx).HotHeading() }),
							core.Show{
								When: func() bool { return len(ps.hot.Get()) == 0 },
								Then: func(cx *core.Scope) core.Node {
									return emptyText(cx, func() string { return locales.For(cx).NoHot() })
								},
							},
							core.Each(ps.hot.Get, func(c idev.Computation) string { return c.Kind + ":" + c.Site }, func(cx *core.Scope, item func() idev.Computation, _ func() int) core.Node {
								return core.View{
									StyleFunc: func() core.Style {
										pal := paletteFor(cx.Env().Dark())
										return core.Style{
											Direction:      core.Row,
											JustifyContent: core.JustifySpaceBetween,
											Padding:        core.Edges{Top: 4, Bottom: 4, Left: 8, Right: 8},
											CornerRadius:   5,
											Background:     pal.surface,
										}
									},
									Children: []core.Node{
										core.Text{
											MaxLines: 1,
											ContentFunc: func() string {
												c := item()
												return fmt.Sprintf("%s %s", c.Kind, formatSite(c.Site))
											},
											StyleFunc: func() core.Style {
												pal := paletteFor(cx.Env().Dark())
												return core.Style{Color: pal.text, FontSize: 11, FontFamily: "monospace", FlexShrink: core.Shrink(1)}
											},
										},
										core.Text{
											ContentFunc: func() string {
												c := item()
												ms := float64(c.Took) / 1e6
												return fmt.Sprintf("×%d (%.2fms)", c.Runs, ms)
											},
											StyleFunc: func() core.Style {
												pal := paletteFor(cx.Env().Dark())
												return core.Style{Color: pal.accentText, FontSize: 11, FontFamily: "monospace", FlexShrink: core.NoShrink}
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

func renderCausalTab(cx *core.Scope, ps *panelState) core.Node {
	return core.View{
		Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0), Direction: core.Column},
		Children: []core.Node{
			renderToolbar(cx,
				chipButton(cx, "nsgo-devtools-refresh", func() string { return locales.For(cx).Refresh() }, nil, ps.refreshCausal),
			),
			core.Scroll{
				Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0)},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Column, Padding: core.Edges{Top: 8, Bottom: 8, Left: 10, Right: 10}, Gap: 8},
						Children: []core.Node{
							core.Show{
								When: func() bool { return !ps.causalAvail.Get() },
								Then: func(cx *core.Scope) core.Node {
									return emptyText(cx, func() string { return locales.For(cx).CausalUnavailable() })
								},
								Else: func(cx *core.Scope) core.Node {
									return core.Group{
										sectionHeading(cx, func() string { return locales.For(cx).TriggersHeading() }),
										core.Show{
											When: func() bool { return len(ps.triggers.Get()) == 0 },
											Then: func(cx *core.Scope) core.Node {
												return emptyText(cx, func() string { return locales.For(cx).NoCausal() })
											},
										},
										core.Each(ps.triggers.Get, func(t indexedTrigger) int {
											return t.idx
										}, func(cx *core.Scope, item func() indexedTrigger, _ func() int) core.Node {
											return core.View{
												StyleFunc: func() core.Style {
													pal := paletteFor(cx.Env().Dark())
													return core.Style{
														Direction:    core.Column,
														Gap:          2,
														Padding:      core.Edges{Top: 5, Bottom: 5, Left: 8, Right: 8},
														CornerRadius: 6,
														Background:   pal.surface,
													}
												},
												Children: []core.Node{
													core.Text{
														ContentFunc: func() string {
															r := item().run
															return fmt.Sprintf("#%d sig:%d %s → %s %s", r.Cause.Seq, r.Cause.SignalID, formatSite(r.Cause.Site), r.Kind, formatSite(r.Site))
														},
														StyleFunc: func() core.Style {
															pal := paletteFor(cx.Env().Dark())
															return core.Style{Color: pal.text, FontSize: 11, FontFamily: "monospace"}
														},
													},
												},
											}
										}),
										sectionHeading(cx, func() string { return locales.For(cx).DisposalsHeading() }),
										core.Show{
											When: func() bool { return len(ps.disposals.Get()) == 0 },
											Then: func(cx *core.Scope) core.Node {
												return emptyText(cx, func() string { return locales.For(cx).NoCausal() })
											},
										},
										core.Each(ps.disposals.Get, func(d idev.DisposalRecord) uint64 { return d.Seq }, func(cx *core.Scope, item func() idev.DisposalRecord, _ func() int) core.Node {
											return core.View{
												StyleFunc: func() core.Style {
													pal := paletteFor(cx.Env().Dark())
													return core.Style{
														Direction:    core.Column,
														Gap:          2,
														Padding:      core.Edges{Top: 5, Bottom: 5, Left: 8, Right: 8},
														CornerRadius: 6,
														Background:   pal.surface,
													}
												},
												Children: []core.Node{
													core.Text{
														ContentFunc: func() string {
															d := item()
															return fmt.Sprintf("#%d %s (%s) · %d cleanups", d.Seq, d.OwnerName, d.Reason, len(d.Cleanups))
														},
														StyleFunc: func() core.Style {
															pal := paletteFor(cx.Env().Dark())
															return core.Style{Color: pal.text, FontSize: 11, FontFamily: "monospace"}
														},
													},
												},
											}
										}),
									}
								},
							},
						},
					},
				},
			},
		},
	}
}

func renderLogsTab(cx *core.Scope, ps *panelState) core.Node {
	filtered := func() []logEntry {
		raw := ps.logs.Get()
		lvl := ps.logLevel.Get()
		q := strings.ToLower(strings.TrimSpace(ps.logFilter.Get()))
		var out []logEntry
		for _, e := range slices.Backward(raw) {
			if lvl >= 0 && int(e.level) != lvl {
				continue
			}
			if q != "" && !strings.Contains(strings.ToLower(e.message), q) {
				continue
			}
			out = append(out, e)
		}
		return out
	}

	levelChip := func(id string, lvl int, label func() string) core.Node {
		return chipButton(cx, "nsgo-devtools-log-level-"+id, label, func() bool {
			return ps.logLevel.Get() == lvl
		}, func() {
			ps.logLevel.Set(lvl)
		})
	}

	return core.View{
		Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0), Direction: core.Column},
		Children: []core.Node{
			renderToolbar(cx,
				filterInput(cx, "nsgo-devtools-logs-filter", ps.logFilter),
				chipButton(cx, "nsgo-devtools-clear", func() string { return locales.For(cx).Clear() }, nil, ClearLogs),
			),
			renderToolbar(cx,
				levelChip("all", -1, func() string { return locales.For(cx).LevelAll() }),
				levelChip("debug", int(LogDebug), func() string { return locales.For(cx).LevelDebug() }),
				levelChip("info", int(LogInfo), func() string { return locales.For(cx).LevelInfo() }),
				levelChip("warn", int(LogWarn), func() string { return locales.For(cx).LevelWarn() }),
				levelChip("error", int(LogError), func() string { return locales.For(cx).LevelError() }),
			),
			core.Scroll{
				Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0)},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Column, Padding: core.Edges{Top: 8, Bottom: 8, Left: 10, Right: 10}, Gap: 4},
						Children: []core.Node{
							core.Show{
								When: func() bool { return len(filtered()) == 0 },
								Then: func(cx *core.Scope) core.Node {
									return emptyText(cx, func() string { return locales.For(cx).NoLogs() })
								},
							},
							core.Each(filtered, func(e logEntry) uint64 { return e.id }, func(cx *core.Scope, item func() logEntry, _ func() int) core.Node {
								return core.View{
									StyleFunc: func() core.Style {
										pal := paletteFor(cx.Env().Dark())
										return core.Style{
											Direction:    core.Row,
											Gap:          6,
											Padding:      core.Edges{Top: 4, Bottom: 4, Left: 8, Right: 8},
											CornerRadius: 5,
											Background:   pal.surface,
										}
									},
									Children: []core.Node{
										core.Text{
											ContentFunc: func() string {
												e := item()
												return e.at.Format("15:04:05") + " " + logLevelTag(e.level)
											},
											StyleFunc: func() core.Style {
												pal := paletteFor(cx.Env().Dark())
												col := pal.muted
												switch item().level {
												case LogWarn:
													col = pal.warn
												case LogError:
													col = pal.danger
												case LogInfo:
													col = pal.accentText
												}
												return core.Style{Color: col, FontSize: 10, FontFamily: "monospace", FontWeight: core.FontWeightSemibold, FlexShrink: core.NoShrink}
											},
										},
										core.Text{
											ContentFunc: func() string { return item().message },
											StyleFunc: func() core.Style {
												pal := paletteFor(cx.Env().Dark())
												return core.Style{Color: pal.text, FontSize: 11, FontFamily: "monospace", FlexGrow: 1, FlexShrink: core.Shrink(1)}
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

func logLevelTag(lvl LogLevel) string {
	switch lvl {
	case LogDebug:
		return "DBG"
	case LogInfo:
		return "INF"
	case LogWarn:
		return "WRN"
	case LogError:
		return "ERR"
	default:
		return "LOG"
	}
}

func sectionHeading(cx *core.Scope, title func() string) core.Node {
	return core.Text{
		ContentFunc: title,
		StyleFunc: func() core.Style {
			pal := paletteFor(cx.Env().Dark())
			return core.Style{Color: pal.muted, FontSize: 11, FontWeight: core.FontWeightSemibold}
		},
	}
}

func emptyText(cx *core.Scope, msg func() string) core.Node {
	return core.Text{
		ContentFunc: msg,
		StyleFunc: func() core.Style {
			pal := paletteFor(cx.Env().Dark())
			return core.Style{Color: pal.muted, FontSize: 12}
		},
	}
}

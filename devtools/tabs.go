//go:build !nsgo_release || nsgodev || nsgoautomation || nsgotest || nsgodevtools

package devtools

import (
	"fmt"
	"slices"
	"strconv"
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
								Style:    core.Style{Direction: core.Column, Padding: core.Edges{Top: 12, Bottom: 12, Left: 12, Right: 12}, Gap: 8},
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
				Gap:          6,
				Height:       core.Pt(38),
				FlexShrink:   core.NoShrink,
				Padding:      core.Edges{Left: 10, Right: 8},
				Background:   pal.bg,
				BorderColors: core.EdgeColors{Bottom: pal.border},
				Borders:      core.Edges{Bottom: 1},
			}
		},
		Children: children,
	}
}

func filterInput(cx *core.Scope, testID string, sig *core.Signal[string]) core.Node {
	return core.View{
		StyleFunc: func() core.Style {
			pal := paletteFor(cx.Env().Dark())
			return core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Gap:          6,
				FlexGrow:     1,
				FlexShrink:   core.Shrink(1),
				FlexBasis:    core.Pt(80),
				MinWidth:     core.Pt(80),
				Height:       core.Pt(26),
				Padding:      core.Edges{Left: 8, Right: 8},
				CornerRadius: 7,
				BorderCurve:  core.BorderCurveContinuous,
				Background:   pal.surface,
				BorderWidth:  1,
				BorderColor:  pal.border,
			}
		},
		Children: []core.Node{
			smallIcon(icoSearch.get(), 12.5, func() core.Color { return paletteFor(cx.Env().Dark()).faint }),
			core.Input{
				TestID:          testID,
				Value:           sig.Get,
				PlaceholderFunc: func() string { return locales.For(cx).FilterPlaceholder() },
				OnChange:        sig.Set,
				StyleFunc: func() core.Style {
					pal := paletteFor(cx.Env().Dark())
					return core.Style{
						FlexGrow:         1,
						FlexBasis:        core.Pt(0),
						MinWidth:         core.Pt(0),
						Background:       core.Color(0),
						Color:            pal.text,
						PlaceholderColor: pal.faint,
						FontSize:         11.5,
					}
				},
			},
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

func elementSpans(n idev.Node, pal panelPalette, selected bool) []core.Span {
	tagCol := pal.syntaxTag
	idCol := pal.syntaxID
	strCol := pal.syntaxStr
	mutedCol := pal.faint
	if n.Hidden {
		tagCol = pal.muted
		idCol = pal.muted
		strCol = pal.muted
	}
	if selected {
		tagCol = pal.accentText
	}
	base := core.Style{FontFamily: core.FontMonospace, FontSize: 11.5}
	tagStyle := base
	tagStyle.Color = tagCol
	tagStyle.FontWeight = core.FontWeightMedium

	bracketStyle := base
	bracketStyle.Color = mutedCol

	spans := []core.Span{
		{Content: "<", Style: bracketStyle},
		{Content: n.Kind, Style: tagStyle},
	}
	if n.TestID != "" {
		st := base
		st.Color = idCol
		st.FontWeight = core.FontWeightMedium
		spans = append(spans, core.Span{Content: " #" + n.TestID, Style: st})
	}
	if n.Component != "" && n.Component != "func" {
		st := base
		st.Color = pal.muted
		spans = append(spans, core.Span{Content: " [" + n.Component + "]", Style: st})
	}
	text := n.Text
	if text == "" {
		text = n.Label
	}
	if text != "" {
		if runes := []rune(text); len(runes) > 32 {
			text = string(runes[:32]) + "…"
		}
		st := base
		st.Color = strCol
		spans = append(spans, core.Span{Content: fmt.Sprintf(" %q", text), Style: st})
	}
	spans = append(spans, core.Span{Content: ">", Style: bracketStyle})
	return spans
}

func formatCompactEdges(e [4]float32) string {
	if e[0] == e[1] && e[1] == e[2] && e[2] == e[3] {
		return formatFloat(e[0])
	}
	if e[0] == e[2] && e[1] == e[3] {
		return formatFloat(e[0]) + " " + formatFloat(e[1])
	}
	return fmt.Sprintf("%s %s %s %s", formatFloat(e[0]), formatFloat(e[1]), formatFloat(e[2]), formatFloat(e[3]))
}

func parseHexColorSwatch(v string) (core.Color, bool) {
	if len(v) != 9 || v[0] != '#' {
		return 0, false
	}
	rgb, err := strconv.ParseUint(v[1:7], 16, 32)
	if err != nil {
		return 0, false
	}
	alpha, err := strconv.ParseUint(v[7:9], 16, 8)
	if err != nil {
		return 0, false
	}
	return core.RGBA(uint32(rgb), float32(alpha)/255), true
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
				iconButton(cx, "nsgo-devtools-refresh", icoRefresh.get(), func() string { return locales.For(cx).Refresh() }, nil, ps.refreshElements),
			),
			core.Scroll{
				Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0)},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Column, Padding: core.Edges{Top: 6, Bottom: 6, Left: 6, Right: 6}, Gap: 1},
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
										indent := core.Points(min(f.depth, 12)*14 + 8)
										bg := core.Color(0)
										hover := &core.Style{Background: pal.surfaceHover}
										if ps.selectedID.Get() == id {
											bg = pal.accentSoft
											hover = nil
										}
										return core.Style{
											Direction:    core.Row,
											AlignItems:   core.AlignCenter,
											Overflow:     core.Hidden,
											Height:       core.Pt(25),
											Padding:      core.Edges{Left: indent, Right: 8},
											CornerRadius: 5,
											BorderCurve:  core.BorderCurveContinuous,
											Background:   bg,
											Hover:        hover,
										}
									},
									OnPress: func(core.PressEvent) {
										ps.selectNode(id)
									},
									Children: []core.Node{
										core.Text{
											MaxLines: 1,
											SpansFunc: func() []core.Span {
												pal := paletteFor(cx.Env().Dark())
												return elementSpans(item().node, pal, ps.selectedID.Get() == id)
											},
											Style: core.Style{
												FlexShrink: core.Shrink(1),
												MinWidth:   core.Pt(0),
											},
										},
									},
								}
							}),
						},
					},
				},
			},
			// Structured inspector drawer for the selected element.
			core.View{
				StyleFunc: func() core.Style {
					pal := paletteFor(cx.Env().Dark())
					return core.Style{
						MaxHeight:    core.Pt(205),
						FlexShrink:   core.NoShrink,
						Direction:    core.Column,
						Background:   pal.rail,
						Borders:      core.Edges{Top: 1},
						BorderColors: core.EdgeColors{Top: pal.border},
					}
				},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						id := ps.selectedID.Get()
						n := findElement(ps.elements.Get(), id)
						m := locales.For(cx)
						if n == nil {
							return core.View{
								Style: core.Style{Padding: core.Edges{Top: 12, Bottom: 12, Left: 12, Right: 12}},
								Children: []core.Node{
									core.Text{
										Content: m.SelectElement(),
										StyleFunc: func() core.Style {
											return core.Style{Color: paletteFor(cx.Env().Dark()).muted, FontSize: 11.5}
										},
									},
								},
							}
						}
						b := n.Bounds
						box := n.Box

						// Compact color-coded Box Model pills matching the overlay highlight colors.
						boxChip := func(tag, val string, bgFn, fgFn func(panelPalette) core.Color) core.Node {
							return core.View{
								StyleFunc: func() core.Style {
									pal := paletteFor(cx.Env().Dark())
									return core.Style{
										Direction:    core.Row,
										AlignItems:   core.AlignCenter,
										Gap:          4,
										Padding:      core.Edges{Top: 2, Bottom: 2, Left: 6, Right: 6},
										CornerRadius: 5,
										BorderCurve:  core.BorderCurveContinuous,
										Background:   bgFn(pal),
									}
								},
								Children: []core.Node{
									core.Text{
										Content: tag,
										StyleFunc: func() core.Style {
											pal := paletteFor(cx.Env().Dark())
											return core.Style{Color: fgFn(pal), FontSize: 10, FontWeight: core.FontWeightSemibold, FontFamily: core.FontMonospace}
										},
									},
									core.Text{
										Content: val,
										StyleFunc: func() core.Style {
											pal := paletteFor(cx.Env().Dark())
											return core.Style{Color: pal.text, FontSize: 10, FontFamily: core.FontMonospace, FontVariant: core.FontTabularNums}
										},
									},
								},
							}
						}

						var detailLines []core.Node
						detailLines = append(detailLines, core.View{
							Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Wrap: core.Wrap, Gap: 5},
							Children: []core.Node{
								boxChip("M", formatCompactEdges(box.Margin), func(p panelPalette) core.Color { return p.warnSoft }, func(p panelPalette) core.Color { return p.warn }),
								boxChip("B", formatCompactEdges(box.Border), func(p panelPalette) core.Color { return p.surface }, func(p panelPalette) core.Color { return p.muted }),
								boxChip("P", formatCompactEdges(box.Padding), func(p panelPalette) core.Color { return p.successSoft }, func(p panelPalette) core.Color { return p.success }),
								boxChip("XY", fmt.Sprintf("%s, %s", formatFloat(b[0]), formatFloat(b[1])), func(p panelPalette) core.Color { return p.surface }, func(p panelPalette) core.Color { return p.muted }),
							},
						})
						if n.Selector != "" {
							detailLines = append(detailLines, detailRow(cx, m.SelectorLabel(), n.Selector))
						}
						if n.Site != "" {
							detailLines = append(detailLines, detailRow(cx, m.SourceLabel(), formatSite(n.Site)))
						}
						if n.Classes != "" {
							detailLines = append(detailLines, detailRow(cx, m.ClassesLabel(), n.Classes))
						}
						if len(n.Style) > 0 {
							var propChips []core.Node
							for _, prop := range n.Style {
								pName, pVal := prop.Name, prop.Value
								swatch, hasSwatch := parseHexColorSwatch(pVal)
								var chipKids []core.Node
								chipKids = append(chipKids, core.Text{
									Content: pName,
									StyleFunc: func() core.Style {
										return core.Style{Color: paletteFor(cx.Env().Dark()).muted, FontSize: 10.5, FontFamily: core.FontMonospace}
									},
								})
								if hasSwatch {
									chipKids = append(chipKids, core.View{
										StyleFunc: func() core.Style {
											return core.Style{
												Width:        core.Pt(8),
												Height:       core.Pt(8),
												CornerRadius: 2.5,
												Background:   swatch,
												BorderWidth:  1,
												BorderColor:  paletteFor(cx.Env().Dark()).borderStrong,
											}
										},
									})
								}
								chipKids = append(chipKids, core.Text{
									Content: pVal,
									StyleFunc: func() core.Style {
										return core.Style{Color: paletteFor(cx.Env().Dark()).text, FontSize: 10.5, FontFamily: core.FontMonospace}
									},
								})
								propChips = append(propChips, core.View{
									StyleFunc: func() core.Style {
										pal := paletteFor(cx.Env().Dark())
										return core.Style{
											Direction:    core.Row,
											AlignItems:   core.AlignCenter,
											Gap:          4,
											Padding:      core.Edges{Top: 2, Bottom: 2, Left: 6, Right: 6},
											CornerRadius: 5,
											BorderCurve:  core.BorderCurveContinuous,
											Background:   pal.bg,
											BorderWidth:  1,
											BorderColor:  pal.border,
										}
									},
									Children: chipKids,
								})
							}
							detailLines = append(detailLines, core.View{
								Style:    core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 4, Padding: core.Edges{Top: 2}},
								Children: propChips,
							})
						}

						return core.View{
							Style: core.Style{Direction: core.Column, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)},
							Children: []core.Node{
								core.View{
									StyleFunc: func() core.Style {
										pal := paletteFor(cx.Env().Dark())
										return core.Style{
											Direction:      core.Row,
											AlignItems:     core.AlignCenter,
											JustifyContent: core.JustifySpaceBetween,
											Gap:            6,
											Height:         core.Pt(32),
											FlexShrink:     core.NoShrink,
											Padding:        core.Edges{Left: 10, Right: 8},
											BorderColors:   core.EdgeColors{Bottom: pal.border},
											Borders:        core.Edges{Bottom: 1},
										}
									},
									Children: []core.Node{
										core.View{
											Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
											Children: []core.Node{
												core.Text{
													MaxLines: 1,
													SpansFunc: func() []core.Span {
														pal := paletteFor(cx.Env().Dark())
														spans := []core.Span{{
															Content: n.Kind,
															Style:   core.Style{Color: pal.syntaxTag, FontSize: 11.5, FontWeight: core.FontWeightSemibold, FontFamily: core.FontMonospace},
														}}
														if n.TestID != "" {
															spans = append(spans, core.Span{
																Content: "#" + n.TestID,
																Style:   core.Style{Color: pal.syntaxID, FontSize: 11.5, FontWeight: core.FontWeightMedium, FontFamily: core.FontMonospace},
															})
														}
														return spans
													},
													Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
												},
												core.View{
													StyleFunc: func() core.Style {
														pal := paletteFor(cx.Env().Dark())
														return core.Style{
															Padding:      core.Edges{Top: 1, Bottom: 1, Left: 6, Right: 6},
															CornerRadius: 4.5,
															Background:   pal.accentSoft,
															FlexShrink:   core.NoShrink,
														}
													},
													Children: []core.Node{
														core.Text{
															Content: fmt.Sprintf("%s × %s", formatFloat(b[2]), formatFloat(b[3])),
															StyleFunc: func() core.Style {
																pal := paletteFor(cx.Env().Dark())
																return core.Style{Color: pal.accentText, FontSize: 10, FontFamily: core.FontMonospace, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums}
															},
														},
													},
												},
											},
										},
										iconButton(cx, "nsgo-devtools-clear-inspect", icoClose.get(), func() string { return locales.For(cx).ClearInspect() }, nil, func() {
											ps.selectNode(0)
										}),
									},
								},
								core.Scroll{
									Style: core.Style{FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)},
									Children: []core.Node{
										core.View{
											Style:    core.Style{Direction: core.Column, Padding: core.Edges{Top: 8, Bottom: 10, Left: 10, Right: 10}, Gap: 6},
											Children: detailLines,
										},
									},
								},
							},
						}
					}),
				},
			},
		},
	}
}

func detailRow(cx *core.Scope, key, value string) core.Node {
	return core.View{
		Style: core.Style{Direction: core.Row, Gap: 8, AlignItems: core.AlignCenter},
		Children: []core.Node{
			core.Text{
				Content: key,
				StyleFunc: func() core.Style {
					pal := paletteFor(cx.Env().Dark())
					return core.Style{Color: pal.muted, FontSize: 11, Width: core.Pt(56), FlexShrink: core.NoShrink}
				},
			},
			core.Text{
				MaxLines: 1,
				Content:  value,
				StyleFunc: func() core.Style {
					pal := paletteFor(cx.Env().Dark())
					return core.Style{Color: pal.text, FontSize: 11, FontFamily: core.FontMonospace, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}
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

func shortFileSite(site string) string {
	parts := splitSlash(site)
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return site
}

func signalValueColor(typ string, pal panelPalette) core.Color {
	switch typ {
	case "string":
		return pal.syntaxStr
	case "bool":
		return pal.syntaxTag
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "float32", "float64":
		return pal.syntaxNum
	default:
		return pal.text
	}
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
				iconButton(cx, "nsgo-devtools-refresh", icoRefresh.get(), func() string { return locales.For(cx).Refresh() }, nil, ps.refreshState),
			),
			core.Show{
				When: func() bool { return ps.editErr.Get() != "" },
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						StyleFunc: func() core.Style {
							pal := paletteFor(cx.Env().Dark())
							return core.Style{
								Padding:      core.Edges{Top: 6, Bottom: 6, Left: 12, Right: 12},
								Background:   pal.dangerSoft,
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
						Style: core.Style{Direction: core.Column},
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
											Gap:          6,
											Padding:      core.Edges{Top: 10, Bottom: 10, Left: 12, Right: 12},
											Borders:      core.Edges{Bottom: 1},
											BorderColors: core.EdgeColors{Bottom: pal.border},
										}
									},
									Children: []core.Node{
										core.View{
											Style: core.Style{Direction: core.Row, JustifyContent: core.JustifySpaceBetween, AlignItems: core.AlignCenter, Gap: 6},
											Children: []core.Node{
												core.View{
													Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
													Children: []core.Node{
														core.Text{
															MaxLines: 1,
															ContentFunc: func() string {
																f := item()
																if f.val.Site != "" {
																	return shortFileSite(f.val.Site)
																}
																return f.ownerName
															},
															StyleFunc: func() core.Style {
																pal := paletteFor(cx.Env().Dark())
																return core.Style{
																	Color:      pal.text,
																	FontSize:   11.5,
																	FontWeight: core.FontWeightMedium,
																	FontFamily: core.FontMonospace,
																	FlexShrink: core.Shrink(1),
																	MinWidth:   core.Pt(0),
																}
															},
														},
														core.View{
															StyleFunc: func() core.Style {
																pal := paletteFor(cx.Env().Dark())
																return core.Style{
																	Padding:      core.Edges{Top: 1, Bottom: 1, Left: 5, Right: 5},
																	CornerRadius: 4,
																	Background:   pal.surface,
																	BorderWidth:  1,
																	BorderColor:  pal.border,
																	FlexShrink:   core.NoShrink,
																}
															},
															Children: []core.Node{
																core.Text{
																	ContentFunc: func() string { return item().val.Type },
																	StyleFunc: func() core.Style {
																		pal := paletteFor(cx.Env().Dark())
																		return core.Style{Color: pal.muted, FontSize: 10, FontFamily: core.FontMonospace}
																	},
																},
															},
														},
													},
												},
												core.Text{
													ContentFunc: func() string {
														return fmt.Sprintf("r:%d", item().val.Readers)
													},
													StyleFunc: func() core.Style {
														pal := paletteFor(cx.Env().Dark())
														return core.Style{
															Color:       pal.faint,
															FontSize:    10.5,
															FontFamily:  core.FontMonospace,
															FontVariant: core.FontTabularNums,
															FlexShrink:  core.NoShrink,
														}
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
																	FlexBasis:    core.Pt(0),
																	MinWidth:     core.Pt(0),
																	Height:       core.Pt(26),
																	Padding:      core.Edges{Top: 3, Bottom: 3, Left: 8, Right: 8},
																	CornerRadius: 6,
																	BorderCurve:  core.BorderCurveContinuous,
																	Background:   pal.bg,
																	BorderWidth:  1.5,
																	BorderColor:  pal.accent,
																	Shadows:      []core.BoxShadow{{Spread: 2, Color: pal.accentSoft}},
																	Color:        pal.text,
																	FontFamily:   core.FontMonospace,
																	FontSize:     11.5,
																}
															},
														},
														primaryButton(cx, "nsgo-devtools-signal-apply", func() string {
															return locales.For(cx).Apply()
														}, func() {
															ps.applySignalEdit(sigID, ps.editDraft.GetUntracked())
														}),
													},
												}
											},
											Else: func(cx *core.Scope) core.Node {
												return core.View{
													TestID: fmt.Sprintf("nsgo-devtools-signal-val-%d", sigID),
													StyleFunc: func() core.Style {
														pal := paletteFor(cx.Env().Dark())
														return core.Style{
															Direction:    core.Row,
															AlignItems:   core.AlignCenter,
															Padding:      core.Edges{Top: 5, Bottom: 5, Left: 8, Right: 8},
															CornerRadius: 6,
															BorderCurve:  core.BorderCurveContinuous,
															Background:   pal.surface,
															BorderWidth:  1,
															BorderColor:  pal.border,
															Hover:        &core.Style{BorderColor: pal.borderStrong},
														}
													},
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
																col := signalValueColor(item().val.Type, pal)
																return core.Style{
																	Color:       col,
																	FontSize:    12,
																	FontFamily:  core.FontMonospace,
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
							}),
						},
					},
				},
			},
		},
	}
}

type commitOriginScope struct {
	multiGraph   bool
	multiSurface bool
}

func computeCommitOriginScope(commits []commitEntry, surfaces []idev.Surface, target idev.Surface) commitOriginScope {
	var sc commitOriginScope
	haveGraph := false
	firstGraph := 0
	haveSurface := false
	firstSurface := 0

	seenGraph := func(g int) {
		if !haveGraph {
			haveGraph, firstGraph = true, g
		} else if g != firstGraph {
			sc.multiGraph = true
		}
	}
	seenSurface := func(id int) {
		if !haveSurface {
			haveSurface, firstSurface = true, id
		} else if id != firstSurface {
			sc.multiSurface = true
		}
	}

	if target != nil {
		seenGraph(target.Graph())
		seenSurface(target.ID())
	}
	for _, s := range surfaces {
		if s != nil {
			seenGraph(s.Graph())
			seenSurface(s.ID())
		}
	}
	for _, c := range commits {
		seenGraph(c.graph)
		seenSurface(c.surface)
	}
	return sc
}

func commitMatchesSurface(c commitEntry, target idev.Surface) bool {
	if target == nil {
		return true
	}
	return c.graph == target.Graph() && c.surface == target.ID()
}

func formatCommitOrigin(c commitEntry, sc commitOriginScope) string {
	if sc.multiGraph {
		return fmt.Sprintf("g%d:s%d", c.graph, c.surface)
	}
	return fmt.Sprintf("s%d", c.surface)
}

func renderProfilerTab(cx *core.Scope, ps *panelState) core.Node {
	originScope := core.NewMemo(cx, func() commitOriginScope {
		return computeCommitOriginScope(ps.commits.Get(), ps.snap.Get().surfaces, ps.currentTarget())
	})
	commits := func() []commitEntry {
		raw := ps.commits.Get()
		onlyCurrent := ps.profilerCurrent.Get()
		target := ps.currentTarget()
		out := make([]commitEntry, 0, len(raw))
		for _, c := range slices.Backward(raw) {
			if onlyCurrent && !commitMatchesSurface(c, target) {
				continue
			}
			out = append(out, c)
		}
		return out
	}
	scopeSeg := func(id string, onlyCurrent bool, label func() string) core.Node {
		return core.View{
			TestID: "nsgo-devtools-profiler-scope-" + id,
			Role:   core.RoleButton,
			StyleFunc: func() core.Style {
				pal := paletteFor(cx.Env().Dark())
				bg := core.Color(0)
				if ps.profilerCurrent.Get() == onlyCurrent {
					bg = pal.bg
				}
				return core.Style{
					Height:         core.Pt(22),
					Padding:        core.Edges{Left: 8, Right: 8},
					CornerRadius:   5,
					BorderCurve:    core.BorderCurveContinuous,
					Background:     bg,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
				}
			},
			OnPress: func(core.PressEvent) {
				ps.profilerCurrent.Set(onlyCurrent)
			},
			Children: []core.Node{
				core.Text{
					ContentFunc: label,
					StyleFunc: func() core.Style {
						pal := paletteFor(cx.Env().Dark())
						col := pal.muted
						w := core.FontWeightNormal
						if ps.profilerCurrent.Get() == onlyCurrent {
							col = pal.text
							w = core.FontWeightMedium
						}
						return core.Style{Color: col, FontSize: 11, FontWeight: w}
					},
				},
			},
		}
	}

	return core.View{
		Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0), Direction: core.Column},
		Children: []core.Node{
			renderToolbar(cx,
				iconButtonFunc(cx, "nsgo-devtools-profiler-pause", func() *core.SVG {
					if ps.snap.Get().profilerPaused {
						return icoPlay.get()
					}
					return icoPause.get()
				}, func() string {
					m := locales.For(cx)
					if ps.snap.Get().profilerPaused {
						return m.Resume()
					}
					return m.Pause()
				}, func() bool { return ps.snap.Get().profilerPaused }, store.toggleProfilerPaused),
				iconButton(cx, "nsgo-devtools-clear", icoTrash.get(), func() string { return locales.For(cx).Clear() }, nil, store.clearCommits),
				iconButton(cx, "nsgo-devtools-refresh", icoRefresh.get(), func() string { return locales.For(cx).Refresh() }, nil, ps.refreshProfiler),
				core.Show{
					When: func() bool {
						sc := originScope.Get()
						return sc.multiGraph || sc.multiSurface
					},
					Then: func(cx *core.Scope) core.Node {
						return core.View{
							StyleFunc: func() core.Style {
								pal := paletteFor(cx.Env().Dark())
								return core.Style{
									Direction:    core.Row,
									AlignItems:   core.AlignCenter,
									Gap:          2,
									Margin:       core.Edges{Left: 4},
									Padding:      core.Edges{Top: 2, Bottom: 2, Left: 2, Right: 2},
									CornerRadius: 7,
									BorderCurve:  core.BorderCurveContinuous,
									Background:   pal.surface,
								}
							},
							Children: []core.Node{
								scopeSeg("all", false, func() string { return locales.For(cx).ProfilerAll() }),
								scopeSeg("current", true, func() string { return locales.For(cx).ProfilerCurrent() }),
							},
						}
					},
				},
			),
			core.Scroll{
				Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0)},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Column, Padding: core.Edges{Top: 10, Bottom: 12, Left: 12, Right: 12}, Gap: 8},
						Children: []core.Node{
							sectionHeading(cx, func() string { return locales.For(cx).CommitsHeading() }),
							core.Show{
								When: func() bool { return len(commits()) == 0 },
								Then: func(cx *core.Scope) core.Node {
									return emptyText(cx, func() string { return locales.For(cx).NoCommits() })
								},
							},
							core.Each(commits, func(c commitEntry) uint64 { return c.id }, func(cx *core.Scope, item func() commitEntry, _ func() int) core.Node {
								commitID := item().id
								return core.View{
									TestID: fmt.Sprintf("nsgo-devtools-commit-%d", commitID),
									StyleFunc: func() core.Style {
										pal := paletteFor(cx.Env().Dark())
										return core.Style{
											Direction:    core.Column,
											Gap:          3,
											Padding:      core.Edges{Top: 7, Bottom: 7},
											Borders:      core.Edges{Bottom: 1},
											BorderColors: core.EdgeColors{Bottom: pal.border},
										}
									},
									Children: []core.Node{
										core.View{
											Style: core.Style{Direction: core.Row, JustifyContent: core.JustifySpaceBetween, AlignItems: core.AlignCenter, Gap: 6},
											Children: []core.Node{
												core.View{
													Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
													Children: []core.Node{
														core.Text{
															ContentFunc: func() string {
																c := item()
																return fmt.Sprintf("#%d · %d items", c.id, c.items)
															},
															StyleFunc: func() core.Style {
																pal := paletteFor(cx.Env().Dark())
																return core.Style{Color: pal.text, FontSize: 11.5, FontFamily: core.FontMonospace, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums}
															},
														},
														core.Show{
															When: func() bool {
																sc := originScope.Get()
																return sc.multiGraph || sc.multiSurface
															},
															Then: func(cx *core.Scope) core.Node {
																return core.View{
																	TestID: fmt.Sprintf("nsgo-devtools-commit-origin-%d", commitID),
																	StyleFunc: func() core.Style {
																		pal := paletteFor(cx.Env().Dark())
																		return core.Style{
																			Padding:      core.Edges{Top: 1, Bottom: 1, Left: 5, Right: 5},
																			CornerRadius: 5,
																			Background:   pal.surface,
																			BorderWidth:  1,
																			BorderColor:  pal.border,
																			FlexShrink:   core.NoShrink,
																		}
																	},
																	Children: []core.Node{
																		core.Text{
																			ContentFunc: func() string {
																				return formatCommitOrigin(item(), originScope.Get())
																			},
																			StyleFunc: func() core.Style {
																				pal := paletteFor(cx.Env().Dark())
																				return core.Style{
																					Color:       pal.textSub,
																					FontSize:    10,
																					FontFamily:  core.FontMonospace,
																					FontWeight:  core.FontWeightMedium,
																					FontVariant: core.FontTabularNums,
																				}
																			},
																		},
																	},
																}
															},
														},
													},
												},
												core.View{
													StyleFunc: func() core.Style {
														pal := paletteFor(cx.Env().Dark())
														ms := float64(item().took.Microseconds()) / 1000
														bg := pal.successSoft
														if ms >= 16 {
															bg = pal.dangerSoft
														} else if ms >= 8 {
															bg = pal.warnSoft
														}
														return core.Style{
															Padding:      core.Edges{Top: 1, Bottom: 1, Left: 6, Right: 6},
															CornerRadius: 5,
															Background:   bg,
														}
													},
													Children: []core.Node{
														core.Text{
															ContentFunc: func() string {
																ms := float64(item().took.Microseconds()) / 1000
																return fmt.Sprintf("%.2f ms", ms)
															},
															StyleFunc: func() core.Style {
																pal := paletteFor(cx.Env().Dark())
																ms := float64(item().took.Microseconds()) / 1000
																col := pal.success
																if ms >= 16 {
																	col = pal.danger
																} else if ms >= 8 {
																	col = pal.warn
																}
																return core.Style{Color: col, FontSize: 10.5, FontFamily: core.FontMonospace, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums}
															},
														},
													},
												},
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
														return core.Style{Color: pal.muted, FontSize: 10.5, FontFamily: core.FontMonospace}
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
											AlignItems:     core.AlignCenter,
											Gap:            8,
											Padding:        core.Edges{Top: 6, Bottom: 6},
											Borders:        core.Edges{Bottom: 1},
											BorderColors:   core.EdgeColors{Bottom: pal.border},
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
												return core.Style{Color: pal.text, FontSize: 11, FontFamily: core.FontMonospace, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}
											},
										},
										core.Text{
											ContentFunc: func() string {
												c := item()
												ms := float64(c.Took) / 1e6
												return fmt.Sprintf("×%d · %.2fms", c.Runs, ms)
											},
											StyleFunc: func() core.Style {
												pal := paletteFor(cx.Env().Dark())
												return core.Style{Color: pal.accentText, FontSize: 10.5, FontFamily: core.FontMonospace, FontVariant: core.FontTabularNums, FlexShrink: core.NoShrink}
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
				iconButton(cx, "nsgo-devtools-refresh", icoRefresh.get(), func() string { return locales.For(cx).Refresh() }, nil, ps.refreshCausal),
			),
			core.Scroll{
				Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0)},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Column, Padding: core.Edges{Top: 10, Bottom: 12, Left: 12, Right: 12}, Gap: 8},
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
														Padding:      core.Edges{Top: 6, Bottom: 6},
														Borders:      core.Edges{Bottom: 1},
														BorderColors: core.EdgeColors{Bottom: pal.border},
													}
												},
												Children: []core.Node{
													core.Text{
														SpansFunc: func() []core.Span {
															pal := paletteFor(cx.Env().Dark())
															r := item().run
															base := core.Style{FontFamily: core.FontMonospace, FontSize: 11, FontVariant: core.FontTabularNums}
															muted := base
															muted.Color = pal.muted
															text := base
															text.Color = pal.text
															arrow := base
															arrow.Color = pal.accent
															return []core.Span{
																{Content: fmt.Sprintf("#%d sig:%d ", r.Cause.Seq, r.Cause.SignalID), Style: muted},
																{Content: formatSite(r.Cause.Site), Style: text},
																{Content: " → ", Style: arrow},
																{Content: r.Kind + " " + formatSite(r.Site), Style: text},
															}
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
														Padding:      core.Edges{Top: 6, Bottom: 6},
														Borders:      core.Edges{Bottom: 1},
														BorderColors: core.EdgeColors{Bottom: pal.border},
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
															return core.Style{Color: pal.text, FontSize: 11, FontFamily: core.FontMonospace, FontVariant: core.FontTabularNums}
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

	segItem := func(id string, lvl int, label func() string) core.Node {
		return core.View{
			TestID: "nsgo-devtools-log-level-" + id,
			Role:   core.RoleButton,
			StyleFunc: func() core.Style {
				pal := paletteFor(cx.Env().Dark())
				active := ps.logLevel.Get() == lvl
				bg := core.Color(0)
				if active {
					bg = pal.bg
				}
				return core.Style{
					Height:         core.Pt(22),
					Padding:        core.Edges{Left: 8, Right: 8},
					CornerRadius:   5,
					BorderCurve:    core.BorderCurveContinuous,
					Background:     bg,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
				}
			},
			OnPress: func(core.PressEvent) {
				ps.logLevel.Set(lvl)
			},
			Children: []core.Node{
				core.Text{
					ContentFunc: label,
					StyleFunc: func() core.Style {
						pal := paletteFor(cx.Env().Dark())
						col := pal.muted
						w := core.FontWeightNormal
						if ps.logLevel.Get() == lvl {
							col = pal.text
							w = core.FontWeightMedium
						}
						return core.Style{Color: col, FontSize: 11, FontWeight: w}
					},
				},
			},
		}
	}

	return core.View{
		Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0), Direction: core.Column},
		Children: []core.Node{
			renderToolbar(cx,
				filterInput(cx, "nsgo-devtools-logs-filter", ps.logFilter),
				iconButton(cx, "nsgo-devtools-clear", icoTrash.get(), func() string { return locales.For(cx).Clear() }, nil, ClearLogs),
			),
			core.View{
				StyleFunc: func() core.Style {
					pal := paletteFor(cx.Env().Dark())
					return core.Style{
						Direction:    core.Row,
						AlignItems:   core.AlignCenter,
						Padding:      core.Edges{Top: 6, Bottom: 6, Left: 10, Right: 10},
						Background:   pal.bg,
						Borders:      core.Edges{Bottom: 1},
						BorderColors: core.EdgeColors{Bottom: pal.border},
					}
				},
				Children: []core.Node{
					core.View{
						StyleFunc: func() core.Style {
							pal := paletteFor(cx.Env().Dark())
							return core.Style{
								Direction:    core.Row,
								AlignItems:   core.AlignCenter,
								Gap:          2,
								Padding:      core.Edges{Top: 2, Bottom: 2, Left: 2, Right: 2},
								CornerRadius: 7,
								BorderCurve:  core.BorderCurveContinuous,
								Background:   pal.surface,
							}
						},
						Children: []core.Node{
							segItem("all", -1, func() string { return locales.For(cx).LevelAll() }),
							segItem("debug", int(LogDebug), func() string { return locales.For(cx).LevelDebug() }),
							segItem("info", int(LogInfo), func() string { return locales.For(cx).LevelInfo() }),
							segItem("warn", int(LogWarn), func() string { return locales.For(cx).LevelWarn() }),
							segItem("error", int(LogError), func() string { return locales.For(cx).LevelError() }),
						},
					},
				},
			},
			core.Scroll{
				Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0)},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Column},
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
										bg := core.Color(0)
										switch item().level {
										case LogError:
											bg = pal.dangerSoft
										case LogWarn:
											bg = pal.warnSoft
										}
										return core.Style{
											Direction:    core.Row,
											AlignItems:   core.AlignCenter,
											Gap:          8,
											Padding:      core.Edges{Top: 7, Bottom: 7, Left: 12, Right: 12},
											Background:   bg,
											Borders:      core.Edges{Bottom: 1},
											BorderColors: core.EdgeColors{Bottom: pal.border},
										}
									},
									Children: []core.Node{
										core.View{
											StyleFunc: func() core.Style {
												pal := paletteFor(cx.Env().Dark())
												col := pal.muted
												switch item().level {
												case LogWarn:
													col = pal.warn
												case LogError:
													col = pal.danger
												case LogInfo:
													col = pal.accent
												}
												return core.Style{
													Width:        core.Pt(6),
													Height:       core.Pt(6),
													CornerRadius: 999,
													Background:   col,
													FlexShrink:   core.NoShrink,
												}
											},
										},
										core.Text{
											ContentFunc: func() string {
												e := item()
												return e.at.Format("15:04:05")
											},
											StyleFunc: func() core.Style {
												pal := paletteFor(cx.Env().Dark())
												return core.Style{Color: pal.faint, FontSize: 10.5, FontFamily: core.FontMonospace, FontVariant: core.FontTabularNums, FlexShrink: core.NoShrink}
											},
										},
										core.Text{
											ContentFunc: func() string { return item().message },
											StyleFunc: func() core.Style {
												pal := paletteFor(cx.Env().Dark())
												return core.Style{Color: pal.text, FontSize: 11.5, FontFamily: core.FontMonospace, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}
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

func sectionHeading(cx *core.Scope, title func() string) core.Node {
	return core.Text{
		ContentFunc: title,
		StyleFunc: func() core.Style {
			pal := paletteFor(cx.Env().Dark())
			return core.Style{
				Color:         pal.faint,
				FontSize:      10,
				FontWeight:    core.FontWeightSemibold,
				LetterSpacing: 0.6,
				TextTransform: core.TextTransformUppercase,
				Padding:       core.Edges{Top: 2},
			}
		},
	}
}

func emptyText(cx *core.Scope, title func() string) core.Node {
	return core.Text{
		ContentFunc: title,
		StyleFunc: func() core.Style {
			pal := paletteFor(cx.Env().Dark())
			return core.Style{
				Color:    pal.muted,
				FontSize: 12,
				Padding:  core.Edges{Top: 18, Bottom: 18, Left: 12, Right: 12},
			}
		},
	}
}

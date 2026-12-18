package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// LinkHint is where a link goes in a tooltip's look: the link's title,
// when it has one, above its destination, whose scheme, host and port stay
// whole and read left to right in every language while the rest gives way,
// cut in its middle: what links show as the pointer rests on them.
type LinkHint base.LinkHint

// linkHint is LinkHint as base's components take it.
func linkHint(h base.LinkHint) core.Node { return LinkHint(h) }

// Render implements core.Node.
func (h LinkHint) Render(cx *core.Scope) core.Node {
	colors := ColorsOf(cx)
	var lines []core.Node
	if h.Title != "" {
		lines = append(lines, core.Text{Content: h.Title, MaxLines: 1, TestID: "link-hint-title",
			Style:     TypeCaption.Merge(core.Style{FontWeight: core.FontWeightSemibold, MaxWidth: core.Pt(480)}),
			StyleFunc: Colored(colors.Background)})
	}
	if h.Head != "" || h.Rest != "" {
		faded := func() core.Style { return core.Style{Color: Alpha(colors.Background(), 0.75)} }
		ltr := core.Style{WritingDirection: core.WritingLTR}
		lines = append(lines, core.View{TestID: "link-hint-url",
			Style: core.Style{Direction: core.Row, LayoutDirection: core.DirectionLTR, MinWidth: core.Pt(0)},
			Children: []core.Node{
				core.Text{Content: h.Head, MaxLines: 1, Style: TypeCaption.Merge(ltr).Merge(core.Style{FlexShrink: core.NoShrink}), StyleFunc: faded},
				core.Text{Content: h.Rest, MaxLines: 1, EllipsizeMode: core.EllipsizeMiddle,
					Style: TypeCaption.Merge(ltr).Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}), StyleFunc: faded},
			}})
	}
	return core.View{Style: core.Style{CornerRadius: RadiusSmall, Padding: core.Symmetric(4, 8), Gap: 2},
		StyleFunc: func() core.Style {
			return core.Style{Background: colors.Text(), Shadows: FinOf(cx).Raised().Shadows}
		},
		Children: lines}
}

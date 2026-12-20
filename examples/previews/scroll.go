package main

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
)

func init() {
	add("scroll/basic", func(cx *core.Scope) core.Node {
		tr := words(cx)
		var rows []core.Node
		for i := range 30 {
			rows = append(rows, core.Text{Content: fmt.Sprintf(tr("Row %d", "第 %d 行"), i+1), Style: textBody})
		}
		return core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			core.VStack(core.Style{Padding: core.All(16), Gap: 12}, rows...),
		}}
	})
	add("scroll/paging", func(cx *core.Scope) core.Node {
		tr := words(cx)
		var pages []core.Node
		for i := range 4 {
			pages = append(pages, core.VStack(
				core.Style{Width: core.Pct(100), Height: core.Pct(100), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
				core.Text{Content: fmt.Sprintf(tr("Page %d of 4", "第 %d 页，共 4 页"), i+1), Style: core.Style{FontSize: 20, FontWeight: core.FontWeightBold}.WithColor(core.ColorText)},
				core.Text{Content: tr("Swipe or scroll up for the next.", "滑动或向上滚动看下一页。"), Style: textMuted},
			))
		}
		return core.Scroll{
			Behavior: core.ScrollBehavior{
				Paging:                    true,
				KeyboardDismissMode:       core.KeyboardDismissOnDrag,
				KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
			},
			Style:    core.Style{FlexGrow: 1},
			Children: pages,
		}
	})
}

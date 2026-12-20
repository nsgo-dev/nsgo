// Command counter is the counter case on NSGo: a count and two buttons.
package main

import (
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/benchmark/internal/bench"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

var (
	page = core.Style{FlexGrow: 1, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 16}
	big  = core.Style{FontSize: 56, FontWeight: core.FontWeightBold}
)

func root(cx *core.Scope) core.Node {
	count := core.NewSignal(cx, 0)
	// The first frame after the first commit is ready.
	cx.RequestAnimationFrame(func(time.Time) { bench.Frame() })
	return core.VStack(page,
		core.Text{ContentFunc: core.Format("%d", count), Style: big},
		core.HStack(core.Style{Gap: 8},
			ui.Button{Text: "−1", Variant: ui.ButtonSecondary, OnPress: func() { count.Update(func(n int) int { return n - 1 }) }},
			ui.Button{Text: "+1", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }},
		),
	)
}

func main() { nsgo.Run(root, nsgo.WindowSize(360, 260)) }

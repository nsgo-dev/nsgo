// Command nsgo is the Android list frame-pacing case on NSGo: 1,000 recycled rows of variable-height text in a core.List, flung by adb ([README](../README.md)).
package main

import (
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
)

// rows and clauses are the dataset every framework's app shows; the RecyclerView and NSH apps hold the same text.
const rows = 1000

var clauses = []string{
	"Recycled rows change line count dynamically as items scroll into the viewport.",
	"Fast flings and immediate direction reversals stress layout measurement, text shaping, and native view reuse.",
	"Android 60 Hz and 120 Hz frame pacing depends on keeping Go commits, pipe IPC, Java UI work, and GPU submission within one vsync.",
	"Variable-height text paragraphs avoid uniform slot geometry and require accurate prefix-sum height updates.",
	"Comparing NSGo against native RecyclerView and NSH isolates engine, IPC, and platform rendering overhead.",
	"Consistent datasets allow reproducible P50, P95, and P99 frame-interval and jank checks across hardware profiles.",
}

// body is row i's paragraph: 1 to 6 clauses, rotating through the list.
func body(i int) string {
	n := i%len(clauses) + 1
	parts := make([]string, n)
	for j := range n {
		parts[j] = clauses[(i+j)%len(clauses)]
	}
	return strings.Join(parts, " ")
}

func root(*core.Scope) core.Node {
	return core.List{
		Count:         func() int { return rows },
		EstimatedSize: 88,
		Gap:           8,
		Style:         core.Style{FlexGrow: 1, Padding: core.Symmetric(12, 16), Background: core.RGB(0xf8fafc)},
		Row: func(cx *core.Scope, r core.ListRow) core.Node {
			return core.View{
				Style: core.Style{Padding: core.All(12), Gap: 4, CornerRadius: 10, Background: core.RGB(0xffffff), BorderWidth: 1, BorderColor: core.RGB(0xe2e8f0)},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Row, JustifyContent: core.JustifySpaceBetween, AlignItems: core.AlignCenter},
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string { return "Row " + strconv.Itoa(r.Index()) },
								Style:       core.Style{FontSize: 15, FontWeight: core.FontWeightSemibold, Color: core.RGB(0x0f172a)},
							},
							core.Text{
								ContentFunc: func() string { return strconv.Itoa(r.Index()%len(clauses)+1) + " clauses" },
								Style:       core.Style{FontSize: 12, Color: core.RGB(0x64748b)},
							},
						},
					},
					core.Text{
						ContentFunc: func() string { return body(r.Index()) },
						Style:       core.Style{FontSize: 14, LineHeight: 20, Color: core.RGB(0x334155)},
					},
				},
			}
		},
	}
}

func main() { nsgo.Run(root) }

package ui

import (
	"fmt"
	"io"
	"log"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func BenchmarkCommandCustomRowFilter(b *testing.B) {
	items := make([]base.CommandItem, 0, 100)
	for i := range 100 {
		title := fmt.Sprintf("Command %03d", i)
		item := base.CommandItem{
			ID:          title,
			Label:       title,
			Description: fmt.Sprintf("Description for %03d", i),
			Group:       fmt.Sprintf("Group %d", i%4),
		}
		if i%2 == 0 {
			item.Shortcut = "mod+k"
		}
		items = append(items, item)
	}
	queries := []string{"1", "12", "2", "23", "3", "34", "4", "45"}

	run := func(b *testing.B, useRow bool) {
		oldOut := log.Writer()
		log.SetOutput(io.Discard)
		defer log.SetOutput(oldOut)

		root := core.NewRoot(core.RootOptions{
			Post:         func(func()) {},
			Clock:        core.NewManualClock(time.Unix(0, 0)),
			RequestFrame: func() {},
		})
		defer root.Dispose()

		query := core.NewSignal(root, "")
		tree := core.NewTree(root, core.ApproxTextEngine{})
		tree.SetViewPacing(false)
		tree.Resize(core.Size{Width: 640, Height: 440}, core.Geometry{})
		tree.Mount(func(cx *core.Scope) core.Node {
			cx.SetTheme(core.DefaultTheme())
			cmd := Command{
				Items: func() []base.CommandItem { return items },
				Query: func() *string {
					q := query.Get()
					return &q
				},
				Style: core.Style{Height: core.Pt(440)},
			}
			if useRow {
				cmd.Row = func(cx *core.Scope, row base.CommandRow) core.Node {
					return core.View{
						Style: core.Style{Direction: core.Row, Gap: 8, FlexGrow: 1},
						Children: []core.Node{
							core.Text{ContentFunc: func() string { return row.Entry().Label }},
							core.Text{ContentFunc: func() string { return row.Entry().Description }},
							core.Text{
								ContentFunc: func() string { return row.Entry().Shortcut },
								StyleFunc: func() core.Style {
									if row.Entry().Shortcut == "" {
										return core.Style{Display: core.DisplayNone}
									}
									return core.Style{}
								},
							},
						},
					}
				}
			} else {
				cmd.RenderItem = func(e base.CommandEntry) core.Node {
					children := []core.Node{
						core.Text{Content: e.Label},
						core.Text{Content: e.Description},
					}
					if e.Shortcut != "" {
						children = append(children, core.Text{Content: e.Shortcut})
					}
					return core.View{
						Style:    core.Style{Direction: core.Row, Gap: 8, FlexGrow: 1},
						Children: children,
					}
				}
			}
			return cmd
		})
		for range 8 {
			if batch := tree.Commit(); batch == nil {
				break
			}
			if !tree.Pacing() {
				break
			}
			root.RunFrame()
		}
		// Prime the cell pool across the query set before timing.
		for _, q := range queries {
			query.Set(q)
			_ = tree.Commit()
		}

		var commits, creates, deletes int
		b.ReportAllocs()
		b.ResetTimer()
		for i := range b.N {
			query.Set(queries[i%len(queries)])
			if batch := tree.Commit(); batch != nil {
				commits += len(batch.Items)
				for _, it := range batch.Items {
					switch it.Kind {
					case driver.ItemCreate:
						creates++
					case driver.ItemDelete:
						deletes++
					}
				}
			}
		}
		b.ReportMetric(float64(commits)/float64(b.N), "items/op")
		b.ReportMetric(float64(creates)/float64(b.N), "creates/op")
		b.ReportMetric(float64(deletes)/float64(b.N), "deletes/op")
	}

	b.Run("RenderItem", func(b *testing.B) { run(b, false) })
	b.Run("Row", func(b *testing.B) { run(b, true) })
}

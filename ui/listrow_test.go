package ui

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func absX(v *nsgotest.View) driver.Points {
	x := driver.Points(0)
	for ; v != nil; v = v.Parent {
		x += v.Frame.Origin.X
	}
	return x
}

// TestListRowTwoLineAlignment verifies line-1 and line-2 leading slots share
// width and center their icons on the same X coordinate, while title and
// subtitle align on their leading edge.
func TestListRowTwoLineAlignment(t *testing.T) {
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(240), Height: core.Pt(200)}, Children: []core.Node{
			ListRow{
				TestID:           "row",
				Icon:             lucide.Folder,
				Title:            "Build native masonry layout",
				Trailing:         core.Text{Content: "2m", Style: core.Style{FontSize: 11}.WithColor(core.ColorTextMuted)},
				SubtitleIcon:     lucide.GitBranch,
				Subtitle:         "nsgo-dev/nsgo",
				SubtitleTrailing: core.Text{Content: "Running", Style: core.Style{FontSize: 11}.WithColor(core.ColorTextMuted)},
				Selected:         func() bool { return false },
				OnPress:          func() {},
			},
		}}
	})
	row := app.Find("row")
	if len(row.Children) != 2 {
		t.Fatalf("two-line row has %d lines, want 2", len(row.Children))
	}
	line1, line2 := row.Children[0], row.Children[1]
	if len(line1.Children) != 3 || len(line2.Children) != 3 {
		t.Fatalf("line children = (%d, %d), want (3, 3)", len(line1.Children), len(line2.Children))
	}
	slot1, title, trail1 := line1.Children[0], line1.Children[1], line1.Children[2]
	slot2, sub, trail2 := line2.Children[0], line2.Children[1], line2.Children[2]
	if slot1.Frame.Size.Width != listRowLeadingWidth || slot2.Frame.Size.Width != listRowLeadingWidth {
		t.Fatalf("leading slot widths = (%v, %v), want %v", slot1.Frame.Size.Width, slot2.Frame.Size.Width, listRowLeadingWidth)
	}
	icon1, icon2 := slot1.Children[0], slot2.Children[0]
	center1 := absX(icon1) + icon1.Frame.Size.Width/2
	center2 := absX(icon2) + icon2.Frame.Size.Width/2
	if math.Abs(float64(center1-center2)) > 0.5 {
		t.Fatalf("line-1 icon center X = %v, line-2 icon center X = %v, want aligned", center1, center2)
	}
	if absX(title) != absX(sub) {
		t.Fatalf("title X = %v, subtitle X = %v, want aligned", absX(title), absX(sub))
	}
	if absX(trail1)+trail1.Frame.Size.Width > absX(row)+row.Frame.Size.Width {
		t.Fatalf("line-1 trailing overflows row")
	}
	if absX(trail2)+trail2.Frame.Size.Width > absX(row)+row.Frame.Size.Width {
		t.Fatalf("line-2 trailing overflows row")
	}
}

// TestListRowSubtitleWithoutSubIconStillAligns aligns Subtitle under Title
// when line 1 has an icon and line 2 has no SubtitleIcon.
func TestListRowSubtitleWithoutSubIconStillAligns(t *testing.T) {
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(240), Height: core.Pt(120)}, Children: []core.Node{
			ListRow{
				TestID:   "row",
				Icon:     lucide.Bell,
				Title:    "Notifications",
				Subtitle: "3 unread",
			},
		}}
	})
	row := app.Find("row")
	title := row.Children[0].Children[1]
	sub := row.Children[1].Children[1]
	if absX(title) != absX(sub) {
		t.Fatalf("title X = %v, subtitle X = %v, want aligned under title", absX(title), absX(sub))
	}
}

// TestListRowTruncationKeepsTrailing keeps Title and Subtitle to a single
// truncated line inside narrow widths while Trailing and SubtitleTrailing stay
// unshrunk and within the row's right edge.
func TestListRowTruncationKeepsTrailing(t *testing.T) {
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(160), Height: core.Pt(120)}, Children: []core.Node{
			ListRow{
				TestID:           "row",
				Icon:             lucide.File,
				Title:            "A very long task title that must truncate cleanly on one line",
				Trailing:         core.View{TestID: "t1", Style: core.Style{Width: core.Pt(32), Height: core.Pt(14)}},
				SubtitleIcon:     lucide.GitBranch,
				Subtitle:         "organization/repository-with-a-very-long-name-that-truncates",
				SubtitleTrailing: core.View{TestID: "t2", Style: core.Style{Width: core.Pt(40), Height: core.Pt(14)}, Children: []core.Node{core.Text{Content: "OK", Style: core.Style{FontSize: 11}.WithColor(core.ColorTextMuted)}}},
				Selected:         func() bool { return false },
				OnPress:          func() {},
			},
		}}
	})
	row := app.Find("row")
	line1, line2 := row.Children[0], row.Children[1]
	title, sub := line1.Children[1], line2.Children[1]
	t1, t2 := app.Find("t1"), app.Find("t2")
	if t1.Frame.Size.Width != 32 || t2.Frame.Size.Width != 40 {
		t.Fatalf("trailing widths shrank: t1=%v t2=%v, want 32 and 40", t1.Frame.Size.Width, t2.Frame.Size.Width)
	}
	if title.Frame.Size.Height > 22 {
		t.Fatalf("title wrapped onto multiple lines: height = %v", title.Frame.Size.Height)
	}
	if sub.Frame.Size.Height > 18 {
		t.Fatalf("subtitle wrapped onto multiple lines: height = %v", sub.Frame.Size.Height)
	}
	if absX(title)+title.Frame.Size.Width > absX(t1) {
		t.Fatalf("title overlaps trailing: title end=%v, trailing start=%v", absX(title)+title.Frame.Size.Width, absX(t1))
	}
	if absX(sub)+sub.Frame.Size.Width > absX(t2) {
		t.Fatalf("subtitle overlaps subtitle trailing: sub end=%v, trailing start=%v", absX(sub)+sub.Frame.Size.Width, absX(t2))
	}
}

// TestListRowSelectionNoHoverAndDimmed verifies ListRow has two looks (default
// and selected, with no hover fill), fades content when Dimmed while keeping
// the selected fill full strength, and updates reactive text in place.
func TestListRowSelectionNoHoverAndDimmed(t *testing.T) {
	var selected, done *core.Signal[bool]
	var title, sub *core.Signal[string]
	pressed := 0
	app, p := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		selected = core.NewSignal(cx, false)
		done = core.NewSignal(cx, true)
		title = core.NewSignal(cx, "Initial title")
		sub = core.NewSignal(cx, "")
		return core.View{Style: core.Style{Width: core.Pt(240), Height: core.Pt(120)}, Children: []core.Node{
			ListRow{
				TestID:       "row",
				Icon:         lucide.Check,
				TitleFunc:    title.Get,
				SubtitleFunc: sub.Get,
				Selected:     selected.Get,
				Dimmed:       done.Get,
				OnPress:      func() { pressed++; selected.Set(true) },
			},
		}}
	})
	row := app.Find("row")
	// Default: no fill, dimmed inner content, single line when SubtitleFunc is empty.
	if row.Style.Background != 0 {
		t.Fatalf("unselected background = %x, want 0", row.Style.Background)
	}
	if len(row.Children) != 1 || row.Children[0].Style.Opacity >= 1 {
		t.Fatalf("dimmed row content opacity = %v, want < 1", row.Children[0].Style.Opacity)
	}
	if len(row.Children[0].Children) != 1 {
		t.Fatalf("empty SubtitleFunc rendered %d lines, want 1", len(row.Children[0].Children))
	}
	// Hovering does not add a hover fill.
	app.Hover("row")
	if got := app.Find("row").Style.Background; got != 0 {
		t.Fatalf("hovered unselected row background = %x, want 0 (no hover look)", got)
	}
	// Pressing selects it even while dimmed.
	app.Press("row")
	if pressed != 1 || !app.Find("row").Props.Selected {
		t.Fatalf("pressing dimmed row: pressed=%d selected=%v", pressed, app.Find("row").Props.Selected)
	}
	if got := app.Find("row").Style.Background; got != Alpha(p.Text, 0.1) {
		t.Fatalf("selected background = %x, want %x", got, Alpha(p.Text, 0.1))
	}
	// Updating TitleFunc, SubtitleFunc and Dimmed updates in place on the same row.
	rowID := app.Find("row").ID
	app.Post(func() {
		title.Set("Updated title")
		sub.Set("Shown subtitle")
		done.Set(false)
	})
	app.Settle()
	after := app.Find("row")
	if after.ID != rowID {
		t.Fatalf("ListRow remounted on reactive update: %v -> %v", rowID, after.ID)
	}
	app.Find("text:Updated title")
	app.Find("text:Shown subtitle")
	if after.Children[0].Style.Opacity != 1 {
		t.Fatalf("undimmed content opacity = %v, want 1", after.Children[0].Style.Opacity)
	}
}

// TestListRowInsideList verifies content-only ListRow fits inside ui.List
// without double padding or nested interactive roles.
func TestListRowInsideList(t *testing.T) {
	items := []struct{ id, title, sub string }{
		{"a", "Alpha", "repo-a"},
		{"b", "Beta", "repo-b"},
	}
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		sel := NewSelection(cx, false)
		return core.View{Style: core.Style{Width: core.Pt(260), Height: core.Pt(200)}, Children: []core.Node{
			List{
				Label:         "Tasks",
				Selection:     sel,
				Count:         func() int { return len(items) },
				Key:           func(i int) any { return items[i].id },
				EstimatedSize: 52,
				Row: func(cx *core.Scope, row core.ListRow) core.Node {
					return ListRow{
						TestID:       "item-" + items[core.Untracked(cx, row.Index)].id,
						Icon:         lucide.File,
						TitleFunc:    func() string { return items[row.Index()].title },
						SubtitleIcon: lucide.GitBranch,
						SubtitleFunc: func() string { return items[row.Index()].sub },
					}
				},
				Style: core.Style{Height: core.Pt(180)},
			},
		}}
	})
	itemA := app.Find("item-a")
	if itemA.Props.Role == core.RoleButton {
		t.Fatalf("content-only ListRow inside ui.List should not expose nested RoleButton")
	}
	if itemA.Frame.Size.Width < 200 {
		t.Fatalf("ListRow inside ui.List did not fill row width: width = %v", itemA.Frame.Size.Width)
	}
}

// TestListRowCustomLeadingSlots verifies LeadingWidth widens both slots
// without inflating line 1's height, and custom SubtitleLeading keeps its own
// width when line 1 has no leading slot or explicit LeadingWidth.
func TestListRowCustomLeadingSlots(t *testing.T) {
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(240), Height: core.Pt(200)}, Children: []core.Node{
			ListRow{
				TestID:       "wide",
				Icon:         lucide.Folder,
				LeadingWidth: 32,
				Title:        "Wide leading",
				SubtitleIcon: lucide.GitBranch,
				Subtitle:     "aligned",
			},
			ListRow{
				TestID:          "sublead",
				Title:           "No line-1 leading",
				SubtitleLeading: core.View{TestID: "pill", Style: core.Style{Width: core.Pt(20), Height: core.Pt(12)}},
				Subtitle:        "custom subtitle leading",
			},
		}}
	})
	wide := app.Find("wide")
	line1, line2 := wide.Children[0], wide.Children[1]
	if line1.Children[0].Frame.Size.Width != 32 || line2.Children[0].Frame.Size.Width != 32 {
		t.Fatalf("wide slot widths = (%v, %v), want (32, 32)", line1.Children[0].Frame.Size.Width, line2.Children[0].Frame.Size.Width)
	}
	if line1.Frame.Size.Height > 22 {
		t.Fatalf("LeadingWidth=32 stretched line 1 height to %v, want <= 22", line1.Frame.Size.Height)
	}
	pill := app.Find("pill")
	if pill.Frame.Size.Width != 20 {
		t.Fatalf("custom SubtitleLeading width = %v, want 20", pill.Frame.Size.Width)
	}
}

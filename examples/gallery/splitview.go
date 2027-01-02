package main

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/nsgo-dev/nsgo/examples/gallery/locales"
)

// splitViewPlayground is a SplitView of mailboxes, a mailbox's messages
// and a message, each column a stack of its own. Choosing a row brings
// the next column forward while one column shows, the narrow window's
// way; on iOS the split is UIKit's, whose sidebar the user shows and
// hides, which the event line reports.
func splitViewPlayground(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	env := cx.Env()
	visibility := core.NewSignal(cx, base.AllColumns)
	triple := core.NewSignal(cx, true)
	compactWidth := core.NewSignal(cx, 0.0)
	sidebarWidth := core.NewSignal(cx, float64(base.SplitSidebarWidth))
	contentWidth := core.NewSignal(cx, float64(base.SplitContentWidth))
	mailbox, message := core.NewSignal(cx, 0), core.NewSignal(cx, 0)
	last := core.NewSignal(cx, "")
	mailboxes := []func() string{tr.SplitViewInbox, tr.SplitViewDrafts, tr.SplitViewArchive}
	subjects := []func() string{tr.SplitViewLunchOnFriday, tr.SplitViewReleaseNotes, tr.SplitViewTripPhotos}
	icons := []func() *core.SVG{lucide.Inbox, lucide.File, lucide.Archive}
	// One column shows: a choice brings the next forward.
	compact := func() bool { return compactWidth.Get() > 0 && env.Window().Width < core.Points(compactWidth.Get()) }
	choose := func(next base.ColumnVisibility) {
		if core.Untracked(cx, compact) {
			visibility.Set(next)
		}
	}
	// A page lists its rows in a scroll view, which the header lies over.
	// In a styled sidebar the page and scroll edge stay transparent so the
	// floating Liquid Glass sidebar shows through on every platform.
	page := func(styled, sidebar bool, title func() string, children ...core.Node) base.NavPage {
		if !styled {
			return base.NavPage{TitleFunc: title, Style: core.Style{Padding: core.All(8), Gap: 2}, Children: children}
		}
		scroll := &core.Ref{}
		body := ui.ScrollView{Ref: scroll, Style: core.Style{FlexGrow: 1}, ContentStyle: core.Style{Padding: core.All(8), Gap: 2}, Children: children}
		p := base.NavPage{TitleFunc: title}
		if sidebar {
			p.Style = core.Style{Background: core.Transparent}
			body.EdgeColor = func() core.Color { return core.Transparent }
		}
		p.Children = []core.Node{body}
		return ui.NavPage(cx, p, ui.NavHeader{Scroll: scroll})
	}
	row := func(styled bool, id string, icon func() *core.SVG, title func() string, selected func() bool, press func()) core.Node {
		if styled {
			return ui.ListRow{Icon: icon, TitleFunc: title, Selected: selected, OnPress: press, TestID: id}
		}
		return base.Button{LabelFunc: title, Selected: selected, OnPress: func(core.PressEvent) { press() }, TestID: id,
			Style: bareRow, StyleFunc: bareRowInk(cx), Children: []core.Node{bareTextf(cx, title)}}
	}
	split := func(styled bool) core.Node {
		sidebarNav, contentNav, detailNav := base.NewNav(cx, "mailboxes"), base.NewNav(cx, "messages"), base.NewNav(cx, "message")
		sidebar := sidebarNav.Stack(core.Style{FlexGrow: 1}, func(*core.Scope, string, func() int) base.NavPage {
			rows := make([]core.Node, len(mailboxes))
			for i, name := range mailboxes {
				rows[i] = row(styled, "mailbox-"+name(), icons[i], name, func() bool { return mailbox.Get() == i }, func() {
					mailbox.Set(i)
					if triple.GetUntracked() {
						choose(base.DoubleColumn)
					} else {
						message.Set(0)
						choose(base.DetailOnly)
					}
				})
			}
			return page(styled, true, tr.SplitViewMailboxes, rows...)
		})
		messages := contentNav.Stack(core.Style{FlexGrow: 1}, func(*core.Scope, string, func() int) base.NavPage {
			rows := make([]core.Node, len(subjects))
			for i, subject := range subjects {
				rows[i] = row(styled, "message-"+subject(), lucide.Mail, subject, func() bool { return message.Get() == i }, func() {
					message.Set(i)
					choose(base.DetailOnly)
				})
			}
			return page(styled, false, func() string { return mailboxes[mailbox.Get()]() }, rows...)
		})
		detail := detailNav.Stack(core.Style{FlexGrow: 1}, func(*core.Scope, string, func() int) base.NavPage {
			subject := func() string { return subjects[message.Get()]() }
			p := page(styled, false, subject, core.Text{ContentFunc: func() string { return tr.SplitViewInMailbox(mailboxes[mailbox.Get()]()) },
				Style: core.Style{Padding: core.All(8), FontSize: 13, Color: core.ColorTextMuted}})
			return p
		})
		s := base.SplitView{TestID: "split-view", Visibility: visibility.Get,
			OnVisibilityChange: func(v base.ColumnVisibility) {
				visibility.Set(v)
				last.Set("OnVisibilityChange(" + v.String() + ")")
			},
			CompactWidth: core.Points(compactWidth.Get()),
			SidebarWidth: base.SplitColumnWidth{Ideal: core.Points(sidebarWidth.Get())},
			ContentWidth: base.SplitColumnWidth{Ideal: core.Points(contentWidth.Get())},
			HandleLabel:  tr.SplitViewResizeTheColumns(),
			Sidebar:      sidebar, Detail: detail,
			Style: core.Style{Height: core.Pt(360), CornerRadius: 8, Overflow: core.Hidden, BorderWidth: 1, BorderColor: ui.ColorLine}}
		if triple.Get() {
			s.Content = messages
		}
		if styled {
			return ui.SplitView(s)
		}
		s.HandleStyle = core.Style{Background: ui.ColorLine}
		return s
	}
	return Playground{Title: "SplitView", Fill: true, Start: true, Adapt: adaptTouch, Event: last.Get,
		Base:  Form{Name: "base.SplitView", Start: true, Stage: func() core.Node { return split(false) }},
		Stage: func() core.Node { return split(true) },
		BaseKnobs: []core.Node{
			choiceKnob("Visibility", visibility, options([]base.ColumnVisibility{base.AllColumns, base.DoubleColumn, base.DetailOnly},
				"AllColumns", "DoubleColumn", "DetailOnly")...),
			boolKnob("Content", triple),
			numberKnob("CompactWidth", compactWidth, 0, 1200, 50),
			numberKnob("SidebarWidth", sidebarWidth, 120, 400, 10),
			numberKnob("ContentWidth", contentWidth, 160, 480, 10),
		}}
}

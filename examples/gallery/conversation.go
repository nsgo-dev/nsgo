package main

import (
	"math/rand/v2"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"

	"github.com/nsgo-dev/nsgo/examples/gallery/locales"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/nsgo/ui/chat"
)

// conversationDemo is ui/chat as an app puts it together: the transcript with
// a turn in each state it can be in, a panel on the glass, and the composer
// with its attachments, choices and toolbar. The running turn's reply streams
// in at a fast pace, its characters fading in. Its controls keep their own
// state and nothing behind them runs.
func conversationDemo(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	state := chat.NewConversationState(cx)
	wide := shell.desktop()
	draft := core.NewSignal(cx, "")
	writing := core.NewSignal(cx, true)
	listening := core.NewSignal(cx, false)
	photo, file := core.NewSignal(cx, true), core.NewSignal(cx, true)
	model, modelOpen := core.NewSignal(cx, chatModel("Swift")), core.NewSignal(cx, false)
	effort, tier := core.NewSignal(cx, "medium"), core.NewSignal(cx, "standard")
	branch, worktree := core.NewSignal(cx, "main"), core.NewSignal(cx, true)

	// script is what the AI Chat's scenario id says and calls.
	script := func(id string) (s scenario, say string, tool chatTool, think string) {
		s, _ = findScenario(id)
		for _, st := range s.steps {
			switch {
			case st.say != "":
				say = st.say
			case st.tool != nil:
				tool = *st.tool
			case st.think != "":
				think = st.think
			}
		}
		return s, say, tool, think
	}
	prompt := func(s scenario) chat.View {
		return func(*core.Scope) core.Node {
			var files []core.Node
			if hasImage(s.image) {
				files = append(files, chat.Attachment{Label: chatPhotoFile.name, Detail: chatPhotoFile.size, Image: s.image})
			}
			if s.file != nil {
				files = append(files, chat.Attachment{Label: s.file.name, Detail: s.file.size})
			}
			text := core.Text{Content: s.prompt, Style: core.Style{FontSize: 13, LineHeight: 19}}
			text.Selectable = core.SelectableOn
			if files == nil {
				return text
			}
			return core.Group{core.HStack(core.Style{AlignItems: core.AlignStretch, Wrap: core.Wrap, Gap: 6}, files...), text}
		}
	}
	markdown := func(md string) chat.View {
		return func(*core.Scope) core.Node {
			return chatMarkdown(func() string { return md }, func() bool { return false })
		}
	}
	thought := func(seconds int, text string) chat.Activity {
		return chat.Activity{ID: "think", Icon: lucide.Brain, Action: tr.ChatThoughtFor(seconds), Status: chat.Completed,
			Content: func(*core.Scope) core.Node {
				t := core.Text{Content: text}
				t.Selectable = core.SelectableOn
				return t
			}}
	}
	activity := func(t chatTool, st toolState, status chat.Status) chat.Activity {
		t.state = st
		a := chat.Activity{ID: t.id, Icon: lucide.Terminal, Action: tr.ChatRunCode(), Detail: t.lang + tr.ChatSandboxed(), Status: status, MaxHeight: 320,
			Content: func(cx *core.Scope) core.Node { return toolBody(cx, func() chatTool { return t }) }}
		switch t.kind {
		case "search":
			a.Icon, a.Action, a.Detail = lucide.Globe, tr.ChatWebSearch(), t.query
		case "weather":
			a.Icon, a.Action, a.Detail = lucide.Sun, tr.ChatWeather(), t.city
		}
		return a
	}
	work := func(title string, activities ...chat.Activity) []chat.Step {
		return []chat.Step{{ID: "work", Title: title, Activities: activities}}
	}
	turn := func(status chat.Status, s scenario, steps []chat.Step, final string, footer chat.View) core.Node {
		agent := s.model
		if agent == "" {
			agent = "Swift"
		}
		t := chat.Turn{Status: func() chat.Status { return status }, Conversation: state, Prompt: prompt(s), Footer: footer,
			User: chat.Author{Name: demoPeople[0]}, Agent: chat.Author{Name: string(agent), Icon: lucide.Sparkles},
			Steps:    func() []chat.Step { return steps },
			Summary:  func() string { return tr.ChatWorked(0, 12) },
			Working:  func() string { return tr.ChatWorking(tr.ChatRunning(), 0, 12) },
			HasFinal: func() bool { return final != "" }, ShowActions: func() bool { return status == chat.Completed },
			Actions: func(*core.Scope) core.Node {
				return core.Group{
					chat.IconAction{Label: tr.ChatCopy(), Icon: lucide.Copy, OnPress: func() {}},
					chat.IconAction{Label: tr.ChatRegenerate(), Icon: lucide.RefreshCw, OnPress: func() {}},
					chat.IconAction{Label: tr.ChatGoodReply(), Icon: lucide.ThumbsUp, OnPress: func() {}},
					chat.IconAction{Label: tr.ChatBadReply(), Icon: lucide.ThumbsDown, OnPress: func() {}},
				}
			}}
		if final != "" {
			t.Final = markdown(final)
		}
		return t
	}
	note := func(text string) chat.View {
		return func(*core.Scope) core.Node {
			return core.Text{Content: text, Style: core.Style{FontSize: 13, Color: ui.ColorFaint}}
		}
	}

	guide, guideSay, _, _ := script("guide")
	vision, visionSay, _, _ := script("vision")
	reason, reasonSay, _, reasonThink := script("reason")
	weather, weatherSay, weatherTool, _ := script("weather")
	failing, failingSay, _, _ := script("error")
	offline, _, _, _ := script("offline")
	search, searchSay, searchTool, _ := script("search")
	files := scenario{prompt: "Draft the launch plan and what goes with it."}

	// reply is the running turn's reply as it streams in, about 140 tokens a
	// second at an uneven pace, until Stop; Send streams it again.
	reply := core.NewSignal(cx, "")
	run := 0
	streamReply := func() {
		run++
		mine := run
		reply.Set("")
		tokens := streamTokens(searchSay)
		var next func(i int)
		next = func(i int) {
			if mine != run || i >= len(tokens) || !writing.GetUntracked() {
				return
			}
			reply.Set(reply.GetUntracked() + tokens[i])
			later(cx, time.Duration(float64(time.Second)/140*(0.2+1.6*rand.Float64())), func() { next(i + 1) })
		}
		later(cx, 400*time.Millisecond, func() { next(0) })
	}
	streamReply()

	results := []chat.SummaryItem{
		{ID: "plan", Label: "launch-plan.md", Detail: "12 KB"},
		{ID: "checklist", Label: "checklist.md", Detail: "3 KB"},
		{ID: "announcement", Label: "announcement.md", Detail: "2 KB"},
		{ID: "budget", Label: "budget.csv", Detail: "8 KB"},
		{ID: "timeline", Label: "timeline.png", Detail: "164 KB"},
	}
	transcript := core.VStack(
		core.Style{Gap: 48, MinWidth: core.Pt(0)},
		dateSeparator(cx, func() string { return "Today" }),
		turn(chat.Completed, guide, nil, guideSay, nil),
		turn(chat.Completed, vision, nil, visionSay, nil),
		turn(chat.Completed, reason, work(tr.ChatRanTools(1), thought(5, reasonThink)), reasonSay, nil),
		turn(chat.Completed, weather, work(tr.ChatRanTools(1), activity(weatherTool, toolDone, chat.Completed)), weatherSay, nil),
		turn(chat.Completed, files, nil, "The launch plan is ready, with the checklist and the announcement beside it.", func(*core.Scope) core.Node {
			return chat.ResultSummary{Title: tr.ChatFilesWritten(len(results)), Description: tr.ChatFilesDescription(), MoreLabel: tr.ChatShowMore(), LessLabel: tr.ChatShowLess(),
				Items: results, Conversation: state}
		}),
		turn(chat.Failed, failing, nil, failingSay, func(cx *core.Scope) core.Node {
			return errorRow(cx, func() string { return "The model is overloaded right now (error 529)." }, func() {})
		}),
		turn(chat.Cancelled, reason, nil, "The ball costs", note(tr.ChatYouStoppedThisReply())),
		turn(chat.Waiting, offline, nil, "", note(tr.ChatWaitingForAConnection())),
		turn(chat.Running, search, append(work(tr.ChatWebSearch(), activity(searchTool, toolRunning, chat.Running)),
			chat.Step{ID: "reply", Message: func(*core.Scope) core.Node { return chatMarkdown(reply.Get, func() bool { return true }) }}), "", nil),
	)
	transcript.Selectable = true

	attachments := func(*core.Scope) core.Node {
		return core.Group{
			core.Show{When: photo.Get, Then: func(*core.Scope) core.Node {
				return chat.Attachment{Label: chatPhotoFile.name, Detail: chatPhotoFile.size, Image: core.Src(chatPhoto), RemoveLabel: tr.ChatRemoveFile(), OnRemove: func() { photo.Set(false) }}
			}},
			core.Show{When: file.Get, Then: func(*core.Scope) core.Node {
				return chat.Attachment{Label: "trip-notes.pdf", Detail: "2.4 MB", RemoveLabel: tr.ChatRemoveFile(), OnRemove: func() { file.Set(false) }}
			}},
		}
	}
	modelRow := func(name chatModel) core.Node {
		return core.View{
			OnPress:  func(core.PressEvent) { model.Set(name); modelOpen.Set(false) },
			Role:     core.RoleButton,
			Label:    string(name),
			Selected: func() bool { return model.Get() == name },
			Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Padding: core.Symmetric(6, 8), CornerRadius: ui.RadiusControl, Hover: &core.Style{Background: core.ColorSurfacePressed}, Selected: &core.Style{Background: core.ColorSurfacePressed}},
			Children: []core.Node{
				core.Text{Content: string(name), Style: core.Style{FontSize: 13, Color: core.ColorText}},
				core.Text{Content: chatTokens(chatWindows[name]), Style: core.Style{FontSize: 12, Color: core.ColorTextMuted}},
			},
		}
	}
	accessory := func(*core.Scope) core.Node {
		label := tr.ChatChooseModel()
		levels := []chat.Option{{ID: "off", Label: tr.ChatEffortOff()}, {ID: "low", Label: tr.ChatEffortLow()},
			{ID: "medium", Label: tr.ChatEffortMedium()}, {ID: "high", Label: tr.ChatEffortHigh()}, {ID: "max", Label: tr.ChatEffortMax()}}
		tiers := []chat.Option{{ID: "standard", Label: tr.ChatTierStandard()}, {ID: "fast", Label: tr.ChatTierFast()}}
		nodes := core.Group{
			chat.ChipPopover{Chip: chat.Chip{TextFunc: func() string { return string(model.Get()) }, Icon: lucide.Sparkles, Caret: true, Yield: true}, Open: modelOpen.Get, OnOpenChange: modelOpen.Set,
				Label: label, Width: 240, TestID: "conversation-model", Children: []core.Node{
					core.VStack(core.Style{Padding: core.All(8), Gap: 1}, modelRow("Swift"), modelRow("Deep"), modelRow("Vision")),
				}},
			chat.EffortPicker{Label: tr.ChatEffort(), Icon: lucide.Brain, Levels: levels, Selected: effort.Get, OnChange: effort.Set, Off: true},
		}
		// A phone's row has no room for a third choice.
		if wide {
			nodes = append(nodes, chat.Picker{Icon: lucide.Zap, Options: tiers, Selected: tier.Get, OnChange: tier.Set, Width: 200, Label: func() string {
				if tier.Get() == "fast" {
					return tr.ChatTierFast()
				}
				return tr.ChatTierStandard()
			}})
		}
		return nodes
	}
	trailing := func(*core.Scope) core.Node {
		value := func() string { return "42.6k / 128k (33%)" }
		nodes := core.Group{chat.IconAction{Label: tr.ChatChooseAPhoto(), Icon: lucide.Paperclip, OnPress: func() { photo.Set(true); file.Set(true) }}}
		if wide {
			nodes = append(nodes, chat.IconAction{Label: tr.ChatVoiceInput(), Icon: lucide.Mic, Tint: colors.Danger, Active: listening.Get, OnPress: func() { listening.Set(!listening.GetUntracked()) }})
		}
		return append(nodes, chat.ContextMeter{Label: tr.ChatContextWindow(), Title: tr.ChatContextWindow(), Tooltip: value, Value: value, Fraction: func() float64 { return 0.33 }})
	}
	quota := chat.Quota{ID: "demo", Title: tr.ChatQuotaAccount(), RefreshLabel: tr.ChatQuotaRefresh(), OpenLabel: tr.ChatQuotaOpen(),
		Countdown: func() string { return "04:32" },
		Leading: func(_ *core.Scope, size core.Points) core.Node {
			return core.Icon{SVGFunc: lucide.Gauge, Style: core.Style{Width: core.Pt(size), Height: core.Pt(size), Color: core.ColorTextMuted}}
		},
		Rows: func() []chat.QuotaRow {
			return []chat.QuotaRow{
				{Label: tr.ChatQuotaFiveHour(), Detail: tr.ChatQuotaFiveHourReset(), Value: tr.ChatQuotaLeft(63), Fraction: 0.63, Pace: 0.4},
				{Label: tr.ChatQuotaWeekly(), Detail: tr.ChatQuotaWeeklyReset(), Value: tr.ChatQuotaLeft(18), Fraction: 0.18, Pace: 0.43},
				{Label: tr.ChatQuotaCredits(), Value: "$12.40", Fraction: -1},
			}
		},
		OnRefresh: func() {}, OnOpen: func() {}}
	footer := func(*core.Scope) core.Node {
		branches := []chat.Option{{ID: "main", Label: "main"}, {ID: "feature/chat-ui", Label: "feature/chat-ui"}, {ID: "release/0.2026.10", Label: "release/0.2026.10"}}
		var nodes core.Group
		if wide {
			nodes = append(nodes, chat.Chip{Text: "MacBook Pro", Icon: lucide.Laptop})
		}
		nodes = append(nodes, chat.Chip{Text: "nsgo", Icon: lucide.Folder},
			chat.Picker{Label: branch.Get, Icon: lucide.GitBranch, Options: branches, Selected: branch.Get, OnChange: branch.Set,
				SearchLabel: tr.ChatSearchBranches(), EmptyText: tr.ChatNoResults(), Searchable: 2})
		if wide {
			nodes = append(nodes, core.HStack(
				core.Style{Gap: 6, Margin: core.Edges{Left: 7}},
				ui.Switch{Checked: worktree.Get, OnChange: worktree.Set, Label: tr.ChatWorktree(), Size: ui.SizeSmall},
				core.Text{Content: tr.ChatWorktree(), Style: core.Style{FontSize: 12.5, Color: core.ColorTextMuted}},
			))
		}
		nodes = append(nodes, core.View{Style: core.Style{FlexGrow: 1, MinWidth: core.Pt(0)}})
		if wide {
			nodes = append(nodes, core.Show{When: writing.Get, Then: func(*core.Scope) core.Node {
				return chat.Shimmer{Text: tr.ChatStreaming, Size: 12.5, Color: colors.Muted, Highlight: colors.Text}
			}})
		}
		first := func() chat.QuotaRow { return quota.Rows()[0] }
		return append(nodes, chat.QuotaSummary{Label: tr.ChatUsageLimits(), Tooltip: func() string { return quota.Title + "\n" + first().Label + " · " + first().Value },
			Row: first, Quotas: []chat.Quota{quota}})
	}
	composer := core.VStack(
		core.Style{Gap: 6},
		chat.GlassPanel{TestID: "conversation-panel", Children: []core.Node{
			core.HStack(
				core.Style{Gap: 8},
				core.Icon{SVGFunc: lucide.CircleAlert, Style: core.Style{Width: core.Pt(14), Height: core.Pt(14), Color: core.ColorDanger}},
				core.Text{Content: tr.ChatYourMessageSendsWhenThe(), Style: core.Style{FontSize: 12.5, Color: core.ColorDanger}},
			),
		}},
		chat.Composer{Draft: draft.Get, OnDraftChange: draft.Set, Label: tr.ChatMessage(), Placeholder: tr.ChatPlaceholder(), SendLabel: tr.ChatSend(), StopLabel: tr.ChatStop(),
			Running: writing.Get, OnSend: func() {
				cx.Batch(func() { draft.Set(""); photo.Set(false); file.Set(false); writing.Set(true) })
				streamReply()
			}, OnStop: func() { writing.Set(false) }, Glass: true, State: state,
			Accessory: accessory, Trailing: trailing, Footer: footer, Attachments: attachments, HasAttachments: func() bool { return photo.Get() || file.Get() }},
	)

	return core.VStack(
		fillPage.Merge(core.Style{Background: core.ColorBackground}),
		core.VStack(
			fillPage.Merge(core.Style{PaddingEnv: core.EnvEdges{Bottom: core.EnvKeyboard}}),
			chat.FloatingConversation{State: state, JumpLabel: tr.ChatJumpToTheLatestMessage(), ContentWidth: chatWidth, TestID: "conversation", Children: []core.Node{transcript}, Composer: []core.Node{composer}},
		),
	)
}

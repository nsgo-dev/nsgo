package main

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

func init() {
	add("input/basic", func(cx *core.Scope) core.Node {
		tr := words(cx)
		name := core.NewSignal(cx, "")
		return form(
			ui.Input{
				Value:       name.Get,
				OnChange:    name.Set,
				Placeholder: tr("Your name", "你的名字"),
				TestID:      "name",
			},
			core.Text{
				ContentFunc: func() string {
					if name.Get() == "" {
						return tr("Hello!", "你好！")
					}
					return tr("Hello, ", "你好，") + name.Get() + tr("!", "！")
				},
				Style: textMuted,
			},
		)
	})
	add("input/submit", func(cx *core.Scope) core.Node {
		tr := words(cx)
		tasks := core.NewSignalFunc(cx, []string{}, nil)
		draft := core.NewSignal(cx, "")
		add := func() {
			if text := strings.TrimSpace(draft.Get()); text != "" {
				tasks.Update(func(list []string) []string { return append(list[:len(list):len(list)], text) })
			}
		}
		return form(
			ui.Input{Value: draft.Get, OnChange: draft.Set, Placeholder: tr("New task", "新任务"),
				OnSubmit: func(string) { add(); draft.Set("") }},
			core.Text{ContentFunc: func() string { return strings.Join(tasks.Get(), " · ") }, Style: textMuted},
		)
	})
	add("input/validation", func(cx *core.Scope) core.Node {
		tr := words(cx)
		email := core.NewSignal(cx, "")
		err := core.NewSignal(cx, "")
		return form(core.VStack(core.Style{Gap: 4},
			ui.Input{Value: email.Get, OnChange: email.Set, Label: tr("Email", "邮箱"),
				Invalid: func() bool { return err.Get() != "" },
				OnSubmit: func(string) {
					if !strings.Contains(email.Get(), "@") {
						err.Set(tr("Enter an email address.", "请输入邮箱地址。"))
					} else {
						err.Set("")
					}
				}},
			core.Text{ContentFunc: err.Get, Style: core.Style{FontSize: 12, Color: core.ColorDanger}},
		))
	})
}

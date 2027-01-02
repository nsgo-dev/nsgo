// Command keyboard is a companion app for the NSGo Keyboard example input method.
package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

func main() {
	nsgo.Run(Root, nsgo.WindowSize(420, 320))
}

func Root(cx *core.Scope) core.Node {
	draft := core.NewSignal(cx, "")
	return core.VStack(
		core.Style{
			Width:      core.Pct(100),
			Height:     core.Pct(100),
			Padding:    core.All(20),
			PaddingEnv: core.EnvAll(core.EnvSafeArea),
			Gap:        12,
			Background: core.ColorBackground,
			Color:      core.ColorText,
		},
		core.Text{
			Content: "NSGo Keyboard",
			TestID:  "title",
			Style:   ui.TypeHeading.Merge(core.Style{FontSize: 24, LineHeight: 30}),
		},
		core.Text{
			Content: "Enable NSGo Keyboard in system input settings, then switch to it and type below.",
			Style:   ui.TypeBody.Merge(core.Style{Color: core.ColorTextMuted}),
		},
		ui.Input{
			Placeholder: "Type with NSGo Keyboard…",
			Value:       draft.Get,
			OnChange:    draft.Set,
			TestID:      "draft",
		},
	)
}

package base_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/i18n"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestHandlesHaveAName holds a handle, which shows no words, to say what it does in the app's language unless the app names it.
func TestHandlesHaveAName(t *testing.T) {
	i18n.SetApp(i18n.NewCatalog("en", "zh-Hans"))
	defer i18n.SetApp(nil)
	for locale, word := range map[string]string{"en-US": "Resize", "zh-CN": "调整大小"} {
		app := nsgotest.Start(t, func(*core.Scope) core.Node {
			page := func(text string) core.Node { return core.Text{Content: text} }
			size := core.Style{Width: core.Pt(600), Height: core.Pt(100)}
			panels := []base.ResizablePanel{{Children: []core.Node{page("a")}}, {Children: []core.Node{page("b")}}}
			return core.View{Children: []core.Node{
				base.SplitView{TestID: "split", Style: size, Sidebar: page("s"), Content: page("c"), Detail: page("d")},
				base.ResizablePanelGroup{TestID: "group", Style: size, Panels: panels},
				base.ResizablePanelGroup{TestID: "named", HandleLabel: "Resize the log", Style: size, Panels: panels},
				core.View{Style: size, Children: []core.Node{base.ResizeHandle{TestID: "edge", Edge: base.HandleTrailing}}},
				core.View{Style: size, Children: []core.Node{base.ResizeHandle{TestID: "labeled", Label: "Width", Edge: base.HandleTrailing}}},
				core.View{Style: size, Children: []core.Node{base.ResizeHandle{TestID: "followed", LabelFunc: func() string { return "Height" }, Edge: base.HandleTrailing}}},
			}}
		}, nsgotest.Size(600, 600), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, Locale: locale}))
		for id, want := range map[string]string{"split-handle-0": word, "split-center-handle-0": word, "group-handle-0": word, "edge": word,
			"named-handle-0": "Resize the log", "labeled": "Width",
			"followed": "Height",
		} {
			if got := app.Find("id:" + id).Props.Label; got != want {
				t.Errorf("%s: %s is named %q, want %q", locale, id, got, want)
			}
		}
	}
}

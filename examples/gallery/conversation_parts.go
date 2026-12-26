package main

import (
	"time"

	"github.com/nsgo-dev/nsgo/icons/lucide"

	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/base/textview/highlight"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/nsgo-dev/nsgo/examples/gallery/locales"
	"github.com/nsgo-dev/nsgo/ui"
)

// caret is the streaming caret: a thin bar in the accent's color, as tall
// as the line's letters and centered on them, that pulses on the platform.
func caret(_ *core.Scope) core.Node {
	return core.View{Style: core.Style{Width: core.Pt(2), Height: core.Pt(16), Margin: core.Edges{Left: 3}, CornerRadius: 1, VerticalAlign: core.VerticalAlignMiddle, Animation: core.KeyframeAnimation{Keyframes: core.KeyframesPulse, Duration: ms(1000)}, Background: core.ColorAccent}}
}

// dateSeparator is a row between days.
func dateSeparator(_ *core.Scope, lbl func() string) core.Node {
	line := func() core.Node {
		return core.View{Style: core.Style{FlexGrow: 1, Height: core.Pt(1), Background: ui.ColorLine}}
	}
	return core.HStack(
		core.Style{Gap: 12, Padding: core.Symmetric(12, 16)},
		line(),
		core.Text{ContentFunc: lbl, Style: core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Color: ui.ColorFaint}},
		line(),
	)
}

// weatherBody is what the weather's tool call returned.
func weatherBody(w weather) core.Node {
	var bars []core.Node
	for i, temp := range w.hours {
		c := ui.ColorRaised
		if i == 0 {
			c = core.ColorWarning
		}
		bars = append(bars, core.VStack(
			core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), FlexBasis: core.Pt(0), AlignItems: core.AlignCenter, Gap: 4},
			core.View{Style: core.Style{Width: core.Pct(100), Height: core.Pt(core.Points(6 + (temp-w.low)*3)), CornerRadius: 3, Background: c}},
			core.Text{ContentFunc: core.Format("%dh", (17+i)%24), Style: core.Style{FontSize: 11, Color: ui.ColorFaint}},
		))
	}
	return core.VStack(
		core.Style{Gap: 12},
		core.HStack(
			core.Style{AlignItems: core.AlignEnd, Gap: 12},
			core.Text{ContentFunc: core.Format("%d°", w.temp), Style: core.Style{FontSize: 40, FontWeight: core.FontWeightSemibold, LetterSpacing: -1, Color: core.ColorText}},
			core.VStack(
				core.Style{FlexGrow: 1, Padding: core.Edges{Bottom: 7}, Gap: 2},
				core.Text{Content: w.condition, Style: core.Style{FontSize: 13, Color: core.ColorText}},
				core.Text{ContentFunc: core.Format("H %d°  L %d°", w.high, w.low), Style: core.Style{FontSize: 13, Color: core.ColorTextMuted}},
			),
		),
		core.HStack(core.Style{AlignItems: core.AlignEnd, Gap: 6, Height: core.Pt(44)}, bars...),
	)
}

// errorRow is the reply's error: what went wrong and a Retry button.
func errorRow(cx *core.Scope, message func() string, onRetry func()) core.Node {
	tr := locales.For(cx)
	fin := ui.FinOf(cx)
	return core.View{
		Style:     core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, Padding: core.All(12), CornerRadius: ui.RadiusInset, BorderCurve: core.BorderCurveContinuous, BorderWidth: 1, BorderColor: core.ColorDanger.Faded(0.32)},
		StyleFunc: func() core.Style { return core.Style{Background: ToneDanger.Tint(cx)} },
		Children: []core.Node{
			core.Icon{SVGFunc: lucide.CircleAlert, Style: core.Style{Width: core.Pt(18), Height: core.Pt(18), Color: core.ColorDanger}},
			core.Text{ContentFunc: message, Style: core.Style{FlexGrow: 1, FontSize: 13, LineHeight: 19, Color: core.ColorText}},
			ui.Press{OnPress: onRetry, Label: tr.ChatRetry(), Children: []core.Node{
				core.View{
					Style:     core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Height: core.Pt(36), Padding: core.Symmetric(0, 14), CornerRadius: 18, Gap: 6, Background: ui.ColorLight},
					StyleFunc: func() core.Style { return fin.Light().Style() },
					Children: []core.Node{
						core.Icon{SVGFunc: lucide.RefreshCw, Style: core.Style{Width: core.Pt(14), Height: core.Pt(14), Color: ui.ColorOnLight}},
						core.Text{Content: tr.ChatRetry(), Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold, Color: ui.ColorOnLight}},
					},
				},
			}},
		},
	}
}

// chatStyles is a reply's typography at a chat's scale: tighter than a
// document's.
func chatStyles(cx *core.Scope) func(textview.Part) core.Style {
	return partStyles(cx, func() textview.Styles {
		s := readingParts(cx)
		s[textview.PartRoot] = core.Style{Gap: 12, FontSize: 13, LineHeight: 22, Color: core.ColorText}
		s[textview.PartHeading1] = core.Style{FontSize: 20, LineHeight: 26}
		s[textview.PartHeading2] = core.Style{FontSize: 15, LineHeight: 22}
		s[textview.PartHeading3] = core.Style{FontSize: 13, LineHeight: 22}
		return s
	})
}

// chatFade is how long each character a streaming reply gains takes to
// fade in.
const chatFade = 320 * time.Millisecond

// chatMarkdown is a reply's Markdown. While it streams, syntax its end
// leaves open shows as if closed, only the block being written renders
// again, the caret at its end, and each character it gains fades in after
// the one before. Each block selects, code blocks carry a
// copy action, and a press on an image opens the viewer.
func chatMarkdown(md func() string, streaming func() bool) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		viewing := newImageSignal(cx)
		// The viewer is made on the first press, and kept for its fade out.
		used := core.NewSignal(cx, false)
		hl := highlight.New(cx)
		return core.VStack(
			core.Style{},
			core.Dynamic(func(cx *core.Scope) core.Node {
				tr := locales.For(cx)
				on := streaming()
				var c core.Node
				var fade time.Duration
				if on {
					c, fade = caret(cx), chatFade
				}
				return textview.TextView{MarkdownFunc: md, Options: textview.Options{Streaming: on}, StreamingCaret: c, FadeIn: fade, Selectable: true, NoCodeBlockScrollbar: true, NoDrawingScrollbar: true,
					StyleOf: chatStyles(cx), Highlighter: hl, CodeBlockActions: []textview.CodeAction{{ID: textview.CopyAction, Label: tr.ChatCopyCode()}}, RenderCodeBlockAction: copyAction,
					OnImagePress: func(im textview.Image) { used.Set(true); viewing.Set(im) }}
			}),
			core.Show{When: used.Get, Then: func(cx *core.Scope) core.Node {
				return imageViewer(cx, viewing.Get, func() { viewing.Set(textview.Image{}) })
			}},
		)
	})
}

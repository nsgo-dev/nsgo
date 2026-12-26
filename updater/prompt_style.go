//go:build !nsgo_steam

package updater

import (
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
)

// The update window's own desktop control looks, kept here instead of
// through ui: updater is linked into every app's update schedule, so it
// must not pull ui's optional canvas, native and selection features into
// an app that never shows these controls.

const (
	promptRadiusSmall   core.Points = 4
	promptRadiusControl core.Points = 8
	promptRadiusFull    core.Points = 9999
	promptIconSize      core.Points = 16
	promptButtonHeight  core.Points = 28
)

var (
	promptTypeCaption = core.Style{FontSize: 12, LineHeight: 16}
	promptTypeBody    = core.Style{FontSize: 13, LineHeight: 18}
	promptTypeLabel   = core.Style{FontSize: 13, LineHeight: 18, FontWeight: core.FontWeightMedium}
	promptTypeTitle   = core.Style{FontSize: 15, LineHeight: 20, FontWeight: core.FontWeightSemibold}
	promptTypeHeading = core.Style{FontSize: 20, LineHeight: 26, FontWeight: core.FontWeightSemibold}
	promptTypeCode    = core.Style{FontSize: 12, LineHeight: 18, FontFamily: core.FontMonospace}
	promptTransition  = core.Transition{Duration: 120 * time.Millisecond, Easing: core.EaseOut, Properties: core.TransitionBackground | core.TransitionBorder}
	promptFocusRing   = &core.Style{OutlineWidth: 2, OutlineColor: core.ColorFocus, OutlineOffset: 2}
)

func promptButton(label string, primary bool, testID string, disabled, autoFocus bool, onPress func()) base.Button {
	fg := core.ColorText
	rest, hover, pressed := core.ColorText.Faded(0.08), core.ColorText.Faded(0.12), core.ColorText.Faded(0.18)
	if primary {
		fg = core.ColorAccentText
		rest, hover, pressed = core.ColorAccent, core.ColorAccentHover, core.ColorAccentPressed
	}
	face := core.Style{
		Direction:      core.Row,
		AlignItems:     core.AlignCenter,
		JustifyContent: core.JustifyCenter,
		Gap:            6,
		FlexGrow:       1,
		FlexShrink:     core.Shrink(1),
		MinHeight:      core.Pt(0),
		Height:         core.Pt(promptButtonHeight),
		Padding:        core.Symmetric(0, 14),
		CornerRadius:   promptRadiusControl,
		BorderCurve:    core.BorderCurveContinuous,
		Background:     rest,
		Transition:     promptTransition,
		GroupStyle: &core.GroupStyle{
			Hover:  &core.Style{Background: hover},
			Active: &core.Style{Background: pressed},
		},
	}
	press := func(core.PressEvent) {}
	if onPress != nil && !disabled {
		press = func(core.PressEvent) { onPress() }
	}
	b := base.Button{
		OnPress:   press,
		AutoFocus: autoFocus,
		Label:     label,
		TestID:    testID,
		Style: core.Style{
			Group:        "button",
			MinWidth:     core.Pt(84),
			Height:       core.Pt(promptButtonHeight),
			FlexShrink:   core.NoShrink,
			CornerRadius: promptRadiusControl,
			FocusVisible: promptFocusRing,
			Disabled:     &core.Style{Opacity: core.Alpha(0.4)},
		},
		Children: []core.Node{
			core.View{Style: face, Children: []core.Node{
				core.Text{Content: label, MaxLines: 1, Style: promptTypeBody.Merge(core.Style{Color: fg, FontWeight: core.FontWeightMedium})},
			}},
		},
	}
	if disabled {
		b.Disabled = func() bool { return true }
	}
	return b
}

func promptCheckbox(text, testID string, checked func() bool, onChange func(bool)) core.Node {
	box := core.Style{
		Width:          core.Pt(promptIconSize),
		Height:         core.Pt(promptIconSize),
		FlexShrink:     core.NoShrink,
		CornerRadius:   promptRadiusSmall,
		BorderWidth:    1,
		BorderColor:    core.ColorBorder,
		Background:     core.ColorBackground,
		AlignItems:     core.AlignCenter,
		JustifyContent: core.JustifyCenter,
		Transition:     promptTransition,
		GroupStyle:     &core.GroupStyle{Hover: &core.Style{BorderColor: core.ColorTextMuted}},
		Checked:        &core.Style{Background: core.ColorAccent, BorderColor: core.ColorAccent},
		Disabled:       &core.Style{Opacity: core.Alpha(0.45)},
	}
	return base.Checkbox{
		TestID:         testID,
		Label:          text,
		Checked:        checked,
		OnChange:       onChange,
		Style:          core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, FocusVisible: promptFocusRing},
		IndicatorStyle: box,
		Indicator: core.Show{
			When: checked,
			Then: func(*core.Scope) core.Node {
				return core.Text{Content: "✓", Style: core.Style{FontSize: 11, LineHeight: 14, FontWeight: core.FontWeightSemibold, Color: core.ColorAccentText}}
			},
		},
		Children: []core.Node{
			core.Text{Content: text, Style: promptTypeBody.Merge(core.Style{Color: core.ColorText})},
		},
	}
}

func promptProgress(cx *core.Scope, indeterminate func() bool, value func() float32, label string) core.Node {
	return promptProgressBar{indeterminate: indeterminate, value: value, label: label}.render(cx)
}

// promptProgressBar draws base.Progress with the look of a compact desktop
// progress bar and a sweeping segment while its extent is unknown.
type promptProgressBar struct {
	indeterminate func() bool
	value         func() float32
	label         string
}

func (p promptProgressBar) render(cx *core.Scope) core.Node {
	const height core.Points = 6
	bar := core.Style{CornerRadius: promptRadiusFull, Background: core.ColorAccent}
	env := cx.Env()
	still := core.Untracked(cx, env.ReduceMotion)
	var sweep *core.Signal[bool]
	if p.indeterminate != nil && !still {
		sweep = core.NewSignal(cx, false)
		const period = 900 * time.Millisecond
		var tick func()
		tick = func() {
			if p.indeterminate != nil && p.indeterminate() {
				sweep.Set(!sweep.GetUntracked())
			}
			cx.AfterFunc(period, tick)
		}
		cx.AfterFunc(0, tick)
	}
	var indicatorStyle core.Style
	var indicatorStyleFunc func() core.Style
	if p.indeterminate == nil {
		indicatorStyle = bar.Merge(core.Style{Height: core.Pt(height), Transition: core.Transition{Duration: 200 * time.Millisecond, Easing: core.EaseOut, Properties: core.TransitionLayout}})
	} else {
		indicatorStyle = bar.Merge(core.Style{Height: core.Pt(height)})
		indicatorStyleFunc = func() core.Style {
			if !p.indeterminate() {
				return core.Style{Transition: core.Transition{Duration: 200 * time.Millisecond, Easing: core.EaseOut, Properties: core.TransitionLayout}}
			}
			if still {
				return core.Style{Width: core.Pct(100), Height: core.Pt(height), Animation: core.KeyframeAnimation{Keyframes: core.KeyframesPulse}}
			}
			s := core.Style{
				Width:      core.Pct(100.0 / 3),
				Height:     core.Pt(height),
				Transition: core.Transition{Duration: 900 * time.Millisecond, Easing: core.EaseInOut, Properties: core.TransitionTransform},
			}
			if sweep.Get() {
				s.Transform.TranslateXPercent = -200
			} else {
				s.Transform.TranslateXPercent = 200
			}
			if env.RTL() {
				s.Transform.TranslateXPercent = -s.Transform.TranslateXPercent
			}
			return s
		}
	}
	return base.Progress{
		Value:              p.value,
		Indeterminate:      p.indeterminate,
		Label:              p.label,
		TestID:             "updater.progress.bar",
		Style:              core.Style{Width: core.Pct(100)},
		TrackStyle:         core.Style{Height: core.Pt(height), CornerRadius: promptRadiusFull, Background: core.ColorText.Faded(0.12), Overflow: core.Hidden},
		IndicatorStyleFunc: indicatorStyleFunc,
		IndicatorStyle:     indicatorStyle,
	}
}

func promptScroll(testID string, children ...core.Node) core.Node {
	return core.Scroll{
		TestID: testID,
		Style:  core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0), MinWidth: core.Pt(0)},
		Children: []core.Node{
			core.View{Style: core.Style{Padding: core.All(12)}, Children: children},
		},
	}
}

func promptNotesText(markdown string) core.Node {
	return textview.TextView{
		TestID:     "updater.notes.text",
		Markdown:   markdown,
		OpenLinks:  true,
		Selectable: true,
		Styles:     promptMarkdownStyles(),
		LinkHint:   promptLinkHint,
	}
}

func promptLinkHint(h base.LinkHint) core.Node {
	var lines []core.Node
	if h.Title != "" {
		lines = append(lines, core.Text{Content: h.Title, MaxLines: 1, TestID: "link-hint-title",
			Style: promptTypeCaption.Merge(core.Style{FontWeight: core.FontWeightSemibold, MaxWidth: core.Pt(480), Color: core.ColorBackground})})
	}
	if h.Head != "" || h.Rest != "" {
		faded := core.ColorBackground.Faded(0.75)
		ltr := core.Style{WritingDirection: core.WritingLTR}
		lines = append(lines, core.View{TestID: "link-hint-url",
			Style: core.Style{Direction: core.Row, LayoutDirection: core.DirectionLTR, MinWidth: core.Pt(0)},
			Children: []core.Node{
				core.Text{Content: h.Head, MaxLines: 1, Style: promptTypeCaption.Merge(ltr).Merge(core.Style{FlexShrink: core.NoShrink, Color: faded})},
				core.Text{Content: h.Rest, MaxLines: 1, EllipsizeMode: core.EllipsizeMiddle,
					Style: promptTypeCaption.Merge(ltr).Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Color: faded})},
			}})
	}
	return core.View{Style: core.Style{CornerRadius: promptRadiusSmall, Padding: core.Symmetric(4, 8), Gap: 2, Background: core.ColorText},
		Children: lines}
}

// promptMarkdownStyles mirrors ui's TextView typography with the default
// palette roles, so release notes read as app content without linking ui.
func promptMarkdownStyles() textview.Styles {
	semibold := core.Style{FontWeight: core.FontWeightSemibold}
	code := promptTypeCode.Merge(core.Style{Background: core.ColorSurfaceHover, CornerRadius: promptRadiusSmall, Color: core.ColorText})
	alert := func(color core.Color) core.Style {
		return core.Style{BorderColors: core.EdgeColors{Left: color}, Color: core.ColorText}
	}
	size := func(s core.Style, by core.Points) core.Style {
		s.FontSize += by
		s.LineHeight += by + by/3
		return s
	}
	return textview.Styles{
		textview.PartRoot:      promptTypeBody.Merge(core.Style{Color: core.ColorText, Gap: 12, SelectionColor: core.ColorSelection}),
		textview.PartParagraph: {},
		textview.PartHeading:   semibold.Merge(core.Style{Color: core.ColorText, Margin: core.Edges{Top: 8}}),
		textview.PartHeading1:  size(promptTypeHeading, 4),
		textview.PartHeading2:  promptTypeHeading,
		textview.PartHeading3:  promptTypeTitle,
		textview.PartHeading4:  size(promptTypeLabel, 1).Merge(semibold),
		textview.PartHeading5:  promptTypeLabel.Merge(semibold),
		textview.PartHeading6:  promptTypeLabel.Merge(semibold).Merge(core.Style{Color: core.ColorTextMuted}),

		textview.PartBlockquote: {Gap: 8, Padding: core.Edges{Left: 12}, Borders: core.Edges{Left: 3},
			BorderColors: core.EdgeColors{Left: core.ColorBorder}, Color: core.ColorTextMuted},
		textview.PartAlert: {Gap: 4, Padding: core.Symmetric(8, 12), Background: core.ColorSurfaceHover, Borders: core.Edges{Left: 3},
			CornerRadii: core.Corners{TopRight: promptRadiusSmall, BottomRight: promptRadiusSmall}},
		textview.PartAlertNote:      alert(core.ColorAccent),
		textview.PartAlertTip:       alert(core.ColorSuccess),
		textview.PartAlertImportant: alert(core.ColorAccent),
		textview.PartAlertWarning:   alert(core.ColorWarning),
		textview.PartAlertCaution:   alert(core.ColorDanger),
		textview.PartAlertTitle:     promptTypeLabel,
		textview.PartAlertContent:   {Gap: 8},

		textview.PartList:       {Gap: 4},
		textview.PartListItem:   {Direction: core.Row, AlignItems: core.AlignStart, Gap: 8},
		textview.PartListMarker: {Color: core.ColorTextMuted, MinWidth: core.Pt(promptTypeBody.FontSize)},
		textview.PartTaskMarker: semibold.Merge(core.Style{Margin: core.Edges{Top: (promptTypeBody.LineHeight - promptIconSize) / 2},
			FontSize: promptTypeCaption.FontSize, LineHeight: promptTypeCaption.FontSize}),
		textview.PartTaskMarkerChecked: core.Style{Background: core.ColorAccent, Color: core.ColorAccentText},
		textview.PartListItemContent:   {Gap: 4, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
		textview.PartTaskDone:          {Color: core.ColorTextMuted, TextDecoration: core.TextDecorationLineThrough},

		textview.PartCodeBlock:       {Background: core.ColorSurfaceHover, CornerRadius: promptRadiusControl, BorderWidth: 1, BorderColor: core.ColorBorder},
		textview.PartCodeBlockHeader: {Direction: core.Row, Gap: 4, Padding: core.All(4), Top: core.Pt(0), Right: core.Pt(0)},
		textview.PartCodeBlockAction: promptTypeCaption.Merge(core.Style{Padding: core.Symmetric(2, 8), CornerRadius: promptRadiusSmall,
			Background: core.ColorBackground, BorderWidth: 1, BorderColor: core.ColorBorder, Color: core.ColorTextMuted,
			Hover: &core.Style{Color: core.ColorText}}),
		textview.PartCodeBlockScroll: {Padding: core.Symmetric(12, 16)},
		textview.PartCodeBlockCode:   promptTypeCode.Merge(core.Style{Color: core.ColorText}),
		textview.PartCode:            code,
		textview.PartKeyboard:        code.Merge(core.Style{Background: core.ColorBackground}),

		textview.PartStrong:        semibold,
		textview.PartEmphasis:      {FontStyle: core.FontStyleItalic},
		textview.PartStrikethrough: {TextDecoration: core.TextDecorationLineThrough},
		textview.PartUnderline:     {TextDecoration: core.TextDecorationUnderline},
		textview.PartMark:          {Background: core.ColorSelection},
		textview.PartSpoiler:       {Background: core.ColorTextMuted, CornerRadius: promptRadiusSmall},
		textview.PartSuperscript:   {FontSize: promptTypeCaption.FontSize, VerticalAlign: core.VerticalAlignSuper},
		textview.PartSubscript:     {FontSize: promptTypeCaption.FontSize, VerticalAlign: core.VerticalAlignSub},
		textview.PartSmall:         {FontSize: promptTypeCaption.FontSize},
		textview.PartLink:          {Color: core.ColorAccent, TextDecoration: core.TextDecorationUnderline, TextDecorationColor: core.ColorAccent.Faded(0.4)},
		textview.PartImage:         {CornerRadius: promptRadiusControl},

		textview.PartTable:           {BorderWidth: 1, BorderColor: core.ColorBorder, CornerRadius: promptRadiusControl, Overflow: core.Hidden},
		textview.PartTableRow:        {Borders: core.Edges{Top: 1}, BorderColors: core.EdgeColors{Top: core.ColorBorder}},
		textview.PartTableHead:       {Background: core.ColorSurfaceHover, Borders: core.Edges{Top: core.Zero}},
		textview.PartTableCell:       {Padding: core.Symmetric(8, 12)},
		textview.PartTableHeaderCell: semibold,
		textview.PartTableActions:    {Direction: core.Row, JustifyContent: core.JustifyEnd, Gap: 4},

		textview.PartRule:          {Height: core.Pt(1), Background: core.ColorBorder, Margin: core.Symmetric(8, 0)},
		textview.PartMath:          promptTypeCode,
		textview.PartMathBlock:     promptTypeCode.Merge(core.Style{Padding: core.All(12), Background: core.ColorSurfaceHover, CornerRadius: promptRadiusControl}),
		textview.PartDrawing:       {Background: core.ColorSurfaceHover, CornerRadius: promptRadiusControl},
		textview.PartDrawingScroll: {Padding: core.All(12)},

		textview.PartDetails:       {Gap: 8, Padding: core.Symmetric(8, 12), BorderWidth: 1, BorderColor: core.ColorBorder, CornerRadius: promptRadiusControl},
		textview.PartSummary:       promptTypeLabel.Merge(core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8}),
		textview.PartSummaryMarker: {Color: core.ColorTextMuted},

		textview.PartFootnotes: promptTypeCaption.Merge(core.Style{Gap: 4, Padding: core.Edges{Top: 12}, Borders: core.Edges{Top: 1},
			BorderColors: core.EdgeColors{Top: core.ColorBorder}, Color: core.ColorTextMuted}),
		textview.PartFootnote:          {Direction: core.Row, Gap: 8},
		textview.PartFootnoteLabel:     {Color: core.ColorTextMuted},
		textview.PartFootnoteReference: {Color: core.ColorAccent, FontSize: promptTypeCaption.FontSize, VerticalAlign: core.VerticalAlignSuper},
	}
}

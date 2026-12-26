package chat

import (
	"cmp"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// Composer is a multiline editor card with send and stop and a row of
// the app's controls. Return sends on desktops and Shift+Return inserts a
// line; phones keep Return for lines. While Running, a nonblank draft or an
// attachment shows Send so the app can interrupt the run with a new message.
// A blank draft without attachments shows Stop. Labels are the app's; it
// clears the draft in OnSend or OnSubmit and owns cancelling in OnStop.
// Send commits any active input method composition before reading the draft.
//
// Plain-text apps bind Draft and OnDraftChange. Apps that place atomic inline
// chips (files, agents, quotes, mentions) inside the draft bind Tokens and
// OnTokensChange (or OnSubmit alone for an uncontrolled token draft), return
// Suggestion.Token or Trigger.OnAcceptRun rows, and read the ordered runs in
// OnSubmit.
type Composer struct {
	Draft         func() string
	OnDraftChange func(string)
	// Tokens is a token-aware draft of text runs and atomic inline chips,
	// replacing Draft when set (or when OnTokensChange, RenderToken,
	// Trigger.OnAcceptRun, or OnSubmit without Draft is set).
	Tokens         func() Draft
	OnTokensChange func(Draft)
	// RenderToken optionally draws an inline token chip in place of the
	// default chip; selected is true while the editor's selection covers it.
	RenderToken                       func(cx *core.Scope, token Token, selected bool) core.Node
	Label                             string
	Placeholder, SendLabel, StopLabel string
	// LabelFunc, PlaceholderFunc, SendLabelFunc and StopLabelFunc replace the strings they are named after and may change, as with the app's language.
	LabelFunc, PlaceholderFunc, SendLabelFunc, StopLabelFunc func() string
	Running                                                  func() bool
	OnSend, OnStop                                           func()
	// OnSubmit receives the structured Draft (text runs and inline tokens in
	// order) when the user sends. In plain Draft mode it receives
	// DraftText(draft).
	OnSubmit func(Draft)
	// Suggest offers rows for the query typed after "@" at the caret, as a Trigger of "@" that SuggestLabel names. Choosing a row replaces the "@" and the query with its Token (in a token-aware composer), its Insert, or its Label when Insert is empty.
	Suggest func(query string) []Suggestion
	// SuggestLabel names Suggest's list for screen readers, such as "Mentions", apart from the editor's Label.
	SuggestLabel string
	// Triggers open lists of their own after Suggest's "@", such as commands after "/" at the draft's start, skills after "$" or issues after "#"; their texts are distinct, Suggest's among them. With no rows for a query nothing shows, and Return sends the draft, a command's included.
	Triggers []Trigger
	// Accessory holds controls in the card's bottom row, such as chips, and
	// shrinks; Trailing compact ones just before Send or Stop, which do not.
	Accessory, Trailing View
	// Attachments shows above the editor while HasAttachments is true.
	Attachments View
	// HasAttachments reports whether the app has attachments to send. The app
	// reads them in OnSend or OnSubmit, including when the draft is blank.
	HasAttachments func() bool
	// Footer shows below the card while the software keyboard is hidden.
	Footer View
	// OnDropFiles makes the card take files dropped from other apps. It gets their URLs, which core.FileFromURL opens; reading them is the app's.
	OnDropFiles func(uris []string)
	// OnPaste hears what the user pastes, images and files included.
	OnPaste func(core.PasteEvent)
	// PasteBehavior is the editor's, as core.Input's: core.PasteReport keeps pasted text out of the draft, for OnPaste to handle, such as by attaching a large paste as a file.
	PasteBehavior core.PasteBehavior
	// SubmitBehavior decides what Return does in the editor, as core.Input's: core.SubmitBehaviorSubmit sends the draft and core.SubmitBehaviorNewline breaks the line. Its default sends on desktops, where Shift+Return breaks the line, and breaks the line on phones and tablets.
	SubmitBehavior core.SubmitBehavior
	// SubmitBehaviorFunc replaces SubmitBehavior and may change, as an app's own "Press Return to send" setting does, keeping the draft and the focus.
	SubmitBehaviorFunc func() core.SubmitBehavior
	// ContinueLists goes on with a Markdown list as the user breaks the line, as core.Input's: the next item after "- one" or "1. one", and no list after an item without words.
	ContinueLists bool
	// EditorHeight is the editor's least height and may change, for a composer that opens into a page to write a long message in. The editor is otherwise as tall as its text, up to ten lines, which it still is where the text needs more than EditorHeight.
	EditorHeight func() core.Points
	// AutoFocus focuses the editor as the composer mounts, as core.Input's.
	AutoFocus bool
	// Ref is the editor's, so Ref.Focus focuses it and core.FocusedRef returns it while it has the focus.
	Ref *core.Ref
	// OnFocus, OnBlur, OnSelectionChange and OnCaretMove are the editor's, as core.Input's; the card's border still follows the focus.
	OnFocus, OnBlur   func()
	OnSelectionChange func(core.TextRange)
	OnCaretMove       func(core.CaretEvent)
	// SendDisabled holds Send while attachments are prepared, and
	// StopDisabled keeps Stop shown but inactive. Editing stays on.
	SendDisabled, StopDisabled func() bool
	// Glass puts the card on glass, for a FloatingConversation; its
	// State measures it, for the edge's blur. The footer stays off the glass
	// so the card stays light.
	Glass bool
	State *ConversationState
	// TestID names the composer; its editor is TestID+"-input" and its suggestions TestID+"-suggestions", or "composer" and "composer-suggestions" when TestID is empty.
	TestID string
}

// Suggestion is a Composer's row: a SuggestItem, the icon drawn before it, and
// an optional inline Token to insert in a token-aware composer instead of plain
// text.
type Suggestion struct {
	base.SuggestItem
	Icon  func() *core.SVG
	Token *Token
}

// Trigger is a text that opens a Composer's list of suggestions of its own.
type Trigger struct {
	// Text starts the query, such as "/", "@" when empty.
	Text string
	// AtStart opens the list only on the Text that starts the draft, as for commands.
	AtStart bool
	// Label names the list for screen readers, such as "Commands", apart from the editor's Label.
	Label string
	// Suggest offers rows for the query typed after Text at the caret.
	Suggest func(query string) []Suggestion
	// OnAccept hears a row chosen and returns the text that replaces Text and the query: row.Text() inserts the row as when OnAccept is nil, and "" removes them, for a row that attaches an item or runs a command instead.
	OnAccept func(row Suggestion, index int) string
	// OnAcceptRun, when set, replaces OnAccept and row.Token in a token-aware
	// composer, returning the Run that replaces Text and the query: a TokenRun
	// inserts an atomic chip, a TextRun inserts plain text, and a zero Run
	// removes them.
	OnAcceptRun func(row Suggestion, index int) Run
}

// Render implements core.Node.
func (m Composer) Render(cx *core.Scope) core.Node {
	tokenMode := m.Tokens != nil || m.OnTokensChange != nil || m.RenderToken != nil || (m.OnSubmit != nil && m.Draft == nil && m.OnDraftChange == nil)
	if !tokenMode {
		for _, t := range m.Triggers {
			if t.OnAcceptRun != nil {
				tokenMode = true
				break
			}
		}
	}
	draft := func() string {
		if m.Draft == nil {
			return ""
		}
		return m.Draft()
	}
	var tokenState *base.TokenInputState
	if tokenMode {
		tokenState = base.NewTokenInputState(cx)
	}
	ref := m.Ref
	if ref == nil {
		ref = new(core.Ref)
	}
	var composing, pendingSend bool
	hasPreedit := core.NewSignal(cx, false)
	hasContent := func() bool {
		if is(m.HasAttachments) || hasPreedit.Get() {
			return true
		}
		if tokenMode {
			return !tokenState.Draft().Blank()
		}
		return strings.TrimSpace(draft()) != ""
	}
	atRestEmpty := func() bool {
		if tokenMode {
			return tokenState.Draft().Empty()
		}
		return draft() == ""
	}
	running := func() bool { return is(m.Running) }
	canSend := func() bool { return hasContent() && !is(m.SendDisabled) }
	send := func() {
		if pendingSend || (m.OnSend == nil && m.OnSubmit == nil) || !core.Untracked(cx, canSend) {
			return
		}
		if composing {
			pendingSend = true
			ref.CommitComposition()
			return
		}
		if m.OnSubmit != nil {
			if tokenMode {
				m.OnSubmit(fromBaseDraft(tokenState.DraftUntracked()))
			} else {
				m.OnSubmit(DraftText(core.Untracked(cx, draft)))
			}
		}
		if m.OnSend != nil {
			m.OnSend()
		}
	}
	compositionChanged := func(c core.Composition) {
		composing = c.Composing
		hasPreedit.Set(strings.TrimSpace(c.Text) != "")
		if !composing && pendingSend {
			pendingSend = false
			send()
		}
	}
	focused, dragging := core.NewSignal(cx, false), core.NewSignal(cx, false)
	height := core.NewSignal(cx, core.Points(chatEditorLine))
	editorHeight := func() core.Points {
		least := core.Points(0)
		if m.EditorHeight != nil {
			least = m.EditorHeight()
		}
		return max(height.Get()+2, least)
	}
	// Suggest is the first trigger, "@".
	var triggers []Trigger
	if m.Suggest != nil {
		triggers = append(triggers, Trigger{Text: "@", Label: m.SuggestLabel, Suggest: m.Suggest})
	}
	triggers = append(triggers, m.Triggers...)
	// listed follows the rows showing, for the editor's Expanded, and shown is what the open trigger's Suggest last returned.
	var suggest *core.Suggest
	var listed *core.Signal[bool]
	var shown []Suggestion
	var pendingAccept *Run
	if len(triggers) > 0 {
		opts := make([]core.SuggestTrigger, len(triggers))
		for i, t := range triggers {
			triggers[i].Text = cmp.Or(t.Text, "@")
			opts[i] = core.SuggestTrigger{Text: triggers[i].Text, AtStart: t.AtStart}
		}
		sopts := core.SuggestOptions{Triggers: opts}
		if tokenMode {
			sopts.OnAccept = func(from, to int, text string) {
				run := TextRun(text)
				if pendingAccept != nil {
					run = *pendingAccept
					pendingAccept = nil
				}
				tokenState.Accept(from, to, toBaseRun(run))
			}
		}
		suggest, listed = core.NewSuggest(cx, sopts), core.NewSignal(cx, false)
	}
	// opened is the trigger the open query follows.
	opened := func() Trigger {
		text := suggest.Trigger()
		for _, t := range triggers {
			if t.Text == text {
				return t
			}
		}
		return Trigger{}
	}
	desktop := cx.Env().Desktop()
	resolve := func(b core.SubmitBehavior) core.SubmitBehavior {
		if b == core.SubmitBehaviorDefault && desktop {
			return core.SubmitBehaviorSubmit
		}
		return b
	}
	submit, submitFunc := m.SubmitBehavior, m.SubmitBehaviorFunc
	if submitFunc == nil {
		submit = resolve(submit)
	} else {
		submitFunc = func() core.SubmitBehavior { return resolve(m.SubmitBehaviorFunc()) }
	}
	// Parts are named after the composer's TestID, so two composers' editors differ.
	editorID, suggestionsID := "composer", "composer-suggestions"
	if m.TestID != "" {
		editorID, suggestionsID = m.TestID+"-input", m.TestID+"-suggestions"
	}
	var editor core.Node
	if tokenMode {
		var listedFn func() bool
		if listed != nil {
			listedFn = listed.Get
		}
		var valueFn func() base.TokenDraft
		if m.Tokens != nil {
			valueFn = func() base.TokenDraft { return toBaseDraft(m.Tokens()) }
		}
		var onChange func(base.TokenDraft)
		if m.OnTokensChange != nil {
			onChange = func(d base.TokenDraft) { m.OnTokensChange(fromBaseDraft(d)) }
		}
		renderToken := func(cx *core.Scope, tok base.InlineToken, selected bool) core.Node {
			ct := fromBaseToken(tok)
			if m.RenderToken != nil {
				return m.RenderToken(cx, ct, selected)
			}
			return defaultTokenChip(cx, ct, selected)
		}
		in := base.TokenInput{
			State:              tokenState,
			Value:              valueFn,
			OnChange:           onChange,
			OnSubmit:           func(base.TokenDraft) { send() },
			SubmitBehavior:     submit,
			SubmitBehaviorFunc: submitFunc,
			ContinueLists:      m.ContinueLists,
			RenderToken:        renderToken,
			Label:              m.Label,
			LabelFunc:          m.LabelFunc,
			Placeholder:        m.Placeholder,
			PlaceholderFunc:    m.PlaceholderFunc,
			TestID:             editorID,
			Suggest:            suggest,
			Expanded:           listedFn,
			AutoFocus:          m.AutoFocus,
			Ref:                ref,
			OnFocus: func() {
				focused.Set(true)
				if m.OnFocus != nil {
					m.OnFocus()
				}
			},
			OnBlur: func() {
				focused.Set(false)
				if m.OnBlur != nil {
					m.OnBlur()
				}
			},
			OnCompositionChange: compositionChanged,
			OnSelectionChange:   m.OnSelectionChange,
			OnCaretMove:         m.OnCaretMove,
			OnPaste:             m.OnPaste,
			PasteBehavior:       m.PasteBehavior,
			OnContentSizeChange: func(s core.Size) { height.Set(min(10*chatEditorLine, max(chatEditorLine, s.Height))) },
			Style: core.Style{Padding: core.Edges{Top: 2, Right: 14, Left: 14}, MinHeight: core.Pt(40), FontSize: 13.5, LineHeight: chatEditorLine,
				Color: core.ColorText, PlaceholderColor: ui.ColorFaint, SelectionColor: core.ColorSelection, CaretColor: core.ColorAccent},
			StyleFunc: func() core.Style {
				return core.Style{Height: core.Pt(editorHeight())}
			},
		}
		if suggest != nil {
			in.Role = core.RoleCombobox
		}
		editor = in
	} else {
		in := base.Input{Value: draft, OnChange: m.OnDraftChange, Multiline: true, SubmitBehavior: submit, SubmitBehaviorFunc: submitFunc, ContinueLists: m.ContinueLists, Label: m.Label, LabelFunc: m.LabelFunc, Placeholder: m.Placeholder, PlaceholderFunc: m.PlaceholderFunc, TestID: editorID, Suggest: suggest, AutoFocus: m.AutoFocus, Ref: ref,
			OnSubmit:      func(string) { send() },
			OnPaste:       m.OnPaste,
			PasteBehavior: m.PasteBehavior,
			OnFocus: func() {
				focused.Set(true)
				if m.OnFocus != nil {
					m.OnFocus()
				}
			},
			OnBlur: func() {
				focused.Set(false)
				if m.OnBlur != nil {
					m.OnBlur()
				}
			},
			OnCompositionChange: compositionChanged,
			OnSelectionChange:   m.OnSelectionChange,
			OnCaretMove:         m.OnCaretMove,
			OnContentSizeChange: func(s core.Size) { height.Set(min(10*chatEditorLine, max(chatEditorLine, s.Height))) },
			Style: core.Style{Padding: core.Edges{Top: 2, Right: 14, Left: 14}, MinHeight: core.Pt(40), FontSize: 13.5, LineHeight: chatEditorLine, TextAlignVertical: core.TextAlignVerticalTop,
				Color: core.ColorText, PlaceholderColor: ui.ColorFaint, SelectionColor: core.ColorSelection, CaretColor: core.ColorAccent},
			StyleFunc: func() core.Style {
				return core.Style{Height: core.Pt(editorHeight())}
			}}
		if suggest != nil {
			// A combobox while it suggests, as base.Combobox's field is.
			in.Role, in.Expanded = core.RoleCombobox, listed.Get
		}
		editor = in
	}
	var row []core.Node
	var accessory []core.Node
	if m.Accessory != nil {
		accessory = append(accessory, core.Func(m.Accessory))
	}
	row = append(row, core.View{Style: core.Style{Direction: core.Row, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), AlignItems: core.AlignCenter, Gap: 4}, Children: accessory})
	if m.Trailing != nil {
		row = append(row, core.View{Style: core.Style{Direction: core.Row, FlexShrink: core.NoShrink, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{core.Func(m.Trailing)}})
	}
	row = append(row, core.Dynamic(func(cx *core.Scope) core.Node {
		if running() && !hasContent() {
			return chatPill{Label: m.StopLabel, LabelFunc: m.StopLabelFunc, Disabled: m.StopDisabled, OnPress: m.OnStop, Background: func() core.Color {
				if is(m.StopDisabled) {
					return chatOverlayStrong
				}
				return ui.Alpha(core.ColorDanger, 0.14)
			}, Foreground: func() core.Color {
				if is(m.StopDisabled) {
					return core.ColorTextMuted
				}
				return core.ColorDanger
			}}
		}
		return chatPill{Label: m.SendLabel, LabelFunc: m.SendLabelFunc, Disabled: func() bool { return !canSend() }, OnPress: send, Background: func() core.Color {
			if canSend() {
				return ui.ColorAccentFill
			}
			return chatOverlayStrong
		}, Foreground: func() core.Color {
			if canSend() {
				return core.ColorAccentText
			}
			return core.ColorTextMuted
		}}
	}))
	var body []core.Node
	if m.Attachments != nil {
		body = append(body, core.Show{When: func() bool { return is(m.HasAttachments) }, Then: func(*core.Scope) core.Node {
			return core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 6, Padding: core.Edges{Right: 10, Bottom: 6, Left: 10}}, Children: []core.Node{core.Func(m.Attachments)}}
		}})
	}
	body = append(body, editor)
	if suggest != nil {
		// With no rows nothing shows, and Return sends. A phone's keyboard sends no arrow keys, so there a row is chosen by tapping it, which leaves the keyboard up and the field focused.
		body = append(body, ui.SuggestList{Suggest: suggest, Placement: core.PlaceTop, LabelFunc: func() string { return opened().Label }, TestID: suggestionsID,
			Items: func(query string) []base.SuggestItem {
				shown = nil
				if t := opened(); t.Suggest != nil {
					shown = t.Suggest(query)
				}
				out := make([]base.SuggestItem, len(shown))
				for i, row := range shown {
					out[i] = row.SuggestItem
				}
				return out
			},
			Leading: func(_ base.SuggestItem, i int) core.Node {
				if i < len(shown) && shown[i].Icon != nil {
					return core.Icon{SVGFunc: shown[i].Icon, Style: core.Style{Width: core.Pt(15), Height: core.Pt(15), Color: core.ColorTextMuted}}
				}
				return nil
			},
			OnAccept: func(_ base.SuggestItem, i int) string {
				row := shown[i]
				t := opened()
				if tokenMode {
					var run Run
					switch {
					case t.OnAcceptRun != nil:
						run = t.OnAcceptRun(row, i)
					case t.OnAccept != nil:
						run = TextRun(t.OnAccept(row, i))
					case row.Token != nil:
						run = TokenRun(*row.Token)
					default:
						run = TextRun(row.Text())
					}
					pendingAccept = &run
					return ""
				}
				if t.OnAccept != nil {
					return t.OnAccept(row, i)
				}
				if row.Token != nil && row.Insert == "" {
					return row.Token.Label
				}
				return row.Text()
			},
			OnOpen: func() { listed.Set(true) }, OnClose: func() { listed.Set(false) }})
	}
	body = append(body, core.View{Style: core.Style{Direction: core.Row, MinWidth: core.Pt(0), Margin: core.Edges{Top: 8}, Padding: core.Symmetric(0, 10), AlignItems: core.AlignCenter, Gap: 8}, Children: row})
	card := core.View{Style: core.Style{MinWidth: core.Pt(0), Padding: core.Symmetric(10, 0), CornerRadius: 13, BorderWidth: 1, FlexShrink: core.NoShrink,
		Shadows: []core.BoxShadow{ui.Shadow(0, 2, 8, 0, ui.Black(0.04))}},
		StyleFunc: func() core.Style {
			surface := core.ColorSurface
			if dragging.Get() {
				surface = ui.Mix(surface, core.ColorText, 0.09)
			}
			border := core.ColorBorder
			switch {
			case dragging.Get():
				border = ui.Alpha(core.ColorAccent, 0.7)
			case focused.Get():
				border = chatStrongBorder
			}
			s := core.Style{Background: surface, BorderColor: border}
			if m.Glass {
				s = s.Merge(chatGlass(ui.Alpha(surface, 0.6)))
				// A dragged file still lights the edge the glass otherwise draws.
				if !dragging.Get() {
					s.BorderColor = chatGlassEdge(cx, border)
				}
			}
			return s
		}, Children: body}
	if m.State != nil {
		// The transcript's edge blurs only while a composer stands over it.
		composers := m.State.composers
		composers.Update(func(n int) int { return n + 1 })
		cx.Cleanup(func() { composers.Update(func(n int) int { return n - 1 }) })
		// Only a single empty line with no attachments shows the card at rest.
		card.OnLayout = func(b core.Bounds) {
			if core.Untracked(cx, func() bool { return atRestEmpty() && !is(m.HasAttachments) }) {
				m.State.card.Set(b.Size.Height)
			}
		}
		if m.Footer != nil {
			m.State.footer.Set(FooterHeight)
		} else {
			m.State.footer.Set(0)
		}
	}
	if m.OnDropFiles != nil {
		card.OnFileDragEnter = func() { dragging.Set(true) }
		card.OnFileDragLeave = func() { dragging.Set(false) }
		card.OnFileDrop = func(uris []string) { dragging.Set(false); m.OnDropFiles(uris) }
	}
	children := []core.Node{card}
	if m.Footer != nil {
		children = append(children, core.Show{When: func() bool { return cx.Env().KeyboardHeight() == 0 }, Then: func(*core.Scope) core.Node {
			return core.View{Style: core.Style{Direction: core.Row, MinWidth: core.Pt(0), Height: core.Pt(FooterHeight), Padding: core.Edges{Top: 4, Right: 10, Left: 10}, AlignItems: core.AlignCenter, Gap: 2},
				Children: []core.Node{core.Func(m.Footer)}}
		}})
	}
	return core.View{TestID: m.TestID, Style: core.Style{MinWidth: core.Pt(0), FlexShrink: core.NoShrink}, Children: children}
}

// FooterHeight is the height of a composer's Footer.
const FooterHeight core.Points = 28

// chatEditorLine is a line of the composer's editor.
const chatEditorLine core.Points = 20

// defaultTokenChip draws the styled chip face for an inline token inside
// Composer when RenderToken is not provided.
func defaultTokenChip(_ *core.Scope, token Token, selected bool) core.Node {
	var inner []core.Node
	if icon := tokenKindIcon(token.Kind); icon != nil {
		inner = append(inner, core.Icon{SVGFunc: icon, Style: core.Style{Width: core.Pt(11), Height: core.Pt(11), Color: core.ColorAccent}})
	}
	inner = append(inner, core.Text{Content: token.Label, MaxLines: 1, Style: core.Style{FontSize: 12, FontWeight: ui.Medium, Color: core.ColorAccent}})
	bg, border := ui.Alpha(core.ColorAccent, 0.12), ui.Alpha(core.ColorAccent, 0.28)
	if selected {
		bg, border = ui.Alpha(core.ColorAccent, 0.24), core.ColorAccent
	}
	return core.View{
		ImportantForAccessibility: core.ImportantNoHideDescendants,
		Style: core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Gap:          4,
			Height:       core.Pt(18),
			Padding:      core.Symmetric(0, 6),
			CornerRadius: 5,
			BorderWidth:  1,
			Background:   bg,
			BorderColor:  border,
		},
		Children: inner,
	}
}

func tokenKindIcon(kind string) func() *core.SVG {
	switch strings.ToLower(kind) {
	case "file":
		return lucide.FileText
	case "agent":
		return lucide.Bot
	case "quote":
		return lucide.Quote
	case "mention":
		return lucide.AtSign
	}
	return nil
}

// chatPill is Send or Stop: a capsule of text.
type chatPill struct {
	Label                  string
	LabelFunc              func() string
	Disabled               func() bool
	OnPress                func()
	Background, Foreground func() core.Color
}

// Render implements core.Node.
func (p chatPill) Render(_ *core.Scope) core.Node {
	return base.Button{Label: p.Label, LabelFunc: p.LabelFunc, Disabled: p.Disabled, OnPress: func(core.PressEvent) {
		if p.OnPress != nil {
			p.OnPress()
		}
	},
		Style: core.Style{Height: core.Pt(26), Padding: core.Symmetric(0, 12), FlexShrink: core.NoShrink, CornerRadius: 13, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
			Hover: &core.Style{Opacity: core.Alpha(0.9)}, Active: &core.Style{Opacity: core.Alpha(0.8)}, FocusVisible: ui.FocusRing(2),
			Disabled: &core.Style{Cursor: core.CursorDefault}},
		StyleFunc: func() core.Style {
			return core.Style{Background: p.Background()}
		},
		Children: []core.Node{core.Text{
			Content:     p.Label,
			ContentFunc: p.LabelFunc,
			Style:       core.Style{FontSize: 12.5, FontWeight: ui.Semibold},
			StyleFunc:   func() core.Style { return core.Style{Color: p.Foreground()} },
		}}}
}

// IconAction is a named icon button with a tooltip, for a turn's
// actions or the composer's slots. Active marks a choice in Tint, such as
// a rating; Label and Icon may follow it through LabelFunc and IconFunc.
type IconAction struct {
	Label     string
	LabelFunc func() string
	Icon      func() *core.SVG
	IconFunc  func() *core.SVG
	Active    func() bool
	Tint      func() core.Color
	Disabled  func() bool
	OnPress   func()
	TestID    string
}

// Render implements core.Node.
func (a IconAction) Render(_ *core.Scope) core.Node {
	name := a.IconFunc
	if name == nil {
		name = a.Icon
	}
	iconWrap := core.View{
		Style:    core.Style{Color: core.ColorTextMuted, GroupStyle: &core.GroupStyle{Name: "chat-action", Hover: &core.Style{Color: core.ColorText}}},
		Children: []core.Node{core.Icon{SVGFunc: name, Style: core.Style{Width: core.Pt(14), Height: core.Pt(14)}}},
	}
	if a.Active != nil && a.Tint != nil {
		iconWrap.StyleFunc = func() core.Style {
			if a.Active() {
				return core.Style{Color: a.Tint()}
			}
			return core.Style{}
		}
	}
	button := base.Button{Label: a.Label, LabelFunc: a.LabelFunc, Selected: a.Active, Disabled: a.Disabled, TestID: a.TestID, OnPress: func(core.PressEvent) {
		if a.OnPress != nil {
			a.OnPress()
		}
	},
		Style: core.Style{Group: "chat-action", Width: core.Pt(26), Height: core.Pt(26), FlexShrink: core.NoShrink, CornerRadius: 6, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
			Hover: &core.Style{Background: core.ColorText.Faded(0.05)}, FocusVisible: ui.FocusRing(2), Disabled: ui.Dimmed()},
		Children: []core.Node{iconWrap}}
	return ui.Tooltip{Text: a.Label, TextFunc: a.LabelFunc, Trigger: button}
}

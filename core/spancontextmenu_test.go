package core

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestSpanOnContextMenuAndReactiveToggle(t *testing.T) {
	var mode *Signal[int]
	var hits []string
	h := newHost(t, Size{Width: 300, Height: 100}, func(cx *Scope) Node {
		mode = NewSignal(cx, 0)
		return View{Children: []Node{
			Text{
				TestID: "dynamic",
				SpansFunc: func() []Span {
					switch mode.Get() {
					case 0:
						return []Span{
							{Content: "see "},
							{Content: "docs", OnContextMenu: func(e ContextMenuEvent) {
								hits = append(hits, "docs")
							}},
							{Content: " secret", Style: Style{Visibility: VisibilityHidden}, OnContextMenu: func(ContextMenuEvent) {
								hits = append(hits, "secret")
							}},
						}
					case 1:
						return []Span{{Content: "see "}, {Content: "docs"}}
					default:
						return []Span{
							{Content: "see "},
							{Content: "docs", OnContextMenu: func(ContextMenuEvent) {
								hits = append(hits, "docs2")
							}},
						}
					}
				},
			},
			Text{
				TestID:        "both",
				OnContextMenu: func(ContextMenuEvent) { hits = append(hits, "text") },
				Spans: []Span{
					{Content: "plain "},
					{Content: "link", OnContextMenu: func(ContextMenuEvent) { hits = append(hits, "span") }},
				},
			},
		}}
	})
	h.commit()
	dyn := h.find("dynamic")
	if !dyn.events().Has(driver.EventContextMenu) {
		t.Fatal("text with a span OnContextMenu does not request EventContextMenu")
	}
	spans := dyn.text.text.Spans
	if len(spans) != 3 || spans[0].ContextMenu || !spans[1].ContextMenu || spans[2].ContextMenu {
		t.Fatalf("dynamic spans ContextMenu flags = %+v", spans)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventContextMenu, ID: dyn.id, Index: 5})
	h.tree.Dispatch(driver.Event{Kind: driver.EventContextMenu, ID: dyn.id, Index: 1})
	h.tree.Dispatch(driver.Event{Kind: driver.EventContextMenu, ID: dyn.id, Index: 10})
	if !slices.Equal(hits, []string{"docs"}) {
		t.Fatalf("hits = %v, want [docs]", hits)
	}

	// Reactive toggle off clears EventContextMenu and TextSpan.ContextMenu.
	mode.Set(1)
	h.commit()
	if dyn.events().Has(driver.EventContextMenu) {
		t.Fatal("text kept EventContextMenu after all span handlers were removed")
	}
	for _, sp := range dyn.text.text.Spans {
		if sp.ContextMenu {
			t.Fatalf("span kept ContextMenu flag after removal: %+v", sp)
		}
	}

	// Reactive toggle back on restores both.
	mode.Set(2)
	h.commit()
	if !dyn.events().Has(driver.EventContextMenu) || !dyn.text.text.Spans[1].ContextMenu {
		t.Fatalf("toggle back on failed: events=%v spans=%+v", dyn.events(), dyn.text.text.Spans)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventContextMenu, ID: dyn.id, Index: 5})
	if !slices.Equal(hits, []string{"docs", "docs2"}) {
		t.Fatalf("hits after re-enable = %v, want [docs docs2]", hits)
	}

	// When Text.OnContextMenu is set, spans leave ContextMenu false so the whole text takes right clicks;
	// clicking on the span still dispatches to the span before falling back to Text.OnContextMenu.
	both := h.find("both")
	for _, sp := range both.text.text.Spans {
		if sp.ContextMenu {
			t.Fatalf("text with view-level OnContextMenu set span.ContextMenu: %+v", sp)
		}
	}
	hits = nil
	h.tree.Dispatch(driver.Event{Kind: driver.EventContextMenu, ID: both.id, Index: 7})
	h.tree.Dispatch(driver.Event{Kind: driver.EventContextMenu, ID: both.id, Index: 1})
	if !slices.Equal(hits, []string{"span", "text"}) {
		t.Fatalf("both hits = %v, want [span text]", hits)
	}
}

func TestMenuItemSubtitleCarriedOnlyOnActions(t *testing.T) {
	var sub *Signal[string]
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		sub = NewSignal(cx, "AirDrop, Messages, Mail")
		cx.Effect(func() {
			cx.SetApplicationMenu([]MenuItem{
				{
					Label:    "File",
					Subtitle: "ignored on submenu",
					Items: []MenuItem{
						{Label: "Share", Subtitle: sub.Get(), OnSelect: func() {}},
						{Separator: true, Subtitle: "ignored on separator"},
					},
				},
			})
		})
		return View{
			TestID: "btn",
			IOS: IOSViewProps{
				Menu: func() []MenuItem {
					return []MenuItem{
						{Label: "Share", Subtitle: sub.Get(), OnSelect: func() {}},
						{Label: "More", Subtitle: "ignored on submenu", Items: []MenuItem{{Label: "Copy", Subtitle: "Plain text", OnSelect: func() {}}}},
					}
				},
			},
		}
	})
	h.tree.SetEnvironment(Environment{OS: OSIOS})
	b := h.commit()
	menu := command(b, driver.ItemMenu)
	if menu == nil {
		t.Fatal("missing initial ItemMenu")
	}
	entries := menu.Menu()
	if entries[0].Subtitle != "" {
		t.Errorf("submenu kept Subtitle = %q", entries[0].Subtitle)
	}
	if entries[0].Items[0].Subtitle != "AirDrop, Messages, Mail" {
		t.Errorf("action Subtitle = %q", entries[0].Items[0].Subtitle)
	}
	if entries[0].Items[1].Subtitle != "" {
		t.Errorf("separator kept Subtitle = %q", entries[0].Items[1].Subtitle)
	}
	// Changing only Subtitle must emit a new ItemMenu (sameMenu includes Subtitle).
	sub.Set("Messages, Mail")
	b = h.commit()
	menu = command(b, driver.ItemMenu)
	if menu == nil || menu.Menu()[0].Items[0].Subtitle != "Messages, Mail" {
		t.Fatalf("subtitle update did not emit updated ItemMenu: %+v", menu)
	}
}

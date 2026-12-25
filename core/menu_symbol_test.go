package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestMenuItemSymbolForwardedAndCompared(t *testing.T) {
	t.Run("application, dock and popup menus carry Symbol and detect changes", func(t *testing.T) {
		h := newHost(t, Size{Width: 100, Height: 100}, nil)
		h.tree.SetEnvironment(Environment{OS: OSMacOS, Idiom: IdiomDesktop})
		var symSig *Signal[string]
		h.tree.Mount(func(cx *Scope) Node {
			symSig = NewSignal(cx, "star.fill")
			cx.Effect(func() {
				s := symSig.Get()
				cx.SetApplicationMenu([]MenuItem{
					{
						Label: "File",
						Items: []MenuItem{
							{Label: "Favorite", Symbol: s, OnSelect: func() {}},
							{Separator: true, Symbol: "ignored"},
							{Label: "More", Symbol: "ellipsis.circle", Items: []MenuItem{
								{Label: "Export", Symbol: "square.and.arrow.up", OnSelect: func() {}},
							}},
						},
					},
				})
			})
			cx.SetDockMenu([]MenuItem{
				{Label: "New Window", Symbol: "plus.rectangle", OnSelect: func() {}},
			})
			cx.PopupMenu([]MenuItem{
				{Label: "Copy", Symbol: "doc.on.doc", OnSelect: func() {}},
			}, Point{}, nil)
			return View{}
		})

		b := h.commit()
		appCmd := command(b, driver.ItemMenu)
		dockCmd := command(b, driver.ItemDockMenu)
		popupCmd := command(b, driver.ItemPopupMenu)
		if appCmd == nil || dockCmd == nil || popupCmd == nil {
			t.Fatalf("missing menu items: app=%v dock=%v popup=%v", appCmd, dockCmd, popupCmd)
		}
		appMenu := appCmd.Menu()
		if len(appMenu) != 1 || len(appMenu[0].Items) != 3 {
			t.Fatalf("unexpected appMenu = %+v", appMenu)
		}
		if got := appMenu[0].Items[0].Symbol; got != "star.fill" {
			t.Fatalf("app action Symbol = %q, want %q", got, "star.fill")
		}
		if got := appMenu[0].Items[1].Symbol; got != "" {
			t.Fatalf("separator Symbol = %q, want empty", got)
		}
		if got := appMenu[0].Items[2].Symbol; got != "ellipsis.circle" {
			t.Fatalf("submenu Symbol = %q, want %q", got, "ellipsis.circle")
		}
		if got := appMenu[0].Items[2].Items[0].Symbol; got != "square.and.arrow.up" {
			t.Fatalf("nested action Symbol = %q, want %q", got, "square.and.arrow.up")
		}
		if dockMenu := dockCmd.Menu(); len(dockMenu) != 1 || dockMenu[0].Symbol != "plus.rectangle" {
			t.Fatalf("dockMenu = %+v, want Symbol plus.rectangle", dockMenu)
		}
		if popupMenu := popupCmd.Menu(); len(popupMenu) != 1 || popupMenu[0].Symbol != "doc.on.doc" {
			t.Fatalf("popupMenu = %+v, want Symbol doc.on.doc", popupMenu)
		}

		// Changing Symbol alone must produce a new ItemMenu batch (sameMenu detects it).
		symSig.Set("heart.fill")
		updatedCmd := command(h.commit(), driver.ItemMenu)
		if updatedCmd == nil || len(updatedCmd.Menu()) != 1 || updatedCmd.Menu()[0].Items[0].Symbol != "heart.fill" {
			t.Fatalf("updated ItemMenu = %+v, want Symbol heart.fill", updatedCmd)
		}
	})

	t.Run("iOS view menu carries Symbol", func(t *testing.T) {
		h := newHost(t, Size{Width: 100, Height: 100}, nil)
		h.tree.SetEnvironment(Environment{OS: OSIOS, Idiom: IdiomPhone})
		h.tree.Mount(func(cx *Scope) Node {
			return View{
				IOS: IOSViewProps{
					Menu: func() []MenuItem {
						return []MenuItem{
							{Label: "Share", Symbol: "square.and.arrow.up", OnSelect: func() {}},
							{Separator: true, Symbol: "ignored"},
							{Label: "More", Symbol: "ellipsis", Items: []MenuItem{
								{Label: "Delete", Symbol: "trash", OnSelect: func() {}},
							}},
						}
					},
				},
			}
		})
		viewCmd := command(h.commit(), driver.ItemViewMenu)
		if viewCmd == nil {
			t.Fatal("missing ItemViewMenu")
		}
		entries := viewCmd.Menu()
		if len(entries) != 3 {
			t.Fatalf("iOS viewMenu len = %d, want 3", len(entries))
		}
		if entries[0].Symbol != "square.and.arrow.up" || entries[1].Symbol != "" ||
			entries[2].Symbol != "ellipsis" || entries[2].Items[0].Symbol != "trash" {
			t.Fatalf("iOS viewMenu entries = %+v", entries)
		}
	})
}

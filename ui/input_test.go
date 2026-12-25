package ui

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestTouchFollowsPointer verifies that ui.Touch follows Env.Pointer() rather
// than hard-coding device idioms: false on desktops, Mac-idiom runs, TVs, and
// non-desktop idioms with a fine pointer; true on phones and tablets with a
// coarse pointer (#4044).
func TestTouchFollowsPointer(t *testing.T) {
	headless(t)
	cases := []struct {
		name string
		env  core.Environment
		want bool
	}{
		{"desktop", core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}, false},
		{"ios-on-mac", core.Environment{OS: core.OSIOS, Idiom: core.IdiomMac}, false},
		{"tv", core.Environment{OS: core.OSAndroid, Idiom: core.IdiomTV}, false},
		{"tablet-fine-pointer", core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet, Pointer: core.PointerFine}, false},
		{"phone-fine-pointer", core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone, Pointer: core.PointerFine}, false},
		{"phone", core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}, true},
		{"tablet", core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet}, true},
		{"desktop-coarse-pointer", core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop, Pointer: core.PointerCoarse}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got bool
			nsgotest.Start(t, func(cx *core.Scope) core.Node {
				got = Touch(cx)
				return core.View{}
			}, nsgotest.Environment(tc.env))
			if got != tc.want {
				t.Fatalf("Touch(%s) = %v, want %v", tc.name, got, tc.want)
			}
		})
	}
}

// TestShortcutHintsFollowHardwareKeyboard verifies that shortcut hints across
// Button, SidebarButton, IconButton tooltips, popup MenuItem and CommandRow
// follow Env.HardwareKeyboard() and update reactively when a physical keyboard
// connects or disconnects (#4044).
func TestShortcutHintsFollowHardwareKeyboard(t *testing.T) {
	headless(t)
	tabletNoKB := core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet, HardwareKeyboard: false, Locale: "en-US"}
	tabletWithKB := core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet, HardwareKeyboard: true, Locale: "en-US"}

	build := func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Gap: 12, AlignItems: core.AlignStart}, Children: []core.Node{
			Button{Text: "Send", Shortcut: "mod+enter", TestID: "send"},
			SidebarButton{Text: "Search", Shortcut: "mod+k", TestID: "search"},
			IconButton{Icon: lucide.Plus, Label: "Zoom in", Shortcut: "mod+=", TestID: "zoom"},
			Menu{TestID: "menu", Trigger: Button{Text: "Edit"}, Children: []core.Node{
				MenuItem{Text: "Copy", Shortcut: "mod+c"},
			}},
			Command{Style: core.Style{Width: core.Pt(320), Height: core.Pt(160)}, Items: func() []base.CommandItem {
				return []base.CommandItem{{ID: "a", Label: "Alpha", Shortcut: "mod+a"}}
			}},
		}}
	}

	// Tablet with a hardware keyboard shows every shortcut hint.
	withKB, _ := start(t, tabletWithKB, build, nsgotest.Size(1000, 760))
	if !withKB.Exists("send-shortcut") {
		t.Fatal("tablet with hardware keyboard did not show Button shortcut")
	}
	if !withKB.Exists("text:⌘K") {
		t.Fatal("tablet with hardware keyboard did not show SidebarButton shortcut")
	}
	if !withKB.Exists("text:⌘A") {
		t.Fatal("tablet with hardware keyboard did not show CommandRow shortcut")
	}
	withKB.Press("menu")
	if !withKB.Exists("text:⌘C") {
		t.Fatal("tablet with hardware keyboard did not show popup MenuItem shortcut")
	}
	withKB.Key("Escape")
	withKB.Settle()

	// Tablet without a hardware keyboard hides every shortcut hint, popup menus included.
	noKB, _ := start(t, tabletNoKB, build, nsgotest.Size(1000, 760))
	if noKB.Exists("send-shortcut") {
		t.Fatal("tablet without hardware keyboard showed Button shortcut")
	}
	if noKB.Exists("text:⌘K") {
		t.Fatal("tablet without hardware keyboard showed SidebarButton shortcut")
	}
	if noKB.Exists("text:⌘A") {
		t.Fatal("tablet without hardware keyboard showed CommandRow shortcut")
	}
	noKB.Press("menu")
	if noKB.Exists("text:⌘C") {
		t.Fatal("tablet without hardware keyboard showed popup MenuItem shortcut")
	}
	noKB.Key("Escape")
	noKB.Settle()

	// Attaching a physical keyboard updates shortcut hints in place, and detaching hides them again.
	noKB.SetEnvironment(tabletWithKB)
	if !noKB.Exists("send-shortcut") {
		t.Fatal("attaching hardware keyboard did not show Button shortcut")
	}
	if !noKB.Exists("text:⌘K") {
		t.Fatal("attaching hardware keyboard did not show SidebarButton shortcut")
	}
	if !noKB.Exists("text:⌘A") {
		t.Fatal("attaching hardware keyboard did not show CommandRow shortcut")
	}
	noKB.Press("menu")
	if !noKB.Exists("text:⌘C") {
		t.Fatal("attaching hardware keyboard did not show popup MenuItem shortcut")
	}
	noKB.SetEnvironment(tabletNoKB)
	if noKB.Exists("send-shortcut") || noKB.Exists("text:⌘K") || noKB.Exists("text:⌘A") || noKB.Exists("text:⌘C") {
		t.Fatal("detaching hardware keyboard did not hide shortcut hints")
	}

	// Tooltip shortcut follows Env.HardwareKeyboard() reactively on a hoverable desktop.
	webNoKB := core.Environment{OS: core.OSWeb, Idiom: core.IdiomDesktop, HardwareKeyboard: false, Locale: "en-US"}
	webWithKB := core.Environment{OS: core.OSWeb, Idiom: core.IdiomDesktop, HardwareKeyboard: true, Locale: "en-US"}
	tipApp, _ := start(t, webNoKB, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{AlignItems: core.AlignStart, Padding: core.All(40)}, Children: []core.Node{
			IconButton{Icon: lucide.Plus, Label: "Zoom in", Shortcut: "mod+=", TestID: "zoom"},
		}}
	}, nsgotest.Size(1000, 760))
	tipApp.Hover("id:zoom")
	tipApp.Advance(600 * time.Millisecond)
	tipApp.Find("text:Zoom in")
	if tipApp.Exists("text:Ctrl+=") || tipApp.Exists("text:⌘=") {
		t.Fatal("tooltip showed shortcut without hardware keyboard")
	}
	tipApp.SetEnvironment(webWithKB)
	if !tipApp.Exists("text:Ctrl+=") {
		t.Fatal("attaching hardware keyboard did not show IconButton tooltip shortcut")
	}
	tipApp.SetEnvironment(webNoKB)
	if tipApp.Exists("text:Ctrl+=") {
		t.Fatal("detaching hardware keyboard did not hide IconButton tooltip shortcut")
	}
}

// TestIdiomMacPointerAndAdapt verifies that an iPhone/iPad app running on a
// Mac (IdiomMac: fine pointer, hardware keyboard) shows AvatarGroup's hover
// fan, hides Sidebar's collapsible arrow until hover, shows shortcut hints,
// and keeps default (non-touch) button heights under TouchAuto (#4044).
func TestIdiomMacPointerAndAdapt(t *testing.T) {
	headless(t)
	macIdiom := core.Environment{OS: core.OSIOS, Idiom: core.IdiomMac, Locale: "en-US"}
	app, _ := start(t, macIdiom, func(cx *core.Scope) core.Node {
		var members []AvatarGroupMember
		for _, name := range []string{"Ada", "Grace", "Alan", "Edsger"} {
			members = append(members, AvatarGroupMember{Name: name})
		}
		sections := sidebarSections(nil, nil)
		return core.View{Style: core.Style{Gap: 12, AlignItems: core.AlignStart}, Children: []core.Node{
			Button{Text: "Send", Shortcut: "mod+enter", TestID: "send"},
			AvatarGroup{TestID: "team", Label: "Team", Max: 3, Members: members},
			core.View{Style: core.Style{Width: core.Pt(220), Height: core.Pt(300)}, Children: []core.Node{
				Sidebar{Sections: sections},
			}},
		}}
	}, nsgotest.Size(1000, 760))

	if got := app.Find("send").Frame.Size.Height; got != ButtonHeight {
		t.Fatalf("IdiomMac button height under TouchAuto = %v, want %v", got, ButtonHeight)
	}
	if !app.Exists("send-shortcut") {
		t.Fatal("IdiomMac did not show Button shortcut hint")
	}
	first := app.Find("role:image Ada").Parent.Parent
	app.Hover("team")
	if got := first.Style.Transform.TranslateX; got >= 0 {
		t.Fatalf("IdiomMac AvatarGroup hovered first slot TranslateX = %v, want < 0", got)
	}
	app.HoverOut()

	arrow := app.Find("role:button Projects").Children[2]
	if got := float32(arrow.Style.Opacity); got != 0 {
		t.Fatalf("IdiomMac sidebar arrow opacity at rest = %v, want 0", got)
	}
	app.Hover("role:button Projects")
	if got := float32(app.Find("role:button Projects").Children[2].Style.Opacity); got != 1 {
		t.Fatalf("IdiomMac sidebar arrow opacity on hover = %v, want 1", got)
	}

	// A TV has PointerNone: TouchAuto keeps non-touch heights, while hover-only UI stays off.
	tvEnv := core.Environment{OS: core.OSAndroid, Idiom: core.IdiomTV, Locale: "en-US"}
	tvApp, _ := start(t, tvEnv, func(cx *core.Scope) core.Node {
		var members []AvatarGroupMember
		for _, name := range []string{"Ada", "Grace", "Alan"} {
			members = append(members, AvatarGroupMember{Name: name})
		}
		sections := sidebarSections(nil, nil)
		return core.View{Style: core.Style{Gap: 12, AlignItems: core.AlignStart}, Children: []core.Node{
			Button{Text: "OK", TestID: "ok"},
			AvatarGroup{TestID: "team", Label: "Team", Max: 3, Members: members},
			core.View{Style: core.Style{Width: core.Pt(220), Height: core.Pt(300)}, Children: []core.Node{
				Sidebar{Sections: sections},
			}},
		}}
	}, nsgotest.Size(1000, 760))
	if got := tvApp.Find("ok").Frame.Size.Height; got != ButtonHeight {
		t.Fatalf("TV button height under TouchAuto = %v, want %v", got, ButtonHeight)
	}
	if got := float32(tvApp.Find("role:button Projects").Children[2].Style.Opacity); got != 1 {
		t.Fatalf("TV sidebar arrow opacity = %v, want 1 (always visible without fine pointer)", got)
	}
	tvFirst := tvApp.Find("role:image Ada").Parent
	tvApp.Hover("team")
	if got := tvFirst.Style.Transform.TranslateX; got != 0 {
		t.Fatalf("TV AvatarGroup hovered first slot TranslateX = %v, want 0", got)
	}
}

// TestInput sizes a field and a multiline one, and checks a disabled
// field.
func TestInput(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		app, p := start(t, e, func(cx *core.Scope) core.Node {
			return core.View{Style: core.Style{Gap: 8}, Children: []core.Node{
				Input{Label: "Email", TestID: "email", Placeholder: "name@example.com"},
				Input{Label: "Notes", TestID: "notes", Multiline: true},
				Input{Label: "Off", TestID: "off", Disabled: func() bool { return true }},
			}}
		})
		if f := app.Find("email"); f.Frame.Size.Height != fieldWant(e) || f.Style.BorderColor != p.FieldBorder {
			t.Fatalf("field = %v tall, edge %x; want %v and the field border", f.Frame.Size.Height, f.Style.BorderColor, fieldWant(e))
		}
		if got := app.Find("email").Input.CaretColor; got != p.Accent {
			t.Fatalf("caret = %x, want the accent", got)
		}
		if h := app.Find("notes").Frame.Size.Height; h <= ButtonHeight {
			t.Fatalf("multiline = %v tall, want more than a line", h)
		}
		if !app.Find("off").Input.Disabled {
			t.Fatal("the disabled field takes input")
		}
	})
}

// TestInputMergesCallerStyle sizes a field with its Style, colors one with its Style, gives one a StyleFunc and sizes multiline fields below their three lines, and checks each keeps the rest of ui's look: the focus rim and the hover rim stay while the caller's style sets neither.
func TestInputMergesCallerStyle(t *testing.T) {
	ink, paper := core.RGB(0x112233), core.RGB(0xfedcba)
	each(t, func(t *testing.T, e core.Environment) {
		app, p := start(t, e, func(cx *core.Scope) core.Node {
			return core.View{Style: core.Style{Width: core.Pt(240), Gap: 8}, Children: []core.Node{
				Input{TestID: "styled", Placeholder: "Search", Style: core.Style{
					Height: core.Pt(24), FontSize: 12, Padding: core.Edges{Left: 10, Right: 28},
				}, StyleFunc: func() core.Style { return core.Style{FontFamily: "Menlo"} }},
				Input{TestID: "colored", Style: core.Style{Color: ink, Background: paper}},
				Input{TestID: "plain"},
				Input{TestID: "short", Multiline: true, Style: core.Style{Height: core.Pt(40)}},
				Input{TestID: "lower", Multiline: true, StyleFunc: func() core.Style { return core.Style{MinHeight: core.Pt(40)} }},
				Input{TestID: "notes", Multiline: true},
			}}
		})
		f := app.Find("styled")
		if f.Frame.Size.Height != 24 {
			t.Fatalf("height = %v, want 24", f.Frame.Size.Height)
		}
		if f.Input.Style.Font.Size != 12 {
			t.Fatalf("font size = %v, want 12", f.Input.Style.Font.Size)
		}
		if right := f.Frame.Size.Width - f.Input.Content.Origin.X - f.Input.Content.Size.Width; right < 28 {
			t.Fatalf("right inset = %v, want at least 28", right)
		}
		if f.Input.Style.Font.Family != "Menlo" {
			t.Fatalf("font family = %q, want Menlo", f.Input.Style.Font.Family)
		}
		if f.Style.BorderColor != p.FieldBorder || f.Input.Style.Color != p.Text {
			t.Fatalf("styled field: edge %x, text %x; want the field border and the text color", f.Style.BorderColor, f.Input.Style.Color)
		}
		if c := app.Find("colored"); c.Input.Style.Color != ink || c.Style.Background != paper || c.Style.BorderColor != p.FieldBorder {
			t.Fatalf("colored field: text %x, fill %x, edge %x; want the style's and the field border", c.Input.Style.Color, c.Style.Background, c.Style.BorderColor)
		}
		if f := app.Find("plain"); f.Frame.Size.Height != fieldWant(e) || f.Input.Style.Font.Size != 13 {
			t.Fatalf("plain field: %v tall, %v pt text; want %v and 13", f.Frame.Size.Height, f.Input.Style.Font.Size, fieldWant(e))
		}
		if h := app.Find("short").Frame.Size.Height; h != 40 {
			t.Fatalf("multiline field with a 40 pt height = %v tall", h)
		}
		if h := app.Find("lower").Frame.Size.Height; h != 40 {
			t.Fatalf("multiline field with a 40 pt minimum = %v tall", h)
		}
		if h := app.Find("notes").Frame.Size.Height; h != ButtonHeight+2*TypeBody.LineHeight {
			t.Fatalf("plain multiline field = %v tall, want three lines (%v)", h, ButtonHeight+2*TypeBody.LineHeight)
		}
		if e.Idiom == core.IdiomDesktop {
			app.Hover("styled")
			if got := app.Find("styled").Style.BorderColor; got == p.FieldBorder {
				t.Fatalf("hovered edge = %x, want darker than the field border", got)
			}
			app.HoverOut()
		}
		app.Focus("styled")
		if got := app.Find("styled").Style.BorderColor; got != p.Accent {
			t.Fatalf("focused edge = %x, want the accent %x", got, p.Accent)
		}
	})
}

// TestComboboxKeepsChevronInset checks that a combobox's text stops before its chevron.
func TestComboboxKeepsChevronInset(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			return core.View{Style: core.Style{Width: core.Pt(240)}, Children: []core.Node{
				Combobox[string]{TestID: "fruit", Label: "Fruit", Options: []Option[string]{{Value: "a", Label: "Apple"}}},
			}}
		})
		var field *nsgotest.View
		var walk func(*nsgotest.View)
		walk = func(v *nsgotest.View) {
			for _, child := range v.Children {
				if field != nil {
					return
				}
				if child.Kind == nsgotest.KindInput {
					field = child
					return
				}
				walk(child)
			}
		}
		walk(app.Find("fruit"))
		if field == nil {
			t.Fatal("combobox has no input field")
		}
		if right := field.Frame.Size.Width - field.Input.Content.Origin.X - field.Input.Content.Size.Width; right < 28 {
			t.Fatalf("text runs under the chevron: right inset %v", right)
		}
	})
}

// TestInputPaddingOff drops ui's padding with core.Zero, so the text
// starts at the field's edge.
func TestInputPaddingOff(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		app, _ := start(t, e, func(cx *core.Scope) core.Node {
			return core.View{Style: core.Style{Width: core.Pt(240)}, Children: []core.Node{
				Input{TestID: "flush", Style: core.Style{Padding: core.All(core.Zero)}},
			}}
		})
		if x := app.Find("flush").Input.Content.Origin.X; x > 1 {
			t.Fatalf("text starts %v in, want at the edge", x)
		}
	})
}

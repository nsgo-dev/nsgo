package ui

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestFormRowTextColumnOptions(t *testing.T) {
	each(t, func(t *testing.T, env core.Environment) {
		var note *core.Signal[string]
		app, _ := start(t, env, func(cx *core.Scope) core.Node {
			note = core.NewSignal(cx, "Preparing")
			return core.View{Style: core.Style{Width: core.Pt(280)}, Children: []core.Node{
				FormRow{TestID: "row", Title: "First line\nSecond line\nThird line", TitleMaxLines: 1,
					Detail: "Details", MinHeight: 84, Leading: core.View{Style: core.Style{Width: core.Pt(24), Height: core.Pt(24)}},
					Control: core.Text{TestID: "control", Content: "Value"},
					Below:   core.Text{TestID: "below", ContentFunc: note.Get}},
				FormRow{TestID: "uncapped", Title: "First line\nSecond line\nThird line"},
			}}
		})
		row := app.Find("row")
		if row.Frame.Size.Height != 84 {
			t.Fatalf("row height = %v, want 84", row.Frame.Size.Height)
		}
		title := row.Children[1].Children[0]
		if title.MaxLines != 1 || title.Frame.Size.Height >= app.Find("uncapped").Children[0].Children[0].Frame.Size.Height {
			t.Fatalf("title was not limited to one line: max %d, height %v", title.MaxLines, title.Frame.Size.Height)
		}
		below, detail, control := app.Find("below"), app.Find("text:Details"), app.Find("control")
		if below.Bounds().Origin.X != title.Bounds().Origin.X || below.Bounds().Origin.Y < detail.Bounds().Origin.Y+detail.Frame.Size.Height || below.Bounds().Origin.X+below.Frame.Size.Width > control.Bounds().Origin.X {
			t.Fatalf("below node is outside the text column: below %v, detail %v, control %v", below.Bounds(), detail.Bounds(), control.Bounds())
		}
		id := below.ID
		app.Post(func() { note.Set("Ready") })
		app.Settle()
		if below = app.Find("below"); below.Text != "Ready" || below.ID != id {
			t.Fatal("the below slot did not update in place")
		}
	})
}

func TestFormRowRadioUsesControlledGroupBehavior(t *testing.T) {
	headless(t)
	var choice *core.Signal[string]
	presses := 0
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		choice = core.NewSignal(cx, "a")
		row := func(name string, disabled bool) core.Node {
			return FormRow{TestID: name, Title: name, Role: core.RoleRadio, Checked: func() bool { return choice.Get() == name },
				Disabled: func() bool { return disabled }, OnPress: func() { presses++; choice.Set(name) }}
		}
		return base.RadioGroup{Label: "Plan", Children: []core.Node{FormSection{Children: []core.Node{row("a", false), row("off", true), row("b", false)}}}}
	})
	a, b := app.Find("a"), app.Find("b")
	if a.Props.Role != core.RoleRadio || !a.Props.Checked || !a.Props.Selected || a.Props.Label != "a" || b.Props.Checked {
		t.Fatalf("radio state = %+v, %+v", a.Props, b.Props)
	}
	app.Press("a")
	if !app.Find("off").Props.Disabled {
		t.Fatal("disabled radio did not report its state")
	}
	if presses != 0 {
		t.Fatal("checked radio invoked its action")
	}
	app.Press("b")
	if choice.GetUntracked() != "b" || presses != 1 || a.Props.Checked || !b.Props.Checked {
		t.Fatal("press did not update the controlled choice")
	}
	app.Key("Tab")
	if !b.Focused || !b.Props.Focusable || a.Props.Focusable {
		t.Fatal("the group did not enter at its checked row")
	}
	app.Key("up")
	if choice.GetUntracked() != "a" || !a.Focused || presses != 2 {
		t.Fatal("arrow navigation did not skip the disabled row and select a")
	}
}

func TestFormRowRadioTitleFuncUpdatesAccessibleName(t *testing.T) {
	headless(t)
	var title *core.Signal[string]
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		title = core.NewSignal(cx, "Plan A")
		return base.RadioGroup{Children: []core.Node{
			FormRow{TestID: "radio", Role: core.RoleRadio, TitleFunc: title.Get, Checked: func() bool { return true }},
		}}
	})
	before := app.Find("id:radio").ID
	app.Post(func() { title.Set("Plan B") })
	app.Settle()
	v := app.Find("id:radio")
	if v.ID != before || v.Props.Label != "Plan B" {
		t.Fatalf("radio after title update = %+v on %v, want updated label on %v", v.Props, v.ID, before)
	}
}

// TestFormRowShortSideStaysWhole keeps the shorter of a row's text and its Value as wide as its words while the longer gives way, in each form of the row and in both directions, and lets two long ones share the row.
func TestFormRowShortSideStaysWhole(t *testing.T) {
	const (
		width = 366
		id    = "0f1e2d3c4b5a69788796a5b4c3d2e1f00f1e2d3c4b5a6"
		words = "Up to 25 messages or 10 seconds, 5 retries, then to orders-failed"
	)
	value := func(s string) func() string { return func() string { return s } }
	press := func() {}
	rows := []struct {
		name string
		row  FormRow
		// short is the text that keeps its width and long the one that gives way; without short both do.
		short, long string
	}{
		{"short title", FormRow{Title: "版本", Value: value(id)}, "版本", id},
		{"short title pressed", FormRow{Title: "版本", Value: value(id), OnPress: press}, "版本", id},
		{"short title danger", FormRow{Title: "版本", Value: value(id), OnPress: press, Variant: FormRowDanger}, "版本", id},
		{"short title radio", FormRow{Title: "版本", Value: value(id), OnPress: press, Role: core.RoleRadio}, "版本", id},
		{"short title icon control", FormRow{Icon: lucide.Bell, Title: "版本", Value: value(id), OnPress: press,
			Control: core.View{Style: core.Style{Width: core.Pt(30), Height: core.Pt(20)}}}, "版本", id},
		{"short value", FormRow{Title: "acme", Detail: words, Value: value("Worker")}, "Worker", words},
		{"short value pressed", FormRow{Title: "acme", Detail: words, Value: value("Worker"), OnPress: press}, "Worker", words},
		{"short value icon", FormRow{Icon: lucide.Bell, Title: words, Value: value("Worker"), OnPress: press}, "Worker", words},
		{"both long", FormRow{Title: words, Value: value(id)}, "", ""},
	}
	find := func(t *testing.T, row *nsgotest.View, text string) *nsgotest.View {
		t.Helper()
		for _, v := range views(row) {
			if v.Text == text {
				return v
			}
		}
		t.Fatalf("no text %q in the row", text)
		return nil
	}
	for _, rtl := range []bool{false, true} {
		direction, name := core.DirectionLTR, "ltr"
		if rtl {
			direction, name = core.DirectionRTL, "rtl"
		}
		t.Run(name, func(t *testing.T) {
			each(t, func(t *testing.T, e core.Environment) {
				app, _ := start(t, e, func(*core.Scope) core.Node {
					section := func(id string, w core.Points) core.Node {
						children := make([]core.Node, len(rows))
						for i, r := range rows {
							r.row.TestID = id + r.name
							children[i] = r.row
						}
						return core.View{Style: core.Style{Width: core.Pt(w), LayoutDirection: direction}, Children: []core.Node{FormSection{Children: children}}}
					}
					return core.Group{section("", width), section("wide ", 2000)}
				}, nsgotest.Size(2100, 2400))
				for _, r := range rows {
					row, wide := app.Find("id:"+r.name), app.Find("id:wide "+r.name)
					if row.Frame.Size.Width != width {
						t.Fatalf("%s: row is %v wide, want %v", r.name, row.Frame.Size.Width, width)
					}
					if r.short == "" {
						title, val := find(t, row, words), find(t, row, id)
						if d := title.Frame.Size.Width - val.Frame.Size.Width; d < -1 || d > 1 {
							t.Errorf("%s: %v beside %v, want the row shared", r.name, title.Frame.Size.Width, val.Frame.Size.Width)
						}
						continue
					}
					short, long := find(t, row, r.short), find(t, row, r.long)
					want := find(t, wide, r.short).Frame.Size
					if r.short == "Worker" && short.Frame.Size != want {
						t.Errorf("%s: %q is %v, want its %v", r.name, r.short, short.Frame.Size, want)
					}
					if r.short != "Worker" && short.Frame.Size.Height != want.Height {
						t.Errorf("%s: %q is %v tall, want one line's %v", r.name, r.short, short.Frame.Size.Height, want.Height)
					}
					if long.Frame.Size.Width >= find(t, wide, r.long).Frame.Size.Width || long.Frame.Size.Width < width/2 {
						t.Errorf("%s: the long side is %v wide, want what the short one leaves", r.name, long.Frame.Size.Width)
					}
					if title, val := find(t, row, r.row.Title).Bounds(), find(t, row, r.row.Value()).Bounds(); rtl != (val.Origin.X < title.Origin.X) {
						t.Errorf("%s: title at %v, value at %v", r.name, title, val)
					}
				}
			})
		})
	}
}

// TestFormRowTextColumnFillsBesideValue keeps the text column as wide as the row leaves it beside a Value, so a bar Below spans it and the Value sits at the row's end.
func TestFormRowTextColumnFillsBesideValue(t *testing.T) {
	each(t, func(t *testing.T, e core.Environment) {
		app, _ := start(t, e, func(*core.Scope) core.Node {
			return core.View{Style: core.Style{Width: core.Pt(320)}, Children: []core.Node{
				FormRow{TestID: "row", Title: "Disk", Value: func() string { return "40%" }, Below: core.View{TestID: "bar", Style: core.Style{Height: core.Pt(4)}}},
			}}
		})
		row, bar, value := app.Find("row").Bounds(), app.Find("bar").Bounds(), app.Find("text:40%").Bounds()
		if end := row.Origin.X + row.Size.Width - formRowPad; value.Origin.X+value.Size.Width != end {
			t.Fatalf("value ends at %v, want the row's end %v", value.Origin.X+value.Size.Width, end)
		}
		if bar.Origin.X != row.Origin.X+formRowPad || bar.Origin.X+bar.Size.Width != value.Origin.X-formRowGap {
			t.Fatalf("bar = %v, want from the row's start to the value at %v", bar, value)
		}
	})
}

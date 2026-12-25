package tui

import (
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

type testNativeWidget struct {
	cx       *driver.NativeContext
	label    string
	fg, bg   driver.Color
	bold     bool
	propLog  []string
	commands []string
	animNum  float64
	animCol  driver.Color
	closed   bool
}

func (w *testNativeWidget) View() any { return w }
func (w *testNativeWidget) SetProp(name string, value any) {
	w.propLog = append(w.propLog, name)
	switch name {
	case "label":
		if s, ok := value.(string); ok {
			w.label = s
		} else if value == nil {
			w.label = ""
		}
	case "fg":
		if c, ok := value.(driver.Color); ok {
			w.fg = c
		}
	case "bg":
		if c, ok := value.(driver.Color); ok {
			w.bg = c
		}
	case "bold":
		if b, ok := value.(bool); ok {
			w.bold = b
		}
	}
}
func (w *testNativeWidget) SetAnimatedNumber(name string, v float64) {
	if name == "progress" {
		w.animNum = v
	}
}
func (w *testNativeWidget) SetAnimatedColor(name string, c driver.Color) {
	if name == "tint" {
		w.animCol = c
	}
}
func (w *testNativeWidget) Command(name string, args any) {
	w.commands = append(w.commands, name)
	if name == "ping" && w.cx != nil {
		w.cx.Emit("pong", args)
	}
	if name == "size" && w.cx != nil {
		w.cx.SetSize(driver.Size{Width: 64, Height: 32})
	}
}
func (w *testNativeWidget) Close() { w.closed = true }
func (w *testNativeWidget) Render(g *driver.TerminalGrid) {
	if g.Width() <= 0 || g.Height() <= 0 {
		return
	}
	for y := range g.Height() {
		for x := range g.Width() {
			g.Set(x, y, driver.TerminalCell{Text: " ", Background: w.bg})
		}
	}
	g.Write(0, 0, w.label, driver.TerminalCell{Foreground: w.fg, Background: w.bg, Bold: w.bold})
}

// directRendererComponent returns nil from View() and implements TerminalRenderer directly.
type directRendererComponent struct {
	text string
}

func (c *directRendererComponent) View() any           { return nil }
func (c *directRendererComponent) SetProp(string, any) {}
func (c *directRendererComponent) Command(string, any) {}
func (c *directRendererComponent) Close()              {}
func (c *directRendererComponent) Render(g *driver.TerminalGrid) {
	g.Write(0, 0, c.text, driver.TerminalCell{})
}

func TestNativeComponentLifecyclePropsCommandsAnimationsAndClipping(t *testing.T) {
	var events []driver.Event
	tr := newTree(func(e driver.Event) { events = append(events, e) })
	var made *testNativeWidget
	tr.setComponents(driver.NativeComponents{
		"nsgo/reserved": func(cx *driver.NativeContext) driver.NativeComponent {
			t.Fatal("reserved nsgo/ component must not be registered")
			return nil
		},
		"example.badge": func(cx *driver.NativeContext) driver.NativeComponent {
			made = &testNativeWidget{cx: cx}
			return made
		},
		"example.direct": func(cx *driver.NativeContext) driver.NativeComponent {
			return &directRendererComponent{text: "Direct"}
		},
	})

	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
		{Kind: driver.ItemFrame, ID: 1, Frame: driver.Bounds{Size: driver.Size{Width: 160, Height: 64}}},
		{Kind: driver.ItemViewStyle, ID: 1, ViewStyle: &driver.ViewStyle{Opacity: 1, Clip: true}},
		// Registered component returning itself from View().
		{Kind: driver.ItemCreate, ID: 2, View: driver.KindNative},
		{Kind: driver.ItemInsert, ID: 2, Parent: 1},
		{Kind: driver.ItemFrame, ID: 2, Frame: driver.Bounds{Origin: driver.Point{X: 8, Y: 16}, Size: driver.Size{Width: 64, Height: 16}}},
		{Kind: driver.ItemAccessibilityLabel, ID: 2, Value: "Fallback"},
		{Kind: driver.ItemAnimation, Payload: []driver.AnimationOp{
			{Kind: driver.AnimCreateValue, Node: 10, Value: 42},
			{Kind: driver.AnimCreateValue, Node: 12, Value: 0},
			{Kind: driver.AnimCreateInterpolate, Node: 11, Input: 12, Interpolation: &driver.Interpolation{Input: []float64{0, 1}, Colors: []driver.Color{0x112233ff, red}}},
		}},
		{Kind: driver.ItemNative, ID: 2, Payload: &driver.NativeConfig{
			Component: "example.badge",
			Props:     map[string]any{"label": "Hi\x1b!", "fg": red, "bg": blue, "bold": true},
			Bind:      true,
			Bindings: []driver.NativeBinding{
				{Name: "progress", Node: 10},
				{Name: "tint", Node: 11, Color: true},
			},
		}},
		// Component implementing TerminalRenderer directly with View() == nil.
		{Kind: driver.ItemCreate, ID: 3, View: driver.KindNative},
		{Kind: driver.ItemInsert, ID: 3, Parent: 1},
		{Kind: driver.ItemFrame, ID: 3, Frame: driver.Bounds{Origin: driver.Point{X: 8, Y: 32}, Size: driver.Size{Width: 64, Height: 16}}},
		{Kind: driver.ItemNative, ID: 3, Payload: &driver.NativeConfig{Component: "example.direct"}},
		// Reserved name must not resolve to the app factory and stays as fallback label.
		{Kind: driver.ItemCreate, ID: 4, View: driver.KindNative},
		{Kind: driver.ItemInsert, ID: 4, Parent: 1},
		{Kind: driver.ItemFrame, ID: 4, Frame: driver.Bounds{Origin: driver.Point{X: 8, Y: 48}, Size: driver.Size{Width: 80, Height: 16}}},
		{Kind: driver.ItemAccessibilityLabel, ID: 4, Value: "Reserved"},
		{Kind: driver.ItemNative, ID: 4, Payload: &driver.NativeConfig{Component: "nsgo/reserved"}},
	}})

	if made == nil {
		t.Fatal("factory for example.badge was not called")
	}
	if !slices.Equal(made.propLog, []string{"bg", "bold", "fg", "label"}) {
		t.Fatalf("props not applied in sorted order: %v", made.propLog)
	}
	// Step animator so bound animated props propagate to SetAnimatedNumber / SetAnimatedColor.
	tr.step(0)
	if made.animNum != 42 || made.animCol != 0x112233ff {
		t.Fatalf("animated props = (%v, %#x), want (42, 0x112233ff)", made.animNum, uint32(made.animCol))
	}

	g := tr.render(20, 4)
	// Row 1 holds "Hi !" (ESC rendered as blank cell) starting at col 1, NOT "Fallback".
	if got := row(g, 1); strings.Contains(got, "Fallback") || !strings.Contains(got, "Hi !") {
		t.Fatalf("registered badge row = %q, want Hi ! without Fallback", got)
	}
	if c := g.at(1, 1); c.text != "H" || c.fg != red || c.bg != blue || !c.bold {
		t.Fatalf("badge cell (1,1) = %+v", c)
	}
	if c := g.at(3, 1); c.text != " " {
		t.Fatalf("control char in native Write = %q, want blank cell", c.text)
	}
	// Row 2 holds Direct from View()==nil component.
	if got := row(g, 2); !strings.Contains(got, "Direct") {
		t.Fatalf("direct renderer row = %q", got)
	}
	// Row 3 holds fallback label for reserved name.
	if got := row(g, 3); !strings.Contains(got, "Reserved") {
		t.Fatalf("reserved fallback row = %q", got)
	}

	// Commands, Emit and SetSize.
	events = nil
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemNativeCommand, ID: 2, Value: "ping", Payload: "payload"},
		{Kind: driver.ItemNativeCommand, ID: 2, Value: "size"},
	}})
	if !slices.Equal(made.commands, []string{"ping", "size"}) {
		t.Fatalf("commands = %v", made.commands)
	}
	if len(events) != 2 || events[0].Kind != driver.EventNative || events[0].Text != "pong" || events[0].Data != "payload" {
		t.Fatalf("native emit event = %+v", events)
	}
	if events[1].Kind != driver.EventNativeSize || events[1].Size != (driver.Size{Width: 64, Height: 32}) {
		t.Fatalf("native size event = %+v", events[1])
	}

	// Deleting the view closes the component and suppresses later callbacks.
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemDelete, ID: 2}}})
	if !made.closed {
		t.Fatal("deleting native view did not call Close")
	}
	events = nil
	made.cx.Emit("late", nil)
	made.cx.SetSize(driver.Size{Width: 16, Height: 16})
	if len(events) != 0 {
		t.Fatalf("closed component still emitted events: %+v", events)
	}
}

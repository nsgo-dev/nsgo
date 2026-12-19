//go:build ios && nsgotest

package ios_test

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/ios"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestMenuButtonOpensTheSystemMenuInOrder checks that base.MenuButton covers its content with a UIButton whose UIMenu keeps its items' order, and that the menu a tap opens upward, from the bottom of the screen, still lists them top to bottom in that order.
func TestMenuButtonOpensTheSystemMenuInOrder(t *testing.T) {
	item := func(label string) core.MenuItem { return core.MenuItem{Label: label, OnSelect: func() {}} }
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{Style: core.Style{FlexGrow: 1, JustifyContent: core.JustifyEnd, Padding: core.All(40)}, Children: []core.Node{
			base.MenuButton{
				TestID: "sort", Label: "Sort",
				Style: core.Style{Width: core.Pt(120), Height: core.Pt(44)}, Class: "bg-gray-300",
				Items: func() []core.MenuItem {
					return []core.MenuItem{item("Name"), item("Date"), {Separator: true}, item("Size")}
				},
				Children: []core.Node{core.Text{Content: "Sort"}},
			},
		}}
	})
	titles, primary, fixed, front, ok := ios.MenuButtonForTest("sort")
	if !ok || !primary || !fixed || !front {
		t.Fatalf("menu button: ok %v, opens on a tap %v, keeps its order %v, frontmost %v", ok, primary, fixed, front)
	}
	if want := []string{"Name", "Date", "-", "Size"}; !slices.Equal(titles, want) {
		t.Fatalf("menu = %q, want %q", titles, want)
	}
	app.Press("id:sort")
	var shown []string
	app.WaitUntil(10*time.Second, func() bool {
		shown = slices.DeleteFunc(ios.ShownMenuLabelsForTest(), func(s string) bool {
			return s != "Name" && s != "Date" && s != "Size"
		})
		return len(shown) == 3
	})
	if want := []string{"Name", "Date", "Size"}; !slices.Equal(shown, want) {
		t.Fatalf("the menu opening upward shows %q, want %q", shown, want)
	}
}

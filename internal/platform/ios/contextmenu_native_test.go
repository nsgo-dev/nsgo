//go:build ios && nsgotest

package ios_test

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/ios"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestLinkContextMenuUsesDetachedSnapshotPreview checks that long-pressing a
// link inside a multi-line paragraph lifts a detached snapshot anchored to the
// text view rather than lifting the live text view itself (which would hide the
// surrounding lines while the menu is open).
func TestLinkContextMenuUsesDetachedSnapshotPreview(t *testing.T) {
	md := "First line of surrounding prose before the link appears on a lower line. " +
		"Reload [http://192.168.1.191:4322/](http://192.168.1.191:4322/) on your phone " +
		"and verify the surrounding paragraph text stays visible while the menu is open.\n\n" +
		"Introductory line before the wrapped link begins on the next lines of this paragraph. " +
		"Open [https://nsgo.dev/docs/guides/getting-started-with-native-text-views-and-menus](https://nsgo.dev/docs/guides/getting-started-with-native-text-views-and-menus) " +
		"and keep reading the trailing lines below to verify multi-line spans."

	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{
			Style: core.Style{
				FlexGrow:   1,
				Background: core.RGB(0x0D0F14),
				Padding:    core.Edges{Top: 72, Left: 20, Right: 20, Bottom: 32},
			},
			Children: []core.Node{
				textview.TextView{
					TestID:   "md",
					Markdown: md,
					Styles: textview.Styles{
						textview.PartRoot: {
							Color:      core.RGB(0xE6EAF2),
							FontSize:   16,
							LineHeight: 24,
						},
						textview.PartLink: {
							Color: core.RGB(0x3B82F6),
						},
					},
					OnLinkPress: func(textview.LinkPressEvent) {},
				},
			},
		}
	})

	checkLink := func(name, needle string) {
		t.Helper()
		x, y, ok := ios.LinkSpanPointForTest(needle)
		if !ok {
			t.Fatalf("%s: link span rect not found", name)
		}
		app.LongPressAt("text:"+needle, core.Point{X: core.Points(x), Y: core.Points(y)})
		app.WaitUntil(5*time.Second, func() bool {
			shown := slices.DeleteFunc(ios.ShownMenuLabelsForTest(), func(s string) bool {
				return s != "Open Link" && s != "Copy Link"
			})
			return len(shown) == 2
		})
		info := ios.ActiveLinkContextMenuPreviewForTest()
		app.ClosePopup()
		if !info.Found {
			t.Fatalf("%s: expected targeted preview for link span", name)
		}
		if info.UsesLiveTextView {
			t.Fatalf("%s: preview must not lift the live text view directly (hides surrounding text)", name)
		}
		if !info.Detached {
			t.Fatalf("%s: preview view should be detached from the view hierarchy", name)
		}
		if !info.TargetIsTextView {
			t.Fatalf("%s: preview target container should be the original text view", name)
		}
		if !info.HasRenderedContent {
			t.Fatalf("%s: snapshot preview drew no visible pixels (size %.1fx%.1f)", name, info.Width, info.Height)
		}
		if info.Height >= info.TextHeight {
			t.Fatalf("%s: snapshot height %.1f should be smaller than full paragraph height %.1f", name, info.Height, info.TextHeight)
		}
	}

	checkLink("single-line link", "http://192.168.1.191:4322/")
	checkLink("multi-line link", "getting-started-with-native-text-views")
}

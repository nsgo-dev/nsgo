//go:build ios && !tvos && nsgotest

package ios

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// Phones show UIScrollView's own indicators, which UIKit keeps within the
// safe area: what NSGo adds for a header, the keyboard and the app's
// ScrollbarInset reaches past it without counting it again.
func TestSystemIndicatorsKeepClearOfWhatCoversThem(t *testing.T) {
	onMainSync(func() {
		bounds := apple.Rect(0, 0, 390, 844)
		window := objc.ID(apple.Class("UIWindow")).Send(selAlloc).Send(selInitWithFrame, bounds)
		defer window.Send(selRelease)
		controller := objc.ID(apple.Class("UIViewController")).Send(selNew)
		defer controller.Send(selRelease)
		controller.Send(sel("setAdditionalSafeAreaInsets:"), edgeInsets{Top: 62, Bottom: 34})
		window.Send(sel("setRootViewController:"), controller)
		window.Send(selSetHidden, false)
		defer window.Send(selSetHidden, true)
		host := controller.Send(selView)
		s := &surface{native: host, animator: driver.NewAnimator(nil), accessories: map[driver.NodeID]*view{}}
		v := s.create(driver.KindScroll, 1)
		s.views, s.root = []*view{nil, v}, 1
		defer s.delete(v, false)
		host.Send(selAddSubview, v.native)
		v.native.Send(selSetFrame, bounds)
		window.Send(sel("layoutIfNeeded"))

		shown := func() (vertical, horizontal bool) {
			return objc.Send[bool](v.native, sel("showsVerticalScrollIndicator")), objc.Send[bool](v.native, sel("showsHorizontalScrollIndicator"))
		}
		for _, tc := range []struct {
			name                 string
			config               driver.ScrollConfig
			vertical, horizontal bool
		}{
			{name: "vertical", vertical: true},
			{name: "horizontal", config: driver.ScrollConfig{Horizontal: true}, horizontal: true},
			{name: "hidden", config: driver.ScrollConfig{HideIndicator: true}},
			{name: "zooming", config: driver.ScrollConfig{MinZoomScale: 1, MaxZoomScale: 3}, vertical: true, horizontal: true},
			{name: "vertical again", vertical: true},
		} {
			v.configureScroll(&tc.config)
			if gotV, gotH := shown(); gotV != tc.vertical || gotH != tc.horizontal {
				t.Errorf("%s: indicators vertical %v horizontal %v, want %v %v", tc.name, gotV, gotH, tc.vertical, tc.horizontal)
			}
		}

		safe := objc.Send[edgeInsets](v.native, sel("safeAreaInsets"))
		if safe.Top <= 0 {
			t.Fatalf("safe area %+v, want the controller's", safe)
		}
		if !objc.Send[bool](v.native, sel("automaticallyAdjustsScrollIndicatorInsets")) {
			t.Fatal("UIKit does not add the safe area to the indicator insets")
		}
		check := func(what string, top, bottom float64) {
			t.Helper()
			in := objc.Send[edgeInsets](v.native, sel("verticalScrollIndicatorInsets"))
			if in.Top+safe.Top != top || in.Bottom+safe.Bottom != bottom {
				t.Errorf("%s: indicator kept %v and %v from the top and bottom, want %v and %v",
					what, in.Top+safe.Top, in.Bottom+safe.Bottom, top, bottom)
			}
		}
		var c driver.ScrollConfig
		v.configureScroll(&c)
		check("nothing over it", safe.Top, safe.Bottom)
		c.Behavior.ScrollbarInset = driver.Edges{Top: 10, Bottom: 20}
		v.configureScroll(&c)
		check("ScrollbarInset", safe.Top+10, safe.Bottom+20)
		header := driver.Points(safe.Top) + 54
		c.HeaderInset, c.Behavior.ContentInset.Top = header, header
		v.configureScroll(&c)
		check("a header", float64(header)+10, safe.Bottom+20)
		v.sc.keyboard = driver.Points(safe.Bottom) + 300
		v.setInset(c.Behavior.ContentInset)
		check("the keyboard", float64(header)+10, safe.Bottom+320)
	})
}

//go:build linux && !android && nsgotest

package linux

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func TestOffscreenInput(t *testing.T) {
	// These steps must fail before touching GTK, menus, alerts or the tray.
	s := &testSurface{w: &window{opts: Options{test: &testOpen{offscreen: testhost.OffscreenGuard(t.Errorf)}}}}
	for _, err := range []error{
		s.keyboard(),
		s.Type("a"),
		s.Compose("a"),
		s.Commit("a"),
		s.Key("a"),
		s.KeyDown("a"),
		s.KeyUp("a"),
		s.KeyCodeDown("KeyA", "a"),
		s.KeyCodeUp("KeyA", "a"),
		s.Back(),
		s.ChooseMenu(1),
		s.ChooseDockMenu(1),
		s.ChoosePopup(1),
		s.ClickTray(1, driver.MouseButtonLeft),
		s.Answer(1, 0),
		s.AnswerInput(1, 0, "hi"),
		s.RightClick(driver.Point{}),
		s.MouseDown(driver.Point{}, driver.MouseButtonRight, driver.Modifiers{}),
		s.MouseUp(driver.Point{}, driver.MouseButtonMiddle, driver.Modifiers{}),
	} {
		if err == nil || !strings.Contains(err.Error(), "-offscreen") {
			t.Errorf("expected an offscreen refusal, got %v", err)
		}
	}
	if err := s.ChoosePopup(0); err != nil {
		t.Errorf("ChoosePopup(0) cleanup failed offscreen: %v", err)
	}
	h := &host{opens: make(chan openRequest), offscreen: true}
	if _, err := h.Open(nil, testhost.Options{FPS: true}); err == nil || !strings.Contains(err.Error(), "-offscreen") {
		t.Errorf("Open with FPS offscreen = %v, want -offscreen error", err)
	}
}

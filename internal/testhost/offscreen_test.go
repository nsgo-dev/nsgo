package testhost

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestConsumeOffscreenFlag(t *testing.T) {
	orig := os.Args
	defer func() { os.Args = orig }()

	os.Args = []string{"prog", "-test.v"}
	if ConsumeOffscreenFlag() {
		t.Fatal("consumed missing -nsgo.offscreen flag")
	}
	if !slices.Equal(os.Args, []string{"prog", "-test.v"}) {
		t.Fatalf("os.Args = %v, want [prog -test.v]", os.Args)
	}

	os.Args = []string{"prog", "-nsgo.offscreen", "-test.run=^TestFoo$"}
	if !ConsumeOffscreenFlag() {
		t.Fatal("did not consume -nsgo.offscreen flag")
	}
	if !slices.Equal(os.Args, []string{"prog", "-test.run=^TestFoo$"}) {
		t.Fatalf("os.Args = %v, want [prog -test.run=^TestFoo$]", os.Args)
	}
}

func TestOffscreenGuard(t *testing.T) {
	window := driver.NewOpenSurfaceItem(&driver.SurfaceConfig{Kind: driver.SurfaceWindow, Main: true})
	closeWindow := driver.NewWindowItem(&driver.WindowCommand{Action: driver.WindowDestroy})
	hideBar := driver.NewWindowItem(&driver.WindowCommand{Action: driver.WindowSetTitleBar, TitleBar: driver.TitleBarHidden, Height: 40})
	moveControls := driver.NewWindowItem(&driver.WindowCommand{Action: driver.WindowSetControls})
	view := driver.MountItem{Kind: driver.ItemCreate, View: driver.KindView, ID: 1}
	takeBack := driver.MountItem{Kind: driver.ItemHistory, BackTaken: true}
	block := driver.MountItem{Kind: driver.ItemBlockNative, ID: 1}
	audioObserve := driver.MountItem{Kind: driver.ItemAudio, Payload: &driver.AudioRequest{Command: driver.AudioObserve}}
	allowed := []driver.MountItem{
		window, hideBar, moveControls, view, takeBack, block, audioObserve,
		{Kind: driver.ItemTrimMemory, Count: 1},
		{Kind: driver.ItemIdleTime, Count: 1},
		{Kind: driver.ItemAnnounce, Value: "Saved"},
		{Kind: driver.ItemBadge, Count: 3},
		{Kind: driver.ItemTaskProgress, Payload: &driver.TaskProgress{}},
	}
	for _, it := range []driver.MountItem{
		driver.NewAlertItem(&driver.AlertConfig{}),
		{Kind: driver.ItemSaveFile}, {Kind: driver.ItemPickMedia}, {Kind: driver.ItemPickFiles}, {Kind: driver.ItemPopupMenu},
		{Kind: driver.ItemTray}, {Kind: driver.ItemSetClipboard}, {Kind: driver.ItemOpenURL},
		{Kind: driver.ItemCreate, View: driver.KindInput},
		{Kind: driver.ItemCreate, View: driver.KindNative},
		{Kind: driver.ItemAudio, Payload: &driver.AudioRequest{Command: driver.AudioPlay}},
		driver.NewViewPropsItem(1, &driver.ViewProps{BeyondWindow: true}),
		driver.NewOpenSurfaceItem(&driver.SurfaceConfig{Kind: driver.SurfacePanel}),
		driver.NewOpenSurfaceItem(&driver.SurfaceConfig{Kind: driver.SurfaceWindow}),
		driver.NewWindowItem(&driver.WindowCommand{Action: driver.WindowShow}),
		driver.NewWindowItem(&driver.WindowCommand{Action: driver.WindowToggleFullScreen}),
		{Kind: 255},
	} {
		var message string
		guard := OffscreenGuard(func(format string, args ...any) {
			message = fmt.Sprintf(format, args...)
		})
		accept := func(items ...driver.MountItem) bool {
			return guard(&driver.MountBatch{Items: items})
		}
		if !accept(allowed...) || message != "" {
			t.Fatalf("refused allowed offscreen items: %s", message)
		}
		if accept(view, it) || !strings.Contains(message, "-offscreen") || !strings.Contains(message, it.Kind.String()) {
			t.Errorf("did not reject %s with a diagnostic: %s", it.Kind, message)
		}
		if accept(view) || !accept(closeWindow) {
			t.Errorf("after %s only teardown should proceed", it.Kind)
		}
	}
}

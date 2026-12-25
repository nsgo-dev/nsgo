//go:build (darwin && !ios) || (linux && !android) || windows

package tui

import (
	"testing"

	"github.com/gdamore/tcell/v3"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestTerminalKeysIncludeLegacyControlCodes(t *testing.T) {
	for _, tc := range []struct {
		event      *tcell.EventKey
		name, text string
	}{
		{tcell.NewEventKey(tcell.KeyCtrlK, "", tcell.ModCtrl), "k", ""},
		{tcell.NewEventKey(tcell.KeyRune, "k", tcell.ModCtrl), "k", ""},
		{tcell.NewEventKeyEx(tcell.KeyRune, "k", tcell.ModCtrl, true, 0, 1), "k", "k"},
		{tcell.NewEventKey(tcell.KeyEnter, "", 0), "enter", ""},
		{tcell.NewEventKey(tcell.KeyBacktab, "", 0), "tab", ""},
		{tcell.NewEventKey(tcell.KeyRune, " ", 0), "space", " "},
		{tcell.NewEventKey(tcell.KeyRune, "界", 0), "界", "界"},
		{tcell.NewEventKey(tcell.KeyBackspace2, "", 0), "backspace", ""},
	} {
		if name, text := keyOf(tc.event); name != tc.name || text != tc.text {
			t.Errorf("%s decoded as %q %q, want %q %q", tc.event.Name(), name, text, tc.name, tc.text)
		}
	}
}

// One press of Escape closes one layer: its repeats neither go back nor cancel the alert that shows next.
func TestHeldEscapeGoesBackOnce(t *testing.T) {
	tr, events := fixture()
	cancelable := func(id uint32) driver.MountItem {
		return driver.MountItem{Kind: driver.ItemAlert, Payload: &driver.AlertConfig{ID: id, Title: "Discard?", Actions: []driver.AlertAction{{Label: "Cancel", Role: driver.AlertCancel}}}}
	}
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{cancelable(1), cancelable(2)}})
	hold := func(want driver.EventKind) {
		t.Helper()
		n := len(*events)
		tr.key("escape", "", driver.Modifiers{}, false)
		tr.key("escape", "", driver.Modifiers{}, true)
		tr.key("escape", "", driver.Modifiers{}, true)
		if got := (*events)[n:]; len(got) != 1 || got[0].Kind != want {
			t.Fatalf("a held Escape reported %+v, want one event of kind %v", got, want)
		}
	}
	hold(driver.EventAlert)
	hold(driver.EventAlert)
	hold(driver.EventBack)
}

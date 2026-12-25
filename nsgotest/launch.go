package nsgotest

import (
	"slices"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Launch describes a desktop launch handed to a running app via App.Launch:
// app-defined payload bytes (nsgo.LaunchData), file paths (desktop.OnOpenFiles),
// and URL-scheme links (desktop.OnOpenLinks).
type Launch struct {
	Data  []byte
	Files []string
	Links []string
}

// Launch reports a desktop launch handoff to the app with the same event
// ordering and reopen suppression as macOS, Windows and Linux: non-empty Data
// delivers EventLaunchData before EventOpenFiles and EventOpenLinks and
// suppresses EventReopen; a links-only launch delivers EventOpenLinks without
// EventReopen; any other launch dispatches EventReopen before any Files or
// Links. Runs headless.
func (a *App) Launch(l Launch) {
	a.t.Helper()
	if a.owner != nil {
		a.owner.Launch(l)
		return
	}
	if a.target != nil {
		a.t.Skip("nsgotest: Launch runs headless")
	}
	a.step("launch(data=%d, files=%d, links=%d)", len(l.Data), len(l.Files), len(l.Links))
	var events []driver.Event
	switch {
	case len(l.Data) > 0:
		events = append(events, driver.Event{Kind: driver.EventLaunchData, Data: slices.Clone(l.Data)})
	case len(l.Links) > 0 && len(l.Files) == 0:
	default:
		events = append(events, driver.Event{Kind: driver.EventReopen})
	}
	if len(l.Files) > 0 {
		events = append(events, driver.Event{Kind: driver.EventOpenFiles, Data: slices.Clone(l.Files)})
	}
	if len(l.Links) > 0 {
		events = append(events, driver.Event{Kind: driver.EventOpenLinks, Data: slices.Clone(l.Links)})
	}
	for _, ev := range events {
		a.dispatch(ev)
	}
}

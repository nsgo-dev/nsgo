package nsgotest

import (
	"slices"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Launch describes a launch, the one that starts the app (LaunchedWith) or a
// desktop's later one handed to the running app (App.Launch): app-defined
// payload bytes (nsgo.LaunchData), file paths (desktop.OnOpenFiles), and
// URL-scheme links (desktop.OnOpenLinks).
type Launch struct {
	Data  []byte
	Files []string
	Links []string
}

// LaunchedWith starts the app with what the system launched it for, such as a link followed while it was not running: l's Data, Files and Links reach the app in that order once its first view is built, before what the app posted meanwhile runs, without EventReopen. As on a device, a handler registered later still gets them, the first one registered alone. Runs headless.
func LaunchedWith(l Launch) Option {
	return func(a *App) { a.launch = l }
}

// events returns the reports of what l opens, in the order every desktop delivers them.
func (l Launch) events() []driver.Event {
	var events []driver.Event
	if len(l.Data) > 0 {
		events = append(events, driver.Event{Kind: driver.EventLaunchData, Data: slices.Clone(l.Data)})
	}
	if len(l.Files) > 0 {
		events = append(events, driver.Event{Kind: driver.EventOpenFiles, Data: slices.Clone(l.Files)})
	}
	if len(l.Links) > 0 {
		events = append(events, driver.Event{Kind: driver.EventOpenLinks, Data: slices.Clone(l.Links)})
	}
	return events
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
	if len(l.Data) == 0 && (len(l.Links) == 0 || len(l.Files) > 0) {
		a.dispatch(driver.Event{Kind: driver.EventReopen})
	}
	for _, ev := range l.events() {
		a.dispatch(ev)
	}
}

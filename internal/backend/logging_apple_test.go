//go:build darwin

package backend

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/applelog"
)

// TestAppleSinkWritesFailuresAsErrors checks that a backend failure, a restart that cannot start the app again, reaches the unified log as an error entry, and a warning as a default one (#4003).
func TestAppleSinkWritesFailuresAsErrors(t *testing.T) {
	type entry struct {
		text    string
		isError bool
	}
	var got []entry
	emit = func(text string, isError bool) { got = append(got, entry{text, isError}) }
	t.Cleanup(func() {
		emit = applelog.Emit
		logging.SetLevel(logging.Info)
		logging.SetSink(nil)
		installLoggingSink(installed)
	})
	installLoggingSink(true)
	logging.SetLevel(logging.Info)

	// No restart was asked for, so core.StartAgain fails as a restart the system refuses does.
	startAgain()
	logging.Warnf("nsgo: --nsgo-os: only a web build runs as another OS")

	if len(got) != 2 {
		t.Fatalf("unified log entries = %+v, want the restart failure and the warning", got)
	}
	if !strings.Contains(got[0].text, "nsgo: cannot restart") || !got[0].isError {
		t.Errorf("restart failure = %+v, want an error entry", got[0])
	}
	if got[1].isError {
		t.Errorf("warning = %+v, want a default entry", got[1])
	}

	got = nil
	logging.SetLevel(logging.Error)
	logging.Warnf("nsgo: --nsgo-os: only a web build runs as another OS")
	if len(got) != 0 {
		t.Errorf("with NSGO_LOG=error, unified log entries = %+v, want none", got)
	}
}

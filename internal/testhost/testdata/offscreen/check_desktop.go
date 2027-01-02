//go:build (linux && !android) || windows

package offscreen_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func checkHidden(t *testing.T, app *nsgotest.App) {
	t.Helper()
	st := app.Surface("index:0").WindowState()
	if st.Visible {
		t.Error("offscreen host showed a window")
	}
	if st.Focused {
		t.Error("offscreen host took focus")
	}
}

func windowFrame(t *testing.T, app *nsgotest.App) core.WindowFrame {
	t.Helper()
	return app.Surface("index:0").WindowState().Frame
}

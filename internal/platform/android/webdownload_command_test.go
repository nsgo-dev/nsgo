//go:build android || nsgoandroidhost

package android

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestWriteWebDownloadDecision verifies that writeWebCommand serializes WebDecideDownload as NsgoView reads it: the command, the download's ID and the path. writeWebCommand is built only with the web view feature, so this test is too.
func TestWriteWebDownloadDecision(t *testing.T) {
	for _, path := range []string{"/data/user/0/app/files/a.txt", ""} {
		it := driver.NewWebDownloadDecisionItem(3, &driver.WebDownloadDecision{ID: "dl-1", Path: path})
		var w writer
		writeWebCommand(&w, &it)
		r := reader{w.buf}
		if command, id, got := driver.WebCommand(r.byte()), r.str(), r.str(); command != driver.WebDecideDownload || id != "dl-1" || got != path || len(r.buf) != 0 {
			t.Errorf("decision %q wrote (%d, %q, %q), %d bytes left", path, command, id, got, len(r.buf))
		}
	}
}

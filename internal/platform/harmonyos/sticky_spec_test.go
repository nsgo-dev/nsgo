package harmonyos

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A list's last header is pinned with no end, which must not lose the page every sticky cell.
func TestStickyCellsWithNoEndReachThePage(t *testing.T) {
	inf := driver.Points(math.Inf(1))
	text, err := stickyJSON([]driver.StickyCell{{Cell: 7, Start: 40, End: 300}, {Cell: 9, Start: 340, End: inf}, {Cell: 11, Start: 90, End: -inf, Pinned: true}})
	if err != nil {
		t.Fatal(err)
	}
	var got []struct {
		C    int
		S, E float64
		P    bool
	}
	if err := json.Unmarshal([]byte(text), &got); err != nil {
		t.Fatalf("%s: %v", text, err)
	}
	if len(got) != 3 || got[0].C != 7 || got[0].S != 40 || got[0].E != 300 {
		t.Fatalf("the page gets %s", text)
	}
	if got[1].C != 9 || got[1].S != 340 || got[1].E < 1e30 || got[2].E > -1e30 || !got[2].P {
		t.Errorf("the endless cells reach the page as %s", text)
	}
}

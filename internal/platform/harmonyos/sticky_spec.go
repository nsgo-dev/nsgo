package harmonyos

import (
	"encoding/json"
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// stickyJSON is the page's message for a scroll view's sticky cells: each
// cell's id and the offsets it travels between. A cell nothing pushes away,
// as a list's last header, travels without end, which JSON has no number
// for, so the largest one stands for it.
func stickyJSON(sticky []driver.StickyCell) (string, error) {
	type cell struct {
		Cell   driver.NodeID `json:"c"`
		Start  driver.Points `json:"s"`
		End    driver.Points `json:"e"`
		Pinned bool          `json:"p,omitempty"`
	}
	finite := func(p driver.Points) driver.Points { return min(max(p, -math.MaxFloat32), math.MaxFloat32) }
	cells := make([]cell, 0, len(sticky))
	for _, c := range sticky {
		cells = append(cells, cell{Cell: c.Cell, Start: finite(c.Start), End: finite(c.End), Pinned: c.Pinned})
	}
	data, err := json.Marshal(cells)
	return string(data), err
}

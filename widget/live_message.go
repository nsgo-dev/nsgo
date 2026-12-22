package widget

import "math"

// liveUpdate is a message to the Android runtime.
type liveUpdate struct {
	Op       string       `json:"op"` // start, update or end
	ID       string       `json:"id"`
	Kind     string       `json:"kind"`
	Title    string       `json:"title,omitempty"`
	Body     string       `json:"body,omitempty"`
	Status   string       `json:"status,omitempty"`
	Timer    int64        `json:"timer,omitempty"` // in milliseconds since 1970
	Progress float64      `json:"progress"`        // -1 for none
	Actions  []liveAction `json:"actions,omitempty"`
	URL      string       `json:"url,omitempty"`
	Tint     int64        `json:"tint,omitempty"` // ARGB, 0 for the system's
	Alert    bool         `json:"alert,omitempty"`
	// Dismiss is when an ended one goes, in milliseconds since 1970: 0 at
	// once.
	Dismiss int64 `json:"dismiss,omitempty"`
}

type liveAction struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

func liveMessage(op string, a *Activity, c ActivityContent) liveUpdate {
	m := liveUpdate{Op: op, ID: a.id, Kind: a.kind, Title: c.Title, Body: c.Body, Status: c.Status, Progress: -1, URL: c.URL, Tint: argb(c.Tint)}
	if !c.Timer.IsZero() {
		m.Timer = c.Timer.UnixMilli()
	}
	if c.ShowProgress {
		m.Progress = min(max(c.Progress, 0), 1)
	}
	for _, act := range c.Actions {
		m.Actions = append(m.Actions, liveAction{ID: act.ID, Title: act.Title})
	}
	return m
}

// argb is c's light color as Android's, 0 for none or a system color.
func argb(c Color) int64 {
	if c.light == 0 {
		return 0
	}
	r, g, b, a := c.light.Components()
	ch := func(f float64) int64 { return int64(math.Round(min(max(f, 0), 1) * 255)) }
	return ch(a)<<24 | ch(r)<<16 | ch(g)<<8 | ch(b)
}

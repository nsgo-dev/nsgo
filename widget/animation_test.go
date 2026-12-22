package widget

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAnimationEncoding(t *testing.T) {
	start, end := time.Unix(0, 0), time.Unix(2, 500_000_000)
	tests := []struct {
		view View
		want string
	}{
		{Symbol{Name: "star", Effect: Pulse}, `{"t":"symbol","symbol":"star","effect":"pulse"}`},
		{Symbol{Effect: VariableColor}, `{"t":"symbol","effect":"variableColor"}`},
		{Symbol{Effect: Bounce}, `{"t":"symbol","effect":"bounce"}`},
		{Symbol{Effect: Replace}, `{"t":"symbol","effect":"replace"}`},
		{Text{Content: "42", Transition: NumericText}, `{"t":"text","text":"42","transition":"numericText"}`},
		{Date{Time: end, Format: Timer, Transition: Interpolate}, `{"t":"date","date":2.5,"dateStyle":"timer","transition":"interpolate"}`},
		{Progress{Value: 0.25, Start: start, End: end}, `{"t":"progress","value":0.25,"start":0,"end":2.5}`},
		{Gauge{Value: 2, Start: start, End: end}, `{"t":"gauge","value":1,"start":0,"end":2.5}`},
		{Symbol{Effect: 255}, `{"t":"symbol"}`},
		{Text{Transition: 255}, `{"t":"text"}`},
		{Progress{Start: start}, `{"t":"progress","value":0}`},
		{Progress{End: end}, `{"t":"progress","value":0}`},
		{Progress{Start: end, End: end}, `{"t":"progress","value":0}`},
		{Gauge{Start: end, End: start}, `{"t":"gauge","value":0}`},
	}
	e := &encoder{}
	for _, tt := range tests {
		n, err := e.node(tt.view, nil)
		if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(n)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != tt.want {
			t.Errorf("%T encoded as %s, want %s", tt.view, data, tt.want)
		}
	}
}

func TestAnimationOmissionV1(t *testing.T) {
	now := time.Unix(1, 0)
	view := Row{Children: []View{
		Text{Content: "Count"}, Symbol{Name: "star"}, Date{Time: now, Format: Timer},
		Progress{Value: 0.5}, Gauge{Value: 0.75},
	}}
	const wantView = `{"t":"row","children":[{"t":"text","text":"Count"},{"t":"symbol","symbol":"star"},{"t":"date","date":1,"dateStyle":"timer"},{"t":"progress","value":0.5},{"t":"gauge","value":0.75}]}`
	dir := t.TempDir()
	if err := writeTimeline(dir, []Entry{{View: view}}, now); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, timelineFile))
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"v":1,"entries":[{"date":1,"view":` + wantView + `}]}`; string(data) != want {
		t.Errorf("timeline = %s, want %s", data, want)
	}
	state, err := ActivityState(ActivityContent{Title: "Count", LockScreen: view})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"v":1,"title":"Count","lock":` + wantView + `}`; string(state) != want {
		t.Errorf("activity state = %s, want %s", state, want)
	}
}

func TestAnimationActivityLimit(t *testing.T) {
	c := ActivityContent{Title: "Count", Body: "x", Minimal: Symbol{Name: "star", Effect: Bounce}}
	state, err := ActivityState(c)
	if err != nil {
		t.Fatal(err)
	}
	c.Body += strings.Repeat("x", 4096-len(state))
	state, err = ActivityState(c)
	if err != nil || len(state) != 4096 {
		t.Fatalf("state at the limit: %d bytes, %v", len(state), err)
	}
	c.Body += "x"
	if _, err := ActivityState(c); !errors.Is(err, ErrActivityTooLarge) {
		t.Errorf("state above the limit: %v", err)
	}
}

func TestLiveMessageAnimationFallback(t *testing.T) {
	c := ActivityContent{
		Title: "Delivery", Body: "On its way", Status: "8 min", Timer: time.Unix(12, 0),
		ShowProgress: true, Progress: 0.25,
		LockScreen: Row{Children: []View{
			Symbol{Name: "star", Effect: Bounce},
			Text{Content: "42", Transition: NumericText},
			Progress{Value: 0.5, Start: time.Unix(1, 0), End: time.Unix(2, 0)},
		}},
	}
	data, err := json.Marshal(liveMessage("update", &Activity{id: "1", kind: "delivery"}, c))
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"op":"update","id":"1","kind":"delivery","title":"Delivery","body":"On its way","status":"8 min","timer":12000,"progress":0.25}`
	if string(data) != want {
		t.Errorf("live message = %s, want %s", data, want)
	}
}

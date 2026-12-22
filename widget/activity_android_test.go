package widget

import (
	"encoding/json"
	"testing"
	"time"
)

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

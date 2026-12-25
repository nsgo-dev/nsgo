package widget

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestActivityState(t *testing.T) {
	timer := time.Unix(1_800_000_000, 0)
	c := ActivityContent{
		Title: "Delivery", Body: "On its way", Status: "8 min", Timer: timer, Symbol: "box.truck.fill",
		ShowProgress: true, Progress: 1.5, Tint: RGB(0x30d158), URL: "https://example.com/order",
		Actions:  []ActivityAction{{ID: "call", Title: "Call", Symbol: "phone"}},
		Trailing: Button{Action: "more", Children: []View{Text{Content: "More"}}},
		Minimal:  Image{Data: []byte("\x89PNG")},
	}
	data, images, err := encodeActivity(c)
	if err != nil {
		t.Fatal(err)
	}
	var st activityState
	if err := json.Unmarshal(data, &st); err != nil {
		t.Fatal(err)
	}
	if st.V != activityStateVersion || st.Title != "Delivery" || st.Body != "On its way" || st.Status != "8 min" || st.Timer != 1_800_000_000 ||
		st.Symbol != "box.truck.fill" || st.URL != "https://example.com/order" || st.Tint == nil {
		t.Errorf("fields = %+v", st)
	}
	if st.Progress == nil || *st.Progress != 1 {
		t.Errorf("progress = %v, want 1", st.Progress)
	}
	if len(st.Actions) != 1 || st.Actions[0] != (stateAction{ID: "call", Title: "Call", Symbol: "phone"}) {
		t.Errorf("actions = %+v", st.Actions)
	}
	if n := st.Trailing; n == nil || n.T != "button" || n.Action != "more" || len(n.Children) != 1 {
		t.Errorf("trailing = %+v", n)
	}
	if st.Lock != nil || st.Leading != nil || st.CL != nil {
		t.Errorf("places without views hold nodes: %+v", st)
	}
	if len(images) != 1 || st.Min == nil || images[st.Min.Image] == nil {
		t.Errorf("images = %v for %+v", images, st.Min)
	}

	// Without a bar, there is no progress, and pushes carry no images.
	c.ShowProgress = false
	if data, _, _ := encodeActivity(c); strings.Contains(string(data), "progress") {
		t.Errorf("state without a bar = %s", data)
	}
	if _, err := ActivityState(c); err == nil {
		t.Error("ActivityState took views with images")
	}
	c.Minimal = nil
	if _, err := ActivityState(c); err != nil {
		t.Error(err)
	}
}

func TestActivityChecks(t *testing.T) {
	for _, c := range []ActivityContent{
		{},
		{Title: "a", Actions: make([]ActivityAction, 4)},
		{Title: "a", Actions: []ActivityAction{{ID: "x"}}},
	} {
		if _, _, err := encodeActivity(c); err == nil {
			t.Errorf("%+v was taken", c)
		}
	}
	large := ActivityContent{Title: "a", Body: strings.Repeat("x", maxActivityState)}
	if _, _, err := encodeActivity(large); !errors.Is(err, ErrActivityTooLarge) {
		t.Errorf("a large activity = %v", err)
	}
	if _, err := StartActivity("no/slash", ActivityContent{Title: "a"}); err == nil {
		t.Error("StartActivity took a kind with a slash")
	}
}

func TestStartActivity(t *testing.T) {
	_, err := StartActivity("delivery", ActivityContent{Title: "a", LockScreen: Symbol{Name: "star", Effect: Bounce}})
	switch runtime.GOOS {
	case "darwin":
		// Live Activities are iOS's alone.
		if !errors.Is(err, ErrActivitiesUnsupported) {
			t.Errorf("StartActivity on macOS = %v", err)
		}
	case "ios":
		// A test is no app built with Live Activities.
		if !errors.Is(err, ErrNoActivities) {
			t.Errorf("StartActivity outside an app = %v", err)
		}
	case "android":
		return
	default:
		if !errors.Is(err, errors.ErrUnsupported) {
			t.Errorf("StartActivity on %s = %v", runtime.GOOS, err)
		}
	}
	if ActivitiesEnabled() || len(Activities()) != 0 {
		t.Error("Live Activities run where they cannot")
	}
}

func TestActivityHandlers(t *testing.T) {
	a := &Activity{id: "1", kind: "k"}
	pressed(ActivityPress{Activity: a, Action: "early"})
	tokenChanged(PushToken{Token: "ab"})
	var presses []string
	OnAction(func(p ActivityPress) {
		presses = append(presses, p.Action)
		if p.Action == "widget" && p.Activity != nil {
			t.Error("a widget press names an activity")
		}
	})
	pressed(ActivityPress{Activity: a, Action: "late"})
	pressed(ActivityPress{Action: "widget"})
	if strings.Join(presses, ",") != "early,late,widget" {
		t.Errorf("presses = %v, want the early one first", presses)
	}
	var tokens []string
	OnPushToken(func(p PushToken) { tokens = append(tokens, p.Token) })
	if strings.Join(tokens, ",") != "ab" {
		t.Errorf("tokens = %v", tokens)
	}
}

func TestActivityPointerViews(t *testing.T) {
	imgFile := filepath.Join(t.TempDir(), "icon.png")
	if err := os.WriteFile(imgFile, []byte("\x89PNG activity-file"), 0o644); err != nil {
		t.Fatal(err)
	}
	inlineImg := []byte("\x89PNG activity-inline")
	timer := time.Unix(1_800_000_000, 0)

	valContent := ActivityContent{
		Title: "Delivery", Body: "On its way", Status: "8 min", Timer: timer,
		LockScreen: Column{
			Style:    Style{FontSize: 15, FontDesign: Rounded, Gap: 4},
			Children: []View{Text{Content: "Order #42"}, Row{Children: []View{Symbol{Name: "box.truck.fill"}, Text{Content: "Arriving"}}}},
		},
		Leading:         Symbol{Name: "bicycle", Style: Style{Color: Accent}},
		Trailing:        Button{Action: "more", Style: Style{CornerRadius: 8}, Children: []View{Text{Content: "More"}}},
		Center:          Date{Time: timer, Format: Relative, Style: Style{TextStyle: Caption}},
		Bottom:          Progress{Value: 0.5, Style: Style{Color: RGB(0x30d158)}},
		CompactLeading:  Image{File: imgFile, Style: Style{Width: 16, Height: 16}},
		CompactTrailing: Gauge{Value: 0.75},
		Minimal:         Image{Data: inlineImg, Cover: true},
	}

	mixedContent := ActivityContent{
		Title: "Delivery", Body: "On its way", Status: "8 min", Timer: timer,
		LockScreen: &Column{
			Style: Style{FontSize: 15, FontDesign: Rounded, Gap: 4},
			Children: []View{
				&Text{Content: "Order #42"},
				&Row{Children: []View{&Symbol{Name: "box.truck.fill"}, Text{Content: "Arriving"}, (*Text)(nil)}},
			},
		},
		Leading:         &Symbol{Name: "bicycle", Style: Style{Color: Accent}},
		Trailing:        &Button{Action: "more", Style: Style{CornerRadius: 8}, Children: []View{&Text{Content: "More"}}},
		Center:          &Date{Time: timer, Format: Relative, Style: Style{TextStyle: Caption}},
		Bottom:          &Progress{Value: 0.5, Style: Style{Color: RGB(0x30d158)}},
		CompactLeading:  &Image{File: imgFile, Style: Style{Width: 16, Height: 16}},
		CompactTrailing: &Gauge{Value: 0.75},
		Minimal:         &Image{Data: inlineImg, Cover: true},
	}

	valData, valImgs, err := encodeActivity(valContent)
	if err != nil {
		t.Fatal(err)
	}
	mixData, mixImgs, err := encodeActivity(mixedContent)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(valData, mixData) {
		t.Errorf("activity state mismatch:\nval: %s\nmix: %s", valData, mixData)
	}
	if !maps.EqualFunc(valImgs, mixImgs, bytes.Equal) {
		t.Errorf("activity images mismatch:\nval: %v\nmix: %v", valImgs, mixImgs)
	}

	// ActivityState rejects pointer Image just like value Image.
	if _, err := ActivityState(ActivityContent{Title: "Push", Minimal: &Image{Data: inlineImg}}); err == nil {
		t.Error("ActivityState accepted pointer Image")
	}

	// Typed nil pointers in activity slots encode as omitted without panicking.
	nilSlots := ActivityContent{
		Title:           "Clean",
		LockScreen:      (*Column)(nil),
		Leading:         (*Symbol)(nil),
		Trailing:        (*Button)(nil),
		CompactLeading:  (*Image)(nil),
		CompactTrailing: (*Gauge)(nil),
		Minimal:         (*Image)(nil),
	}
	data, err := ActivityState(nilSlots)
	if err != nil {
		t.Fatalf("ActivityState with typed nil slots failed: %v", err)
	}
	var st activityState
	if err := json.Unmarshal(data, &st); err != nil {
		t.Fatal(err)
	}
	if st.Lock != nil || st.Leading != nil || st.Trailing != nil || st.CL != nil || st.CT != nil || st.Min != nil {
		t.Errorf("typed nil slots produced nodes: %+v", st)
	}

	// Missing image file in pointer form reports os.ErrNotExist.
	missing := filepath.Join(t.TempDir(), "missing.png")
	if _, _, err := encodeActivity(ActivityContent{Title: "Err", Minimal: &Image{File: missing}}); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("pointer missing image in activity = %v, want os.ErrNotExist", err)
	}
}

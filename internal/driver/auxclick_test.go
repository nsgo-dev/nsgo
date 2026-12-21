package driver

import "testing"

func TestAuxClicksFollowEachButton(t *testing.T) {
	var a AuxClicks
	a.Press(MouseButtonLeft, 0, Point{}, 3)
	if a.Active() {
		t.Fatal("the left button was followed")
	}
	a.Press(MouseButtonMiddle, 0, Point{X: 10, Y: 10}, 3)
	a.Press(MouseButtonOther, 5, Point{X: 10, Y: 10}, 4)
	a.Press(MouseButtonOther, 6, Point{X: 10, Y: 10}, 4)
	a.CancelButton(MouseButtonOther, 6)
	if _, ok := a.Release(MouseButtonOther, 6, Point{X: 10, Y: 10}, 4, Modifiers{}); ok {
		t.Error("a cancelled button clicked")
	}
	ev, ok := a.Release(MouseButtonOther, 5, Point{X: 12, Y: 10}, 9, Modifiers{Shift: true})
	if !ok || ev.Kind != EventAuxClick || ev.ID != 9 || ev.Index != 4 || ev.Count != 5 || ev.Button != MouseButtonOther || !ev.Modifiers.Shift {
		t.Errorf("other button's click = %+v, %v", ev, ok)
	}
	a.Move(Point{X: 30, Y: 10})
	a.Move(Point{X: 10, Y: 10})
	if _, ok := a.Release(MouseButtonMiddle, 0, Point{X: 10, Y: 10}, 3, Modifiers{}); ok || a.Active() {
		t.Error("a press moved past the slop clicked after coming back")
	}
	a.Press(MouseButtonBack, 0, Point{}, 3)
	a.Cancel()
	if _, ok := a.Release(MouseButtonBack, 0, Point{}, 3, Modifiers{}); ok {
		t.Error("a cancelled press clicked")
	}
	a.Press(MouseButtonForward, 0, Point{}, 3)
	if _, ok := a.Release(MouseButtonForward, 0, Point{X: 6, Y: 8}, 3, Modifiers{}); !ok {
		t.Error("a release 10 points away did not click")
	}
}

package android

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// readTouches reads the fingers of an EventTouch the runtime sends, joined
// by ";": each "id x y changed", in points, then the device as
// MotionEvent reports it, "tool pressure tilt orientation buttons", and the
// samples merged into a move, each "ms x y pressure tilt orientation". A
// runtime older than the device fields sends the first four alone.
func readTouches(s string, phase driver.GesturePhase) []driver.Touch {
	s, _, _ = strings.Cut(s, "\n")
	var out []driver.Touch
	lifting := phase == driver.GestureEnded || phase == driver.GestureCancelled
	for f := range strings.SplitSeq(s, ";") {
		p := strings.Fields(f)
		if len(p) < 4 {
			continue
		}
		id, _ := strconv.Atoi(p[0])
		t := driver.Touch{ID: id, PagePosition: driver.Point{X: num(p[1]), Y: num(p[2])}, Changed: p[3] == "1"}
		if len(p) >= 9 {
			tool, _ := strconv.Atoi(p[4])
			buttons, _ := strconv.Atoi(p[8])
			t.PointerState = motionState(tool, float32(num(p[5])), float64(num(p[6])), float64(num(p[7])), buttons)
			if lifting && t.Changed {
				t.Pressure = 0
			}
			if phase == driver.GestureChanged && t.Changed {
				var samples []driver.PointerSample
				for h := p[9:]; len(h) >= 6; h = h[6:] {
					ms, _ := strconv.ParseInt(h[0], 10, 64)
					st := motionState(tool, float32(num(h[3])), float64(num(h[4])), float64(num(h[5])), buttons)
					samples = append(samples, st.Sample(driver.Point{X: num(h[1]), Y: num(h[2])}, time.Duration(ms)*time.Millisecond))
				}
				t.SetCoalesced(samples)
			}
		}
		out = append(out, t)
	}
	return out
}

func num(s string) driver.Points {
	v, _ := strconv.ParseFloat(s, 32)
	return driver.Points(v)
}

// MotionEvent's tool types and stylus button.
const (
	toolFinger        = 1
	toolStylus        = 2
	toolMouse         = 3
	toolEraser        = 4
	buttonStylusFirst = 32 // BUTTON_STYLUS_PRIMARY
)

// motionState is a MotionEvent pointer's device from its tool type,
// pressure, AXIS_TILT (radians from upright), AXIS_ORIENTATION (radians
// clockwise from the top of the screen) and button state.
func motionState(tool int, pressure float32, tilt, orientation float64, buttons int) driver.PointerState {
	st := driver.PointerState{Pressure: min(max(pressure, 0), 1)}
	switch tool {
	case toolStylus, toolEraser:
		st.Pointer = driver.PointerPen
		st.Eraser = tool == toolEraser
		st.Barrel = buttons&buttonStylusFirst != 0
		// The pen leans toward where it points: orientation 0 is up and
		// π/2 right, so its azimuth from the right is orientation - π/2.
		st.TiltX, st.TiltY = driver.TiltFromAngles(math.Pi/2-tilt, orientation-math.Pi/2)
	case toolMouse:
		st.Pointer = driver.PointerMouse
	default:
		st.Pointer = driver.PointerTouch
	}
	return st
}

// readTouchEvent adds the runtime's presentation snapshot to the finger list: t <finger> <target>, then p <view> <x0> <y0> ... in finger order, in points.
func readTouchEvent(s string, phase driver.GesturePhase) ([]driver.Touch, *driver.TouchGeometry) {
	points, lines, snapshot := strings.Cut(s, "\n")
	touches := readTouches(points, phase)
	if !snapshot {
		return touches, nil
	}
	g := &driver.TouchGeometry{Targets: map[int]driver.NodeID{}, Positions: map[driver.NodeID][]driver.Point{}}
	for line := range strings.SplitSeq(lines, "\n") {
		p := strings.Fields(line)
		if len(p) < 2 {
			continue
		}
		switch p[0] {
		case "t":
			id, err := strconv.Atoi(p[1])
			if err == nil && len(p) == 3 {
				target, err := strconv.ParseUint(p[2], 10, 32)
				if err == nil {
					g.Targets[id] = driver.NodeID(target)
				}
			}
		case "p":
			id, err := strconv.ParseUint(p[1], 10, 32)
			if err != nil || len(p) != 2+2*len(touches) {
				continue
			}
			var positions []driver.Point
			for i := 2; i < len(p); i += 2 {
				x, ex := strconv.ParseFloat(p[i], 32)
				y, ey := strconv.ParseFloat(p[i+1], 32)
				if ex != nil || ey != nil {
					break
				}
				positions = append(positions, driver.Point{X: driver.Points(x), Y: driver.Points(y)})
			}
			if len(positions) == len(touches) {
				g.Positions[driver.NodeID(id)] = positions
			}
		}
	}
	return touches, g
}

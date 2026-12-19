package android

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestTouchEventReadsNativeCoordinatesForEveryFinger(t *testing.T) {
	touches, g := readTouchEvent("7 120 80 1;9 160 100 0\nt 7 12\np 12 10 20 30 40\np 4 60 40 80 50\n", driver.GestureBegan)
	if len(touches) != 2 || touches[0].ID != 7 || !touches[0].Changed || touches[1].Changed ||
		touches[1].PagePosition != (driver.Point{X: 160, Y: 100}) {
		t.Fatalf("touches = %+v", touches)
	}
	if g == nil || g.Targets[7] != 12 || !reflect.DeepEqual(g.Positions[12], []driver.Point{{X: 10, Y: 20}, {X: 30, Y: 40}}) ||
		g.Positions[4][1] != (driver.Point{X: 80, Y: 50}) {
		t.Fatalf("geometry = %+v", g)
	}
	_, g = readTouchEvent("7 120 80 1\nt 7 0\np 12 10\np 4 invalid 20\n", driver.GestureBegan)
	if target, reported := g.Targets[7]; !reported || target != 0 || len(g.Positions) != 0 {
		t.Fatalf("invalid positions or a native miss = %+v", g)
	}
	_, g = readTouchEvent("7 120 80 1", driver.GestureBegan)
	if g != nil {
		t.Fatal("a legacy report acquired native geometry")
	}
}

func TestTouchesReadTheirDeviceAndMergedSamples(t *testing.T) {
	near := func(a, b float32) bool { return math.Abs(float64(a-b)) < 0.01 }
	// A stylus leaning 45° toward the right (orientation π/2) with its
	// barrel button held, a finger, and the samples merged into the move.
	move := "3 50 60 1 2 0.8 0.7853982 1.5707964 32 1000 48 58 0.6 0.7853982 1.5707964 1008 49 59 0.7 0 0;" +
		"4 10 10 0 1 1.0 0 0 0\nt 3 0"
	touches, _ := readTouchEvent(move, driver.GestureChanged)
	if len(touches) != 2 {
		t.Fatalf("touches = %+v", touches)
	}
	pen := touches[0]
	if pen.Pointer != driver.PointerPen || !near(pen.Pressure, 0.8) || !near(pen.TiltX, 45) || !near(pen.TiltY, 0) || !pen.Barrel || pen.Eraser {
		t.Fatalf("pen = %+v", pen.PointerState)
	}
	samples := pen.Coalesced()
	if len(samples) != 2 || samples[0].PagePosition != (driver.Point{X: 48, Y: 58}) || samples[0].Time != time.Second ||
		!near(samples[0].Pressure, 0.6) || !near(samples[0].TiltX, 45) || samples[1].TiltX != 0 || samples[1].Time != 1008*time.Millisecond {
		t.Fatalf("samples = %+v", samples)
	}
	if f := touches[1]; f.Pointer != driver.PointerTouch || f.Pressure != 1 || f.TiltX != 0 || f.Coalesced() != nil {
		t.Fatalf("finger = %+v", f)
	}
	// The eraser end, leaning toward the top; lifting, it presses nothing.
	touches, _ = readTouchEvent("5 1 2 1 4 0.4 0.5235988 0 0", driver.GestureEnded)
	if e := touches[0]; e.Pointer != driver.PointerPen || !e.Eraser || e.Pressure != 0 || !near(e.TiltY, -30) || !near(e.TiltX, 0) {
		t.Fatalf("eraser = %+v", e.PointerState)
	}
	touches, _ = readTouchEvent("6 1 2 1 3 0 0 0 1", driver.GestureBegan)
	if touches[0].Pointer != driver.PointerMouse {
		t.Fatalf("mouse = %+v", touches[0].PointerState)
	}
	// A runtime without the device fields leaves the core to name a finger.
	if touches, _ = readTouchEvent("7 1 2 1", driver.GestureBegan); touches[0].PointerState != (driver.PointerState{}) {
		t.Fatalf("legacy = %+v", touches[0].PointerState)
	}
}

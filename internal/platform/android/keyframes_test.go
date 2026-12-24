package android

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestKeyframesMatchJava(t *testing.T) {
	animations := []struct {
		name string
		anim driver.KeyframeAnimation
	}{
		{"none", driver.KeyframeAnimation{}},
		{"spin", driver.KeyframeAnimation{Keyframes: driver.KeyframesSpin}},
		{"pulse", driver.KeyframeAnimation{Keyframes: driver.KeyframesPulse}},
		{"ping", driver.KeyframeAnimation{Keyframes: driver.KeyframesPing}},
		{"bounce", driver.KeyframeAnimation{Keyframes: driver.KeyframesBounce}},
		{"custom", driver.KeyframeAnimation{
			Keyframes: driver.KeyframesSpin, Duration: 840 * time.Millisecond, Delay: 75 * time.Millisecond, Iterations: 3,
			Easing: driver.Curve{X1: 0.2, Y1: 0.4, X2: 0.8, Y2: 0.9},
		}},
		{"fall-both", driver.KeyframeAnimation{
			Keyframes: driver.CustomKeyframes(
				driver.KeyframeStep{Offset: 0, Opacity: driver.Alpha(1), TranslateY: -0.5},
				driver.KeyframeStep{Offset: 1, Opacity: driver.Alpha(0), TranslateY: 3},
			),
			Duration: 900 * time.Millisecond, Delay: 500 * time.Millisecond, Iterations: 1, Fill: driver.FillBoth,
		}},
		{"fall-backwards", driver.KeyframeAnimation{
			Keyframes: driver.CustomKeyframes(
				driver.KeyframeStep{Offset: 0, Scale: 0.5},
				driver.KeyframeStep{Offset: 1, Opacity: driver.Alpha(0), TranslateY: 3},
			),
			Duration: 900 * time.Millisecond, Delay: 500 * time.Millisecond, Iterations: 2, Fill: driver.FillBackwards,
		}},
		{"custom-pulse", driver.KeyframeAnimation{
			Keyframes: driver.CustomKeyframes(
				driver.KeyframeStep{Offset: 0, Opacity: driver.Alpha(1)},
				driver.KeyframeStep{Offset: 0.5, Opacity: driver.Alpha(0.35)},
				driver.KeyframeStep{Offset: 1, Opacity: driver.Alpha(1)},
			),
			Duration: 1200 * time.Millisecond,
			Easing:   driver.Curve{X1: 0.4, Y1: 0, X2: 0.6, Y2: 1},
		}},
		{"custom-pop-slide", driver.KeyframeAnimation{
			Keyframes: driver.CustomKeyframes(
				driver.KeyframeStep{Offset: 0, Opacity: driver.Alpha(0), Scale: 1.3, TranslateX: -0.2, TranslateY: 0.1, Rotate: -15},
				driver.KeyframeStep{Offset: 1, Opacity: driver.Alpha(1), Scale: 1},
			),
			Duration:   400 * time.Millisecond,
			Iterations: 1,
			Fill:       driver.FillForwards,
			Easing:     driver.Curve{X1: 0, Y1: 0, X2: 0.2, Y2: 1},
		}},
		{"rate-capped-30", driver.KeyframeAnimation{
			Keyframes: driver.KeyframesPing,
			FrameRate: 30,
		}},
		{"rate-capped-45", driver.KeyframeAnimation{
			Keyframes: driver.KeyframesSpin,
			FrameRate: 45,
		}},
	}
	progress := []float32{0, 0.125, 0.25, 0.5, 0.6875, 0.75, 0.875, 1}
	const width, height = 200, 120
	const opacity, scaleX, scaleY, rotation, translateX, translateY = 0.8, 1.2, 0.7, -20, -8, 12
	var input writer
	input.u32(uint32(len(animations)))
	wantBytes := 0
	for _, tc := range animations {
		writeKeyframes(&input, tc.anim)
		input.u32(width)
		input.u32(height)
		input.floats(opacity, scaleX, scaleY, rotation, translateX, translateY)
		input.u32(uint32(len(progress)))
		input.floats(progress...)
		_, frames := tc.anim.Cycle()
		wantBytes += 32 + 40*len(frames) + 24*(len(progress)+2)
	}
	out := runJavaAlgorithm(t, "keyframes", "KeyframesCheck", input.buf, "Keyframes", "KeyframeGate", "Animator", "Protocol")
	if len(out) != wantBytes {
		t.Fatalf("Java wrote %d bytes, want %d", len(out), wantBytes)
	}
	r := reader{out}
	for _, tc := range animations {
		t.Run(tc.name, func(t *testing.T) {
			d, frames := tc.anim.Cycle()
			if duration, delay, iterations, fill, count, rate := r.u64(), r.u64(), r.u32(), r.u32(), r.u32(), r.float(); duration != uint64(d.Milliseconds()) ||
				delay != uint64(tc.anim.Delay.Milliseconds()) || iterations != uint32(tc.anim.Iterations) ||
				fill != uint32(tc.anim.Fill) || count != uint32(len(frames)) || rate != float32(tc.anim.FrameRate) {
				t.Errorf("metadata duration %d, delay %d, iterations %d, fill %d, steps %d, frameRate %g (want %g)", duration, delay, iterations, fill, count, rate, tc.anim.FrameRate)
			}
			for i, k := range frames {
				want := [10]float32{k.Offset, k.Opacity, k.Scale, k.Rotate, k.TranslateX, k.TranslateY, k.Easing.X1, k.Easing.Y1, k.Easing.X2, k.Easing.Y2}
				for j, value := range want {
					if got := r.float(); got != value {
						t.Errorf("step %d field %d: Java %g, Go %g", i, j, got, value)
					}
				}
			}
			look := func(what string, k driver.Keyframe) {
				t.Helper()
				want := [6]float32{k.Opacity * opacity, k.Scale * scaleX, k.Scale * scaleY, rotation + k.Rotate, translateX + k.TranslateX*width, translateY + k.TranslateY*height}
				for i, value := range want {
					got := r.float()
					difference := math.Abs(float64(got - value))
					if math.IsNaN(difference) || difference > max(1e-4, 1e-5*math.Abs(float64(value))) {
						t.Errorf("%s field %d: Java %g, Go %g", what, i, got, value)
					}
				}
			}
			// Java receives a cycle's progress from ValueAnimator. Sample
			// Go's single cycle, holding its last step, so progress 1 means
			// the final step.
			cycle := tc.anim
			cycle.Iterations, cycle.Fill = 1, driver.FillForwards
			for _, fraction := range progress {
				k, _ := cycle.At(cycle.Delay + time.Duration(float64(d)*float64(fraction)))
				look(fmt.Sprintf("progress %g", fraction), k)
			}
			// Before the animator runs and after it ends, Java shows what
			// the fill says, as Go does during Delay and past the last
			// iteration; one that repeats forever ends as one that runs
			// once would.
			k, _ := tc.anim.At(tc.anim.Delay - time.Millisecond)
			look("delay", k)
			ended := tc.anim
			ended.Iterations = max(ended.Iterations, 1)
			k, _ = ended.At(ended.Delay + d*time.Duration(ended.Iterations))
			look("ended", k)
		})
	}
}

func TestKeyframeFrameRateWireCompatibility(t *testing.T) {
	anim := driver.KeyframeAnimation{
		Keyframes:  driver.KeyframesPing,
		Duration:   1000 * time.Millisecond,
		Iterations: 2,
		FrameRate:  30,
	}
	var legacy, modern writer
	writeKeyframesWith(&legacy, anim, false, false)
	writeKeyframesWith(&modern, anim, true, false)
	if len(modern.buf) != len(legacy.buf)+4 {
		t.Fatalf("modern len = %d, want legacy (%d) + 4", len(modern.buf), len(legacy.buf))
	}
	r := reader{buf: modern.buf[len(legacy.buf):]}
	if got := r.float(); got != 30 {
		t.Fatalf("encoded FrameRate = %g, want 30", got)
	}

	// Non-positive, NaN and Inf frame rates normalize to 0 on the wire.
	for _, bad := range []float64{0, -15, math.NaN(), math.Inf(1), math.Inf(-1)} {
		var w writer
		a := anim
		a.FrameRate = bad
		writeKeyframesWith(&w, a, true, false)
		r := reader{buf: w.buf[len(w.buf)-4:]}
		if got := r.float(); got != 0 {
			t.Errorf("FrameRate(%v) encoded as %g, want 0", bad, got)
		}
	}
}

// A runtime without featKeyframeFill, such as a classes.dex built before it, reads none.
func TestKeyframeFillWireCompatibility(t *testing.T) {
	anim := driver.KeyframeAnimation{Keyframes: driver.KeyframesPing, Duration: time.Second, FrameRate: 30, Fill: driver.FillBoth}
	var without, with writer
	writeKeyframesWith(&without, anim, true, false)
	writeKeyframesWith(&with, anim, true, true)
	if want := append(without.buf[:len(without.buf):len(without.buf)], byte(driver.FillBoth)); !bytes.Equal(with.buf, want) {
		t.Fatalf("with the fill % x, want % x", with.buf, want)
	}
}

// Endless keyframes that reduced motion stopped run again as it turns off, and finite ones are over, at the last step when they fill forwards.
func TestKeyframeGateJava(t *testing.T) {
	runJavaAlgorithm(t, "keyframes", "KeyframeGateCheck", nil, "Keyframes", "KeyframeGate", "Animator", "Protocol")
}

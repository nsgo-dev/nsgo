package windows

import (
	"math"
	"testing"
	"time"
)

func TestXAClockAnchoringAndSpacing(t *testing.T) {
	const (
		masterRate uint32 = 48000
		quantum           = 480 // 10 ms at 48 kHz
		quantumDur        = 10 * time.Millisecond
		wantGap           = 24000 // 500 ms at 48 kHz
	)
	base := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)

	t.Run("cold_start_pending_until_first_quantum", func(t *testing.T) {
		var c xaClock
		// Zero StartAt is always ready immediately.
		if d, ready := c.delaySeconds(base, time.Time{}, 0, masterRate); d != 0 || !ready {
			t.Fatalf("zero StartAt = (%g, %v), want (0, true)", d, ready)
		}
		// Future StartAt stays pending while SamplesPlayed == 0.
		if d, ready := c.delaySeconds(base, base.Add(200*time.Millisecond), 0, masterRate); ready || d <= 0 {
			t.Fatalf("cold future StartAt = (%g, %v), want (>0, false)", d, ready)
		}
		if !c.pending() {
			t.Fatal("clock should be pending before first quantum")
		}
		// Past StartAt is ready even while SamplesPlayed == 0.
		if d, ready := c.delaySeconds(base.Add(50*time.Millisecond), base, 0, masterRate); d != 0 || !ready {
			t.Fatalf("cold past StartAt = (%g, %v), want (0, true)", d, ready)
		}
		// Zero masterRate is never ready for a future start.
		if _, ready := c.delaySeconds(base, base.Add(100*time.Millisecond), 480, 0); ready {
			t.Fatal("zero masterRate reported ready")
		}
		// First quantum transitions out of pending.
		if started := c.update(base.Add(quantumDur), quantum, masterRate); !started || c.pending() {
			t.Fatalf("first quantum update: started=%v pending=%v, want true/false", started, c.pending())
		}
	})

	t.Run("two_starts_500ms_apart_across_turns_and_quantum_phases", func(t *testing.T) {
		for _, phase := range []time.Duration{
			100 * time.Microsecond,
			3 * time.Millisecond,
			7 * time.Millisecond,
			9900 * time.Microsecond,
		} {
			var c xaClock
			// Anchor on first quantum.
			c.update(base, quantum, masterRate)

			// Schedule two sounds 500 ms apart, arming them at different quantum
			// phases (70 ms apart in arrival, armed ~100 ms before each onset).
			t1 := base.Add(300 * time.Millisecond)
			t2 := t1.Add(500 * time.Millisecond)

			arm1Now := base.Add(200*time.Millisecond + phase)
			// Completed engine quanta by arm1Now.
			q1 := uint64(1 + arm1Now.Sub(base)/quantumDur)
			s1 := q1 * quantum
			d1, ok1 := c.delaySeconds(arm1Now, t1, s1, masterRate)
			if !ok1 {
				t.Fatalf("phase %v: first start not ready", phase)
			}
			// Voice armed at s1 begins mixing at s1 + quantum.
			onset1 := int64(s1+quantum) + xaScheduleFrames(d1, masterRate, 1)

			// Arm second sound ~500 ms later at the opposite end of a quantum.
			arm2Now := base.Add(700*time.Millisecond + (quantumDur - phase))
			q2 := uint64(1 + arm2Now.Sub(base)/quantumDur)
			s2 := q2 * quantum
			d2, ok2 := c.delaySeconds(arm2Now, t2, s2, masterRate)
			if !ok2 {
				t.Fatalf("phase %v: second start not ready", phase)
			}
			onset2 := int64(s2+quantum) + xaScheduleFrames(d2, masterRate, 1)

			gotGap := onset2 - onset1
			if diff := gotGap - wantGap; diff < -1 || diff > 1 {
				t.Fatalf("phase %v: onset gap = %d samples (%.3f ms), want %d ± 1",
					phase, gotGap, float64(gotGap)*1000/float64(masterRate), wantGap)
			}
		}
	})

	t.Run("same_target_before_and_after_quantum_boundary_lands_on_same_sample", func(t *testing.T) {
		var c xaClock
		c.update(base, quantum, masterRate)
		target := base.Add(100 * time.Millisecond)

		// 0.2 ms before quantum 3 rolls over (SamplesPlayed == 2*quantum).
		dBefore, ok := c.delaySeconds(base.Add(19800*time.Microsecond), target, 2*quantum, masterRate)
		if !ok {
			t.Fatal("not ready before boundary")
		}
		onsetBefore := int64(2*quantum+quantum) + xaScheduleFrames(dBefore, masterRate, 1)

		// 0.2 ms after quantum 3 rolls over (SamplesPlayed == 3*quantum).
		dAfter, ok := c.delaySeconds(base.Add(20200*time.Microsecond), target, 3*quantum, masterRate)
		if !ok {
			t.Fatal("not ready after boundary")
		}
		onsetAfter := int64(3*quantum+quantum) + xaScheduleFrames(dAfter, masterRate, 1)

		if onsetBefore != onsetAfter {
			t.Fatalf("onset before boundary (%d) != onset after boundary (%d)", onsetBefore, onsetAfter)
		}
	})
}

func TestXAScheduleFramesAndSilenceSpans(t *testing.T) {
	if got := xaScheduleFrames(0, 48000, 1); got != 0 {
		t.Fatalf("zero delay = %d, want 0", got)
	}
	if got := xaScheduleFrames(-0.1, 48000, 1); got != 0 {
		t.Fatalf("negative delay = %d, want 0", got)
	}
	if got := xaScheduleFrames(math.NaN(), 48000, 1); got != 0 {
		t.Fatalf("NaN delay = %d, want 0", got)
	}
	if got := xaScheduleFrames(math.Inf(1), 48000, 1); got != 0 {
		t.Fatalf("Inf delay = %d, want 0", got)
	}
	if got := xaScheduleFrames(0.5, 0, 1); got != 0 {
		t.Fatalf("zero sourceRate = %d, want 0", got)
	}
	if got := xaScheduleFrames(0.5, 48000, 0); got != 0 {
		t.Fatalf("zero rate = %d, want 0", got)
	}
	if got := xaScheduleFrames(0.5, 24000, 1); got != 12000 {
		t.Fatalf("0.5s at 24kHz 1x = %d, want 12000", got)
	}
	if got := xaScheduleFrames(0.15, 48000, 2.5); got != 18000 {
		t.Fatalf("0.15s at 48kHz 2.5x = %d, want 18000", got)
	}
	if got := xaScheduleFrames(0.1, 44100, 0.25); got != 1103 {
		t.Fatalf("0.1s at 44.1kHz 0.25x = %d, want 1103", got)
	}

	const chunk uint32 = 8192
	for _, total := range []int64{
		0,
		1,
		480,
		int64(chunk) - 1,
		int64(chunk),
		int64(chunk) + 1,
		3*int64(chunk) + 4224,
		255 * int64(chunk),
		255*int64(chunk) + 7,
		512*int64(chunk) + 123,
	} {
		spans := xaSilenceSpans(total, chunk)
		if total == 0 {
			if len(spans) != 0 {
				t.Fatalf("0 frames produced %+v", spans)
			}
			continue
		}
		var sum int64
		for _, sp := range spans {
			if sp.frames == 0 || sp.frames > chunk {
				t.Fatalf("total %d: invalid span frames %d", total, sp.frames)
			}
			if sp.loopCount > 254 {
				t.Fatalf("total %d: span loopCount %d exceeds XAUDIO2_MAX_LOOP_COUNT (254)", total, sp.loopCount)
			}
			sum += int64(sp.frames) * int64(sp.loopCount+1)
		}
		if sum != total {
			t.Fatalf("total %d: spans %+v sum to %d", total, spans, sum)
		}
	}
	if spans := xaSilenceSpans(100, 0); len(spans) != 0 {
		t.Fatalf("zero chunkFrames produced %+v", spans)
	}
}

func TestWindowsOutputLatency(t *testing.T) {
	if got := windowsOutputLatency(0, 0, 0, 0, 0, 0); got != 0 {
		t.Fatalf("no device latency = %v, want 0 (unknown)", got)
	}
	// Shared-mode WASAPI: 1056 frames @ 48 kHz (22 ms) + 5.3333 ms stream latency.
	wantWASAPI := 22*time.Millisecond + 5333300*time.Nanosecond
	if got := windowsOutputLatency(1056, 48000, 53333, 100000, 0, 0); got != wantWASAPI {
		t.Fatalf("WASAPI-only latency = %v, want %v", got, wantWASAPI)
	}
	// Fallback to default device period when IAudioClient.Initialize failed.
	if got := windowsOutputLatency(0, 48000, 0, 100000, 0, 0); got != 10*time.Millisecond {
		t.Fatalf("device-period fallback latency = %v, want 10ms", got)
	}
	// XAudio2 mastering voice latency larger than WASAPI wins without double-counting.
	if got := windowsOutputLatency(1056, 48000, 53333, 100000, 1440, 48000); got != 30*time.Millisecond {
		t.Fatalf("combined latency (XAudio2 > WASAPI) = %v, want 30ms", got)
	}
	// WASAPI latency larger than XAudio2 (e.g., before XAudio2 finishes first quantum) wins.
	if got := windowsOutputLatency(1056, 48000, 53333, 100000, 480, 48000); got != wantWASAPI {
		t.Fatalf("combined latency (WASAPI > XAudio2) = %v, want %v", got, wantWASAPI)
	}
	// XAudio2 latency alone when WASAPI returned 0.
	if got := windowsOutputLatency(0, 0, 0, 0, 960, 48000); got != 20*time.Millisecond {
		t.Fatalf("XAudio2-only latency = %v, want 20ms", got)
	}
}

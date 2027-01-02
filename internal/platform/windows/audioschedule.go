package windows

import (
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// xaZeroBufBytes is the size of soundOutput's shared read-only zero buffer
// used by the silent engine clock voice and scheduled voices' leading silence.
const xaZeroBufBytes = 64 * 1024 // 64 KiB: 16384 mono or 8192 stereo float32 frames

// xaScheduleLead is how far ahead of a voice's StartAt we arm it on XAudio2
// with exact sample-counted leading silence. Wide enough to absorb Windows'
// default 15.6 ms timer tick and message-loop jitter while keeping voices
// pending (cancellable and editable without holding a native voice) earlier.
const xaScheduleLead = 150 * time.Millisecond

// xaClock anchors XAudio2's monotonically advancing mastering-rate sample
// counter to Go's monotonic clock (time.Time). XAudio2 advances SamplesPlayed
// one 10 ms quantum at a time, so anchoring via driver.AudioClock preserves
// sample-accurate spacing between voices scheduled across different turns.
type xaClock struct {
	clock driver.AudioClock
}

// update advances the clock anchor from samplesPlayed at masterRate. It returns
// true once a pending anchor transitions to the running engine clock.
func (c *xaClock) update(now time.Time, samplesPlayed uint64, masterRate uint32) bool {
	if masterRate == 0 {
		return false
	}
	current := float64(samplesPlayed) / float64(masterRate)
	return c.clock.Update(now, current, samplesPlayed > 0)
}

// pending reports whether the engine clock has not yet processed its first
// quantum since opening.
func (c *xaClock) pending() bool {
	return c.clock.Pending()
}

// delaySeconds returns how many seconds of output silence must precede a voice
// started at now so its first sound sample lands at startAt on XAudio2's sample
// clock. ready is false only when startAt is in the future and XAudio2 has not
// yet completed its first quantum (samplesPlayed == 0).
func (c *xaClock) delaySeconds(now, startAt time.Time, samplesPlayed uint64, masterRate uint32) (delay float64, ready bool) {
	if startAt.IsZero() {
		return 0, true
	}
	if masterRate == 0 {
		return 0, false
	}
	c.update(now, samplesPlayed, masterRate)
	if c.clock.Pending() {
		if !startAt.After(now) {
			return 0, true
		}
		return startAt.Sub(now).Seconds(), false
	}
	target := c.clock.Time(startAt)
	current := float64(samplesPlayed) / float64(masterRate)
	delay = target - current
	if delay <= 0 {
		return 0, true
	}
	return delay, true
}

// xaScheduleFrames converts a delay in output seconds into source-voice PCM
// frames at sourceRate and frequency ratio rate.
func xaScheduleFrames(delaySec float64, sourceRate uint32, rate float32) int64 {
	if delaySec <= 0 || sourceRate == 0 || rate <= 0 {
		return 0
	}
	frames := math.Round(delaySec * float64(sourceRate) * float64(rate))
	if frames <= 0 || math.IsNaN(frames) || math.IsInf(frames, 0) {
		return 0
	}
	return int64(frames)
}

// xaSilenceSpan describes one XAUDIO2_BUFFER submission referencing a shared
// zero buffer. loopCount is XAUDIO2_BUFFER.LoopCount (0 plays once, k plays
// k+1 times; capped at XAUDIO2_MAX_LOOP_COUNT = 254).
type xaSilenceSpan struct {
	frames    uint32
	loopCount uint32
}

// xaSilenceSpans decomposes delayFrames of leading silence into zero-buffer
// submissions of at most chunkFrames frames per buffer.
func xaSilenceSpans(delayFrames int64, chunkFrames uint32) []xaSilenceSpan {
	if delayFrames <= 0 || chunkFrames == 0 {
		return nil
	}
	const maxReps = 255 // LoopCount <= 254 (255 is XAUDIO2_LOOP_INFINITE)
	var spans []xaSilenceSpan
	full := delayFrames / int64(chunkFrames)
	rem := delayFrames % int64(chunkFrames)
	for full > 0 {
		reps := min(full, maxReps)
		spans = append(spans, xaSilenceSpan{
			frames:    chunkFrames,
			loopCount: uint32(reps - 1),
		})
		full -= reps
	}
	if rem > 0 {
		spans = append(spans, xaSilenceSpan{frames: uint32(rem)})
	}
	return spans
}

// windowsOutputLatency combines WASAPI endpoint latency (allocated shared-mode
// buffer size or default engine period plus IAudioClient.GetStreamLatency in
// 100 ns units) and XAudio2's mastering voice latency (CurrentLatencyInSamples
// at masterRate). Returns 0 (unknown) when no audio endpoint is available.
func windowsOutputLatency(bufferFrames uint32, mixRate int, streamLatencyHns, defaultPeriodHns int64, xaLatencySamples, masterRate uint32) time.Duration {
	var wasapi time.Duration
	if bufferFrames > 0 && mixRate > 0 {
		wasapi = wasapiLatency(bufferFrames, mixRate, streamLatencyHns)
	} else {
		if defaultPeriodHns > 0 {
			wasapi += time.Duration(defaultPeriodHns) * 100 * time.Nanosecond
		}
		if streamLatencyHns > 0 {
			wasapi += time.Duration(streamLatencyHns) * 100 * time.Nanosecond
		}
	}
	var xaudio time.Duration
	if xaLatencySamples > 0 && masterRate > 0 {
		xaudio = time.Duration(int64(xaLatencySamples) * int64(time.Second) / int64(masterRate))
	}
	return max(wasapi, xaudio)
}

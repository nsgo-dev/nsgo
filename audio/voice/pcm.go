package voice

import (
	"encoding/binary"
	"math"
	"sync/atomic"
	"time"
)

// voiceStats holds atomic real-time counters shared by platform backends.
type voiceStats struct {
	captureFrames   atomic.Int64
	renderFrames    atomic.Int64
	captureDrops    atomic.Int64
	renderUnderruns atomic.Int64
	latencyNanos    atomic.Int64
}

func (s *voiceStats) snapshot() Stats {
	return Stats{
		CaptureFrames:   s.captureFrames.Load(),
		RenderFrames:    s.renderFrames.Load(),
		CaptureDrops:    s.captureDrops.Load(),
		RenderUnderruns: s.renderUnderruns.Load(),
		Latency:         time.Duration(s.latencyNanos.Load()),
	}
}

// renderInto invokes render to fill dst (frames * channels samples), zero-fills
// any unwritten tail, and updates render frame and underrun counters.
func renderInto(render func([]float32) int, dst []float32, frames, channels int, stats *voiceStats) {
	if frames <= 0 || channels <= 0 || len(dst) < frames*channels {
		return
	}
	buf := dst[:frames*channels]
	if render == nil {
		clear(buf)
		if stats != nil {
			stats.renderFrames.Add(int64(frames))
		}
		return
	}
	written := min(max(render(buf), 0), frames)
	if written < frames {
		clear(buf[written*channels:])
		if stats != nil {
			stats.renderUnderruns.Add(1)
		}
	}
	if stats != nil {
		stats.renderFrames.Add(int64(frames))
	}
}

// deliverCapture applies mute (zeroing in place) and delivers frames to onCapture.
func deliverCapture(onCapture func([]float32), buf []float32, frames, channels int, muted bool, stats *voiceStats) {
	if frames <= 0 || channels <= 0 {
		return
	}
	n := frames * channels
	if n > len(buf) {
		n = len(buf)
		frames = n / channels
	}
	if frames <= 0 {
		return
	}
	slice := buf[:frames*channels]
	if muted {
		clear(slice)
	}
	if onCapture != nil {
		onCapture(slice)
	}
	if stats != nil {
		stats.captureFrames.Add(int64(frames))
	}
}

// frameChunker accumulates variable-sized float32 sample slices into fixed
// frameSize-frame blocks for OnCapture without per-block allocations.
type frameChunker struct {
	channels  int
	frameSize int
	buf       []float32
	fill      int
}

func newFrameChunker(frameSize, channels int) *frameChunker {
	if frameSize <= 0 {
		frameSize = 960
	}
	if channels <= 0 {
		channels = 1
	}
	return &frameChunker{
		channels:  channels,
		frameSize: frameSize,
		buf:       make([]float32, frameSize*channels),
	}
}

func (c *frameChunker) reset() {
	c.fill = 0
}

func (c *frameChunker) push(samples []float32, emit func([]float32)) {
	block := c.frameSize * c.channels
	if block <= 0 || len(samples) == 0 {
		return
	}
	for len(samples) > 0 {
		if c.fill == 0 && len(samples) >= block {
			if emit != nil {
				emit(samples[:block])
			}
			samples = samples[block:]
			continue
		}
		need := block - c.fill
		take := min(need, len(samples))
		copy(c.buf[c.fill:c.fill+take], samples[:take])
		c.fill += take
		samples = samples[take:]
		if c.fill == block {
			if emit != nil {
				emit(c.buf[:block])
			}
			c.fill = 0
		}
	}
}

// decodeFloat32LE reads little-endian IEEE 754 float32 samples into dst.
func decodeFloat32LE(dst []float32, src []byte) int {
	n := min(len(dst), len(src)/4)
	for i := range n {
		dst[i] = math.Float32frombits(binary.LittleEndian.Uint32(src[4*i:]))
	}
	return n
}

// encodeFloat32LE writes little-endian IEEE 754 float32 samples into dst.
func encodeFloat32LE(dst []byte, src []float32) int {
	n := min(len(src), len(dst)/4)
	for i := range n {
		binary.LittleEndian.PutUint32(dst[4*i:], math.Float32bits(src[i]))
	}
	return n * 4
}

func clampFloat32(v float32) float32 {
	if v > 1 {
		return 1
	}
	if v < -1 {
		return -1
	}
	return v
}

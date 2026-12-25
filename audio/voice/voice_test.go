package voice

import (
	"errors"
	"slices"
	"testing"
	"time"
)

func TestNormalizeConfig(t *testing.T) {
	c, err := normalizeConfig(Config{})
	if err != nil {
		t.Fatalf("normalizeConfig(zero): %v", err)
	}
	if c.SampleRate != 48000 || c.Channels != 1 || c.FrameDuration != 20*time.Millisecond {
		t.Fatalf("unexpected defaults: %+v", c)
	}
	if c.requestedProcessing() != Full3A() {
		t.Fatalf("default requestedProcessing = %+v, want Full3A", c.requestedProcessing())
	}

	badCases := []Config{
		{SampleRate: -1},
		{SampleRate: 4000},
		{SampleRate: 384000},
		{Channels: -1},
		{Channels: 3},
		{FrameDuration: -time.Millisecond},
		{FrameDuration: time.Second},
		{Route: OutputRoute(99)},
	}
	for _, tc := range badCases {
		if _, err := normalizeConfig(tc); !errors.Is(err, ErrInvalidConfig) {
			t.Errorf("normalizeConfig(%+v) = %v, want ErrInvalidConfig", tc, err)
		}
	}
}

func TestFrameSizeAndChunker(t *testing.T) {
	if got := frameSizeFor(48000, 20*time.Millisecond); got != 960 {
		t.Fatalf("frameSizeFor(48k, 20ms) = %d, want 960", got)
	}
	if got := frameSizeFor(16000, 10*time.Millisecond); got != 160 {
		t.Fatalf("frameSizeFor(16k, 10ms) = %d, want 160", got)
	}
	if got := frameSizeFor(8000, time.Millisecond); got != minFrameSize {
		t.Fatalf("frameSizeFor(8k, 1ms) = %d, want %d", got, minFrameSize)
	}

	ch := newFrameChunker(4, 1)
	var blocks [][]float32
	emit := func(b []float32) { blocks = append(blocks, slices.Clone(b)) }

	ch.push([]float32{1, 2}, emit)
	ch.push([]float32{3, 4, 5, 6, 7, 8, 9}, emit)
	if len(blocks) != 2 {
		t.Fatalf("got %d blocks, want 2: %v", len(blocks), blocks)
	}
	if !slices.Equal(blocks[0], []float32{1, 2, 3, 4}) || !slices.Equal(blocks[1], []float32{5, 6, 7, 8}) {
		t.Fatalf("unexpected blocks: %v", blocks)
	}
	ch.reset()
	ch.push([]float32{10, 11, 12, 13}, emit)
	if len(blocks) != 3 || !slices.Equal(blocks[2], []float32{10, 11, 12, 13}) {
		t.Fatalf("after reset: %v", blocks)
	}
}

func TestRenderIntoDeliverCaptureAndLECodec(t *testing.T) {
	var st voiceStats
	buf := make([]float32, 6)
	renderInto(func(b []float32) int {
		b[0], b[1] = 0.5, -0.5
		return 1 // 1 stereo frame written out of 3
	}, buf, 3, 2, &st)
	if !slices.Equal(buf, []float32{0.5, -0.5, 0, 0, 0, 0}) {
		t.Fatalf("renderInto buffer = %v", buf)
	}
	snap := st.snapshot()
	if snap.RenderFrames != 3 || snap.RenderUnderruns != 1 {
		t.Fatalf("stats = %+v", snap)
	}

	var got []float32
	in := []float32{0.25, -0.75}
	deliverCapture(func(s []float32) { got = slices.Clone(s) }, in, 2, 1, true, &st)
	if !slices.Equal(got, []float32{0, 0}) {
		t.Fatalf("muted deliverCapture = %v, want zeros", got)
	}
	if st.snapshot().CaptureFrames != 2 {
		t.Fatalf("CaptureFrames = %d, want 2", st.snapshot().CaptureFrames)
	}

	src := []float32{-1.0, -0.25, 0.0, 0.5, 1.0}
	raw := make([]byte, len(src)*4)
	encodeFloat32LE(raw, src)
	dec := make([]float32, len(src))
	decodeFloat32LE(dec, raw)
	if !slices.Equal(dec, src) {
		t.Fatalf("LE round-trip = %v, want %v", dec, src)
	}
}

func TestProcessingHelpers(t *testing.T) {
	if (Processing{}).Any() {
		t.Fatal("zero Processing.Any() should be false")
	}
	if !Full3A().Any() {
		t.Fatal("Full3A().Any() should be true")
	}
	if !(Processing{EchoCancellation: true}).Any() {
		t.Fatal("AEC-only Processing.Any() should be true")
	}
}

//go:build linux && !android && !nsgotui && !nsgoandroidhost

package voice

import (
	"strings"
	"testing"
)

func TestGstWebRTCRate(t *testing.T) {
	cases := []struct {
		in, want int
	}{
		{48000, 48000},
		{44100, 48000},
		{32000, 32000},
		{24000, 32000},
		{16000, 16000},
		{8000, 8000},
	}
	for _, tc := range cases {
		if got := gstWebRTCRate(tc.in); got != tc.want {
			t.Errorf("gstWebRTCRate(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestGstVoicePipelineDesc(t *testing.T) {
	cfg, err := normalizeConfig(Config{SampleRate: 44100, Channels: 1})
	if err != nil {
		t.Fatalf("normalizeConfig: %v", err)
	}
	desc := gstVoicePipelineDesc(cfg, true)
	wantDSP := "audio/x-raw,format=S16LE,layout=interleaved,rate=48000,channels=1"
	if strings.Count(desc, wantDSP) != 2 {
		t.Fatalf("expected matching DSP caps %q before both probe and webrtcdsp, got:\n%s", wantDSP, desc)
	}
	for _, want := range []string{
		"pulsesrc buffer-time=40000 latency-time=10000",
		"pulsesink buffer-time=40000 latency-time=10000",
		"noise-suppression-level=high",
		"echo-cancel=true",
		"noise-suppression=true",
		"gain-control=true",
	} {
		if !strings.Contains(desc, want) {
			t.Errorf("pipeline missing %q:\n%s", want, desc)
		}
	}

	fallback := gstVoicePipelineDesc(cfg, false)
	if !strings.Contains(fallback, "autoaudiosrc") || !strings.Contains(fallback, "autoaudiosink") {
		t.Errorf("expected autoaudiosrc/autoaudiosink fallback when hasPulse=false:\n%s", fallback)
	}

	if loadGstVoice() && gstVoice.hasWebRTC3A {
		var gerr uintptr
		pipe := gstVoice.parseLaunch(cstr(gstVoicePipelineDesc(cfg, gstVoice.hasPulse)), &gerr)
		if gerr != 0 {
			gstVoice.errorFree(gerr)
			if pipe != 0 {
				gstVoice.objectUnref(pipe)
			}
			t.Fatalf("gst_parse_launch failed for generated pipeline")
		}
		if pipe == 0 {
			t.Fatal("gst_parse_launch returned nil pipeline")
		}
		gstVoice.objectUnref(pipe)
	}
}

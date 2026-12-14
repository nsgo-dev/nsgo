//go:build linux && !android && !nsgoandroidhost && !nsgotui

package camera

import (
	"strings"
	"testing"
)

func TestLinuxGSTFormatMapping(t *testing.T) {
	cases := []struct {
		in      PixelFormat
		wantStr string
		wantFmt PixelFormat
	}{
		{FormatAny, "NV12", FormatNV12},
		{FormatNV12, "NV12", FormatNV12},
		{FormatI420, "I420", FormatI420},
		{FormatBGRA, "BGRA", FormatBGRA},
		{FormatRGBA, "RGBA", FormatRGBA},
	}
	for _, tc := range cases {
		gotStr, gotFmt := linuxGSTFormatName(tc.in)
		if gotStr != tc.wantStr || gotFmt != tc.wantFmt {
			t.Errorf("linuxGSTFormatName(%v) = (%q, %v), want (%q, %v)", tc.in, gotStr, gotFmt, tc.wantStr, tc.wantFmt)
		}
	}
}

func TestBuildLinuxPipelineDesc(t *testing.T) {
	desc, outFmt := buildLinuxPipelineDesc("pipewiresrc fd=9", Options{Format: FormatBGRA})
	if outFmt != FormatBGRA {
		t.Fatalf("outFmt = %v, want BGRA", outFmt)
	}
	if !strings.Contains(desc, "pipewiresrc fd=9") || !strings.Contains(desc, "format=BGRA") || !strings.Contains(desc, "appsink name=sink") {
		t.Fatalf("unexpected pipeline description: %q", desc)
	}
}

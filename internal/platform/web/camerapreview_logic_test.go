package web

import (
	"strings"
	"testing"
)

func TestWebCameraObjectFitMapping(t *testing.T) {
	for _, tc := range []struct {
		mode any
		want string
	}{
		{"cover", "cover"},
		{"contain", "contain"},
		{"stretch", "fill"},
		{"", "cover"},
		{nil, "cover"},
		{"unknown", "cover"},
	} {
		if got := webCameraObjectFit(tc.mode); got != tc.want {
			t.Errorf("webCameraObjectFit(%v) = %q, want %q", tc.mode, got, tc.want)
		}
	}
}

func TestWebCameraPreviewErrorMapping(t *testing.T) {
	cases := []struct {
		name, msg, device string
		wantReason        string
		wantSubstr        string
	}{
		{"NotAllowedError", "Permission dismissed", "", "denied", "Permission dismissed"},
		{"NotAllowedError", "", "", "denied", "camera access denied"},
		{"PermissionDeniedError", "", "", "denied", "camera access denied"},
		{"SecurityError", "insecure context", "", "denied", "insecure context"},
		{"NotFoundError", "", "", "not-found", "no camera is connected"},
		{"NotFoundError", "", "cam-usb", "not-found", `the camera "cam-usb" is not connected`},
		{"DevicesNotFoundError", "Requested device not found", "cam-1", "not-found", "Requested device not found"},
		{"OverconstrainedError", "", "cam-missing", "not-found", `the camera "cam-missing" is not connected`},
		{"NotReadableError", "Device in use", "", "failed", "Device in use"},
		{"TrackStartError", "", "", "failed", "the camera cannot be used"},
		{"AbortError", "aborted", "", "failed", "aborted"},
		{"UnknownError", "", "", "failed", "the camera cannot be used"},
	}
	for _, tc := range cases {
		got := webCameraPreviewError(tc.name, tc.msg, tc.device)
		if got.Reason != tc.wantReason || !strings.Contains(got.Message, tc.wantSubstr) {
			t.Errorf("webCameraPreviewError(%q, %q, %q) = %+v, want reason=%q message containing %q",
				tc.name, tc.msg, tc.device, got, tc.wantReason, tc.wantSubstr)
		}
	}
}

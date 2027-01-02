package ios

import "testing"

func TestCameraPreviewGravityMapping(t *testing.T) {
	for _, tc := range []struct {
		mode any
		want string
	}{
		{"cover", "AVLayerVideoGravityResizeAspectFill"},
		{"contain", "AVLayerVideoGravityResizeAspect"},
		{"stretch", "AVLayerVideoGravityResize"},
		{"", "AVLayerVideoGravityResizeAspectFill"},
		{nil, "AVLayerVideoGravityResizeAspectFill"},
		{"unknown", "AVLayerVideoGravityResizeAspectFill"},
	} {
		if got := cameraPreviewGravity(tc.mode); got != tc.want {
			t.Errorf("cameraPreviewGravity(%v) = %q, want %q", tc.mode, got, tc.want)
		}
	}
}

func TestCameraPreviewVideoOrientationMapping(t *testing.T) {
	for _, tc := range []struct {
		in, want int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{3, 3},
		{4, 4},
		{-1, 0},
		{5, 0},
	} {
		if got := cameraPreviewVideoOrientation(tc.in); got != tc.want {
			t.Errorf("cameraPreviewVideoOrientation(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

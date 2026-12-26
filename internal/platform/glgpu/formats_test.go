package glgpu

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestFormatUsagesFollowTheContext(t *testing.T) {
	const s, f, r, b = driver.GPUFormatSampled, driver.GPUFormatFilterable, driver.GPUFormatRenderable, driver.GPUFormatBlendable
	for _, tc := range []struct {
		name         string
		exts         []string
		major, minor int32
		es           bool
		want         driver.GPUFormatUsage // of RGBA32Float
	}{
		{"desktop", nil, 3, 3, false, s | f | r | b},
		{"ES 3.0", nil, 3, 0, true, s},
		{"ES 3.0 linear", []string{"GL_OES_texture_float_linear"}, 3, 0, true, s | f},
		{"ES 3.1 render", []string{"GL_EXT_color_buffer_float"}, 3, 1, true, s | r},
		{"ES 3.2", nil, 3, 2, true, s | r},
		{"ES 3.2 blend", []string{"GL_EXT_float_blend"}, 3, 2, true, s | r | b},
		{"ES 3.0 blend without render", []string{"GL_EXT_float_blend"}, 3, 0, true, s},
	} {
		exts := map[string]bool{}
		for _, e := range tc.exts {
			exts[e] = true
		}
		if got := FormatUsages(exts, tc.major, tc.minor, tc.es)[driver.GPUFormatRGBA32Float]; got != tc.want {
			t.Errorf("%s: RGBA32Float = %b, want %b", tc.name, got, tc.want)
		}
	}
}

func TestIndirectFirstInstance(t *testing.T) {
	for _, tc := range []struct {
		ext          string
		major, minor int32
		es, want     bool
	}{
		{major: 4, minor: 1},
		{major: 4, minor: 2, want: true},
		{major: 4, minor: 1, ext: "GL_ARB_base_instance", want: true},
		{major: 3, minor: 2, es: true},
		{major: 3, minor: 1, es: true, ext: "GL_EXT_base_instance", want: true},
	} {
		if got := IndirectFirstInstance(map[string]bool{tc.ext: true}, tc.major, tc.minor, tc.es); got != tc.want {
			t.Errorf("%+v: got %t", tc, got)
		}
	}
}

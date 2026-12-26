package driver

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"testing"

	_ "golang.org/x/image/webp"
)

func TestSoftwareTextureSourceImageRange(t *testing.T) {
	loader := GPUSoftwareImageLoader
	GPUSoftwareImageLoader = nil
	t.Cleanup(func() { GPUSoftwareImageLoader = loader })
	fixture := func(name string) []byte {
		t.Helper()
		// Reuse the WebP fixtures and libwebp reference colors from #6314.
		data, err := os.ReadFile("../platform/imagedecode/testdata/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	type sample struct {
		x, y int
		rgba [4]byte
	}
	patches := []sample{
		{7, 7, [4]byte{0, 0, 0, 255}},
		{23, 7, [4]byte{255, 255, 255, 255}},
		{39, 7, [4]byte{128, 128, 128, 255}},
		{55, 7, [4]byte{255, 1, 0, 255}},
		{71, 7, [4]byte{0, 0, 255, 255}},
	}
	type testCase struct {
		name      string
		data      []byte
		w, h      int
		want      []sample
		tolerance int
	}
	cases := []testCase{
		{"lossy WebP", fixture("patches-lossy-80x16.webp"), 80, 16, patches, 2},
		{"lossy WebP alpha", fixture("green-half-lossy-16x16.webp"), 16, 16, []sample{{8, 8, [4]byte{0, 255, 0, 128}}}, 2},
		{"lossless WebP", fixture("red-2x2.webp"), 2, 2, []sample{{1, 1, [4]byte{255, 0, 0, 255}}}, 0},
		{"lossless WebP alpha", fixture("blue-half-2x2.webp"), 2, 2, []sample{{1, 1, [4]byte{0, 0, 255, 128}}}, 0},
	}
	// Full-range JPEG grays at 16 and 235 catch an accidental video-range
	// conversion of every image.YCbCr, even when black and white still pass.
	for _, format := range []string{"PNG", "JPEG"} {
		img := image.NewNRGBA(image.Rect(0, 0, 64, 16))
		var want []sample
		for i, v := range []byte{0, 16, 235, 255} {
			for y := range 16 {
				for x := range 16 {
					img.SetNRGBA(i*16+x, y, color.NRGBA{v, v, v, 255})
				}
			}
			want = append(want, sample{i*16 + 7, 7, [4]byte{v, v, v, 255}})
		}
		var buf bytes.Buffer
		var err error
		if format == "PNG" {
			err = png.Encode(&buf, img)
		} else {
			err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 100})
		}
		if err != nil {
			t.Fatal(err)
		}
		cases = append(cases, testCase{format, buf.Bytes(), 64, 16, want, 0})
	}
	for _, tc := range cases {
		for _, alpha := range []GPUAlphaMode{GPUAlphaPremultiplied, GPUAlphaStraight} {
			for _, format := range []GPUTextureFormat{GPUFormatRGBA8Unorm, GPUFormatBGRA8Unorm} {
				t.Run(fmt.Sprintf("%s/alpha=%d/format=%d", tc.name, alpha, format), func(t *testing.T) {
					dev := NewGPUSoftwareDevice(1, 1, GPUViewConfig{})
					defer dev.Close()
					got := dev.execCreateTextureFromSource(GPUResourceOp{
						Kind: GPUOpCreateTextureFromSource,
						ID:   1,
						TextureSource: &GPUTextureSourceDesc{
							Source:    ImageSource{Data: tc.data},
							Format:    format,
							AlphaMode: alpha,
							Usage:     GPUTextureSampled | GPUTextureCopySrc,
						},
					})
					if got.ErrorCode != 0 || got.ImageError != "" {
						t.Fatalf("load texture: %+v", got)
					}
					if got.Width != uint32(tc.w) || got.Height != uint32(tc.h) {
						t.Fatalf("texture size = %dx%d, want %dx%d", got.Width, got.Height, tc.w, tc.h)
					}
					readback, err := dev.execOp(GPUResourceOp{Kind: GPUOpReadTexture, ID: 1})
					if err != nil {
						t.Fatal(err)
					}
					if readback == nil || readback.Err != "" || len(readback.Pixels) != tc.w*tc.h*4 {
						t.Fatalf("read texture: %+v", readback)
					}
					for _, s := range tc.want {
						want := s.rgba
						if alpha == GPUAlphaPremultiplied {
							for c := range 3 {
								want[c] = byte(uint16(want[c]) * uint16(want[3]) / 255)
							}
						}
						off := (s.y*tc.w + s.x) * 4
						pixel := readback.Pixels[off : off+4]
						for c, v := range pixel {
							if d := int(v) - int(want[c]); d < -tc.tolerance || d > tc.tolerance {
								t.Errorf("pixel (%d,%d) = %v, want %v (tolerance %d)", s.x, s.y, pixel, want, tc.tolerance)
								break
							}
						}
					}
				})
			}
		}
	}
}

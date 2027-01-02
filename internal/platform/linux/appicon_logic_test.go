package linux

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"slices"
	"testing"
)

func encodeTestAppIconPNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	return buf.Bytes()
}

func solidTestImage(w, h int, c color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	return img
}

func TestAppIconSizes(t *testing.T) {
	cases := []struct {
		w, h int
		want []int
	}{
		{0, 64, nil},
		{64, 0, nil},
		{-1, 16, nil},
		{12, 12, []int{12}},
		{16, 16, []int{16}},
		{32, 32, []int{16, 32}},
		{41, 41, []int{16, 32, 41}},
		{64, 64, []int{16, 32, 48, 64}},
		{128, 128, []int{16, 32, 48, 128}},
		{512, 512, []int{16, 32, 48, 128}},
		{1024, 512, []int{16, 32, 48, 128}},
	}
	for _, tc := range cases {
		if got := appIconSizes(tc.w, tc.h); !slices.Equal(got, tc.want) {
			t.Errorf("appIconSizes(%d, %d) = %v, want %v", tc.w, tc.h, got, tc.want)
		}
	}
}

func TestAppIconDecodeAndNetWMIconRoundTrip(t *testing.T) {
	data := encodeTestAppIconPNG(t, solidTestImage(256, 256, color.NRGBA{R: 0xde, G: 0xad, B: 0xbe, A: 0xff}))
	bitmaps, ok := decodeAppIconPNG(data, 4096*4096)
	if !ok {
		t.Fatal("decodeAppIconPNG rejected a valid 256x256 PNG")
	}
	if len(bitmaps) != 4 {
		t.Fatalf("len(bitmaps) = %d, want 4", len(bitmaps))
	}
	cardinals := encodeNetWMIcon(bitmaps)
	if len(cardinals) != (2+16*16)+(2+32*32)+(2+48*48)+(2+128*128) {
		t.Fatalf("len(cardinals) = %d, want %d", len(cardinals), (2+16*16)+(2+32*32)+(2+48*48)+(2+128*128))
	}
	decoded, ok := decodeNetWMIcon(cardinals)
	if !ok {
		t.Fatal("decodeNetWMIcon failed on encoded cardinals")
	}
	wantSizes := []int{16, 32, 48, 128}
	if len(decoded) != len(wantSizes) {
		t.Fatalf("len(decoded) = %d, want %d", len(decoded), len(wantSizes))
	}
	const wantARGB = uint32(0xffdeadbe)
	for i, entry := range decoded {
		s := wantSizes[i]
		if entry.width != s || entry.height != s {
			t.Errorf("entry[%d] = %dx%d, want %dx%d", i, entry.width, entry.height, s, s)
		}
		if entry.argb[0] != wantARGB || entry.argb[len(entry.argb)-1] != wantARGB {
			t.Errorf("entry[%d] ARGB corners = (%#08x, %#08x), want %#08x", i, entry.argb[0], entry.argb[len(entry.argb)-1], wantARGB)
		}
		// Premultiplied BGRA bytes for Wayland GdkMemoryTexture.
		gotBGRA := bitmaps[i].bgraPremul[:4]
		wantBGRA := []byte{0xbe, 0xad, 0xde, 0xff}
		if !bytes.Equal(gotBGRA, wantBGRA) {
			t.Errorf("bitmaps[%d].bgraPremul[:4] = %x, want %x", i, gotBGRA, wantBGRA)
		}
	}
}

func TestAppIconNonSquareCentersIntoSquareWithAlpha(t *testing.T) {
	// 128x64 wide green image should center vertically inside a 16x16 square
	// (rows 4..11 green, rows 0..3 and 12..15 transparent) so Wayland
	// xdg-toplevel-icon-v1's square buffer constraint is always satisfied.
	data := encodeTestAppIconPNG(t, solidTestImage(128, 64, color.NRGBA{G: 255, A: 255}))
	bitmaps, ok := decodeAppIconPNG(data, 4096*4096)
	if !ok {
		t.Fatal("decodeAppIconPNG rejected a valid 128x64 PNG")
	}
	bm := bitmaps[0] // 16x16
	if bm.side != 16 {
		t.Fatalf("bitmaps[0].side = %d, want 16", bm.side)
	}
	// Top padding row (y=0) and bottom padding row (y=15) must be transparent.
	if got := bm.argbStraight[0]; got != 0 {
		t.Errorf("top-left padding ARGB = %#08x, want 0", got)
	}
	if got := bm.argbStraight[15*16+8]; got != 0 {
		t.Errorf("bottom padding ARGB = %#08x, want 0", got)
	}
	// Center row (y=8) must be opaque green.
	if got := bm.argbStraight[8*16+8]; got != 0xff00ff00 {
		t.Errorf("center ARGB = %#08x, want 0xff00ff00", got)
	}
}

func TestAppIconDownscaleBoxAverageAndSemiTransparentAlpha(t *testing.T) {
	// Half red, half blue 64x64 image keeps both halves cleanly at 16x16.
	img := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for y := range 64 {
		for x := range 64 {
			if x < 32 {
				img.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255})
			} else {
				img.SetNRGBA(x, y, color.NRGBA{B: 255, A: 255})
			}
		}
	}
	bm := scaleAppIconBitmap(img, 16)
	if got := bm.argbStraight[0]; got != 0xffff0000 {
		t.Errorf("left pixel ARGB = %#08x, want 0xffff0000", got)
	}
	if got := bm.argbStraight[15]; got != 0xff0000ff {
		t.Errorf("right pixel ARGB = %#08x, want 0xff0000ff", got)
	}

	// Semi-transparent pure red must produce straight ARGB (0x80ff0000) for
	// _NET_WM_ICON and premultiplied BGRA ({0, 0, 0x80, 0x80}) for GDK.
	semi := scaleAppIconBitmap(solidTestImage(16, 16, color.NRGBA{R: 255, A: 128}), 16)
	if got := semi.argbStraight[0]; got != 0x80ff0000 {
		t.Errorf("semi-transparent straight ARGB = %#08x, want 0x80ff0000", got)
	}
	if got := semi.bgraPremul[:4]; !bytes.Equal(got, []byte{0x00, 0x00, 0x80, 0x80}) {
		t.Errorf("semi-transparent premultiplied BGRA = %x, want 00008080", got)
	}
}

func TestAppIconDecodeRejectsInvalidOrOversizedPNG(t *testing.T) {
	valid := encodeTestAppIconPNG(t, solidTestImage(32, 32, color.NRGBA{R: 1, A: 255}))
	for _, tc := range []struct {
		name      string
		data      []byte
		maxPixels int64
	}{
		{"empty", nil, 1024},
		{"garbage", []byte("not a png"), 1024},
		{"truncated", valid[:len(valid)/2], 1024},
		{"exceeds pixel limit", valid, 16 * 16},
	} {
		if _, ok := decodeAppIconPNG(tc.data, tc.maxPixels); ok {
			t.Errorf("%s: decodeAppIconPNG accepted invalid input", tc.name)
		}
	}
}

func TestDecodeNetWMIconRejectsMalformedInput(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   []uintptr
	}{
		{"empty", nil},
		{"only width", []uintptr{16}},
		{"zero dimension", []uintptr{0, 16}},
		{"truncated pixels", []uintptr{2, 2, 0xff000000, 0xff000000}},
	} {
		if _, ok := decodeNetWMIcon(tc.in); ok {
			t.Errorf("%s: decodeNetWMIcon accepted malformed input", tc.name)
		}
	}
}

func TestAppIconCapabilityGating(t *testing.T) {
	cases := []struct {
		name      string
		probe     CompositorProbe
		wantOK    bool
		wantProto string
	}{
		{
			name: "native X11 with bindings ready",
			probe: CompositorProbe{
				GDKBackend:      "x11",
				XDGSessionType:  "x11",
				X11AppIconReady: true,
			},
			wantOK:    true,
			wantProto: "x11:_NET_WM_ICON",
		},
		{
			name: "XWayland with bindings ready",
			probe: CompositorProbe{
				GDKBackend:      "x11",
				WaylandDisplay:  "wayland-0",
				XDGSessionType:  "wayland",
				X11AppIconReady: true,
			},
			wantOK:    true,
			wantProto: "x11:_NET_WM_ICON",
		},
		{
			name: "X11 without bindings",
			probe: CompositorProbe{
				GDKBackend:      "x11",
				X11AppIconReady: false,
			},
			wantOK: false,
		},
		{
			name: "Wayland KDE GTK 4.20 with xdg_toplevel_icon_manager_v1",
			probe: CompositorProbe{
				GDKBackend:      "wayland",
				GTKMinorVersion: 20,
				WaylandGlobals:  map[string]uint32{ProtoXdgToplevelIconManager: 1},
			},
			wantOK:    true,
			wantProto: ProtoXdgToplevelIconManager,
		},
		{
			name: "Wayland with xdg_toplevel_icon_manager_v1 but GTK 4.18 lacks forwarding",
			probe: CompositorProbe{
				GDKBackend:      "wayland",
				GTKMinorVersion: 18,
				WaylandGlobals:  map[string]uint32{ProtoXdgToplevelIconManager: 1},
			},
			wantOK: false,
		},
		{
			name: "Wayland with xdg_toplevel_icon_manager_v1 disabled via GDK_WAYLAND_DISABLE",
			probe: CompositorProbe{
				GDKBackend:        "wayland",
				GTKMinorVersion:   20,
				GDKWaylandDisable: ProtoXdgToplevelIconManager,
				WaylandGlobals:    map[string]uint32{ProtoXdgToplevelIconManager: 1},
			},
			wantOK: false,
		},
		{
			name: "Wayland GNOME without xdg_toplevel_icon_manager_v1",
			probe: CompositorProbe{
				GDKBackend:        "wayland",
				XDGCurrentDesktop: "GNOME",
				GTKMinorVersion:   24,
				WaylandGlobals:    map[string]uint32{ProtoExtIdleNotifier: 1},
			},
			wantOK: false,
		},
		{
			name: "headless / unknown display",
			probe: CompositorProbe{
				GDKBackend: "",
			},
			wantOK: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			caps := DeriveCompositorCapabilities(tc.probe)
			assertCapInvariants(t, caps)
			if caps.AppIcon.Supported() != tc.wantOK {
				t.Fatalf("AppIcon = %+v, want supported=%v", caps.AppIcon, tc.wantOK)
			}
			if tc.wantOK && caps.AppIcon.Protocol != tc.wantProto {
				t.Fatalf("AppIcon.Protocol = %q, want %q", caps.AppIcon.Protocol, tc.wantProto)
			}
		})
	}
}

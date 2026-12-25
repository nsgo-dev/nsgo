//go:build android || nsgoandroidhost

package android

import (
	"bufio"
	"context"
	"errors"
	"os"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/raster"
)

// TestImageDecodeRequests checks the request a decode sends and its answers: pixels, a probe's size, a picture over the limit and a runtime without featImageDecode.
func TestImageDecodeRequests(t *testing.T) {
	old := imageDecodes.surface.Load()
	t.Cleanup(func() { imageDecodes.surface.Store(old) })
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	defer pw.Close()
	s := &surface{out: pw}
	s.extendedMessages.Store(true)
	imageDecodes.surface.Store(s)
	host := imageDecodeHost{}
	if _, err := host.ReadRaster(context.Background(), raster.Request{Data: []byte("png")}); !errors.Is(err, driver.ErrImageDecodeUnsupported) {
		t.Fatalf("a runtime without featImageDecode: %v", err)
	}
	s.protocolFeatures.Store(featImageDecode)

	in := bufio.NewReader(pr)
	answer := func(want func(rd *reader), reply func(id uint32) []byte) {
		go func() {
			kind, payload, err := readMessage(in)
			if err != nil || kind != msgExtended || payload[0] != extImageDecode {
				t.Errorf("request: kind %d, %v", kind, err)
				return
			}
			rd := reader{buf: payload[1:]}
			id := rd.u32()
			want(&rd)
			deliverImageDecode(reply(id))
		}()
	}
	head := func(id uint32, failure string, w, h, pw, ph, stride int) *writer {
		var wr writer
		wr.u32(id)
		wr.str(failure)
		for _, v := range []int{w, h, pw, ph, stride} {
			wr.u32(uint32(v))
		}
		return &wr
	}

	answer(func(rd *reader) {
		if flags, edge, pixels, data := rd.byte(), rd.u32(), rd.u64(), string(rd.buf); flags != 0 || edge != 2 || pixels != 100 || data != "png" {
			t.Errorf("decode request: flags %b, edge %d, pixels %d, data %q", flags, edge, pixels, data)
		}
	}, func(id uint32) []byte {
		wr := head(id, "", 4, 2, 2, 1, 12)
		return append(wr.buf, 1, 2, 3, 4, 5, 6, 7, 8, 0, 0, 0, 0)
	})
	d, err := host.ReadRaster(context.Background(), raster.Request{Data: []byte("png"), MaxEdge: 2, MaxPixels: 100})
	if err != nil || d.Width != 4 || d.Height != 2 || d.Image.Rect.Dx() != 2 || d.Image.Rect.Dy() != 1 || d.Image.Pix[7] != 8 {
		t.Fatalf("decode: %+v, %v", d, err)
	}

	answer(func(rd *reader) {
		if flags, _, _, path := rd.byte(), rd.u32(), rd.u64(), rd.str(); flags != 3 || path != "/p.heic" {
			t.Errorf("probe request: flags %b, path %q", flags, path)
		}
	}, func(id uint32) []byte { return head(id, "", 3000, 4000, 0, 0, 0).buf })
	d, err = host.ReadRaster(context.Background(), raster.Request{Path: "/p.heic", Probe: true})
	if err != nil || d.Width != 3000 || d.Height != 4000 || d.Image != nil {
		t.Fatalf("probe: %+v, %v", d, err)
	}

	answer(func(*reader) {}, func(id uint32) []byte { return head(id, imageTooLarge, 0, 0, 0, 0, 0).buf })
	if _, err := host.ReadRaster(context.Background(), raster.Request{Data: []byte("png")}); !errors.Is(err, driver.ErrImageTooLarge) {
		t.Fatalf("too large: %v", err)
	}

	answer(func(*reader) {}, func(id uint32) []byte { return head(id, "", 2, 2, 2, 2, 8).buf })
	if _, err := host.ReadRaster(context.Background(), raster.Request{Data: []byte("png")}); err == nil {
		t.Fatal("a reply without its pixels decoded")
	}
}

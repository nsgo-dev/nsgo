//go:build android || nsgoandroidhost

package android

import (
	"bufio"
	"os"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestMediaSupportFromDecoders checks the request for the runtime's decoders, its reply and the answers and runtime info made from it.
func TestMediaSupportFromDecoders(t *testing.T) {
	old, oldImages := decoderLists.surface.Load(), imageDecodes.surface.Load()
	t.Cleanup(func() {
		decoderLists.surface.Store(old)
		imageDecodes.surface.Store(oldImages)
		decoders.list = nil
	})
	host := mediaSupportHost{}
	decoders.list = nil
	decoderLists.surface.Store(nil)
	if got := host.CanPlayMedia(driver.MediaType{Type: "video/mp4", Codecs: []string{"avc1.42E01E"}}); got != driver.MediaMaybe {
		t.Errorf("before a runtime connects: %v", got)
	}

	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	defer pw.Close()
	s := &surface{out: pw}
	s.extendedMessages.Store(true)
	s.protocolFeatures.Store(featDecoders | featImageDecode)
	decoderLists.surface.Store(s)
	imageDecodes.surface.Store(s)
	go func() {
		kind, payload, err := readMessage(bufio.NewReader(pr))
		if err != nil || kind != msgExtended || payload[0] != extDecoders {
			t.Errorf("request: kind %d, %v", kind, err)
			return
		}
		rd := reader{buf: payload[1:]}
		var w writer
		w.u32(rd.u32())
		w.str("")
		w.u32(3)
		for _, d := range []mediaDecoder{
			{"c2.qti.avc.decoder", []string{"video/avc"}},
			{"c2.android.avc.decoder", []string{"Video/AVC"}},
			{"c2.android.aac.decoder", []string{"audio/mp4a-latm"}},
		} {
			w.str(d.name)
			w.u32(uint32(len(d.types)))
			for _, t := range d.types {
				w.str(t)
			}
		}
		w.u32(2)
		w.str("image/jpeg")
		w.str("image/heic")
		w.str("Roboto")
		w.str("Roboto")
		w.str("Noto Serif")
		w.str("Droid Sans Mono")
		deliverDecoders(w.buf)
	}()

	for _, c := range []struct {
		t    driver.MediaType
		want driver.MediaSupport
	}{
		{driver.MediaType{Type: "video/mp4", Codecs: []string{"avc1.42E01E", "mp4a.40.2"}}, driver.MediaProbably},
		{driver.MediaType{Type: "video/mp4", Codecs: []string{"hvc1.1.6.L93.B0"}}, driver.MediaUnsupported},
		{driver.MediaType{Type: "video/webm", Codecs: []string{"theora"}}, driver.MediaUnsupported},
		{driver.MediaType{Type: "video/mp4"}, driver.MediaMaybe},
		{driver.MediaType{Type: "video/x-msvideo", Codecs: []string{"avc1"}}, driver.MediaMaybe},
	} {
		if got := host.CanPlayMedia(c.t); got != c.want {
			t.Errorf("CanPlayMedia(%v) = %v, want %v", c.t, got, c.want)
		}
	}
	got := host.MediaDecoders(driver.MediaType{Type: "video/mp4", Codecs: []string{"avc1.42E01E", "avc3", "mp4a.40.2"}})
	if want := []string{"c2.qti.avc.decoder", "c2.android.avc.decoder", "c2.android.aac.decoder"}; !slices.Equal(got, want) {
		t.Errorf("MediaDecoders = %v, want %v", got, want)
	}
	info := RuntimeInfo()
	if info.Fonts.Engine != "android" || info.Fonts.UI != "Roboto" || info.Fonts.SansSerif != "Roboto" ||
		info.Fonts.Serif != "Noto Serif" || info.Fonts.Monospace != "Droid Sans Mono" {
		t.Errorf("RuntimeInfo.Fonts = %+v", info.Fonts)
	}
	if len(info.Images) != 2 || info.Images[0].Name != "imagedecoder" ||
		!slices.Equal(info.Images[0].MIMETypes, []string{"image/jpeg", "image/heic"}) ||
		info.Images[1].Name != "svgdecode" || !slices.Equal(info.Images[1].MIMETypes, []string{"image/svg+xml"}) {
		t.Errorf("RuntimeInfo.Images = %+v", info.Images)
	}
}

func TestRuntimeInfoLegacyReplyAndDisconnected(t *testing.T) {
	old, oldImages := decoderLists.surface.Load(), imageDecodes.surface.Load()
	t.Cleanup(func() {
		decoderLists.surface.Store(old)
		imageDecodes.surface.Store(oldImages)
		decoders.list = nil
	})

	// Disconnected runtime does not block, reports Android default fonts, and marks imagedecoder off.
	decoders.list = nil
	decoderLists.surface.Store(nil)
	imageDecodes.surface.Store(nil)
	offline := RuntimeInfo()
	if offline.Fonts.Engine != "android" || offline.Fonts.UI != "sans-serif" ||
		offline.Fonts.SansSerif != "sans-serif" || offline.Fonts.Serif != "serif" || offline.Fonts.Monospace != "monospace" {
		t.Fatalf("offline Fonts = %+v", offline.Fonts)
	}
	if len(offline.Images) != 2 || offline.Images[0].Name != "imagedecoder" || offline.Images[0].Off == "" ||
		offline.Images[1].Name != "svgdecode" {
		t.Fatalf("offline Images = %+v", offline.Images)
	}

	// Older prebuilt runtime replies end after images without trailing font fields.
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	defer pw.Close()
	s := &surface{out: pw}
	s.extendedMessages.Store(true)
	s.protocolFeatures.Store(featDecoders | featImageDecode)
	decoderLists.surface.Store(s)
	imageDecodes.surface.Store(s)
	go func() {
		kind, payload, err := readMessage(bufio.NewReader(pr))
		if err != nil || kind != msgExtended || payload[0] != extDecoders {
			t.Errorf("request: kind %d, %v", kind, err)
			return
		}
		rd := reader{buf: payload[1:]}
		var w writer
		w.u32(rd.u32())
		w.str("")
		w.u32(0)
		w.u32(1)
		w.str("image/png")
		deliverDecoders(w.buf)
	}()

	legacy := RuntimeInfo()
	if legacy.Fonts.Engine != "android" || legacy.Fonts.UI != "sans-serif" ||
		legacy.Fonts.Serif != "serif" || legacy.Fonts.Monospace != "monospace" {
		t.Fatalf("legacy Fonts = %+v", legacy.Fonts)
	}
	if len(legacy.Images) != 2 || legacy.Images[0].Off != "" || !slices.Equal(legacy.Images[0].MIMETypes, []string{"image/png"}) {
		t.Fatalf("legacy Images = %+v", legacy.Images)
	}
}

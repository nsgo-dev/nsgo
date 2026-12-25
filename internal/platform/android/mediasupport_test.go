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
	if len(info.Images) != 1 || info.Images[0].Name != "imagedecoder" || !slices.Equal(info.Images[0].MIMETypes, []string{"image/jpeg", "image/heic"}) {
		t.Errorf("RuntimeInfo = %+v", info)
	}
}

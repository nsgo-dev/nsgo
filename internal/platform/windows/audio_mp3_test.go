//go:build windows

package windows

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/mp3tag/mp3tagtest"
)

type decodedMP3 struct {
	pcm decodedSound
	ev  driver.AudioEvent
	err error
}

// decodeMP3 decodes data as a sound of at most limit and maxDecoded bytes.
func decodeMP3(t *testing.T, data []byte, limit time.Duration, maxDecoded int64) (decodedSound, driver.AudioEvent) {
	t.Helper()
	done := make(chan decodedMP3, 1)
	soundDecoder() <- func(err error) {
		var r decodedMP3
		if r.err = err; err == nil {
			r.pcm, r.ev, r.err = decodeWindowsSound(data, "sound.mp3", limit, maxDecoded)
		}
		done <- r
	}
	r := waitAudioTest(t, done, "the decoded sound")
	if r.err != nil {
		t.Fatal(r.err)
	}
	return r.pcm, r.ev
}

// leftSamples is the first channel of a decoded sound.
func leftSamples(s decodedSound) []float32 {
	stride := int(s.format.channels) * 4
	samples := make([]float32, len(s.data)/stride)
	for i := range samples {
		samples[i] = math.Float32frombits(binary.LittleEndian.Uint32(s.data[i*stride:]))
	}
	return samples
}

// writtenMP3s is f as ffmpeg and LAME write it, each with an Info header and with the Xing one of a variable bitrate.
func writtenMP3s(f mp3tagtest.File) map[string][]byte {
	xing := func(data []byte) []byte { return bytes.Replace(data, []byte("Info"), []byte("Xing"), 1) }
	return map[string][]byte{"ffmpeg": f.Data, "LAME": f.LAME(), "ffmpeg as Xing": xing(f.Data), "LAME as Xing": xing(f.LAME())}
}

// TestWindowsAudioMP3SoundsPlayWithoutTheirEncodersDelay decodes MP3s as sounds, which Media Foundation starts with the encoder's delay, and an Info header's frame before it.
func TestWindowsAudioMP3SoundsPlayWithoutTheirEncodersDelay(t *testing.T) {
	if mfCreateSourceReader.Find() != nil {
		t.Skip("Media Foundation is unavailable")
	}
	for _, f := range mp3tagtest.Files {
		frames := int(mp3tagtest.Length * time.Duration(f.Rate) / time.Second)
		size := int64(frames * f.Channels * 4)
		for encoder, data := range writtenMP3s(f) {
			t.Run(f.Name+" by "+encoder, func(t *testing.T) {
				pcm, ev := decodeMP3(t, data, time.Second, driver.MaxDecodedBytes)
				samples := leftSamples(pcm)
				if len(samples) != frames || ev.Duration != mp3tagtest.Length || int(pcm.format.rate) != f.Rate {
					t.Fatalf("decoded %d frames at %d Hz, %v, want %d at %d Hz, %v", len(samples), pcm.format.rate, ev.Duration, frames, f.Rate, mp3tagtest.Length)
				}
				if lag := mp3tagtest.Lag(samples, f.Rate, 0); math.Abs(lag) > 1 {
					t.Errorf("the sound is %.2f frames late", lag)
				}
				// What the encoder added counts toward no limit.
				if _, ev := decodeMP3(t, data, mp3tagtest.Length, size); ev.Phase != driver.AudioLoaded || ev.Cut {
					t.Errorf("a sound as long and as large as its limits: %+v", ev)
				}
				if _, ev := decodeMP3(t, data, mp3tagtest.Length-time.Millisecond, driver.MaxDecodedBytes); !ev.Cut {
					t.Errorf("a sound longer than its limit: %+v", ev)
				}
				if _, ev := decodeMP3(t, data, time.Second, size-1); ev.Error != driver.AudioQuotaExceeded {
					t.Errorf("a sound larger than its limit: %+v", ev)
				}
			})
		}
	}
	// A file that does not tell its delay keeps it.
	pcm, _ := decodeMP3(t, mp3tagtest.NoHeader.Data, time.Second, driver.MaxDecodedBytes)
	if lag := mp3tagtest.Lag(leftSamples(pcm), mp3tagtest.NoHeader.Rate, 0); lag < 500 {
		t.Errorf("a sound without a header is %.2f frames late, want its encoder's delay", lag)
	}
}

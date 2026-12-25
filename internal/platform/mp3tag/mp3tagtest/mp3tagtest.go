// Package mp3tagtest has MP3s for the tests of what decodes them, and tells how far a decoding is from the audio that was encoded.
//
// Each file holds Length of the same signal, encoded by ffmpeg 9.0.2 with -c:a libmp3lame at 48, 64, 32, 16 and 48 kbit/s, the last with -write_xing 0. All start with ffmpeg's ID3v2 tag.
package mp3tagtest

import (
	"bytes"
	_ "embed"
	"math"
	"time"
)

// Length is how much audio each file holds, without what the encoder added.
const Length = 400 * time.Millisecond

// File is an MP3 ffmpeg wrote.
type File struct {
	Name           string
	Rate, Channels int
	Data           []byte
}

var (
	//go:embed mpeg1-mono.mp3
	mpeg1Mono []byte
	//go:embed mpeg1-stereo.mp3
	mpeg1Stereo []byte
	//go:embed mpeg2-mono.mp3
	mpeg2Mono []byte
	//go:embed mpeg2.5-mono.mp3
	mpeg25Mono []byte
	//go:embed no-header.mp3
	noHeader []byte
)

// Files are the MP3s with an Info header.
var Files = []File{
	{"MPEG-1 mono", 48000, 1, mpeg1Mono},
	{"MPEG-1 stereo", 44100, 2, mpeg1Stereo},
	{"MPEG-2 mono", 22050, 1, mpeg2Mono},
	{"MPEG-2.5 mono", 11025, 1, mpeg25Mono},
}

// NoHeader is the first of Files encoded without a Xing or Info header, so that its delay is unknown.
var NoHeader = File{"no header", 48000, 1, noHeader}

// LAME is f as LAME itself would have written it: with its own name in the header.
func (f File) LAME() []byte {
	at := bytes.Index(f.Data, []byte("Info"))
	at += bytes.Index(f.Data[at:], []byte("Lavc"))
	data := bytes.Clone(f.Data)
	copy(data[at:], "LAME3.100")
	return data
}

func signal(t float64) float64 {
	var v float64
	for i := range 25 {
		v += math.Sin(2*math.Pi*150*math.Pow(1.13, float64(i))*t + float64(i*i))
	}
	return 0.04 * v
}

// Lag is by how many frames the mono samples decoded at rate are late, early when below 0, taking the first to be the signal's at from. It searches 60 ms either way, to a fraction of a frame.
func Lag(samples []float32, rate int, from time.Duration) float64 {
	most := rate * 60 / 1000
	reference := make([]float64, len(samples)+2*most+2)
	for i := range reference {
		reference[i] = signal(from.Seconds() + float64(i-most-1)/float64(rate))
	}
	// Leave the ends out: a decoding that is late or early has none of the signal there.
	window := samples[min(most, len(samples)/4) : len(samples)-min(most, len(samples)/4)]
	skip := min(most, len(samples)/4)
	match := func(lag int) float64 {
		var sum float64
		for i, s := range window {
			sum += float64(s) * reference[i+skip-lag+most+1]
		}
		return sum
	}
	best, peak := 0, math.Inf(-1)
	for lag := -most; lag <= most; lag++ {
		if m := match(lag); m > peak {
			best, peak = lag, m
		}
	}
	before, after := match(best-1), match(best+1)
	return float64(best) + (before-after)/(2*(before-2*peak+after))
}

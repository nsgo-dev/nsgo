// Package mp3tag makes the platform decoders trim the encoder delay and padding of MP3s that ffmpeg wrote.
//
// The first frame of such a file is a Xing or Info header whose LAME extension counts the samples the encoder added before and after the audio. Core Audio and GStreamer trim them, and keep positions, durations and seeks on the trimmed timeline, only when the encoder's name there starts with "LAME"; ffmpeg writes "Lavc" or "Lavf" over the same fields, and its own demuxer, which Chrome uses, takes all three. Giving the decoder a copy that says "LAME" trims each file once, in the decoder, where cutting the decoded samples would have to know what each decoder and version already cut, and could not reach a player's timeline.
//
// Core Audio also counts one MPEG frame too many in some files below 44.1 kHz whose header is an Info one, which marks a constant bitrate, whoever wrote them, and leaves that much padding at their end. It takes the header's own count from a Xing one, so the copy says that too; other decoders read both alike.
//
// Media Foundation goes by none of these fields, whoever wrote them, so an Extent tells the Windows backend what to leave out.
package mp3tag

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"time"
)

// encoder replaces the name of the encoder, which fills nine bytes, and header the name of the header.
const (
	encoder = "LAME3.100"
	header  = "Xing"
)

// HeaderSize is the most of the first frame that tells its delay and padding: the frame's header, the side information, the Xing header with all its fields, and the LAME extension up to them.
const HeaderSize = 4 + 32 + 8 + 4 + 4 + 100 + 4 + 24

// maxTags bounds the ID3v2 tags skipped before the first frame.
const maxTags = 8

// tag is the LAME extension of a Xing or Info header.
type tag struct {
	// headerAt and encoderAt are the offsets of the header's name, Xing or Info, and the encoder's in the file.
	headerAt, encoderAt int64
	header, encoder     string
	// delay and padding are the samples the encoder added before and after the audio, and samples all of the file's, both included.
	delay, padding int
	samples        int64
	// rate is the file's samples a second, and frame how many one MPEG frame has.
	rate, frame int64
}

// read finds the LAME extension in the first MPEG audio frame of r, after its ID3v2 tags. It reports false for a file without one, or cut short inside it.
func read(r io.ReaderAt) (tag, bool) {
	var start int64
	for n := 0; ; n++ {
		var id3 [10]byte
		if _, err := r.ReadAt(id3[:], start); err != nil {
			return tag{}, false
		}
		if string(id3[:3]) != "ID3" {
			break
		}
		if n == maxTags || (id3[6]|id3[7]|id3[8]|id3[9])&0x80 != 0 {
			return tag{}, false
		}
		start += 10 + (int64(id3[6])<<21 | int64(id3[7])<<14 | int64(id3[8])<<7 | int64(id3[9]))
		if id3[5]&0x10 != 0 { // a footer follows the tag
			start += 10
		}
	}

	var buf [HeaderSize]byte
	n, err := r.ReadAt(buf[:], start)
	if err != nil && err != io.EOF {
		return tag{}, false
	}
	b := buf[:n]
	if len(b) < 4 || b[0] != 0xFF || b[1]&0xE0 != 0xE0 {
		return tag{}, false
	}
	version, layer, mono := b[1]>>3&3, b[1]>>1&3, b[3]>>6 == 3
	if version == 1 || layer != 1 || b[2]>>4 == 15 || b[2]>>2&3 == 3 {
		return tag{}, false // not a layer III frame
	}
	side, frame := 32, int64(1152)
	if version != 3 { // MPEG-2 and 2.5
		side, frame = 17, 576
		if mono {
			side = 9
		}
	} else if mono {
		side = 17
	}
	at := 4 + side
	headerAt := at
	if len(b) < at+8 || string(b[at:at+4]) != "Xing" && string(b[at:at+4]) != "Info" {
		return tag{}, false
	}
	flags := binary.BigEndian.Uint32(b[at+4:])
	at += 8
	var frames int64
	if flags&1 != 0 {
		if len(b) < at+4 {
			return tag{}, false
		}
		frames = int64(binary.BigEndian.Uint32(b[at:]))
		at += 4
	}
	for _, field := range []struct {
		flag uint32
		size int
	}{{2, 4}, {4, 100}, {8, 4}} { // bytes, seek table, quality
		if flags&field.flag != 0 {
			at += field.size
		}
	}
	if len(b) < at+24 {
		return tag{}, false
	}
	return tag{
		headerAt:  start + int64(headerAt),
		encoderAt: start + int64(at),
		header:    string(b[headerAt : headerAt+len(header)]),
		encoder:   string(b[at : at+len(encoder)]),
		delay:     int(b[at+21])<<4 | int(b[at+22])>>4,
		padding:   int(b[at+22]&15)<<8 | int(b[at+23]),
		samples:   frames * frame,
		rate:      [3]int64{44100, 48000, 32000}[b[2]>>2&3] >> [4]int{2, 0, 1, 0}[version],
		frame:     frame,
	}, true
}

// Extent is how much of what an MP3 decodes to is the audio that was encoded, in samples.
type Extent struct {
	// Rate is in samples a second, and Frame how many one MPEG frame has.
	Rate, Frame int64
	// Delay and Padding are what the encoder added before and after the audio, and Samples all of the file's, both included and the frame of the header not.
	Delay, Padding, Samples int64
}

// ExtentOf is the extent of the MP3 r. It reports false for a file without a header by ffmpeg or LAME, and for one whose delay and padding the file cannot have.
func ExtentOf(r io.ReaderAt) (Extent, bool) {
	t, ok := read(r)
	if !ok || !t.sound() {
		return Extent{}, false
	}
	return Extent{Rate: t.rate, Frame: t.frame, Delay: int64(t.delay), Padding: int64(t.padding), Samples: t.samples}, true
}

// sound reports whether ffmpeg or LAME wrote t, with a delay and padding the file can have.
func (t tag) sound() bool {
	switch t.encoder[:4] {
	case "Lavc", "Lavf", "LAME":
		return int64(t.delay+t.padding) < t.samples
	}
	return false
}

// misread is the tag of r when a decoder does not go by it as it is: ffmpeg's, or LAME's in an Info header below 44.1 kHz. It leaves out one whose delay and padding the file cannot have.
func misread(r io.ReaderAt) (tag, bool) {
	t, ok := read(r)
	if !ok || !t.sound() {
		return tag{}, false
	}
	return t, t.encoder[:4] != "LAME" || t.header != header && t.rate < 44100
}

// Patch is what changes in an MP3 for the decoder to trim it; the zero Patch changes nothing.
type Patch struct {
	// headerAt and encoderAt are where the names go, both 0 in a zero Patch, and below 0 for a name that stays.
	headerAt, encoderAt int64
	// Length is how much audio the file has without its delay and padding.
	Length time.Duration
}

// Find is the patch of the MP3 at r, or the zero Patch for one the decoder reads as it is. It reads the headers of the ID3v2 tags and the start of the first frame, nothing else.
func Find(r io.ReaderAt) Patch {
	t, ok := misread(r)
	if !ok {
		return Patch{}
	}
	audio, rate := t.samples-int64(t.delay+t.padding), int64(t.rate)
	return Patch{headerAt: t.headerAt, encoderAt: t.encoderAt, Length: time.Duration(audio/rate)*time.Second + time.Duration(audio%rate)*time.Second/time.Duration(rate)}
}

// KeepBitrate is p without the change from Info, which marks a constant bitrate, to Xing. Core Audio works out where a time is in a stream from the bitrate after Info, and only estimates it after Xing, some frames off. It then still counts a frame too many in some files, so the audio ends at p's Length.
func (p Patch) KeepBitrate() Patch {
	if p != (Patch{}) {
		p.headerAt = -1
	}
	return p
}

// Apply changes b, the file's bytes from at on, where the names fall in them.
func (p Patch) Apply(b []byte, at int64) {
	if p == (Patch{}) {
		return
	}
	for _, name := range []struct {
		at   int64
		text string
	}{{p.headerAt, header}, {p.encoderAt, encoder}} {
		from := name.at - at
		if name.at < 0 || from >= int64(len(b)) || from+int64(len(name.text)) <= 0 {
			continue
		}
		copy(b[max(from, 0):], name.text[max(-from, 0):])
	}
}

// Bytes is data as the decoder should read it: data itself, or a copy with the names changed.
func Bytes(data []byte) []byte {
	p := Find(bytes.NewReader(data))
	if p == (Patch{}) {
		return data
	}
	data = bytes.Clone(data)
	p.Apply(data, 0)
	return data
}

// open is the regular file at path, or nil: opening a pipe could block.
func open(path string) *os.File {
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	return f
}

// NeedsCopy reports whether the decoder should read a Copy of the file at path in its place.
func NeedsCopy(path string) bool {
	f := open(path)
	if f == nil {
		return false
	}
	defer f.Close()
	_, ok := misread(f)
	return ok
}

// Copy writes the file at path to a temporary file with the names changed, for the caller to remove. It returns "" for a file the decoder reads as it is, and for one it cannot copy, which then plays with its delay.
func Copy(path string) string {
	in := open(path)
	if in == nil {
		return ""
	}
	defer in.Close()
	t, ok := misread(in)
	if !ok {
		return ""
	}
	out, err := os.CreateTemp("", "nsgo-audio-*.mp3")
	if err != nil {
		return ""
	}
	_, err = io.Copy(out, in)
	if err == nil {
		_, err = out.WriteAt([]byte(header), t.headerAt)
	}
	if err == nil {
		_, err = out.WriteAt([]byte(encoder), t.encoderAt)
	}
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(out.Name())
		return ""
	}
	return out.Name()
}

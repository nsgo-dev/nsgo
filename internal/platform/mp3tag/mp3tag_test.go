package mp3tag

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/platform/mp3tag/mp3tagtest"
)

// frame is the first frame of an MP3 with a LAME extension after the fields flags names.
func frame(version, mode byte, side int, flags uint32, name string, delay, padding int) []byte {
	b := append([]byte{0xFF, 0xE0 | version<<3 | 1<<1 | 1, 0x90, mode << 6}, make([]byte, side)...)
	b = append(b, "Info"...)
	b = binary.BigEndian.AppendUint32(b, flags)
	for _, field := range []struct {
		flag uint32
		size int
	}{{1, 4}, {2, 4}, {4, 100}, {8, 4}} {
		if flags&field.flag != 0 {
			b = append(b, make([]byte, field.size)...)
			if field.flag == 1 {
				b[len(b)-1] = 10
			}
		}
	}
	b = append(b, (name + "\x00\x00\x00\x00\x00\x00\x00\x00\x00")[:9]...)
	b = append(b, make([]byte, 12)...)
	return append(b, byte(delay>>4), byte(delay<<4|padding>>8), byte(padding))
}

func TestRead(t *testing.T) {
	id3 := func(size int, footer bool) []byte {
		b := append([]byte("ID3\x04\x00\x00"), byte(size>>21&127), byte(size>>14&127), byte(size>>7&127), byte(size&127))
		b = append(b, make([]byte, size)...)
		if footer {
			b[5] = 0x10
			b = append(b, make([]byte, 10)...)
		}
		return b
	}
	for _, c := range []struct {
		name          string
		before        []byte
		version, mode byte
		side          int
		flags         uint32
		samples       int64
	}{
		{"MPEG-1 stereo", nil, 3, 0, 32, 15, 11520},
		{"MPEG-1 mono", nil, 3, 3, 17, 15, 11520},
		{"MPEG-2 stereo", nil, 2, 1, 17, 15, 5760},
		{"MPEG-2 mono", nil, 2, 3, 9, 15, 5760},
		{"MPEG-2.5 mono", nil, 0, 3, 9, 15, 5760},
		{"only a frame count", nil, 3, 0, 32, 1, 11520},
		{"no frame count", nil, 3, 0, 32, 14, 0},
		{"after an ID3v2 tag", id3(300, false), 3, 0, 32, 15, 11520},
		{"after two, one with a footer", append(id3(5, true), id3(200, false)...), 3, 0, 32, 15, 11520},
	} {
		t.Run(c.name, func(t *testing.T) {
			data := append(bytes.Clone(c.before), frame(c.version, c.mode, c.side, c.flags, "Lavc61.19", 576, 1234)...)
			got, ok := read(bytes.NewReader(data))
			if want := (tag{headerAt: int64(len(c.before) + 4 + c.side), encoderAt: int64(len(data) - 24), header: "Info", encoder: "Lavc61.19",
				delay: 576, padding: 1234, samples: c.samples, rate: map[byte]int64{3: 44100, 2: 22050, 0: 11025}[c.version], frame: map[bool]int64{true: 1152, false: 576}[c.version == 3]}); !ok || got != want {
				t.Errorf("read %+v, %v, want %+v", got, ok, want)
			}
			for n := range len(data) {
				if got, ok := read(bytes.NewReader(data[:n])); ok {
					t.Fatalf("read %+v from the first %d of %d bytes", got, n, len(data))
				}
			}
		})
	}
	for name, data := range map[string][]byte{
		"layer II":           func() []byte { b := frame(3, 0, 32, 15, "Lavc", 576, 0); b[1] = 0xFD; return b }(),
		"a reserved version": frame(1, 0, 32, 15, "Lavc", 576, 0),
		"a reserved rate":    func() []byte { b := frame(3, 0, 32, 15, "Lavc", 576, 0); b[2] |= 0x0C; return b }(),
		"a bad ID3v2 size":   append([]byte("ID3\x04\x00\x00\xFF\xFF\xFF\xFF"), frame(3, 0, 32, 15, "Lavc", 576, 0)...),
		"an endless ID3v2":   append([]byte("ID3\x04\x00\x00\x7F\x7F\x7F\x7F"), frame(3, 0, 32, 15, "Lavc", 576, 0)...),
		"only ID3v2 tags":    bytes.Repeat(id3(0, false), 100),
	} {
		if got, ok := read(bytes.NewReader(data)); ok {
			t.Errorf("%s: read %+v", name, got)
		}
	}
}

func TestExtentLeavesTheLengthThatWasEncoded(t *testing.T) {
	for _, f := range mp3tagtest.Files {
		for encoder, data := range map[string][]byte{"ffmpeg": f.Data, "LAME": f.LAME()} {
			x, ok := ExtentOf(bytes.NewReader(data))
			want := int64(mp3tagtest.Length) * int64(f.Rate) / int64(time.Second)
			if !ok || x.Rate != int64(f.Rate) || x.Samples%x.Frame != 0 || x.Samples-x.Delay-x.Padding != want {
				t.Errorf("%s by %s: extent %+v, %v, want %d samples at %d Hz", f.Name, encoder, x, ok, want, f.Rate)
			}
		}
	}
	for name, data := range map[string][]byte{
		"no header":                   mp3tagtest.NoHeader.Data,
		"another encoder's":           frame(3, 0, 32, 15, "GOGO3.13", 576, 1000),
		"no frame count":              frame(3, 0, 32, 14, "LAME", 576, 1000),
		"more padding than the audio": frame(2, 3, 9, 15, "LAME", 4000, 4000),
	} {
		if x, ok := ExtentOf(bytes.NewReader(data)); ok {
			t.Errorf("%s: extent %+v", name, x)
		}
	}
}

// asRead is f as the decoder should read it.
func asRead(f mp3tagtest.File) []byte {
	return bytes.Replace(f.LAME(), []byte("Info"), []byte("Xing"), 1)
}

func TestBytesChangesOnlyTheNames(t *testing.T) {
	for _, f := range mp3tagtest.Files {
		original := bytes.Clone(f.Data)
		if got := Bytes(f.Data); !bytes.Equal(got, asRead(f)) {
			t.Errorf("%s: is not the file with only the names changed", f.Name)
		}
		want := asRead(f)
		if f.Rate >= 44100 {
			want = f.LAME()
		}
		if got := Bytes(f.LAME()); !bytes.Equal(got, want) {
			t.Errorf("%s: LAME's file is wrong", f.Name)
		}
		if !bytes.Equal(f.Data, original) {
			t.Fatalf("%s: changed the caller's bytes", f.Name)
		}
	}
	for name, data := range map[string][]byte{
		"one already changed":         asRead(mp3tagtest.Files[2]),
		"no header":                   mp3tagtest.NoHeader.Data,
		"another encoder's":           frame(3, 0, 32, 15, "GOGO3.13", 576, 1000),
		"no frame count":              frame(3, 0, 32, 14, "Lavc", 576, 1000),
		"more padding than the audio": frame(2, 3, 9, 15, "Lavf", 4000, 4000),
		"no bytes":                    nil,
	} {
		if got := Bytes(data); !bytes.Equal(got, data) {
			t.Errorf("%s: changed", name)
		}
	}
	if got := Bytes(frame(3, 0, 32, 15, "Lavf", 0, 0)); !bytes.Contains(got, []byte(encoder)) {
		t.Error("kept Lavf, which ffmpeg writes for a stream it copies")
	}
}

// TestPatchAppliesInParts changes a file that comes in parts of any size, and tells the length of its audio.
func TestPatchAppliesInParts(t *testing.T) {
	for _, f := range append([]mp3tagtest.File{mp3tagtest.Repeated(3)}, mp3tagtest.Files...) {
		patch, whole := Find(bytes.NewReader(f.Data)), Bytes(f.Data)
		length := mp3tagtest.Length
		if f.Name == mp3tagtest.Repeated(1).Name {
			length += 2 * mp3tagtest.RepeatPeriod
		}
		if patch.Length != length {
			t.Errorf("%s: has %v of audio, want %v", f.Name, patch.Length, length)
		}
		for _, size := range []int{1, 3, 7, 100, len(f.Data)} {
			var got []byte
			for part := range slices.Chunk(f.Data, size) {
				part = bytes.Clone(part)
				patch.Apply(part, int64(len(got)))
				got = append(got, part...)
			}
			if !bytes.Equal(got, whole) {
				t.Errorf("%s: differs in parts of %d bytes", f.Name, size)
			}
		}
	}
	data := []byte("LAME")
	if (Patch{}).Apply(data, 0); string(data) != "LAME" {
		t.Error("the zero Patch changed a file")
	}
}

// TestPatchKeepsTheBitrate changes only the encoder's name for a player that seeks by the bitrate Info marks.
func TestPatchKeepsTheBitrate(t *testing.T) {
	for _, f := range mp3tagtest.Files {
		patch := Find(bytes.NewReader(f.Data))
		kept := patch.KeepBitrate()
		if kept.Length != patch.Length {
			t.Errorf("%s: has %v of audio, want %v", f.Name, kept.Length, patch.Length)
		}
		got := bytes.Clone(f.Data)
		for at := range got {
			kept.Apply(got[at:at+1], int64(at))
		}
		if !bytes.Equal(got, f.LAME()) {
			t.Errorf("%s: is not the file with only the encoder's name changed", f.Name)
		}
	}
	if got := (Patch{}).KeepBitrate(); got != (Patch{}) {
		t.Errorf("the zero Patch became %+v", got)
	}
}

func TestCopy(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	dir := t.TempDir()
	write := func(name string, data []byte) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	f := mp3tagtest.Files[1]
	path := write("ffmpeg.mp3", f.Data)
	copied := Copy(path)
	if copied == "" || !NeedsCopy(path) {
		t.Fatal("did not copy ffmpeg's file")
	}
	defer os.Remove(copied)
	if got, err := os.ReadFile(copied); err != nil || !bytes.Equal(got, asRead(f)) {
		t.Errorf("the copy is not the file with only the names changed: %v", err)
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, f.Data) {
		t.Errorf("changed the file: %v", err)
	}
	for _, path := range []string{write("lame.mp3", f.LAME()), write("empty.mp3", nil), dir, filepath.Join(dir, "missing.mp3")} {
		if got := Copy(path); got != "" || NeedsCopy(path) {
			t.Errorf("copied %s to %q", path, got)
		}
	}
}

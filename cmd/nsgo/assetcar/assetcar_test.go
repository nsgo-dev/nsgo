package assetcar

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/bom"
)

// expand reads what compress writes.
func expand(data []byte) (out []byte, err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("the stream ends early")
		}
	}()
	for {
		magic := string(data[:4])
		if len(out) > 0 && magic != "bvx$" {
			return nil, errors.New("a second block, which Apple's decoder refuses")
		}
		if magic == "bvx$" {
			if len(data) != 4 {
				return nil, errors.New("data after the stream's end")
			}
			return out, nil
		}
		n := int(binary.LittleEndian.Uint32(data[4:]))
		if magic == "bvx-" {
			out = append(out, data[8:8+n]...)
			data = data[8+n:]
			continue
		}
		if magic != "bvxn" {
			return nil, errors.New("unknown block " + magic)
		}
		size := int(binary.LittleEndian.Uint32(data[8:]))
		start := len(out)
		if out, err = expandLZVN(out, data[12:12+size]); err != nil {
			return nil, err
		}
		if len(out)-start != n {
			return nil, errors.New("a block of another size")
		}
		data = data[12+size:]
	}
}

func expandLZVN(out, in []byte) ([]byte, error) {
	distance := 0
	for {
		op := in[0]
		literals, n := int(op>>6), int(op>>3&7)+3
		switch {
		case op == 6:
			if len(in) != 8 {
				return nil, errors.New("data after a block's end")
			}
			return out, nil
		case op == 0xf0:
			literals, n, in = 0, int(in[1])+16, in[2:]
		case op > 0xf0:
			literals, n, in = 0, int(op&15), in[1:]
		case op == 0xe0:
			literals, n, in = int(in[1])+16, 0, in[2:]
		case op > 0xe0:
			literals, n, in = int(op&15), 0, in[1:]
		case op>>5 == 5:
			literals, n = int(op>>3&3), (int(op&7)<<2|int(in[1]&3))+3
			distance, in = int(in[1]>>2)|int(in[2])<<6, in[3:]
		case op>>4 == 7 || op>>4 == 13 || op&7 == 6 && literals == 0:
			return nil, errors.New("an undefined opcode")
		case op&7 == 6:
			in = in[1:]
		case op&7 == 7:
			distance, in = int(in[1])|int(in[2])<<8, in[3:]
		default:
			distance, in = int(op&7)<<8|int(in[1]), in[2:]
		}
		out, in = append(out, in[:literals]...), in[literals:]
		for range n {
			out = append(out, out[len(out)-distance])
		}
	}
}

func TestCompress(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	noise := func(n, values int) []byte {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(r.IntN(values))
		}
		return b
	}
	far := append(append(noise(500, 256), noise(60000, 256)...), noise(500, 256)...)
	copy(far[60500:], far[:500])
	cases := [][]byte{nil, {1}, []byte("abcd"), bytes.Repeat([]byte{7}, 3<<20), noise(5000, 256), far}
	for range 300 {
		cases = append(cases, noise(r.IntN(4000), 1+r.IntN(5)))
	}
	for i, data := range cases {
		packed := compress(data)
		got, err := expand(packed)
		if err != nil || !bytes.Equal(got, data) {
			t.Fatalf("case %d of %d bytes: %v", i, len(data), err)
		}
	}
	if n := len(compress(cases[3])); n > 30000 {
		t.Errorf("3 MiB of one byte take %d bytes", n)
	}
}

// pixelsOf reads what encodeImage writes.
func pixelsOf(data []byte) ([]byte, error) {
	var out []byte
	chunks := binary.LittleEndian.Uint32(data[12:])
	data = data[16:]
	for range chunks {
		if string(data[:4]) != "KCBC" {
			return nil, errors.New("no chunk")
		}
		n := binary.LittleEndian.Uint32(data[16:])
		rows, err := expand(data[20 : 20+n])
		if err != nil {
			return nil, err
		}
		if len(rows) > 768<<10 {
			return nil, errors.New("a chunk CoreUI does not read to its end")
		}
		out, data = append(out, rows...), data[20+n:]
	}
	return out, nil
}

// TestLargeImage checks an image of more pixels than one compressed stream may hold.
func TestLargeImage(t *testing.T) {
	m := image.NewRGBA(image.Rect(0, 0, 1024, 1024))
	r := rand.New(rand.NewPCG(3, 4))
	for i := range m.Pix {
		m.Pix[i] = 255
		if i%4 == 1 && i%64 > 30 {
			m.Pix[i] = uint8(r.IntN(256))
		}
	}
	got, err := pixelsOf(encodeImage(m))
	if err != nil {
		t.Fatal(err)
	}
	want := slices.Clone(m.Pix)
	for i := 0; i < len(want); i += 4 {
		want[i], want[i+2] = want[i+2], want[i]
	}
	if !bytes.Equal(got, want) {
		t.Error("the image reads back otherwise")
	}
}

func TestCatalog(t *testing.T) {
	m := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	m.Set(1, 2, color.NRGBA{R: 200, G: 100, A: 128})
	c := New(IOS, "15.0")
	c.AddIcon("AppIcon", "Icon.png", m, Phone, Pad)
	c.AddImages("Launch", Image{Image: m, File: "a@2x.png", Scale: 2}, Image{Image: m, File: "b.png", Scale: 1, Dark: true})
	c.AddColors("Background", Color{NRGBA: color.NRGBA{R: 255, A: 255}})
	data, err := c.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	s, err := bom.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := s.Entries(s.Var("RENDITIONS"))
	if err != nil || len(entries) != 7 {
		t.Fatalf("%d renditions, %v", len(entries), err)
	}
	// The key's order is appearance, scale and the idiom's, so the light image at 2x comes before the dark one.
	value := s.Block(entries[5].Value)
	if name := string(value[40:48]); name != "a@2x.png" {
		t.Fatalf("the sixth rendition is %q", name)
	}
	pixels := value[184+binary.LittleEndian.Uint32(value[168:]):]
	got, err := pixelsOf(pixels)
	if err != nil {
		t.Fatal(err)
	}
	if want := []byte{0, 50, 100, 128}; !bytes.Equal(got[4*9:4*10], want) { // premultiplied BGRA
		t.Errorf("pixel %v, want %v", got[4*9:4*10], want)
	}
	if _, err := New(IOS, "15.0").Bytes(); err == nil {
		t.Error("wrote an empty catalog")
	}
}

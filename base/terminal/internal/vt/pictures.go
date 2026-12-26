package vt

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
	"unsafe"
)

// Pictures of the Sixel protocol and of iTerm2's OSC 1337, which libghostty-vt ignores. The observer of the output (probe.go) collects their sequences, which still go to the library, and as one ends its picture is stored as a Kitty image that shows through placeholder cells. So a picture is part of the cells it covers, as in the terminals these protocols come from: text written over it replaces it, and it scrolls and is cleared with them.

// ImagePlaceholder is the character whose cells show a Kitty image: the color of its text names the image, and the first two of its diacritics, of ImageDiacritics, the row and the column of the image, the third the high byte of its number.
const ImagePlaceholder = '\U0010eeee'

const (
	// pictureIDs is the high byte of the images made of pictures, apart from the numbers programs count up from 1 and those the library gives out.
	pictureIDs = 0xc5
	// tileCells is how many cells a side of an image has at most: a longer picture is several of them, as there are only so many diacritics.
	tileCells = 256
)

// picture is a sequence being collected.
type picture struct {
	kind pictureKind
	// ending is set between the ESC that ends the sequence and the \ after it, without which it was given up.
	ending bool
	buf    []byte
	// file is a picture that iTerm2's protocol sends in parts, between MultipartFile and FileEnd.
	file struct {
		on   bool
		args string
		data []byte
	}
	// next numbers the images, display is mode 80 and right mode 8452, both of Sixel.
	next           uint32
	display, right bool
}

// IsPicture tells that an image was made of a Sixel or iTerm2 picture, as large as the cells it shows through.
func IsPicture(id uint32) bool { return id>>24 == pictureIDs }

type pictureKind uint8

const (
	pictureNone   pictureKind = iota
	pictureHeader             // of a DCS, up to its final character
	pictureSixel
	pictureFile // of an OSC 1337
)

// drop gives up what is being collected.
func (p *picture) drop() { p.kind, p.ending, p.buf = pictureNone, false, nil }

// begin starts to collect a sequence, while images are taken.
func (t *Terminal) beginPicture(kind pictureKind) {
	t.pic.drop()
	if t.imageLimit > 0 {
		t.pic.kind = kind
	}
}

// collectPicture takes a byte of the string being collected.
func (t *Terminal) collectPicture(b byte) {
	p := &t.pic
	switch p.kind {
	case pictureNone:
		return
	case pictureHeader:
		switch {
		case b == 'q':
			// The header stands at the start of buf, up to the q.
			p.kind = pictureSixel
		case b != ';' && (b < '0' || b > '9') || len(p.buf) >= 64:
			p.drop() // another device control string
			return
		}
	case pictureFile:
		if len(p.buf) == len("MultipartFile=") && !isPictureFile(p.buf) {
			p.drop() // one of the protocol's other commands
			return
		}
	}
	if uint64(len(p.buf)) >= min(t.imageLimit, maxImageBytes) {
		p.drop()
		return
	}
	p.buf = append(p.buf, b)
}

func isPictureFile(b []byte) bool {
	return bytes.HasPrefix(b, []byte("File=")) || bytes.HasPrefix(b, []byte("MultipartFile=")) ||
		bytes.HasPrefix(b, []byte("FilePart=")) || bytes.HasPrefix(b, []byte("FileEnd"))
}

// showPicture shows the picture whose sequence ended.
func (t *Terminal) showPicture() {
	kind, buf := t.pic.kind, t.pic.buf
	t.pic.drop()
	switch kind {
	case pictureSixel:
		head, data, _ := bytes.Cut(buf, []byte("q"))
		if img := decodeSixel(head, data, t.imageLimit); img != nil {
			t.place(img, t.pic.display, t.pic.right)
		}
	case pictureFile:
		command, value, _ := bytes.Cut(buf, []byte("="))
		file := &t.pic.file
		switch string(command) {
		case "File":
			args, data, _ := bytes.Cut(value, []byte(":"))
			t.showFile(string(args), data)
		case "MultipartFile":
			file.on, file.args, file.data = true, string(value), nil
		case "FilePart":
			if file.on && uint64(len(file.data)+len(value)) <= min(t.imageLimit, maxImageBytes) {
				file.data = append(file.data, value...)
			} else {
				file.on, file.data = false, nil
			}
		case "FileEnd":
			on, args, data := file.on, file.args, file.data
			file.on, file.args, file.data = false, "", nil
			if on {
				t.showFile(args, data)
			}
		}
	}
}

// showFile shows a file of iTerm2's protocol.
func (t *Terminal) showFile(args string, data []byte) {
	f := parseFileArgs(args)
	if !f.inline {
		return
	}
	cols, rows, cw, ch := t.cells()
	x, _ := t.Cursor()
	img := f.decode(data, t.imageLimit, (cols-x)*cw, image.Pt(cols*cw, rows*ch), image.Pt(cw, ch))
	if img == nil {
		return
	}
	placed := t.place(img, false, true)
	if f.keepCursor && placed > 0 {
		at, _ := t.Cursor()
		t.move(at-x, placed-1)
	}
}

// cells returns the size of the screen in cells and of a cell in pixels.
func (t *Terminal) cells() (cols, rows, cellWidth, cellHeight int) {
	cols, rows = t.Size()
	if t.effects.Size != nil {
		_, _, cellWidth, cellHeight = t.effects.Size()
	}
	if cellWidth <= 0 || cellHeight <= 0 {
		cellWidth, cellHeight = 8, 16
	}
	return cols, rows, cellWidth, cellHeight
}

// place writes the cells of a picture from the cursor on, scrolling as text does, as far as the row goes. It leaves the cursor on the picture's last row, to its right or else in its first column. In display mode the picture is at the top left of the screen, cut at its end, and the cursor stays. It returns how many rows the picture takes.
func (t *Terminal) place(img *image.RGBA, display, right bool) int {
	cols, rows, cw, ch := t.cells()
	x, y := t.Cursor()
	left := x
	if display {
		left = 0
	}
	nc := min((img.Rect.Dx()+cw-1)/cw, cols-left)
	nr := (img.Rect.Dy() + ch - 1) / ch
	if display {
		nr = min(nr, rows)
	}
	side := min(tileCells, maxImageSide/cw, maxImageSide/ch)
	if nc <= 0 || nr <= 0 || side <= 0 {
		return 0
	}
	// The images first: without them, as beyond the limit, the cells keep what they show.
	ids := make([][]uint32, 0, nr/side+1)
	for r := 0; r < nr; r += side {
		var line []uint32
		for c := 0; c < nc; c += side {
			id := t.storeTile(img, image.Pt(c*cw, r*ch), min(side, nc-c), min(side, nr-r), cw, ch)
			if id == 0 {
				return 0
			}
			line = append(line, id)
		}
		ids = append(ids, line)
	}

	var pen style
	t.get(dataCursorStyle, unsafe.Pointer(&pen))
	wrap, insert, origin := t.Mode(modeWrap), t.Mode(modeInsert), t.Mode(modeOrigin)
	// A character in the last column takes its diacritics only while text wraps.
	t.SetMode(modeWrap, true)
	t.SetMode(modeInsert, false)
	if display {
		t.SetMode(modeOrigin, false)
	}
	var b []byte
	for r := range nr {
		b = b[:0]
		if display {
			b = fmt.Appendf(b, "\x1b[%dH", r+1)
		}
		for c := range nc {
			if id := ids[r/side][c/side]; c%side == 0 {
				// The background and the rest of the style stay, but for what gives the color of the text another meaning.
				b = fmt.Appendf(b, "\x1b[27;59;38;2;%d;%d;%dm", uint8(id>>16), uint8(id>>8), uint8(id))
			}
			b = utf8.AppendRune(b, ImagePlaceholder)
			b = utf8.AppendRune(b, ImageDiacritics[r%side])
			b = utf8.AppendRune(b, ImageDiacritics[c%side])
			b = utf8.AppendRune(b, ImageDiacritics[pictureIDs])
		}
		t.vtWrite(b)
		if last := r == nr-1; !display && (!last || !right) {
			at, _ := t.Cursor()
			t.move(at-left, 0)
			if !last {
				t.vtWrite([]byte("\x1bD")) // down a line, whatever a line feed does besides
			}
		}
	}
	t.vtWrite([]byte(pen.style().SGR()))
	if display {
		t.vtWrite(fmt.Appendf(nil, "\x1b[%d;%dH", y+1, x+1))
		t.SetMode(modeOrigin, origin)
	}
	t.SetMode(modeInsert, insert)
	t.SetMode(modeWrap, wrap)
	return nr
}

// move moves the cursor left and up.
func (t *Terminal) move(left, up int) {
	if left > 0 {
		t.vtWrite(fmt.Appendf(nil, "\x1b[%dD", left))
	}
	if up > 0 {
		t.vtWrite(fmt.Appendf(nil, "\x1b[%dA", up))
	}
}

// storeTile stores the part of a picture from at on that nc columns and nr rows show, and returns the number of its image, 0 when it was refused.
func (t *Terminal) storeTile(img *image.RGBA, at image.Point, nc, nr, cw, ch int) uint32 {
	// The image is as large as its cells, which then show it pixel for pixel.
	w, h := nc*cw, nr*ch
	pix := make([]byte, 4*w*h)
	for y := range min(h, img.Rect.Dy()-at.Y) {
		from := (at.Y+y)*img.Stride + 4*at.X
		copy(pix[4*w*y:4*w*(y+1)], img.Pix[from:(at.Y+y+1)*img.Stride])
	}
	straightAlpha(pix)
	t.pic.next = t.pic.next%0xffffff + 1
	id := uint32(pictureIDs)<<24 | t.pic.next
	data := base64.StdEncoding.AppendEncode(nil, pix)
	const chunk = 4096
	b := make([]byte, 0, len(data)+len(data)/chunk*16+128)
	for i := 0; i < len(data); i += chunk {
		part, more := data[i:min(i+chunk, len(data))], 0
		if i+chunk < len(data) {
			more = 1
		}
		if i == 0 {
			b = fmt.Appendf(b, "\x1b_Ga=T,U=1,C=1,f=32,s=%d,v=%d,c=%d,r=%d,i=%d,q=2,m=%d;", w, h, nc, nr, id, more)
		} else {
			b = fmt.Appendf(b, "\x1b_Gm=%d;", more)
		}
		b = append(append(b, part...), "\x1b\\"...)
	}
	t.vtWrite(b)
	if t.ImageGeneration(id) == 0 {
		return 0
	}
	return id
}

// straightAlpha turns premultiplied pixels into those the protocol sends.
func straightAlpha(pix []byte) {
	for i := 0; i+3 < len(pix); i += 4 {
		if a := int(pix[i+3]); a != 0 && a != 255 {
			for c := range 3 {
				pix[i+c] = uint8(min(int(pix[i+c])*255/a, 255))
			}
		}
	}
}

// answerGraphics answers XTSMGRAPHICS (CSI ? item ; action ; value S), by which programs learn how many colors a Sixel picture may have and how large it may be. Both are fixed, so setting them answers what they are.
func (t *Terminal) answerGraphics(item int) {
	if t.imageLimit == 0 || t.effects.WritePTY == nil {
		return
	}
	cols, rows, cw, ch := t.cells()
	switch item {
	case 1:
		t.effects.WritePTY([]byte("\x1b[?1;0;256S"))
	case 2:
		t.effects.WritePTY(fmt.Appendf(nil, "\x1b[?2;0;%d;%dS", min(cols*cw, maxImageSide), min(rows*ch, maxImageSide)))
	default:
		t.effects.WritePTY(fmt.Appendf(nil, "\x1b[?%d;1;0S", item))
	}
}

// withoutPictures returns text without the characters that stand for pictures, spaces in their place.
func withoutPictures(s string) string {
	if !strings.ContainsRune(s, ImagePlaceholder) {
		return s
	}
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if !strings.ContainsRune(line, ImagePlaceholder) {
			continue
		}
		var b strings.Builder
		marks := false
		for _, r := range line {
			if r == ImagePlaceholder {
				b.WriteByte(' ')
				marks = true
				continue
			}
			if marks {
				if _, marks = slices.BinarySearch(ImageDiacritics[:], r); marks {
					continue
				}
			}
			b.WriteRune(r)
		}
		lines[i] = strings.TrimRight(b.String(), " ")
	}
	return strings.Join(lines, "\n")
}

// fileArgs are the arguments of a file of iTerm2's protocol.
type fileArgs struct {
	width, height               string
	inline, stretch, keepCursor bool
}

func parseFileArgs(args string) (f fileArgs) {
	for arg := range strings.SplitSeq(args, ";") {
		k, v, _ := strings.Cut(arg, "=")
		switch k {
		case "width":
			f.width = v
		case "height":
			f.height = v
		case "inline":
			f.inline = v == "1"
		case "preserveAspectRatio":
			f.stretch = v == "0"
		case "doNotMoveCursor":
			f.keepCursor = v == "1"
		}
	}
	return f
}

// length returns the pixels of a width or a height: a number of cells, "Npx", or "N%" of the screen. It returns 0 for "auto".
func length(s string, cell, screen int) float64 {
	unit := float64(cell)
	if n, ok := strings.CutSuffix(s, "px"); ok {
		s, unit = n, 1
	} else if n, ok := strings.CutSuffix(s, "%"); ok {
		s, unit = n, float64(screen)/100
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return 0
	}
	return float64(min(n, maxSixel)) * unit
}

// size returns the size at which a picture of w×h pixels shows, no wider than room.
func (f fileArgs) size(w, h, room int, screen, cell image.Point) (int, int) {
	pw, ph := float64(w), float64(h)
	aw, ah := length(f.width, cell.X, screen.X), length(f.height, cell.Y, screen.Y)
	switch {
	case aw > 0 && ah > 0 && f.stretch:
		pw, ph = aw, ah
	case aw > 0 && ah > 0:
		s := min(aw/pw, ah/ph)
		pw, ph = pw*s, ph*s
	case aw > 0:
		pw, ph = aw, ph*aw/pw
	case ah > 0:
		pw, ph = pw*ah/ph, ah
	}
	if pw > float64(room) {
		pw, ph = float64(room), ph*float64(room)/pw
	}
	// A side beyond what an image may have is refused as such, however far.
	round := func(v float64) int { return int(math.Round(min(max(v, 1), maxImageSide+1))) }
	return round(pw), round(ph)
}

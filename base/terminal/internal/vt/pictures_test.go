package vt

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"runtime"
	"strings"
	"testing"
	"time"

	"golang.org/x/image/bmp"
)

// pictureTerminal is a terminal of 20×5 cells of 10×20 pixels that takes images.
func pictureTerminal(t *testing.T, limit uint64) (*Terminal, *bytes.Buffer) {
	t.Helper()
	loadLib(t)
	var out bytes.Buffer
	term, err := NewTerminal(20, 5, Effects{
		WritePTY: func(p []byte) { out.Write(p) },
		Size:     func() (int, int, int, int) { return 20, 5, 10, 20 },
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(term.Free)
	term.Resize(20, 5, 10, 20)
	term.SetImageLimit(limit)
	return term, &out
}

// shown is what a cell shows of a picture.
type shown struct {
	id       uint32
	row, col int
}

// pictureCells returns the cells of the screen that show pictures.
func pictureCells(t *testing.T, term *Terminal) map[image.Point]shown {
	t.Helper()
	rs, err := NewRenderState()
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Free()
	if err := rs.Update(term); err != nil {
		t.Fatal(err)
	}
	mark := func(r rune) int {
		for i, d := range ImageDiacritics {
			if d == r {
				return i
			}
		}
		t.Fatalf("%U is no diacritic", r)
		return 0
	}
	cells := map[image.Point]shown{}
	rs.Rows()
	for y := 0; rs.NextRow(); y++ {
		for x, c := range rs.RowCells() {
			if c.Codepoint != ImagePlaceholder {
				continue
			}
			fg := rs.CellStyle(x).FG.RGB
			g := rs.CellGraphemes(x, nil)
			if len(g) != 4 {
				t.Fatalf("cell %d,%d holds %U", x, y, g)
			}
			cells[image.Pt(x, y)] = shown{uint32(mark(g[3]))<<24 | uint32(fg.R)<<16 | uint32(fg.G)<<8 | uint32(fg.B), mark(g[1]), mark(g[2])}
		}
	}
	return cells
}

// pixelAt returns the pixel of the pictures at a point of the screen.
func pixelAt(t *testing.T, term *Terminal, cells map[image.Point]shown, x, y int) color.NRGBA {
	t.Helper()
	c, ok := cells[image.Pt(x/10, y/20)]
	if !ok {
		return color.NRGBA{}
	}
	img, ok := term.Image(c.id)
	if !ok {
		t.Fatalf("image %x is missing", c.id)
	}
	i := 4 * ((c.row*20+y%20)*img.Width + c.col*10 + x%10)
	return color.NRGBA{img.Pixels[i], img.Pixels[i+1], img.Pixels[i+2], img.Pixels[i+3]}
}

func wantCursor(t *testing.T, term *Terminal, x, y int) {
	t.Helper()
	if cx, cy := term.Cursor(); cx != x || cy != y {
		t.Errorf("cursor at %d,%d, want %d,%d", cx, cy, x, y)
	}
}

var (
	red  = color.NRGBA{255, 0, 0, 255}
	blue = color.NRGBA{0, 0, 255, 255}
)

// redSixel is a red picture of 15×24 pixels: 2×2 cells.
const redSixel = "\x1bPq\"1;1;15;24#1;2;100;0;0#1!15~-!15~-!15~-!15~\x1b\\"

func TestDecodeSixel(t *testing.T) {
	const limit = 1 << 20
	at := func(img *image.RGBA, x, y int) color.RGBA {
		if img == nil {
			t.Fatal("no picture")
		}
		return img.RGBAAt(x, y)
	}
	for _, c := range []struct {
		name, head, data string
		w, h             int
		pixels           map[image.Point]color.RGBA
	}{
		{"sizes by what is drawn", "7;1", "#1;2;0;100;0~$#2;2;0;0;100?@", 2, 6, map[image.Point]color.RGBA{{}: {0, 255, 0, 255}, {X: 1}: {0, 0, 255, 255}, {X: 1, Y: 1}: {}}},
		{"grows to the size it names", "", "\"1;1;9;8#0~", 9, 8, map[image.Point]color.RGBA{{}: {0, 0, 0, 255}, {X: 8, Y: 7}: {}}},
		{"repeats and goes on", "9", "#1;2;100;0;0!3~~~", 5, 6, map[image.Point]color.RGBA{{X: 4, Y: 5}: {255, 0, 0, 255}}},
		{"next line", "9", "#1;2;100;0;0~-~", 1, 12, map[image.Point]color.RGBA{{Y: 11}: {255, 0, 0, 255}}},
		{"pixels twice as tall by default", "0;0;0", "#1;2;100;0;0@", 1, 2, map[image.Point]color.RGBA{{Y: 1}: {255, 0, 0, 255}}},
		{"named aspect", "", "\"3;1#1;2;100;0;0@", 1, 3, nil},
		{"hue, lightness and saturation", "9", "#1;1;0;50;100~#1;1;120;50;100~#1;1;240;50;100~#1;1;7;100;0~", 4, 6, map[image.Point]color.RGBA{{}: {0, 0, 255, 255}, {X: 1}: {255, 0, 0, 255}, {X: 2}: {0, 255, 0, 255}, {X: 3}: {255, 255, 255, 255}}},
		{"registers of the VT340", "9", "#3~#200~", 2, 6, map[image.Point]color.RGBA{{}: {51, 204, 51, 255}, {X: 1}: {0, 0, 0, 255}}},
		{"other characters between", "9", " \r\n#1;2;100;0;0\n~\x00~", 2, 6, nil},
		{"unfinished numbers", "9", "#1;2;100;0;0~!12", 1, 6, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			img := decodeSixel([]byte(c.head), []byte(c.data), limit)
			if img == nil || img.Rect.Dx() != c.w || img.Rect.Dy() != c.h {
				t.Fatalf("picture %v, want %d×%d", img, c.w, c.h)
			}
			for p, want := range c.pixels {
				if got := at(img, p.X, p.Y); got != want {
					t.Errorf("pixel %v is %v, want %v", p, got, want)
				}
			}
		})
	}
	for _, data := range []string{"", "#1", "-----", "???"} {
		if decodeSixel(nil, []byte(data), limit) != nil {
			t.Errorf("%q made a picture", data)
		}
	}
}

// What a stream claims takes no memory beyond the limit, and no time to speak of.
func TestSixelHostile(t *testing.T) {
	const limit = 4 << 20
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()
	for _, data := range []string{
		"\"1;1;99999999999999999999;99999999999999999999~",
		"!99999999999999999999~",
		"\"99999999;1~",
		strings.Repeat("!999999999~-", 1000),
		strings.Repeat("-", 1<<20) + "~",
		"\"1;1;1000;1000" + strings.Repeat("!1000~$", 200_000),
		strings.Repeat("#99999999999;2;1;1;1", 10_000) + "~",
		strings.Repeat(";", 1<<20),
	} {
		decodeSixel([]byte("0;1;"), []byte(data), limit)
	}
	runtime.ReadMemStats(&after)
	if n := after.TotalAlloc - before.TotalAlloc; n > 4*limit {
		t.Errorf("allocated %d MB", n>>20)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("took %v", d)
	}
}

func TestSixelPicture(t *testing.T) {
	term, _ := pictureTerminal(t, 1<<20)
	term.Write([]byte("ab\x1b[1;4;35;44m" + redSixel))
	cells := pictureCells(t, term)
	if len(cells) != 4 {
		t.Fatalf("cells %v", cells)
	}
	for _, p := range []image.Point{{2, 0}, {3, 0}, {2, 1}, {3, 1}} {
		if c, ok := cells[p]; !ok || c.col != p.X-2 || c.row != p.Y {
			t.Errorf("cell %v shows %v", p, c)
		}
	}
	for p, want := range map[image.Point]color.NRGBA{{20, 0}: red, {34, 23}: red, {35, 0}: {}, {20, 24}: {}} {
		if got := pixelAt(t, term, cells, p.X, p.Y); got != want {
			t.Errorf("pixel %v is %v, want %v", p, got, want)
		}
	}
	// The cursor is in the first column of the last row, with the style it had.
	wantCursor(t, term, 2, 1)
	term.Write([]byte("\r\nx"))
	rs, err := NewRenderState()
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Free()
	rs.Update(term)
	rs.Rows()
	for range 3 {
		rs.NextRow()
	}
	rs.RowCells()
	if s := rs.CellStyle(0); !s.Bold || s.Underline != UnderlineSingle || s.FG.Index != 5 || s.BG.Index != 4 {
		t.Errorf("style after the picture %+v", s)
	}
	if got, want := term.Text(), "ab\n\nx"; got != want {
		t.Errorf("text %q, want %q", got, want)
	}
	// Text written over a picture takes its place, and a cleared screen its cells.
	term.Write([]byte("\x1b[1;3Hz"))
	if cells := pictureCells(t, term); len(cells) != 3 {
		t.Errorf("cells after text %v", cells)
	}
	term.Write([]byte("\x1b[2J"))
	if cells := pictureCells(t, term); len(cells) != 0 {
		t.Errorf("cells after clearing %v", cells)
	}
}

// PTY reads split a sequence anywhere.
func TestPictureSplit(t *testing.T) {
	for name, seq := range map[string]string{"sixel": redSixel, "file": file("inline=1", testPNG(t, 15, 24)), "file with BEL": strings.ReplaceAll(file("inline=1", testPNG(t, 15, 24)), "\x1b\\", "\a")} {
		for i := 1; i < len(seq); i++ {
			term, _ := pictureTerminal(t, 1<<20)
			for _, part := range []string{"a" + seq[:i], seq[i:] + "b"} {
				term.Write([]byte(part))
			}
			cells := pictureCells(t, term)
			// The b stands where the cursor was left: on the picture's own cell for Sixel.
			if want := map[bool]int{true: 3, false: 4}[name == "sixel"]; len(cells) != want || !strings.Contains(term.Text(), "b") {
				t.Fatalf("%s split at %d: cells %v, text %q", name, i, cells, term.Text())
			}
			term.Free()
		}
	}
}

func TestPictureGivenUp(t *testing.T) {
	term, _ := pictureTerminal(t, 1<<20)
	body := strings.TrimSuffix(redSixel, "\x1b\\")
	png := testPNG(t, 15, 24)
	for _, seq := range []string{
		body + "\x18", body + "\x1a", body + "\x1b[m", body + "\x1b\x1b[m",
		strings.TrimSuffix(file("inline=1", png), "\x1b\\") + "\x18",
		file("inline=0", png), file("", png), file("inline=1", png[:20]), file("inline=1", nil),
		"\x1b]1337;SetMark\a", "\x1b]1337;SetUserVar=a=b\x1b\\", "\x1b]133;A\a", "\x1b]1;x\a",
		"\x1b]1337;FilePart=AAAA\a", "\x1b]1337;FileEnd\a",
		"\x1bP$qm\x1b\\", "\x1bP+q544e\x1b\\", "\x1bPzz\x1b\\", "\x1bXq~\x1b\\", "\x1b^q~\x1b\\",
		"\x1bPq\x1b\\",
	} {
		term.Write([]byte("\x1bc" + seq + "ok"))
		if cells := pictureCells(t, term); len(cells) != 0 {
			t.Errorf("%.40q shows %v", seq, cells)
		}
		if got := strings.TrimSpace(term.Text()); got != "ok" {
			t.Errorf("text after %.40q is %q", seq, got)
		}
		if term.pic.kind != pictureNone || term.pic.buf != nil {
			t.Errorf("%.40q is still collected", seq)
		}
	}
}

func TestPictureLimit(t *testing.T) {
	// A cell takes 800 bytes, the picture's four 3200.
	for limit, want := range map[uint64]int{0: 0, 1000: 0, 1 << 16: 4} {
		term, _ := pictureTerminal(t, limit)
		term.Write([]byte(redSixel + "\x1b[H" + file("inline=1", testPNG(t, 15, 24)) + "\x1b[5;1Hok"))
		if cells := pictureCells(t, term); len(cells) != want {
			t.Errorf("limit %d: %d cells, want %d", limit, len(cells), want)
		}
		if !strings.HasSuffix(term.Text(), "ok") {
			t.Errorf("limit %d: text %q", limit, term.Text())
		}
	}
	// A sequence longer than the limit is let go, and what follows shows.
	term, _ := pictureTerminal(t, 1<<12)
	term.Write([]byte("\x1bPq" + strings.Repeat("~", 1<<13)))
	if term.pic.buf != nil {
		t.Error("kept more than the limit")
	}
	term.Write([]byte("\x1b\\ok"))
	if got := term.Text(); got != "ok" {
		t.Errorf("text %q", got)
	}
}

func TestSixelScrolls(t *testing.T) {
	term, _ := pictureTerminal(t, 1<<20)
	term.Write([]byte("1\r\n2\r\n3\r\n4\r\n5 " + redSixel + "\r\n6"))
	if got, want := term.Text(), "1\n2\n3\n4\n5\n\n6"; got != want {
		t.Errorf("text %q, want %q", got, want)
	}
	cells := pictureCells(t, term)
	if len(cells) != 4 || cells[image.Pt(2, 2)].row != 0 || cells[image.Pt(3, 3)].row != 1 {
		t.Errorf("cells %v", cells)
	}
	// Taller than the screen: the top scrolled off.
	term.Write([]byte("\x1b[2J\x1b[H\x1bPq\"1;1;10;200#1;2;100;0;0#1" + strings.Repeat("!10~-", 33) + "!10B\x1b\\"))
	cells = pictureCells(t, term)
	if len(cells) != 5 || cells[image.Pt(0, 0)].row != 5 || cells[image.Pt(0, 4)].row != 9 {
		t.Errorf("cells of the tall picture %v", cells)
	}
	wantCursor(t, term, 0, 4)
}

func TestSixelModes(t *testing.T) {
	term, _ := pictureTerminal(t, 1<<20)
	// Modes of the program stay as they were.
	term.Write([]byte("\x1b[?7l\x1b[4h\x1b[?8452h" + redSixel))
	wantCursor(t, term, 2, 1)
	if term.Mode(modeWrap) || !term.Mode(modeInsert) {
		t.Error("modes changed")
	}
	term.Write([]byte("\x1b[?8452l\x1b[4l\x1b[?7h\x1b[2J\x1b[4;5H\x1b[?80h" + redSixel))
	wantCursor(t, term, 4, 3)
	cells := pictureCells(t, term)
	if _, ok := cells[image.Pt(0, 0)]; !ok || len(cells) != 4 {
		t.Errorf("cells in display mode %v", cells)
	}
	// Display mode with an origin of the program's own, and a picture taller than the screen.
	term.Write([]byte("\x1b[2J\x1b[2;4r\x1b[?6h\x1b[2;3H\x1bPq\"1;1;10;400#1~\x1b\\"))
	wantCursor(t, term, 2, 2)
	if cells := pictureCells(t, term); len(cells) != 5 || !term.Mode(modeOrigin) {
		t.Errorf("cells %v, origin %v", cells, term.Mode(modeOrigin))
	}
	term.Write([]byte("\x1bc" + redSixel))
	wantCursor(t, term, 0, 1)
	// At the right edge a picture is cut.
	term.Write([]byte("\x1b[1;20H" + redSixel + "\x1b[1;1H"))
	if cells := pictureCells(t, term); len(cells) != 6 {
		t.Errorf("cells at the edge %v", cells)
	}
}

func TestSixelQueries(t *testing.T) {
	for limit, want := range map[uint64]string{
		0:       "\x1b[?62;22c",
		1 << 20: "\x1b[?62;4;22c\x1b[?1;0;256S\x1b[?2;0;200;100S\x1b[?3;1;0S",
	} {
		term, out := pictureTerminal(t, limit)
		term.Write([]byte("a\x1b[c\x1b[?1;1;0S\x1b[?2;1;0S\x1b[?3;1;0Sb"))
		if got := out.String(); got != want {
			t.Errorf("limit %d: answers %q, want %q", limit, got, want)
		}
		if got := term.Text(); got != "ab" {
			t.Errorf("text %q", got)
		}
	}
}

func testPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		copy(img.Pix[i:], []byte{0, 0, 255, 255})
	}
	img.SetNRGBA(0, 0, color.NRGBA{200, 100, 50, 128})
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func file(args string, data []byte) string {
	return fmt.Sprintf("\x1b]1337;File=name=eA==;%s:%s\x1b\\", args, base64.StdEncoding.EncodeToString(data))
}

func TestInlineFile(t *testing.T) {
	term, _ := pictureTerminal(t, 1<<20)
	small := testPNG(t, 15, 24)
	for _, c := range []struct {
		args       string
		cols, rows int
		curX, curY int
	}{
		{"inline=1", 2, 2, 3, 1},
		{"inline=1;width=auto;height=auto", 2, 2, 3, 1},
		{"inline=1;width=4", 4, 4, 5, 3},                // 40 × 64
		{"inline=1;height=1", 2, 1, 3, 0},               // 13 × 20
		{"inline=1;width=30px;height=20px", 2, 1, 3, 0}, // fits 13 × 20
		{"inline=1;width=30px;height=20px;preserveAspectRatio=0", 3, 1, 4, 0},
		{"inline=1;width=50%;height=20%;preserveAspectRatio=0", 10, 1, 11, 0},
		{"inline=1;width=100;height=1;preserveAspectRatio=0", 19, 1, 19, 0}, // no wider than the row
		{"inline=1;doNotMoveCursor=1", 2, 2, 1, 0},
	} {
		term.Write([]byte("\x1bca" + file(c.args, small)))
		cells := pictureCells(t, term)
		if len(cells) != c.cols*c.rows {
			t.Errorf("%s: %d cells, want %d×%d", c.args, len(cells), c.cols, c.rows)
		}
		wantCursor(t, term, c.curX, c.curY)
	}
	term.Write([]byte("\x1bc" + file("inline=1", small)))
	cells := pictureCells(t, term)
	if got, want := pixelAt(t, term, cells, 0, 0), (color.NRGBA{200, 100, 50, 128}); max(got.R, want.R)-min(got.R, want.R) > 2 || got.A != want.A {
		t.Errorf("translucent pixel %v, want %v", got, want)
	}
	if got := pixelAt(t, term, cells, 14, 23); got != blue {
		t.Errorf("last pixel %v", got)
	}
	// Doing without the cursor's move holds where the picture scrolls, too.
	term.Write([]byte("\x1bc\x1b[5;1Ha" + file("inline=1;doNotMoveCursor=1", small)))
	wantCursor(t, term, 1, 3)

	var b bytes.Buffer
	gif.Encode(&b, image.NewGray(image.Rect(0, 0, 15, 24)), nil)
	term.Write([]byte("\x1bc" + file("inline=1", b.Bytes())))
	b.Reset()
	bmp.Encode(&b, image.NewGray(image.Rect(0, 0, 15, 24)))
	term.Write([]byte("\r\n" + file("inline=1", b.Bytes())))
	if cells := pictureCells(t, term); len(cells) != 8 {
		t.Errorf("GIF and BMP: %d cells", len(cells))
	}
	b.Reset()
	jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, 400, 100)), nil)
	term.Write([]byte("\x1bc" + file("inline=1", b.Bytes())))
	if cells := pictureCells(t, term); len(cells) != 20*3 {
		t.Errorf("wide picture: %d cells", len(cells))
	}
	// A header that claims 20000×20000 pixels is refused before it is decoded.
	term.Write([]byte("\x1bc" + file("inline=1", pngClaiming(20000, 20000))))
	if cells := pictureCells(t, term); len(cells) != 0 {
		t.Errorf("huge picture: %d cells", len(cells))
	}
}

func TestInlineFileInParts(t *testing.T) {
	term, _ := pictureTerminal(t, 1<<20)
	data := base64.StdEncoding.EncodeToString(testPNG(t, 15, 24))
	var b strings.Builder
	b.WriteString("\x1b]1337;MultipartFile=inline=1;size=9\a")
	for len(data) > 0 {
		n := min(len(data), 50)
		b.WriteString("\x1b]1337;FilePart=" + data[:n] + "\a")
		data = data[n:]
	}
	b.WriteString("\x1b]1337;FileEnd\a")
	term.Write([]byte(b.String()))
	if cells := pictureCells(t, term); len(cells) != 4 {
		t.Errorf("cells %v", cells)
	}
	if term.pic.file.data != nil {
		t.Error("the parts are kept")
	}
	// Parts beyond the limit are let go.
	term.SetImageLimit(1000)
	term.Write([]byte("\x1bc\x1b]1337;MultipartFile=inline=1\a" + strings.Repeat("\x1b]1337;FilePart="+strings.Repeat("A", 400)+"\a", 4)))
	if term.pic.file.data != nil || term.pic.file.on {
		t.Error("kept parts beyond the limit")
	}
}

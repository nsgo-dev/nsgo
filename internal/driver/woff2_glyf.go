package driver

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// WOFF2 §3, 255UInt16 (point counts and instruction lengths).
func (s *woff2Stream) uint255() int {
	if len(*s) == 0 {
		return -1
	}
	v := s.take(1)[0]
	switch v {
	case 253:
		if p := s.take(2); p != nil {
			return int(binary.BigEndian.Uint16(p))
		}
	case 254, 255:
		if p := s.take(1); p != nil {
			return int(p[0]) + (256-int(v))*253
		}
	default:
		return int(v)
	}
	return -1
}

// WOFF2 §5.1. All glyphs share seven streams. Each glyph consumes its
// contours, points, components and instructions independently of the others.
type woff2Glyphs struct {
	points, flags, triplets, components, boxes, instructions woff2Stream
	xs, ys, encoded                                          []byte // scratch for one simple glyph
}

func reconstructGlyf(out, src []byte, loca, count, format int) ([]byte, error) {
	be := binary.BigEndian
	if len(src) < 36 || be.Uint16(src) != 0 || be.Uint16(src[2:]) > 1 || int(be.Uint16(src[4:])) != count || int(be.Uint16(src[6:])) != format {
		return nil, errors.New("invalid transform header")
	}
	var g woff2Glyphs
	var contours woff2Stream
	streams := [...]*woff2Stream{&contours, &g.points, &g.flags, &g.triplets, &g.components, &g.boxes, &g.instructions}
	s := woff2Stream(src[36:])
	for i, stream := range streams {
		n := be.Uint32(src[8+4*i:])
		if n > uint32(len(s)) {
			return nil, errors.New("truncated substream")
		}
		*stream = s.take(int(n))
	}
	boxes := g.boxes.take(4 * ((count + 31) / 32))
	if len(contours) != 2*count || boxes == nil || len(s) != int(src[3])*((count+7)/8) {
		return nil, errors.New("invalid contour stream or bitmap size")
	}
	base := len(out)
	for i := range count {
		start := len(out)
		n := int(int16(be.Uint16(contours.take(2))))
		mask := byte(0x80 >> (i % 8))
		explicit := boxes[i/8]&mask != 0
		if n < -1 || n == -1 && !explicit || n == 0 && explicit {
			return nil, fmt.Errorf("invalid contour count or bounding box for glyph %d", i)
		}
		if n != 0 {
			if start+10 > maxWOFFDecodedSize {
				return nil, errors.New("glyph header exceeds size limit")
			}
			out = be.AppendUint16(out, uint16(n))
			if explicit {
				box := g.boxes.take(8)
				if box == nil {
					return nil, errors.New("truncated bounding box")
				}
				out = append(out, box...)
			} else {
				out = append(out, 0, 0, 0, 0, 0, 0, 0, 0)
			}
			var err error
			if n == -1 {
				out, err = g.composite(out, i, count)
			} else {
				overlap := len(s) != 0 && s[i/8]&mask != 0
				out, err = g.simple(out, n, explicit, overlap)
			}
			if err != nil {
				return nil, fmt.Errorf("glyph %d: %w", i, err)
			}
			if len(out)%2 != 0 {
				out = append(out, 0)
			}
		}
		// The initial offset is already zero; an empty glyph repeats the
		// preceding offset. Short offsets are measured in pairs of bytes.
		off := len(out) - base
		if format == 0 {
			if off/2 > 65535 {
				return nil, errors.New("short loca overflow")
			}
			be.PutUint16(out[loca+2*(i+1):], uint16(off/2))
		} else {
			be.PutUint32(out[loca+4*(i+1):], uint32(off))
		}
	}
	for _, stream := range streams {
		if len(*stream) != 0 {
			return nil, errors.New("unused substream data")
		}
	}
	return out, nil
}

func (g *woff2Glyphs) addInstructions(out []byte) ([]byte, error) {
	n := g.triplets.uint255()
	if n < 0 || n > len(g.instructions) || len(out)+2+n > maxWOFFDecodedSize {
		return nil, errors.New("invalid instruction length")
	}
	out = binary.BigEndian.AppendUint16(out, uint16(n))
	return append(out, g.instructions.take(n)...), nil
}

// Components already use the TrueType representation, except instructions
// follow the final component in a separate stream.
func (g *woff2Glyphs) composite(out []byte, index, count int) ([]byte, error) {
	start := g.components
	instructions := false
	for {
		p := g.components.take(4)
		if p == nil {
			return nil, errors.New("truncated component")
		}
		flags := binary.BigEndian.Uint16(p)
		ref := int(binary.BigEndian.Uint16(p[2:]))
		if ref == index || ref >= count {
			return nil, errors.New("invalid component reference")
		}
		n := 2
		if flags&1 != 0 { // ARG_1_AND_2_ARE_WORDS
			n = 4
		}
		switch flags & (8 | 64 | 128) {
		case 0:
		case 8: // WE_HAVE_A_SCALE
			n += 2
		case 64: // WE_HAVE_AN_X_AND_Y_SCALE
			n += 4
		case 128: // WE_HAVE_A_TWO_BY_TWO
			n += 8
		default:
			return nil, errors.New("conflicting component scales")
		}
		if g.components.take(n) == nil {
			return nil, errors.New("truncated component transform")
		}
		instructions = instructions || flags&256 != 0
		if flags&32 == 0 { // no MORE_COMPONENTS
			break
		}
	}
	n := len(start) - len(g.components)
	if len(out)+n > maxWOFFDecodedSize {
		return nil, errors.New("components exceed size limit")
	}
	out = append(out, start[:n]...)
	if instructions {
		return g.addInstructions(out)
	}
	return out, nil
}

func (g *woff2Glyphs) simple(out []byte, contours int, explicit, overlap bool) ([]byte, error) {
	be := binary.BigEndian
	box := len(out) - 8
	if len(out)+2*contours > maxWOFFDecodedSize {
		return nil, errors.New("contours exceed size limit")
	}
	points := 0
	for range contours {
		n := g.points.uint255()
		if n <= 0 || points+n > 65535 {
			return nil, errors.New("invalid contour point count")
		}
		points += n
		out = be.AppendUint16(out, uint16(points-1))
	}
	flags := g.flags.take(points)
	if flags == nil {
		return nil, errors.New("truncated flags")
	}
	g.encoded, g.xs, g.ys = g.encoded[:0], g.xs[:0], g.ys[:0]
	var x, y, xmin, ymin, xmax, ymax int
	var prev, repeats byte
	for i, f := range flags {
		dx, dy, ok := g.triplets.delta(f & 127)
		x, y = x+dx, y+dy
		if !ok || x < -32768 || x > 32767 || y < -32768 || y > 32767 {
			return nil, errors.New("invalid point triplet")
		}
		if !explicit {
			if i == 0 {
				xmin, ymin, xmax, ymax = x, y, x, y
			} else {
				xmin, ymin, xmax, ymax = min(xmin, x), min(ymin, y), max(xmax, x), max(ymax, y)
			}
		}
		flag := 1 - (f >> 7) // ON_CURVE_POINT
		if i == 0 && overlap {
			flag |= 64
		}
		g.xs, flag = encodeGlyphDelta(g.xs, dx, flag, 2)
		g.ys, flag = encodeGlyphDelta(g.ys, dy, flag, 4)
		if i > 0 && flag == prev && repeats < 255 {
			repeats++
			if repeats == 1 {
				g.encoded[len(g.encoded)-1] |= 8 // REPEAT_FLAG
				g.encoded = append(g.encoded, 1)
			} else {
				g.encoded[len(g.encoded)-1] = repeats
			}
		} else {
			g.encoded = append(g.encoded, flag)
			prev, repeats = flag, 0
		}
	}
	if !explicit {
		be.PutUint16(out[box:], uint16(xmin))
		be.PutUint16(out[box+2:], uint16(ymin))
		be.PutUint16(out[box+4:], uint16(xmax))
		be.PutUint16(out[box+6:], uint16(ymax))
	}
	out, err := g.addInstructions(out)
	if err != nil {
		return nil, err
	}
	if len(out)+len(g.encoded)+len(g.xs)+len(g.ys) > maxWOFFDecodedSize {
		return nil, errors.New("coordinates exceed size limit")
	}
	out = append(out, g.encoded...)
	out = append(out, g.xs...)
	return append(out, g.ys...), nil
}

// TrueType uses separate x and y streams. The same/positive bit is three
// positions above the short-vector bit for each axis.
func encodeGlyphDelta(dst []byte, delta int, flag, short byte) ([]byte, byte) {
	switch {
	case delta == 0:
		return dst, flag | short<<3
	case delta > 0 && delta < 256:
		return append(dst, byte(delta)), flag | short | short<<3
	case delta < 0 && delta > -256:
		return append(dst, byte(-delta)), flag | short
	default:
		return binary.BigEndian.AppendUint16(dst, uint16(delta)), flag
	}
}

// WOFF2 §5.2 triplet encoding. Low flag bits give signs; the remaining
// bits select base magnitudes and how the payload is split across axes.
func (s *woff2Stream) delta(flag byte) (x, y int, ok bool) {
	f := int(flag)
	n := 1
	switch {
	case f >= 124:
		n = 4
	case f >= 120:
		n = 3
	case f >= 84:
		n = 2
	}
	p := s.take(n)
	if p == nil {
		return 0, 0, false
	}
	switch {
	case f < 10:
		y = (f>>1)*256 + int(p[0])
	case f < 20:
		x = ((f-10)>>1)*256 + int(p[0])
	case f < 84:
		base := (f - 20) >> 2
		x = 1 + (base/4)*16 + int(p[0]>>4)
		y = 1 + (base%4)*16 + int(p[0]&15)
	case f < 120:
		base := (f - 84) >> 2
		x = 1 + (base/3)*256 + int(p[0])
		y = 1 + (base%3)*256 + int(p[1])
	case f < 124:
		x = int(p[0])<<4 | int(p[1]>>4)
		y = int(p[1]&15)<<8 | int(p[2])
	default:
		x = int(binary.BigEndian.Uint16(p))
		y = int(binary.BigEndian.Uint16(p[2:]))
	}
	if f&1 == 0 {
		x = -x
	}
	if f < 10 && f&1 == 0 || f >= 20 && f&2 == 0 {
		y = -y
	}
	return x, y, x >= -32768 && x <= 32767 && y >= -32768 && y <= 32767
}

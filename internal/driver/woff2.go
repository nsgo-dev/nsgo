package driver

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"sort"

	"github.com/nsgo-dev/nsgo/internal/brotli"
)

// WOFF2 §4.1. Index 63 is followed by an explicit four-byte tag.
var woff2Tags = [...]string{
	"cmap", "head", "hhea", "hmtx", "maxp", "name", "OS/2", "post",
	"cvt ", "fpgm", "glyf", "loca", "prep", "CFF ", "VORG", "EBDT",
	"EBLC", "gasp", "hdmx", "kern", "LTSH", "PCLT", "VDMX", "vhea",
	"vmtx", "BASE", "GDEF", "GPOS", "GSUB", "EBSC", "JSTF", "MATH",
	"CBDT", "CBLC", "COLR", "CPAL", "SVG ", "sbix", "acnt", "avar",
	"bdat", "bloc", "bsln", "cvar", "fdsc", "feat", "fmtx", "fvar",
	"gvar", "hsty", "just", "lcar", "mort", "morx", "opbd", "prop",
	"trak", "Zapf", "Silf", "Glat", "Gloc", "Feat", "Sill",
}

type woff2Stream []byte

func (s *woff2Stream) take(n int) []byte {
	if n < 0 || n > len(*s) {
		return nil
	}
	p := (*s)[:n]
	*s = (*s)[n:]
	return p
}

// All UIntBase128 values here are lengths. Reject overlong encodings and
// check the size limit before converting to int, including on 32-bit targets.
func (s *woff2Stream) length() int {
	var n uint64
	for i := 0; i < 5 && len(*s) != 0; i++ {
		b := s.take(1)[0]
		if i == 0 && b == 0x80 {
			break
		}
		n = n<<7 | uint64(b&127)
		if n > maxWOFFDecodedSize {
			break
		}
		if b < 128 {
			return int(n)
		}
	}
	return -1
}

type woff2Table struct {
	tag         string
	transformed bool
	size        int // in the Brotli output
	src         []byte
	off, length int // in the reconstructed SFNT
}

func (t *woff2Table) data(font []byte) []byte { return font[t.off : t.off+t.length] }

func decodeWOFF2(data []byte) ([]byte, error) {
	if len(data) < 48 {
		return nil, errors.New("woff2: truncated header")
	}
	be := binary.BigEndian
	flavor := be.Uint32(data[4:])
	if !validSFNTFlavor(flavor) {
		return nil, fmt.Errorf("woff2: unsupported SFNT flavor %q (expected a single font)", data[4:8])
	}
	count := int(be.Uint16(data[12:]))
	if uint64(be.Uint32(data[8:])) != uint64(len(data)) || count == 0 || count > maxWOFFTables {
		return nil, errors.New("woff2: invalid file length or table count")
	}
	if be.Uint16(data[14:]) != 0 {
		return nil, errors.New("woff2: non-zero reserved header field")
	}
	// totalSfntSize and the original glyf length are not exact after
	// reconstruction. Bound both the declared and actual sizes independently.
	if size := be.Uint32(data[16:]); size <= sfntHeaderSize || size > maxWOFFDecodedSize {
		return nil, errors.New("woff2: invalid or oversized totalSfntSize")
	}
	s := woff2Stream(data[48:])
	dir := make([]woff2Table, count)
	tables := make(map[string]*woff2Table, count)
	sfntSize := sfntHeaderSize + count*sfntDirEntrySize
	decodedSize := 0
	for i := range dir {
		if len(s) == 0 {
			return nil, errors.New("woff2: truncated table directory")
		}
		flags := s.take(1)[0]
		idx, version := flags&63, flags>>6
		t := &dir[i]
		if idx == 63 {
			t.tag = string(s.take(4))
		} else {
			t.tag = woff2Tags[idx]
		}
		if len(t.tag) != 4 || tables[t.tag] != nil {
			return nil, fmt.Errorf("woff2: truncated or duplicate tag %q", t.tag)
		}
		switch t.tag {
		case "glyf", "loca":
			if version != 0 && version != 3 || t.tag == "loca" && tables["glyf"] == nil {
				return nil, errors.New("woff2: invalid glyf/loca transform or order")
			}
			t.transformed = version == 0
		default:
			if version != 0 && !(t.tag == "hmtx" && version == 1) {
				return nil, fmt.Errorf("woff2: unsupported %q transform %d", t.tag, version)
			}
			t.transformed = version != 0
		}
		t.length = s.length()
		t.size = t.length
		if t.transformed {
			t.size = s.length()
		}
		if t.length < 0 || t.size < 0 || t.tag == "loca" && t.transformed && t.size != 0 {
			return nil, fmt.Errorf("woff2: invalid %q length", t.tag)
		}
		sfntSize += (t.length + 3) &^ 3
		decodedSize += t.size
		if sfntSize > maxWOFFDecodedSize || decodedSize > maxWOFFDecodedSize {
			return nil, errors.New("woff2: decoded font exceeds size limit")
		}
		tables[t.tag] = t
	}
	compressed := be.Uint32(data[20:])
	if compressed == 0 || compressed > maxWOFFDecodedSize || uint64(compressed) > uint64(len(s)) {
		return nil, errors.New("woff2: truncated or oversized compressed stream")
	}
	src := s.take(int(compressed))
	if !woff2Trailer(data, len(data)-len(s)) {
		return nil, errors.New("woff2: invalid padding, metadata or private data bounds")
	}
	if !brotli.HasDictionary() {
		return nil, errors.New("woff2: Brotli static dictionary not loaded")
	}
	// Read at most one extra byte without pre-allocating up to 64 MiB from
	// an untrusted header. Require a real end of stream even when the last
	// output byte arrived before a truncated/corrupt Brotli trailer.
	r := brotli.NewReader(bytes.NewReader(src))
	raw, err := io.ReadAll(io.LimitReader(r, int64(decodedSize)+1))
	if err != nil {
		return nil, fmt.Errorf("woff2: invalid Brotli stream at byte %d of %d: %w", len(raw), decodedSize, err)
	}
	if len(raw) > decodedSize {
		return nil, errors.New("woff2: Brotli stream exceeds declared size")
	}
	if len(raw) < decodedSize {
		return nil, fmt.Errorf("woff2: Brotli stream truncated at byte %d of %d", len(raw), decodedSize)
	}
	block := woff2Stream(raw)
	for i := range dir {
		dir[i].src = block.take(dir[i].size)
	}
	return buildWOFF2Font(flavor, dir, tables, sfntSize)
}

// Metadata and private data are not font tables. Skip them without inflating
// them, checking their order, alignment and the intervening zero padding.
func woff2Trailer(data []byte, end int) bool {
	be := binary.BigEndian
	padding := func(next int) bool {
		if next < end || next > len(data) || next-end > 3 {
			return false
		}
		for _, b := range data[end:next] {
			if b != 0 {
				return false
			}
		}
		return true
	}
	for _, i := range [...]int{28, 40} {
		off, size := be.Uint32(data[i:]), be.Uint32(data[i+4:])
		if i == 28 && (off == 0) != (be.Uint32(data[36:]) == 0) {
			return false
		}
		if off == 0 && size == 0 {
			continue
		}
		if size == 0 || off%4 != 0 || uint64(off)+uint64(size) > uint64(len(data)) || !padding(int(off)) {
			return false
		}
		end = int(off) + int(size)
	}
	return end == len(data) || len(data)%4 == 0 && be.Uint32(data[40:]) == 0 && padding(len(data))
}

func buildWOFF2Font(flavor uint32, dir []woff2Table, tables map[string]*woff2Table, size int) ([]byte, error) {
	be := binary.BigEndian
	head, maxp, hhea, hmtx := tables["head"], tables["maxp"], tables["hhea"], tables["hmtx"]
	name, glyf, loca := tables["name"], tables["glyf"], tables["loca"]
	if head == nil || head.length < 54 || maxp == nil || maxp.length < 6 || hhea == nil || hhea.length < 36 || hmtx == nil || name == nil || name.length < 6 || tables["cmap"] == nil {
		return nil, errors.New("woff2: missing or truncated required SFNT table")
	}
	if 6+12*int(be.Uint16(name.src[2:])) > name.length || readSFNTPreferredName(name.src, 1) == "" && readSFNTPreferredName(name.src, 16) == "" {
		return nil, errors.New("woff2: invalid font family name table")
	}
	glyphs, metrics := int(be.Uint16(maxp.src[4:])), int(be.Uint16(hhea.src[34:]))
	if metrics == 0 || metrics > glyphs || hmtx.length != 2*(glyphs+metrics) {
		return nil, errors.New("woff2: invalid horizontal metric count or length")
	}
	format := int(be.Uint16(head.src[50:]))
	if glyf != nil {
		if loca == nil || glyf.transformed != loca.transformed || format > 1 || loca.length != (glyphs+1)*(2<<format) {
			return nil, errors.New("woff2: inconsistent glyf/loca pair")
		}
	} else if loca != nil || hmtx.transformed ||
		tables["CFF "] == nil && tables["CFF2"] == nil &&
			tables["CBDT"] == nil && tables["sbix"] == nil && tables["EBDT"] == nil && tables["SVG "] == nil {
		return nil, errors.New("woff2: missing glyph outlines")
	}

	// Place transformed glyf last: its final size depends on how point flags
	// are packed. Keep offsets, not pointers into out, across any growth.
	fixed := size
	capacity := size
	if glyf != nil && glyf.transformed {
		fixed -= (glyf.length + 3) &^ 3
		// Avoid pre-allocating up to 64 MiB from an untrusted origLength before
		// reconstructGlyf validates and expands the transformed stream.
		capacity = fixed + min((glyf.length+3)&^3, 4*len(glyf.src)+4096)
	}
	out := make([]byte, fixed, capacity)
	off := sfntHeaderSize + len(dir)*sfntDirEntrySize
	for i := range dir {
		t := &dir[i]
		if t == glyf && t.transformed {
			continue
		}
		t.off = off
		if !t.transformed {
			copy(t.data(out), t.src)
		}
		off += (t.length + 3) &^ 3
	}
	if glyf != nil {
		if glyf.transformed {
			glyf.off = fixed
			var err error
			out, err = reconstructGlyf(out, glyf.src, loca.off, glyphs, format)
			if err != nil {
				return nil, fmt.Errorf("woff2: glyf: %w", err)
			}
			glyf.length = len(out) - fixed
			for len(out)%4 != 0 {
				out = append(out, 0)
			}
		}
		if err := woff2Metrics(glyf.data(out), loca.data(out), hmtx.data(out), hmtx, glyphs, metrics, format); err != nil {
			return nil, err
		}
	}

	// Directory order is lexical, independent of physical table order. Sort
	// only after using the map, whose pointers refer to the unsorted slice.
	adjustment := head.off + 8
	be.PutUint32(out[adjustment:], 0)
	sort.Slice(dir, func(i, j int) bool { return dir[i].tag < dir[j].tag })
	writeSFNTHeader(out, flavor, uint16(len(dir)))
	var sum uint32
	for i, t := range dir {
		rec := out[sfntHeaderSize+i*sfntDirEntrySize:]
		checksum := sfntTableChecksum(out[t.off:(t.off+t.length+3)&^3], false)
		sum += checksum
		copy(rec, t.tag)
		be.PutUint32(rec[4:], checksum)
		be.PutUint32(rec[8:], uint32(t.off))
		be.PutUint32(rec[12:], uint32(t.length))
	}
	sum += sfntTableChecksum(out[:sfntHeaderSize+len(dir)*sfntDirEntrySize], false)
	be.PutUint32(out[adjustment:], sfntChecksumMagic-sum)
	return out, nil
}

// WOFF2 §5.4. Either bearing array, or both, can be omitted. Read xMin
// through loca so this works even when the glyphs use the null transform.
func woff2Metrics(glyf, loca, dst []byte, hmtx *woff2Table, glyphs, metrics, format int) error {
	be := binary.BigEndian
	var flags byte
	var widths, bearings woff2Stream
	if hmtx.transformed {
		if len(hmtx.src) < 1+2*metrics || hmtx.src[0] == 0 || hmtx.src[0] > 3 {
			return errors.New("woff2: invalid hmtx transform flags or widths")
		}
		flags = hmtx.src[0]
		widths, bearings = hmtx.src[1:1+2*metrics], hmtx.src[1+2*metrics:]
	}
	offset := func(i int) uint32 {
		if format == 0 {
			return 2 * uint32(be.Uint16(loca[2*i:]))
		}
		return be.Uint32(loca[4*i:])
	}
	start := offset(0)
	for i := range glyphs {
		end := offset(i + 1)
		if end < start || end > uint32(len(glyf)) || end != start && end-start < 10 {
			return errors.New("woff2: invalid glyph offsets")
		}
		if hmtx.transformed {
			mask := byte(2)
			if i < metrics {
				copy(dst, widths.take(2))
				dst = dst[2:]
				mask = 1
			}
			if flags&mask == 0 {
				if len(bearings) < 2 {
					return errors.New("woff2: truncated hmtx bearings")
				}
				copy(dst, bearings.take(2))
			} else if start != end {
				copy(dst, glyf[start+2:start+4])
			}
			dst = dst[2:]
		}
		start = end
	}
	if len(bearings) != 0 {
		return errors.New("woff2: excess hmtx bearings")
	}
	return nil
}

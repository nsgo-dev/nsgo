package fontfile

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"sort"
	"testing"

	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/gosmallcaps"
)

func wrapAsWOFF1(t *testing.T, sfntData []byte) []byte {
	t.Helper()
	flavor := binary.BigEndian.Uint32(sfntData[0:4])
	numTables := int(binary.BigEndian.Uint16(sfntData[4:6]))
	type tbl struct {
		tag      uint32
		raw      []byte
		comp     []byte
		checksum uint32
	}
	tables := make([]tbl, numTables)
	for i := range numTables {
		rec := 12 + 16*i
		tag := binary.BigEndian.Uint32(sfntData[rec : rec+4])
		off := binary.BigEndian.Uint32(sfntData[rec+8 : rec+12])
		length := binary.BigEndian.Uint32(sfntData[rec+12 : rec+16])
		raw := sfntData[off : off+length]
		padded := make([]byte, (len(raw)+3)&^3)
		copy(padded, raw)
		var sum uint32
		for j := 0; j < len(padded); j += 4 {
			if tag == 0x68656164 && j == 8 {
				continue
			}
			sum += binary.BigEndian.Uint32(padded[j : j+4])
		}
		var buf bytes.Buffer
		zw := zlib.NewWriter(&buf)
		_, _ = zw.Write(raw)
		_ = zw.Close()
		comp := raw
		if buf.Len() < len(raw) {
			comp = buf.Bytes()
		}
		tables[i] = tbl{tag: tag, raw: raw, comp: comp, checksum: sum}
	}
	sort.Slice(tables, func(i, j int) bool { return tables[i].tag < tables[j].tag })
	totalSfntSize := uint32(12 + 16*numTables)
	for _, tb := range tables {
		totalSfntSize += uint32((len(tb.raw) + 3) &^ 3)
	}
	var body bytes.Buffer
	dir := make([]byte, numTables*20)
	baseOff := 44 + len(dir)
	for i, tb := range tables {
		for body.Len()%4 != 0 {
			body.WriteByte(0)
		}
		off := uint32(baseOff + body.Len())
		body.Write(tb.comp)
		rec := i * 20
		binary.BigEndian.PutUint32(dir[rec:rec+4], tb.tag)
		binary.BigEndian.PutUint32(dir[rec+4:rec+8], off)
		binary.BigEndian.PutUint32(dir[rec+8:rec+12], uint32(len(tb.comp)))
		binary.BigEndian.PutUint32(dir[rec+12:rec+16], uint32(len(tb.raw)))
		binary.BigEndian.PutUint32(dir[rec+16:rec+20], tb.checksum)
	}
	out := make([]byte, 44+len(dir)+body.Len())
	copy(out[:4], "wOFF")
	binary.BigEndian.PutUint32(out[4:8], flavor)
	binary.BigEndian.PutUint32(out[8:12], uint32(len(out)))
	binary.BigEndian.PutUint16(out[12:14], uint16(numTables))
	binary.BigEndian.PutUint32(out[16:20], totalSfntSize)
	copy(out[44:], dir)
	copy(out[44+len(dir):], body.Bytes())
	return out
}

func TestDescribeReadsFamilyWeightAndSlant(t *testing.T) {
	for _, c := range []struct {
		data   []byte
		family string
		weight int
		italic bool
	}{
		{gosmallcaps.TTF, "Go Smallcaps", 400, false},
		{gobolditalic.TTF, "Go", 600, true}, // the Go fonts declare bold as 600
		{wrapAsWOFF1(t, gosmallcaps.TTF), "Go Smallcaps", 400, false},
		{wrapAsWOFF1(t, gobolditalic.TTF), "Go", 600, true},
	} {
		faces, err := Describe(c.data)
		if err != nil || len(faces) != 1 {
			t.Fatalf("faces %v, %v", faces, err)
		}
		if f := faces[0]; f.Family != c.family || f.Weight != c.weight || f.Italic != c.italic {
			t.Errorf("face = %+v, want %s %d %v", f, c.family, c.weight, c.italic)
		}
	}
	for _, bad := range [][]byte{
		[]byte("not a font, not at all"),
		gosmallcaps.TTF[:128],
		wrapAsWOFF1(t, gosmallcaps.TTF)[:64],
	} {
		if _, err := Describe(bad); err == nil {
			t.Errorf("invalid font len=%d described without error", len(bad))
		}
	}
}

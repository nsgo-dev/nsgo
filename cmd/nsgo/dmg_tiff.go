package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"image"
	"image/draw"
)

// TIFF 6.0 tag IDs, field types, and constants for multi-page HiDPI images.
const (
	tiffTypeShort    = 3
	tiffTypeLong     = 4
	tiffTypeRational = 5

	tiffTagNewSubfileType      = 254
	tiffTagImageWidth          = 256
	tiffTagImageLength         = 257
	tiffTagBitsPerSample       = 258
	tiffTagCompression         = 259
	tiffTagPhotometric         = 262
	tiffTagStripOffsets        = 273
	tiffTagOrientation         = 274
	tiffTagSamplesPerPixel     = 277
	tiffTagRowsPerStrip        = 278
	tiffTagStripByteCounts     = 279
	tiffTagXResolution         = 282
	tiffTagYResolution         = 283
	tiffTagPlanarConfiguration = 284
	tiffTagResolutionUnit      = 296
	tiffTagPredictor           = 317
	tiffTagExtraSamples        = 338

	tiffCompressionDeflate = 8 // Adobe Deflate (RFC 1950 zlib)
	tiffPhotometricRGB     = 2
	tiffOrientationTopLeft = 1
	tiffPlanarChunky       = 1
	tiffResUnitInch        = 2
	tiffPredictorHorizDiff = 2
	tiffExtraUnassocAlpha  = 2
)

type tiffPage struct {
	img image.Image
	dpi uint32
}

// encodeHiDPITIFF encodes a 1x image (72 DPI) and its 2x Retina twin (144 DPI)
// as a two-IFD TIFF 6.0 file matching what Finder expects from tiffutil
// -cathidpicheck.
func encodeHiDPITIFF(img1x, img2x image.Image) ([]byte, error) {
	return encodeTIFFPages([]tiffPage{
		{img: img1x, dpi: 72},
		{img: img2x, dpi: 144},
	})
}

func encodeTIFFPages(pages []tiffPage) ([]byte, error) {
	if len(pages) == 0 {
		return nil, fmt.Errorf("tiff: at least one image page is required")
	}
	le := binary.LittleEndian

	var buf bytes.Buffer
	// Little-endian TIFF 6.0 header: "II", magic 42, offset to IFD 0.
	buf.Write([]byte{'I', 'I', 42, 0, 0, 0, 0, 0})

	prevNextIFDOff := 4 // header bytes 4..7 hold offset to first IFD
	for i, page := range pages {
		b := page.img.Bounds()
		w, h := b.Dx(), b.Dy()
		if w <= 0 || h <= 0 {
			return nil, fmt.Errorf("tiff: page %d has invalid size %dx%d", i, w, h)
		}
		nrgba := toNRGBA(page.img)
		opaque := isOpaqueNRGBA(nrgba)
		spp := 4
		if opaque {
			spp = 3
		}
		strip, err := compressTIFFStrip(nrgba, spp)
		if err != nil {
			return nil, err
		}

		// Align pixel strip on a 4-byte boundary.
		pad4(&buf)
		stripOff := uint32(buf.Len())
		buf.Write(strip)

		// Out-of-line tag values: BitsPerSample (spp * uint16), XResolution (8B), YResolution (8B).
		pad4(&buf)
		bpsOff := uint32(buf.Len())
		for range spp {
			binary.Write(&buf, le, uint16(8))
		}
		pad4(&buf)
		xResOff := uint32(buf.Len())
		binary.Write(&buf, le, page.dpi)
		binary.Write(&buf, le, uint32(1))
		yResOff := uint32(buf.Len())
		binary.Write(&buf, le, page.dpi)
		binary.Write(&buf, le, uint32(1))

		// Align IFD on a 4-byte boundary and link from header or previous IFD.
		pad4(&buf)
		ifdOff := uint32(buf.Len())
		le.PutUint32(buf.Bytes()[prevNextIFDOff:prevNextIFDOff+4], ifdOff)

		type ifdEntry struct {
			tag   uint16
			typ   uint16
			count uint32
			val   uint32
		}
		// Entries MUST be sorted strictly by ascending tag number per TIFF 6.0.
		entries := []ifdEntry{
			{tiffTagNewSubfileType, tiffTypeLong, 1, 0},
			{tiffTagImageWidth, tiffTypeLong, 1, uint32(w)},
			{tiffTagImageLength, tiffTypeLong, 1, uint32(h)},
			{tiffTagBitsPerSample, tiffTypeShort, uint32(spp), bpsOff},
			{tiffTagCompression, tiffTypeShort, 1, tiffCompressionDeflate},
			{tiffTagPhotometric, tiffTypeShort, 1, tiffPhotometricRGB},
			{tiffTagStripOffsets, tiffTypeLong, 1, stripOff},
			{tiffTagOrientation, tiffTypeShort, 1, tiffOrientationTopLeft},
			{tiffTagSamplesPerPixel, tiffTypeShort, 1, uint32(spp)},
			{tiffTagRowsPerStrip, tiffTypeLong, 1, uint32(h)},
			{tiffTagStripByteCounts, tiffTypeLong, 1, uint32(len(strip))},
			{tiffTagXResolution, tiffTypeRational, 1, xResOff},
			{tiffTagYResolution, tiffTypeRational, 1, yResOff},
			{tiffTagPlanarConfiguration, tiffTypeShort, 1, tiffPlanarChunky},
			{tiffTagResolutionUnit, tiffTypeShort, 1, tiffResUnitInch},
			{tiffTagPredictor, tiffTypeShort, 1, tiffPredictorHorizDiff},
		}
		if spp == 4 {
			entries = append(entries, ifdEntry{tiffTagExtraSamples, tiffTypeShort, 1, tiffExtraUnassocAlpha})
		}

		binary.Write(&buf, le, uint16(len(entries)))
		for _, e := range entries {
			binary.Write(&buf, le, e.tag)
			binary.Write(&buf, le, e.typ)
			binary.Write(&buf, le, e.count)
			if e.typ == tiffTypeShort && e.count == 1 {
				// Inline SHORT is left-aligned in the 4-byte value field.
				binary.Write(&buf, le, uint16(e.val))
				binary.Write(&buf, le, uint16(0))
			} else {
				binary.Write(&buf, le, e.val)
			}
		}
		prevNextIFDOff = buf.Len()
		binary.Write(&buf, le, uint32(0)) // next IFD offset, patched on next iteration
	}
	return buf.Bytes(), nil
}

func pad4(buf *bytes.Buffer) {
	for buf.Len()%4 != 0 {
		buf.WriteByte(0)
	}
}

func toNRGBA(img image.Image) *image.NRGBA {
	if m, ok := img.(*image.NRGBA); ok && m.Rect.Min.X == 0 && m.Rect.Min.Y == 0 {
		return m
	}
	b := img.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Src)
	return dst
}

func isOpaqueNRGBA(m *image.NRGBA) bool {
	w, h := m.Rect.Dx(), m.Rect.Dy()
	for y := range h {
		row := m.Pix[y*m.Stride : y*m.Stride+w*4]
		for x := range w {
			if row[x*4+3] != 0xff {
				return false
			}
		}
	}
	return true
}

// compressTIFFStrip applies TIFF horizontal differencing (Predictor=2) per
// scanline and compresses the strip with zlib (Adobe Deflate, Compression=8).
func compressTIFFStrip(m *image.NRGBA, spp int) ([]byte, error) {
	w, h := m.Rect.Dx(), m.Rect.Dy()
	rowBuf := make([]byte, w*spp)
	var out bytes.Buffer
	zw, err := zlib.NewWriterLevel(&out, zlib.BestCompression)
	if err != nil {
		return nil, err
	}
	for y := range h {
		src := m.Pix[y*m.Stride : y*m.Stride+w*4]
		var prev [4]byte
		for x := range w {
			si := x * 4
			di := x * spp
			for c := range spp {
				v := src[si+c]
				rowBuf[di+c] = v - prev[c]
				prev[c] = v
			}
		}
		if _, err := zw.Write(rowBuf); err != nil {
			zw.Close()
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

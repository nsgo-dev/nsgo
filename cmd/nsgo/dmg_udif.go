package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"strings"
	"unicode/utf16"
)

// Pure-Go GPT + UDIF (UDZO zlib-compressed) disk image writer.
//
// Virtual disk layout (512-byte sectors):
//   - Sector 0:             Protective MBR (0xEE)
//   - Sector 1:             Primary GPT Header ("EFI PART")
//   - Sectors 2..33:        Primary GPT Partition Entry Array (128 * 128B)
//   - Sectors 34..39:       Apple_Free alignment pad (aligns HFS+ to 4 KiB)
//   - Sectors 40..40+N-1:   Apple_HFS partition (GUID 48465300-0000-11AA-AA11-00306543ECAC)
//   - Sectors 40+N..+31:    Backup GPT Partition Entry Array
//   - Sector 40+N+32:       Backup GPT Header

const (
	udifSectorSize       = 512
	udifChunkSectors     = 512 // 256 KiB per compressed chunk
	udifGPTTableSectors  = 32  // 128 entries * 128 bytes = 16384 bytes
	udifHFSStartSector   = 40  // aligned to 4096 bytes (8 sectors)
	udifChecksumTypeCRC  = 2   // IEEE CRC-32
	udifChecksumSizeBits = 32

	udifChunkZero       = 0x00000000
	udifChunkRaw        = 0x00000001
	udifChunkIgnore     = 0x00000002
	udifChunkZlib       = 0x80000005
	udifChunkTerminator = 0xFFFFFFFF
)

// Apple HFS+ GPT Partition Type GUID: 48465300-0000-11AA-AA11-00306543ECAC
// encoded in UEFI GPT mixed-endian byte order.
var gptTypeAppleHFS = [16]byte{
	0x00, 0x53, 0x46, 0x48,
	0x00, 0x00,
	0xAA, 0x11,
	0xAA, 0x11,
	0x00, 0x30, 0x65, 0x43, 0xEC, 0xAC,
}

type udifChunk struct {
	entryType        uint32
	sectorNumber     uint64
	sectorCount      uint64
	compressedOffset uint64
	compressedLength uint64
}

type udifPartition struct {
	id          int
	name        string
	startSector uint64
	sectorCount uint64
	dataOffset  uint64
	crc         uint32
	buffersNeed uint32
	chunks      []udifChunk
}

// writeUDZO wraps vol in a GPT disk and writes a UDIF UDZO (zlib-compressed)
// DMG to w. seed makes the GPT GUIDs and UDIF segment ID deterministic.
func writeUDZO(w io.Writer, vol *hfsVolume, seed string) error {
	hfsSectors := vol.totalSectors()
	backupTableLBA := udifHFSStartSector + hfsSectors
	backupHeaderLBA := backupTableLBA + udifGPTTableSectors
	totalSectors := backupHeaderLBA + 1

	diskGUID := dmgUUID("nsgo-dmg-disk:" + seed)
	partGUID := dmgUUID("nsgo-dmg-part:" + seed)
	segID := dmgUUID("nsgo-dmg-seg:" + seed)

	mbr := buildProtectiveMBR(totalSectors)
	gptTable := buildGPTTable(partGUID, udifHFSStartSector, udifHFSStartSector+hfsSectors-1)
	primaryHeader := buildGPTHeader(1, backupHeaderLBA, 34, backupTableLBA-1, 2, diskGUID, gptTable)
	backupHeader := buildGPTHeader(backupHeaderLBA, 1, 34, backupTableLBA-1, backupTableLBA, diskGUID, gptTable)

	dataCRC := crc32.NewIEEE()
	cw := &countingWriter{w: io.MultiWriter(w, dataCRC)}

	var parts []udifPartition

	writeBufPart := func(id int, name string, startSector uint64, raw []byte) error {
		p, err := writeUDIFStreamPartition(cw, id, name, startSector, uint64(len(raw))/udifSectorSize, bytes.NewReader(raw))
		if err != nil {
			return err
		}
		parts = append(parts, p)
		return nil
	}

	if err := writeBufPart(-1, "Protective Master Boot Record (MBR : 0)", 0, mbr); err != nil {
		return err
	}
	if err := writeBufPart(0, "GPT Header (Primary GPT Header : 1)", 1, primaryHeader); err != nil {
		return err
	}
	if err := writeBufPart(1, "GPT Partition Data (Primary GPT Table : 2)", 2, gptTable); err != nil {
		return err
	}

	// Sectors 34..39: Apple_Free alignment gap.
	freeSectors := uint64(udifHFSStartSector - (2 + udifGPTTableSectors))
	if freeSectors > 0 {
		parts = append(parts, udifPartition{
			id:          2,
			name:        " (Apple_Free : 3)",
			startSector: 2 + udifGPTTableSectors,
			sectorCount: freeSectors,
			dataOffset:  cw.n,
			crc:         0,
			buffersNeed: uint32(freeSectors),
			chunks: []udifChunk{
				{entryType: udifChunkIgnore, sectorNumber: 0, sectorCount: freeSectors},
				{entryType: udifChunkTerminator, sectorNumber: freeSectors},
			},
		})
	}

	// Apple_HFS partition streamed from vol.
	volReader := vol.openReader()
	hfsPart, err := writeUDIFStreamPartition(cw, 3, "disk image (Apple_HFS : 4)", udifHFSStartSector, hfsSectors, volReader)
	closeErr := volReader.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	parts = append(parts, hfsPart)

	if err := writeBufPart(4, "GPT Partition Data (Backup GPT Table : 5)", backupTableLBA, gptTable); err != nil {
		return err
	}
	if err := writeBufPart(5, "GPT Header (Backup GPT Header : 6)", backupHeaderLBA, backupHeader); err != nil {
		return err
	}

	dataForkLen := cw.n
	dataForkCRC := dataCRC.Sum32()

	// Master checksum: CRC32 over concatenated 4-byte BE mish CRC32s of every blkx entry.
	masterBuf := make([]byte, 0, len(parts)*4)
	for _, p := range parts {
		masterBuf = binary.BigEndian.AppendUint32(masterBuf, p.crc)
	}
	masterCRC := crc32.ChecksumIEEE(masterBuf)

	xmlPlist := encodeUDIFPlist(parts)
	if _, err := w.Write(xmlPlist); err != nil {
		return err
	}

	koly := encodeKolyTrailer(dataForkLen, dataForkCRC, dataForkLen, uint64(len(xmlPlist)), masterCRC, totalSectors, segID)
	_, err = w.Write(koly)
	return err
}

func writeUDIFStreamPartition(cw *countingWriter, id int, name string, startSector, sectorCount uint64, r io.Reader) (udifPartition, error) {
	part := udifPartition{
		id:          id,
		name:        name,
		startSector: startSector,
		sectorCount: sectorCount,
		dataOffset:  cw.n,
	}
	partCRC := crc32.NewIEEE()
	rawBuf := make([]byte, udifChunkSectors*udifSectorSize)
	var zbuf bytes.Buffer
	zw, err := zlib.NewWriterLevel(&zbuf, zlib.BestCompression)
	if err != nil {
		return udifPartition{}, err
	}

	var curSec uint64
	for curSec < sectorCount {
		sec := uint64(udifChunkSectors)
		if curSec+sec > sectorCount {
			sec = sectorCount - curSec
		}
		if uint32(sec) > part.buffersNeed {
			part.buffersNeed = uint32(sec)
		}
		chunkBytes := rawBuf[:sec*udifSectorSize]
		if _, err := io.ReadFull(r, chunkBytes); err != nil {
			return udifPartition{}, err
		}
		_, _ = partCRC.Write(chunkBytes)

		if isAllZero(chunkBytes) {
			// Merge consecutive zero chunks up to udifChunkSectors? Keeping each <= udifChunkSectors
			// keeps buffersNeeded bounded.
			part.chunks = append(part.chunks, udifChunk{
				entryType:    udifChunkZero,
				sectorNumber: curSec,
				sectorCount:  sec,
			})
			curSec += sec
			continue
		}

		zbuf.Reset()
		zw.Reset(&zbuf)
		if _, err := zw.Write(chunkBytes); err != nil {
			return udifPartition{}, err
		}
		if err := zw.Close(); err != nil {
			return udifPartition{}, err
		}

		compOff := cw.n - part.dataOffset
		if zbuf.Len() < len(chunkBytes) {
			if _, err := cw.Write(zbuf.Bytes()); err != nil {
				return udifPartition{}, err
			}
			part.chunks = append(part.chunks, udifChunk{
				entryType:        udifChunkZlib,
				sectorNumber:     curSec,
				sectorCount:      sec,
				compressedOffset: compOff,
				compressedLength: uint64(zbuf.Len()),
			})
		} else {
			if _, err := cw.Write(chunkBytes); err != nil {
				return udifPartition{}, err
			}
			part.chunks = append(part.chunks, udifChunk{
				entryType:        udifChunkRaw,
				sectorNumber:     curSec,
				sectorCount:      sec,
				compressedOffset: compOff,
				compressedLength: uint64(len(chunkBytes)),
			})
		}
		curSec += sec
	}

	part.chunks = append(part.chunks, udifChunk{
		entryType:    udifChunkTerminator,
		sectorNumber: sectorCount,
	})
	part.crc = partCRC.Sum32()
	// hdiutil adds a small margin to buffersNeeded for decompression scratch.
	if part.buffersNeed < 8 {
		part.buffersNeed = 8
	}
	return part, nil
}

func isAllZero(b []byte) bool {
	for _, v := range b {
		if v != 0 {
			return false
		}
	}
	return true
}

func encodeMish(p udifPartition, desc uint32) []byte {
	be := binary.BigEndian
	buf := make([]byte, 204+len(p.chunks)*40)
	copy(buf[0:4], "mish")
	be.PutUint32(buf[4:8], 1)
	be.PutUint64(buf[8:16], p.startSector)
	be.PutUint64(buf[16:24], p.sectorCount)
	be.PutUint64(buf[24:32], p.dataOffset)
	be.PutUint32(buf[32:36], p.buffersNeed)
	be.PutUint32(buf[36:40], desc)
	// Checksum at [64:200]: type=2 (CRC32), size=32, data[0]=crc.
	be.PutUint32(buf[64:68], udifChecksumTypeCRC)
	be.PutUint32(buf[68:72], udifChecksumSizeBits)
	be.PutUint32(buf[72:76], p.crc)
	be.PutUint32(buf[200:204], uint32(len(p.chunks)))
	for i, c := range p.chunks {
		off := 204 + i*40
		be.PutUint32(buf[off:off+4], c.entryType)
		be.PutUint32(buf[off+4:off+8], 0)
		be.PutUint64(buf[off+8:off+16], c.sectorNumber)
		be.PutUint64(buf[off+16:off+24], c.sectorCount)
		be.PutUint64(buf[off+24:off+32], c.compressedOffset)
		be.PutUint64(buf[off+32:off+40], c.compressedLength)
	}
	return buf
}

func encodeUDIFPlist(parts []udifPartition) []byte {
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	b.WriteString("<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n")
	b.WriteString("<plist version=\"1.0\">\n")
	b.WriteString("<dict>\n")
	b.WriteString("\t<key>resource-fork</key>\n")
	b.WriteString("\t<dict>\n")
	b.WriteString("\t\t<key>blkx</key>\n")
	b.WriteString("\t\t<array>\n")
	for i, p := range parts {
		mish := encodeMish(p, uint32(i))
		b.WriteString("\t\t\t<dict>\n")
		b.WriteString("\t\t\t\t<key>Attributes</key>\n")
		b.WriteString("\t\t\t\t<string>0x0050</string>\n")
		b.WriteString("\t\t\t\t<key>CFName</key>\n")
		b.WriteString("\t\t\t\t<string>" + xmlEscape(p.name) + "</string>\n")
		b.WriteString("\t\t\t\t<key>Data</key>\n")
		b.WriteString("\t\t\t\t<data>\n")
		writeBase64Lines(&b, mish, "\t\t\t\t")
		b.WriteString("\t\t\t\t</data>\n")
		b.WriteString("\t\t\t\t<key>ID</key>\n")
		b.WriteString(fmt.Sprintf("\t\t\t\t<string>%d</string>\n", p.id))
		b.WriteString("\t\t\t\t<key>Name</key>\n")
		b.WriteString("\t\t\t\t<string>" + xmlEscape(p.name) + "</string>\n")
		b.WriteString("\t\t\t</dict>\n")
	}
	b.WriteString("\t\t</array>\n")
	b.WriteString("\t\t<key>plst</key>\n")
	b.WriteString("\t\t<array>\n")
	b.WriteString("\t\t\t<dict>\n")
	b.WriteString("\t\t\t\t<key>Attributes</key>\n")
	b.WriteString("\t\t\t\t<string>0x0050</string>\n")
	b.WriteString("\t\t\t\t<key>Data</key>\n")
	b.WriteString("\t\t\t\t<data>\n")
	writeBase64Lines(&b, make([]byte, 1024), "\t\t\t\t")
	b.WriteString("\t\t\t\t</data>\n")
	b.WriteString("\t\t\t\t<key>ID</key>\n")
	b.WriteString("\t\t\t\t<string>0</string>\n")
	b.WriteString("\t\t\t\t<key>Name</key>\n")
	b.WriteString("\t\t\t\t<string></string>\n")
	b.WriteString("\t\t\t</dict>\n")
	b.WriteString("\t\t</array>\n")
	b.WriteString("\t</dict>\n")
	b.WriteString("</dict>\n")
	b.WriteString("</plist>\n")
	return []byte(b.String())
}

func writeBase64Lines(b *strings.Builder, data []byte, indent string) {
	enc := base64.StdEncoding.EncodeToString(data)
	for len(enc) > 0 {
		n := min(len(enc), 52)
		b.WriteString(indent)
		b.WriteString(enc[:n])
		b.WriteByte('\n')
		enc = enc[n:]
	}
}

func encodeKolyTrailer(dataForkLen uint64, dataForkCRC uint32, xmlOff, xmlLen uint64, masterCRC uint32, sectorCount uint64, segID [16]byte) []byte {
	be := binary.BigEndian
	k := make([]byte, 512)
	copy(k[0:4], "koly")
	be.PutUint32(k[4:8], 4)    // version
	be.PutUint32(k[8:12], 512) // headerSize
	be.PutUint32(k[12:16], 1)  // flags: kUDIFFlagsFlattened
	be.PutUint64(k[16:24], 0)  // runningDataForkOffset
	be.PutUint64(k[24:32], 0)  // dataForkOffset
	be.PutUint64(k[32:40], dataForkLen)
	be.PutUint64(k[40:48], 0) // rsrcForkOffset
	be.PutUint64(k[48:56], 0) // rsrcForkLength
	be.PutUint32(k[56:60], 1) // segmentNumber
	be.PutUint32(k[60:64], 1) // segmentCount
	copy(k[64:80], segID[:])
	// dataForkChecksum [80:216]
	be.PutUint32(k[80:84], udifChecksumTypeCRC)
	be.PutUint32(k[84:88], udifChecksumSizeBits)
	be.PutUint32(k[88:92], dataForkCRC)
	be.PutUint64(k[216:224], xmlOff)
	be.PutUint64(k[224:232], xmlLen)
	// masterChecksum [352:488]
	be.PutUint32(k[352:356], udifChecksumTypeCRC)
	be.PutUint32(k[356:360], udifChecksumSizeBits)
	be.PutUint32(k[360:364], masterCRC)
	be.PutUint32(k[488:492], 1) // imageVariant: kUDIFDeviceImageType
	be.PutUint64(k[492:500], sectorCount)
	return k
}

// --- Protective MBR and GPT (Little-Endian) ---

func buildProtectiveMBR(totalSectors uint64) []byte {
	le := binary.LittleEndian
	mbr := make([]byte, udifSectorSize)
	// Partition entry 0 at byte 446: type 0xEE covering LBAs 1..totalSectors-1.
	entry := mbr[446:462]
	entry[0] = 0x00 // non-bootable
	entry[1], entry[2], entry[3] = 0x00, 0x02, 0x00
	entry[4] = 0xEE // GPT protective
	entry[5], entry[6], entry[7] = 0xFF, 0xFF, 0xFF
	le.PutUint32(entry[8:12], 1)
	secCnt := min(totalSectors-1, 0xFFFFFFFF)
	le.PutUint32(entry[12:16], uint32(secCnt))
	mbr[510], mbr[511] = 0x55, 0xAA
	return mbr
}

func buildGPTTable(partGUID [16]byte, firstLBA, lastLBA uint64) []byte {
	le := binary.LittleEndian
	table := make([]byte, udifGPTTableSectors*udifSectorSize)
	entry := table[:128]
	copy(entry[0:16], gptTypeAppleHFS[:])
	copy(entry[16:32], partGUID[:])
	le.PutUint64(entry[32:40], firstLBA)
	le.PutUint64(entry[40:48], lastLBA)
	le.PutUint64(entry[48:56], 0)
	name := utf16.Encode([]rune("disk image"))
	for i, u := range name {
		le.PutUint16(entry[56+2*i:], u)
	}
	return table
}

func buildGPTHeader(currentLBA, backupLBA, firstUsable, lastUsable, partEntryLBA uint64, diskGUID [16]byte, partTable []byte) []byte {
	le := binary.LittleEndian
	hdr := make([]byte, udifSectorSize)
	copy(hdr[0:8], "EFI PART")
	le.PutUint32(hdr[8:12], 0x00010000) // revision 1.0
	le.PutUint32(hdr[12:16], 92)        // header size
	le.PutUint64(hdr[24:32], currentLBA)
	le.PutUint64(hdr[32:40], backupLBA)
	le.PutUint64(hdr[40:48], firstUsable)
	le.PutUint64(hdr[48:56], lastUsable)
	copy(hdr[56:72], diskGUID[:])
	le.PutUint64(hdr[72:80], partEntryLBA)
	le.PutUint32(hdr[80:84], 128) // number of partition entries
	le.PutUint32(hdr[84:88], 128) // size of partition entry
	le.PutUint32(hdr[88:92], crc32.ChecksumIEEE(partTable))
	le.PutUint32(hdr[16:20], crc32.ChecksumIEEE(hdr[:92]))
	return hdr
}

func dmgUUID(seed string) [16]byte {
	sum := sha256.Sum256([]byte(seed))
	var id [16]byte
	copy(id[:], sum[:16])
	id[6] = (id[6] & 0x0f) | 0x40 // version 4
	id[8] = (id[8] & 0x3f) | 0x80 // RFC 4122 variant
	return id
}

type countingWriter struct {
	w io.Writer
	n uint64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += uint64(n)
	return n, err
}

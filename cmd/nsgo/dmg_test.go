package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"flag"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

func TestEncodeHiDPITIFF(t *testing.T) {
	t.Run("opaque arrow background", func(t *testing.T) {
		l := layoutFor(160, 100)
		img1 := arrowBackground(l, 1)
		img2 := arrowBackground(l, 2)
		data, err := encodeHiDPITIFF(img1, img2)
		if err != nil {
			t.Fatal(err)
		}
		pages := decodeTestTIFF(t, data)
		if len(pages) != 2 {
			t.Fatalf("got %d IFDs, want 2", len(pages))
		}
		checkTIFFPage(t, pages[0], img1, 72, 3)
		checkTIFFPage(t, pages[1], img2, 144, 3)
	})

	t.Run("translucent RGBA images", func(t *testing.T) {
		img1 := image.NewNRGBA(image.Rect(0, 0, 12, 8))
		img2 := image.NewNRGBA(image.Rect(0, 0, 24, 16))
		for y := range 8 {
			for x := range 12 {
				img1.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 20), G: uint8(y * 30), B: 0x80, A: uint8(100 + x*10)})
			}
		}
		for y := range 16 {
			for x := range 24 {
				img2.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 10), G: uint8(y * 15), B: 0x40, A: uint8(50 + y*12)})
			}
		}
		data, err := encodeHiDPITIFF(img1, img2)
		if err != nil {
			t.Fatal(err)
		}
		pages := decodeTestTIFF(t, data)
		if len(pages) != 2 {
			t.Fatalf("got %d IFDs, want 2", len(pages))
		}
		checkTIFFPage(t, pages[0], img1, 72, 4)
		checkTIFFPage(t, pages[1], img2, 144, 4)
	})
}

type decodedTIFFPage struct {
	width, height uint32
	spp           uint16
	dpiX, dpiY    uint32
	compression   uint16
	predictor     uint16
	extraSamples  uint16
	pixels        []byte
}

func decodeTestTIFF(t *testing.T, data []byte) []decodedTIFFPage {
	t.Helper()
	le := binary.LittleEndian
	if len(data) < 8 || data[0] != 'I' || data[1] != 'I' || le.Uint16(data[2:4]) != 42 {
		t.Fatalf("invalid TIFF header: %x", data[:min(len(data), 8)])
	}
	var pages []decodedTIFFPage
	off := le.Uint32(data[4:8])
	for off != 0 {
		count := int(le.Uint16(data[off : off+2]))
		p := decodedTIFFPage{}
		var stripOff, stripLen uint32
		var prevTag uint16
		for i := range count {
			e := data[off+2+uint32(i*12) : off+2+uint32((i+1)*12)]
			tag := le.Uint16(e[0:2])
			typ := le.Uint16(e[2:4])
			cnt := le.Uint32(e[4:8])
			if i > 0 && tag <= prevTag {
				t.Fatalf("TIFF tags not strictly sorted: %d after %d", tag, prevTag)
			}
			prevTag = tag
			val32 := le.Uint32(e[8:12])
			val16 := le.Uint16(e[8:10])
			switch tag {
			case tiffTagImageWidth:
				p.width = val32
			case tiffTagImageLength:
				p.height = val32
			case tiffTagCompression:
				p.compression = val16
			case tiffTagStripOffsets:
				stripOff = val32
			case tiffTagSamplesPerPixel:
				p.spp = val16
			case tiffTagStripByteCounts:
				stripLen = val32
			case tiffTagXResolution:
				if typ != tiffTypeRational || cnt != 1 {
					t.Fatalf("unexpected XResolution type=%d count=%d", typ, cnt)
				}
				p.dpiX = le.Uint32(data[val32:val32+4]) / le.Uint32(data[val32+4:val32+8])
			case tiffTagYResolution:
				p.dpiY = le.Uint32(data[val32:val32+4]) / le.Uint32(data[val32+4:val32+8])
			case tiffTagPredictor:
				p.predictor = val16
			case tiffTagExtraSamples:
				p.extraSamples = val16
			}
		}
		zr, err := zlib.NewReader(bytes.NewReader(data[stripOff : stripOff+stripLen]))
		if err != nil {
			t.Fatalf("zlib decode strip: %v", err)
		}
		raw, err := io.ReadAll(zr)
		zr.Close()
		if err != nil {
			t.Fatalf("read strip: %v", err)
		}
		// Reverse horizontal differencing (Predictor = 2).
		spp := int(p.spp)
		stride := int(p.width) * spp
		if len(raw) != int(p.height)*stride {
			t.Fatalf("strip len %d, want %d", len(raw), int(p.height)*stride)
		}
		for y := range int(p.height) {
			row := raw[y*stride : (y+1)*stride]
			for x := 1; x < int(p.width); x++ {
				for c := range spp {
					row[x*spp+c] += row[(x-1)*spp+c]
				}
			}
		}
		p.pixels = raw
		pages = append(pages, p)
		off = le.Uint32(data[off+2+uint32(count*12) : off+6+uint32(count*12)])
	}
	return pages
}

func checkTIFFPage(t *testing.T, got decodedTIFFPage, want *image.NRGBA, wantDPI uint32, wantSPP uint16) {
	t.Helper()
	b := want.Bounds()
	if got.width != uint32(b.Dx()) || got.height != uint32(b.Dy()) {
		t.Fatalf("size %dx%d, want %dx%d", got.width, got.height, b.Dx(), b.Dy())
	}
	if got.dpiX != wantDPI || got.dpiY != wantDPI {
		t.Fatalf("DPI %dx%d, want %d", got.dpiX, got.dpiY, wantDPI)
	}
	if got.spp != wantSPP || got.compression != tiffCompressionDeflate || got.predictor != tiffPredictorHorizDiff {
		t.Fatalf("spp=%d comp=%d pred=%d", got.spp, got.compression, got.predictor)
	}
	if wantSPP == 4 && got.extraSamples != tiffExtraUnassocAlpha {
		t.Fatalf("extraSamples=%d, want %d", got.extraSamples, tiffExtraUnassocAlpha)
	}
	spp := int(wantSPP)
	for y := range b.Dy() {
		for x := range b.Dx() {
			c := want.NRGBAAt(x, y)
			i := (y*b.Dx() + x) * spp
			if got.pixels[i] != c.R || got.pixels[i+1] != c.G || got.pixels[i+2] != c.B || (spp == 4 && got.pixels[i+3] != c.A) {
				t.Fatalf("pixel (%d,%d) mismatch", x, y)
			}
		}
	}
}

func TestHFSPlusVolumeAndUDZORoundTrip(t *testing.T) {
	ts := time.Unix(1700000000, 0).UTC()
	hb, err := newHFSBuilder("画廊 Gallery", ts)
	if err != nil {
		t.Fatal(err)
	}
	hb.root.finderFlags = finderHasCustomIcon

	// Add disk-backed multi-block file (> 12 KiB), empty file, symlinks,
	// Unicode NFD & non-decomposed symbols, and >120 files to force multi-level
	// Catalog B-tree with index nodes.
	tmp := t.TempDir()
	bigPayload := bytes.Repeat([]byte("NSGO-HFS-DATA-BLOCK-"), 700) // 14000 bytes (> 3 blocks)
	bigPath := filepath.Join(tmp, "AppBin")
	if err := os.WriteFile(bigPath, bigPayload, 0o755); err != nil {
		t.Fatal(err)
	}

	appDir, err := hb.addDir(hb.root, "Café™.app", 0o755, ts, 0)
	if err != nil {
		t.Fatal(err)
	}
	contents, err := hb.addDir(appDir, "Contents", 0o755, ts, 0)
	if err != nil {
		t.Fatal(err)
	}
	macosDir, err := hb.addDir(contents, "MacOS", 0o755, ts, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hb.addDiskFile(macosDir, "Café", bigPath, uint64(len(bigPayload)), 0o755, ts, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := hb.addMemoryFile(contents, "empty.txt", nil, 0o644, ts, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := hb.addMemoryFile(contents, "a:b.txt", []byte("colon"), 0o644, ts, 0); err != nil {
		t.Fatal(err)
	}
	// Many files to force multi-leaf Catalog B-tree (treeDepth >= 2).
	manyDir, err := hb.addDir(contents, "Resources", 0o755, ts, 0)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 120 {
		name := fmt.Sprintf("item-%03d-with-long-filename-for-btree-split.dat", i)
		if _, err := hb.addMemoryFile(manyDir, name, []byte{byte(i)}, 0o644, ts, 0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := hb.addSymlink(hb.root, "Applications", "/Applications", ts); err != nil {
		t.Fatal(err)
	}
	bgDir, err := hb.addDir(hb.root, ".background", 0o755, ts, finderIsInvisible)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hb.addMemoryFile(bgDir, "background.tiff", []byte("II*\x00"), 0o644, ts, finderIsInvisible); err != nil {
		t.Fatal(err)
	}

	vol, err := hb.build()
	if err != nil {
		t.Fatal(err)
	}

	// Stream raw HFS+ image and validate headers, bitmap, extents, catalog B-tree.
	vr := vol.openReader()
	rawVol, err := io.ReadAll(vr)
	vr.Close()
	if err != nil {
		t.Fatal(err)
	}
	if uint64(len(rawVol)) != vol.totalBytes() {
		t.Fatalf("raw volume size %d, want %d", len(rawVol), vol.totalBytes())
	}

	be := binary.BigEndian
	primaryVH := rawVol[1024:1536]
	altVH := rawVol[len(rawVol)-1024 : len(rawVol)-512]
	if !bytes.Equal(primaryVH, altVH) {
		t.Fatal("primary and alternate HFS+ volume headers differ")
	}
	if string(primaryVH[0:2]) != "H+" || be.Uint16(primaryVH[2:4]) != 4 {
		t.Fatalf("bad HFS+ signature/version: %x", primaryVH[:4])
	}
	if be.Uint32(primaryVH[4:8])&hfsVolumeUnmounted == 0 {
		t.Fatal("volume missing kHFSVolumeUnmountedBit")
	}
	if got := be.Uint32(primaryVH[32:36]); got != hb.fileCount {
		t.Fatalf("fileCount %d, want %d", got, hb.fileCount)
	}
	if got := be.Uint32(primaryVH[36:40]); got != hb.dirCount {
		t.Fatalf("folderCount %d, want %d", got, hb.dirCount)
	}
	if got := be.Uint32(primaryVH[48:52]); got != 0 {
		t.Fatalf("freeBlocks %d, want 0", got)
	}

	// Verify Catalog B-tree multi-level depth and sorted keys.
	catStart := be.Uint32(primaryVH[272+16 : 272+20])
	catBlocks := be.Uint32(primaryVH[272+20 : 272+24])
	catData := rawVol[uint64(catStart)*hfsBlockSize : uint64(catStart+catBlocks)*hfsBlockSize]
	treeDepth := be.Uint16(catData[14:16])
	rootNode := be.Uint32(catData[16:20])
	leafRecords := be.Uint32(catData[20:24])
	firstLeaf := be.Uint32(catData[24:28])
	lastLeaf := be.Uint32(catData[28:32])
	if treeDepth < 2 {
		t.Fatalf("expected multi-level catalog B-tree (depth >= 2), got %d", treeDepth)
	}
	if wantRecs := uint32(len(hb.nodes) * 2); leafRecords != wantRecs {
		t.Fatalf("leafRecords %d, want %d", leafRecords, wantRecs)
	}
	if rootNode == 0 || firstLeaf == 0 || lastLeaf <= firstLeaf {
		t.Fatalf("unexpected B-tree pointers root=%d first=%d last=%d", rootNode, firstLeaf, lastLeaf)
	}

	// Walk all leaf nodes via fLink and verify key ordering and file payload.
	foundAppBin := false
	foundSymlink := false
	foundColon := false
	var prevParent uint32
	var prevName []uint16
	var seenRecs uint32
	for nodeNum := firstLeaf; nodeNum != 0; {
		node := catData[int(nodeNum)*hfsCatalogNodeSize : int(nodeNum+1)*hfsCatalogNodeSize]
		if int8(node[8]) != hfsBTLeafNode {
			t.Fatalf("node %d has kind %d, want leaf", nodeNum, int8(node[8]))
		}
		numRecs := int(be.Uint16(node[10:12]))
		for i := range numRecs {
			off := int(be.Uint16(node[hfsCatalogNodeSize-2*(i+1):]))
			keyLen := int(be.Uint16(node[off : off+2]))
			parentID := be.Uint32(node[off+2 : off+6])
			nameLen := int(be.Uint16(node[off+6 : off+8]))
			name := make([]uint16, nameLen)
			for j := range nameLen {
				name[j] = be.Uint16(node[off+8+2*j:])
			}
			if seenRecs > 0 {
				cmp := 0
				if parentID != prevParent {
					if parentID < prevParent {
						cmp = -1
					} else {
						cmp = 1
					}
				} else {
					cmp = hfsCompareUTF16(name, prevName)
				}
				if cmp <= 0 {
					t.Fatalf("catalog keys out of order at rec %d: (%d,%v) after (%d,%v)", seenRecs, parentID, name, prevParent, prevName)
				}
			}
			prevParent, prevName = parentID, name
			seenRecs++

			rec := node[off+2+keyLen:]
			recType := be.Uint16(rec[0:2])
			decodedName := string(utf16.Decode(name))
			if recType == hfsFileRecord && parentID == macosDir.cnid {
				foundAppBin = true
				mode := be.Uint16(rec[42:44])
				if mode != hfsModeIFREG|0o755 {
					t.Fatalf("AppBin mode %#o, want %#o", mode, hfsModeIFREG|0o755)
				}
				size := be.Uint64(rec[88:96])
				startBlk := be.Uint32(rec[88+16 : 88+20])
				gotBytes := rawVol[uint64(startBlk)*hfsBlockSize : uint64(startBlk)*hfsBlockSize+size]
				if !bytes.Equal(gotBytes, bigPayload) {
					t.Fatal("AppBin data fork content mismatch")
				}
			}
			if recType == hfsFileRecord && decodedName == "Applications" {
				foundSymlink = true
				if string(rec[48:52]) != hfsSymLinkFileType || string(rec[52:56]) != hfsSymLinkCreator {
					t.Fatalf("symlink type/creator = %q/%q", rec[48:52], rec[52:56])
				}
				if mode := be.Uint16(rec[42:44]); mode != hfsModeIFLNK|0o777 {
					t.Fatalf("symlink mode %#o", mode)
				}
				size := be.Uint64(rec[88:96])
				startBlk := be.Uint32(rec[88+16 : 88+20])
				target := string(rawVol[uint64(startBlk)*hfsBlockSize : uint64(startBlk)*hfsBlockSize+size])
				if target != "/Applications" {
					t.Fatalf("symlink target %q, want /Applications", target)
				}
			}
			if recType == hfsFileRecord && decodedName == "a/b.txt" {
				foundColon = true
			}
		}
		nodeNum = be.Uint32(node[0:4])
	}
	if seenRecs != leafRecords || !foundAppBin || !foundSymlink || !foundColon {
		t.Fatalf("catalog walk incomplete: seen=%d/%d appBin=%v sym=%v colon=%v", seenRecs, leafRecords, foundAppBin, foundSymlink, foundColon)
	}

	// Now wrap vol in UDZO and verify koly, blkx, checksums, GPT, and full round-trip.
	var dmgBuf bytes.Buffer
	if err := writeUDZO(&dmgBuf, vol, "test-seed"); err != nil {
		t.Fatal(err)
	}
	disk := verifyAndDecompressUDZO(t, dmgBuf.Bytes())
	// Verify HFS+ partition at sector 40 matches rawVol byte for byte!
	extracted := disk[udifHFSStartSector*udifSectorSize : (udifHFSStartSector+vol.totalSectors())*udifSectorSize]
	if !bytes.Equal(extracted, rawVol) {
		t.Fatal("decompressed UDZO HFS+ partition differs from original volume")
	}
}

func TestHFSPlusCollisionAndNonDecomposed(t *testing.T) {
	// Verify ™ (U+2122) is NOT decomposed per TN1150, while é (U+00E9) IS decomposed.
	u16, err := hfsEncodeName("Café™")
	if err != nil {
		t.Fatal(err)
	}
	got := utf16.Decode(u16)
	want := []rune{'C', 'a', 'f', 'e', 0x0301, 0x2122}
	if string(got) != string(want) {
		t.Fatalf("hfsEncodeName = %U, want %U", got, want)
	}

	// Verify case-insensitive collision detection.
	hb, err := newHFSBuilder("Vol", time.Unix(1700000000, 0).UTC())
	if err != nil {
		t.Fatal(err)
	}
	_, _ = hb.addMemoryFile(hb.root, "Readme.txt", []byte("a"), 0o644, time.Unix(1700000000, 0), 0)
	_, _ = hb.addMemoryFile(hb.root, "readme.txt", []byte("b"), 0o644, time.Unix(1700000000, 0), 0)
	if _, err := hb.build(); err == nil || !strings.Contains(err.Error(), "collision") {
		t.Fatalf("expected collision error, got %v", err)
	}
}

func verifyAndDecompressUDZO(t *testing.T, dmg []byte) []byte {
	t.Helper()
	be := binary.BigEndian
	le := binary.LittleEndian
	if len(dmg) < 512 {
		t.Fatalf("DMG too short: %d bytes", len(dmg))
	}
	koly := dmg[len(dmg)-512:]
	if string(koly[0:4]) != "koly" || be.Uint32(koly[4:8]) != 4 || be.Uint32(koly[8:12]) != 512 {
		t.Fatalf("bad koly header: %x", koly[:12])
	}
	dataOff := be.Uint64(koly[24:32])
	dataLen := be.Uint64(koly[32:40])
	wantDataCRC := be.Uint32(koly[88:92])
	xmlOff := be.Uint64(koly[216:224])
	xmlLen := be.Uint64(koly[224:232])
	wantMasterCRC := be.Uint32(koly[360:364])
	totalSectors := be.Uint64(koly[492:500])

	if got := crc32.ChecksumIEEE(dmg[dataOff : dataOff+dataLen]); got != wantDataCRC {
		t.Fatalf("dataFork CRC %#x, want %#x", got, wantDataCRC)
	}

	plistVal, err := decodePlist(dmg[xmlOff : xmlOff+xmlLen])
	if err != nil {
		t.Fatalf("decode UDIF plist: %v", err)
	}
	rootDict := plistVal.(map[string]any)
	rsrc := rootDict["resource-fork"].(map[string]any)
	blkx := rsrc["blkx"].([]any)

	disk := make([]byte, totalSectors*udifSectorSize)
	var masterBuf []byte
	for _, entry := range blkx {
		d := entry.(map[string]any)
		mish := d["Data"].([]byte)
		if string(mish[0:4]) != "mish" || be.Uint32(mish[4:8]) != 1 {
			t.Fatalf("bad mish signature/version: %x", mish[:8])
		}
		startSec := be.Uint64(mish[8:16])
		secCnt := be.Uint64(mish[16:24])
		baseOff := be.Uint64(mish[24:32])
		wantPartCRC := be.Uint32(mish[72:76])
		nChunks := int(be.Uint32(mish[200:204]))
		masterBuf = binary.BigEndian.AppendUint32(masterBuf, wantPartCRC)

		partCRC := crc32.NewIEEE()
		for i := range nChunks {
			c := mish[204+i*40 : 204+(i+1)*40]
			typ := be.Uint32(c[0:4])
			cSec := be.Uint64(c[8:16])
			cCnt := be.Uint64(c[16:24])
			cOff := be.Uint64(c[24:32])
			cLen := be.Uint64(c[32:40])
			dstOff := (startSec + cSec) * udifSectorSize
			dstLen := cCnt * udifSectorSize
			switch typ {
			case udifChunkZero:
				partCRC.Write(make([]byte, dstLen))
			case udifChunkIgnore:
				// contributes nothing to CRC
			case udifChunkRaw:
				raw := dmg[baseOff+cOff : baseOff+cOff+cLen]
				copy(disk[dstOff:dstOff+dstLen], raw)
				partCRC.Write(raw)
			case udifChunkZlib:
				zr, err := zlib.NewReader(bytes.NewReader(dmg[baseOff+cOff : baseOff+cOff+cLen]))
				if err != nil {
					t.Fatalf("zlib chunk: %v", err)
				}
				raw, err := io.ReadAll(zr)
				zr.Close()
				if err != nil {
					t.Fatalf("read zlib chunk: %v", err)
				}
				if uint64(len(raw)) != dstLen {
					t.Fatalf("chunk expanded to %d bytes, want %d", len(raw), dstLen)
				}
				copy(disk[dstOff:dstOff+dstLen], raw)
				partCRC.Write(raw)
			case udifChunkTerminator:
				if cSec != secCnt {
					t.Fatalf("terminator sector %d != partition sectors %d", cSec, secCnt)
				}
			default:
				t.Fatalf("unexpected chunk type %#x", typ)
			}
		}
		if got := partCRC.Sum32(); got != wantPartCRC {
			t.Fatalf("partition %v CRC %#x, want %#x", d["Name"], got, wantPartCRC)
		}
	}
	if got := crc32.ChecksumIEEE(masterBuf); got != wantMasterCRC {
		t.Fatalf("master CRC %#x, want %#x", got, wantMasterCRC)
	}

	// Verify MBR + Primary & Backup GPT headers.
	if disk[510] != 0x55 || disk[511] != 0xAA || disk[446+4] != 0xEE {
		t.Fatal("invalid protective MBR")
	}
	for _, lba := range []uint64{1, totalSectors - 1} {
		hdr := append([]byte(nil), disk[lba*udifSectorSize:lba*udifSectorSize+92]...)
		if string(hdr[0:8]) != "EFI PART" {
			t.Fatalf("missing EFI PART at LBA %d", lba)
		}
		wantCRC := le.Uint32(hdr[16:20])
		hdr[16], hdr[17], hdr[18], hdr[19] = 0, 0, 0, 0
		if got := crc32.ChecksumIEEE(hdr); got != wantCRC {
			t.Fatalf("GPT header CRC at LBA %d: %#x, want %#x", lba, got, wantCRC)
		}
	}
	return disk
}

func writeMacAppFixture(t *testing.T) (appDir, bundleDir string) {
	t.Helper()
	root := t.TempDir()
	appDir = filepath.Join(root, "project")
	bundleDir = filepath.Join(root, "Crychic.app")
	localesDir := filepath.Join(root, "locales")
	writeFiles(t, localesDir, map[string]string{
		"en.yaml": "appName: Crychic\n",
	})
	writeFiles(t, appDir, map[string]string{
		"nsgo.yaml": "name: Crychic\nid: crychic.moe\nversion: 1.2.3\ni18n:\n  dir: ../locales\n  source: en\nmacos:\n  dmg_icon: icon.png\n",
	})
	icon := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for y := range 64 {
		for x := range 64 {
			icon.SetNRGBA(x, y, color.NRGBA{R: 0x33, G: 0x66, B: 0x99, A: 0xff})
		}
	}
	var iconPNG bytes.Buffer
	if err := png.Encode(&iconPNG, icon); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "icon.png"), iconPNG.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	writeFiles(t, bundleDir, map[string]string{
		"Contents/Info.plist":                              "<?xml version=\"1.0\"?><plist version=\"1.0\"><dict><key>CFBundleName</key><string>Crychic</string></dict></plist>\n",
		"Contents/MacOS/Crychic":                           "#!/bin/sh\necho hi\n",
		"Contents/_CodeSignature/CodeResources":            "<plist>signature-seal</plist>\n",
		"Contents/Frameworks/Foo.framework/Versions/A/Foo": "dylib-bytes",
	})
	if err := os.Chmod(filepath.Join(bundleDir, "Contents/MacOS/Crychic"), 0o755); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		fw := filepath.Join(bundleDir, "Contents/Frameworks/Foo.framework")
		if err := os.Symlink("A", filepath.Join(fw, "Versions/Current")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("Versions/Current/Foo", filepath.Join(fw, "Foo")); err != nil {
			t.Fatal(err)
		}
	}
	return appDir, bundleDir
}

func TestPackageCommandMacDMG(t *testing.T) {
	appDir, bundleDir := writeMacAppFixture(t)
	t.Setenv("SOURCE_DATE_EPOCH", "1700000000")

	// Keep -from read-only to verify packaging never writes to or modifies the bundle.
	if runtime.GOOS != "windows" {
		if err := os.Chmod(filepath.Join(bundleDir, "Contents/_CodeSignature/CodeResources"), 0o444); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(bundleDir, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_ = os.Chmod(bundleDir, 0o755)
			_ = os.Chmod(filepath.Join(bundleDir, "Contents/_CodeSignature/CodeResources"), 0o644)
		})
	}

	outPath := filepath.Join(t.TempDir(), "out", "crychic.dmg")
	fs := flag.NewFlagSet("package", flag.ContinueOnError)
	o := bindPackageFlags(fs)
	if err := fs.Parse([]string{
		"-target", "macos_arm64",
		"-from", bundleDir,
		"-version", "2.0.0",
		"-o", outPath,
	}); err != nil {
		t.Fatal(err)
	}
	got, err := packageCommand(t.Context(), appDir, o)
	if err != nil {
		t.Fatal(err)
	}
	if got != outPath {
		t.Fatalf("got path %q, want %q", got, outPath)
	}

	dmgBytes, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	disk := verifyAndDecompressUDZO(t, dmgBytes)

	// Extract HFS+ partition and verify .DS_Store alias matches exact HFS+ CNIDs.
	hfs := disk[udifHFSStartSector*udifSectorSize:]
	be := binary.BigEndian
	if string(hfs[1024:1026]) != "H+" {
		t.Fatal("extracted partition is not HFS+")
	}
	catStart := be.Uint32(hfs[1024+272+16 : 1024+272+20])
	catBlocks := be.Uint32(hfs[1024+272+20 : 1024+272+24])
	catData := hfs[uint64(catStart)*hfsBlockSize : uint64(catStart+catBlocks)*hfsBlockSize]
	firstLeaf := be.Uint32(catData[24:28])

	var rootFinderFlags, bgDirFinderFlags uint16
	var bgDirCNID, bgFileCNID uint32
	var dsStoreBytes, bgTIFFBytes, volIconBytes []byte
	for nodeNum := firstLeaf; nodeNum != 0; {
		node := catData[int(nodeNum)*hfsCatalogNodeSize : int(nodeNum+1)*hfsCatalogNodeSize]
		numRecs := int(be.Uint16(node[10:12]))
		for i := range numRecs {
			off := int(be.Uint16(node[hfsCatalogNodeSize-2*(i+1):]))
			keyLen := int(be.Uint16(node[off : off+2]))
			parentID := be.Uint32(node[off+2 : off+6])
			nameLen := int(be.Uint16(node[off+6 : off+8]))
			nameU16 := make([]uint16, nameLen)
			for j := range nameLen {
				nameU16[j] = be.Uint16(node[off+8+2*j:])
			}
			name := string(utf16.Decode(nameU16))
			rec := node[off+2+keyLen:]
			switch be.Uint16(rec[0:2]) {
			case hfsFolderRecord:
				cnid := be.Uint32(rec[8:12])
				ff := be.Uint16(rec[56:58])
				if cnid == hfsRootFolderID {
					rootFinderFlags = ff
				}
				if parentID == hfsRootFolderID && name == ".background" {
					bgDirCNID = cnid
					bgDirFinderFlags = ff
				}
			case hfsFileRecord:
				cnid := be.Uint32(rec[8:12])
				size := be.Uint64(rec[88:96])
				startBlk := be.Uint32(rec[88+16 : 88+20])
				content := hfs[uint64(startBlk)*hfsBlockSize : uint64(startBlk)*hfsBlockSize+size]
				if parentID == bgDirCNID && name == "background.tiff" {
					bgFileCNID = cnid
					bgTIFFBytes = content
				}
				if parentID == hfsRootFolderID && name == ".DS_Store" {
					dsStoreBytes = content
				}
				if parentID == hfsRootFolderID && name == ".VolumeIcon.icns" {
					volIconBytes = content
				}
			}
		}
		nodeNum = be.Uint32(node[0:4])
	}

	if rootFinderFlags&finderHasCustomIcon == 0 {
		t.Fatalf("root folder missing finderHasCustomIcon flag: %#x", rootFinderFlags)
	}
	if bgDirFinderFlags&finderIsInvisible == 0 {
		t.Fatalf(".background missing finderIsInvisible flag: %#x", bgDirFinderFlags)
	}
	if bgDirCNID == 0 || bgFileCNID == 0 {
		t.Fatalf("missing .background (%d) or background.tiff (%d)", bgDirCNID, bgFileCNID)
	}
	if len(volIconBytes) < 8 || string(volIconBytes[:4]) != "icns" {
		t.Fatalf("missing or invalid .VolumeIcon.icns (%d bytes)", len(volIconBytes))
	}
	if pages := decodeTestTIFF(t, bgTIFFBytes); len(pages) != 2 {
		t.Fatalf("background.tiff has %d pages, want 2", len(pages))
	}

	// Verify .DS_Store contains the exact alias pointing to bgDirCNID and bgFileCNID.
	wantAlias := macAlias(macAliasInfo{
		volume:        "Crychic",
		volumeCreated: toMacTime(time.Unix(1700000000, 0).UTC()),
		parentCNID:    bgDirCNID,
		parentName:    ".background",
		fileCNID:      bgFileCNID,
		fileCreated:   toMacTime(time.Unix(1700000000, 0).UTC()),
		fileName:      "background.tiff",
		path:          "/.background/background.tiff",
	})
	if !bytes.Contains(dsStoreBytes, wantAlias) {
		t.Fatal(".DS_Store does not contain the exact HFS+ alias for /.background/background.tiff")
	}

	// Verify reproducibility with SOURCE_DATE_EPOCH even when -from mtime changes.
	outPath2 := filepath.Join(t.TempDir(), "crychic2.dmg")
	later := time.Unix(1800000000, 0)
	if err := os.Chtimes(filepath.Join(bundleDir, "Contents/Info.plist"), later, later); err != nil {
		t.Fatal(err)
	}
	if _, err := packageCommand(t.Context(), appDir, &packageOptions{
		target: "macos_universal",
		from:   bundleDir,
		out:    outPath2,
	}); err != nil {
		t.Fatal(err)
	}
	dmgBytes2, err := os.ReadFile(outPath2)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(dmgBytes, dmgBytes2) {
		t.Fatal("DMG outputs with identical SOURCE_DATE_EPOCH differ")
	}

	// Verify default output filename for macos_x64 and macos_universal.
	wd := t.TempDir()
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(wd); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })
	gotDefault, err := packageCommand(t.Context(), appDir, &packageOptions{
		target: "macos_x64",
		from:   bundleDir,
	})
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(gotDefault) != "crychic-1.2.3-macos-x64.dmg" {
		t.Fatalf("default DMG name = %q, want crychic-1.2.3-macos-x64.dmg", filepath.Base(gotDefault))
	}
}

func TestPackageCommandMacDMGValidation(t *testing.T) {
	appDir, bundleDir := writeMacAppFixture(t)
	notAppDir := filepath.Join(t.TempDir(), "plaindir")
	if err := os.MkdirAll(notAppDir, 0o755); err != nil {
		t.Fatal(err)
	}
	emptyApp := filepath.Join(t.TempDir(), "Broken.app")
	if err := os.MkdirAll(emptyApp, 0o755); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		opts packageOptions
		want string
	}{
		{name: "exe flag on macOS", opts: packageOptions{target: "macos_arm64", from: bundleDir, exe: "Crychic"}, want: "-exe applies only to Windows"},
		{name: "from not .app", opts: packageOptions{target: "macos_arm64", from: notAppDir}, want: "must be a macOS .app bundle"},
		{name: "missing Info.plist", opts: packageOptions{target: "macos_x64", from: emptyApp}, want: "missing Contents/Info.plist"},
		{name: "output inside from", opts: packageOptions{target: "macos_universal", from: bundleDir, out: filepath.Join(bundleDir, "out.dmg")}, want: "cannot be inside -from"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := packageCommand(t.Context(), appDir, &tc.opts)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got err %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestPackageCommandMacDMGCustomBackground(t *testing.T) {
	writePNG := func(path string, w, h int, c color.NRGBA) {
		t.Helper()
		img := image.NewNRGBA(image.Rect(0, 0, w, h))
		for y := range h {
			for x := range w {
				img.SetNRGBA(x, y, c)
			}
		}
		var b bytes.Buffer
		if err := png.Encode(&b, img); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("1x PNG only", func(t *testing.T) {
		appDir, bundleDir := writeMacAppFixture(t)
		writePNG(filepath.Join(appDir, "bg.png"), 400, 300, color.NRGBA{R: 0xee, G: 0xdd, B: 0xcc, A: 0xff})
		cfg := filepath.Join(appDir, "nsgo.yaml")
		raw, err := os.ReadFile(cfg)
		if err != nil {
			t.Fatal(err)
		}
		raw = append(raw, []byte("  dmg_background: bg.png\n")...)
		if err := os.WriteFile(cfg, raw, 0o644); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(t.TempDir(), "custom1x.dmg")
		if _, err := packageCommand(t.Context(), appDir, &packageOptions{
			target: "macos_arm64",
			from:   bundleDir,
			out:    out,
		}); err != nil {
			t.Fatal(err)
		}
		dmgBytes, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		disk := verifyAndDecompressUDZO(t, dmgBytes)
		if !bytes.Contains(disk, []byte("/.background/background.png")) {
			t.Fatal("expected /.background/background.png alias in .DS_Store")
		}
	})

	t.Run("1x and 2x HiDPI TIFF", func(t *testing.T) {
		appDir, bundleDir := writeMacAppFixture(t)
		writePNG(filepath.Join(appDir, "bg.png"), 320, 200, color.NRGBA{R: 0x10, G: 0x20, B: 0x30, A: 0xff})
		writePNG(filepath.Join(appDir, "bg@2x.png"), 640, 400, color.NRGBA{R: 0x10, G: 0x20, B: 0x30, A: 0xff})
		cfg := filepath.Join(appDir, "nsgo.yaml")
		raw, err := os.ReadFile(cfg)
		if err != nil {
			t.Fatal(err)
		}
		raw = append(raw, []byte("  dmg_background: bg.png\n")...)
		if err := os.WriteFile(cfg, raw, 0o644); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(t.TempDir(), "custom2x.dmg")
		if _, err := packageCommand(t.Context(), appDir, &packageOptions{
			target: "macos_arm64",
			from:   bundleDir,
			out:    out,
		}); err != nil {
			t.Fatal(err)
		}
		dmgBytes, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		disk := verifyAndDecompressUDZO(t, dmgBytes)
		if !bytes.Contains(disk, []byte("/.background/background.tiff")) {
			t.Fatal("expected /.background/background.tiff alias in .DS_Store")
		}
	})
}

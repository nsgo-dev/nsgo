package main

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"

	"golang.org/x/text/unicode/norm"
)

// Pure-Go read-only HFS+ volume writer following Apple Technical Note TN1150.
// Every on-disk HFS+ integer is big-endian. Files are allocated contiguously,
// so the Extents Overflow B-tree stays empty and data forks stream directly
// from their source files when the UDIF writer reads the volume.

const (
	hfsSectorSize       = 512
	hfsBlockSize        = 4096
	hfsExtentsNodeSize  = 4096
	hfsCatalogNodeSize  = 8192
	hfsRootParentID     = 1
	hfsRootFolderID     = 2
	hfsFirstUserCNID    = 16
	hfsMaxNameUTF16     = 255
	hfsCatalogMaxKeyLen = 516 // 4 (parentID) + 2 (length) + 255*2 (unicode)
	hfsExtentsMaxKeyLen = 10
	hfsVolumeUnmounted  = 1 << 8
	hfsThreadExistsMask = 0x0002
	hfsCaseFolding      = 0xCF
	hfsBTBigKeys        = 0x0002
	hfsBTVarIndexKeys   = 0x0004
	hfsFolderRecord     = 0x0001
	hfsFileRecord       = 0x0002
	hfsFolderThread     = 0x0003
	hfsFileThread       = 0x0004
	hfsBTLeafNode       = -1
	hfsBTIndexNode      = 0
	hfsBTHeaderNode     = 1
	hfsBTMapNode        = 2
	finderIsInvisible   = 0x4000
	finderHasCustomIcon = 0x0400
	hfsModeIFDIR        = 0o040000
	hfsModeIFREG        = 0o100000
	hfsModeIFLNK        = 0o120000
	hfsSymLinkFileType  = "slnk"
	hfsSymLinkCreator   = "rhap"
)

type hfsNodeKind uint8

const (
	hfsKindDir hfsNodeKind = iota
	hfsKindFile
	hfsKindSymlink
)

type hfsEntry struct {
	cnid        uint32
	parentID    uint32
	name        string   // original name
	nameUTF16   []uint16 // HFS+ NFD UTF-16 code units
	kind        hfsNodeKind
	mode        uint16 // POSIX mode including file type bits
	finderFlags uint16
	createDate  uint32
	modDate     uint32
	size        uint64
	data        []byte // in-memory content (virtual files, symlinks)
	srcPath     string // disk path for streamed regular files
	startBlock  uint32
	blockCount  uint32
	children    []*hfsEntry
}

// hfsBuilder constructs an HFS+ directory tree in memory (without holding disk
// file contents) and compiles it into a streamable read-only hfsVolume.
type hfsBuilder struct {
	volumeName string
	volumeTime uint32
	root       *hfsEntry
	nextCNID   uint32
	nodes      []*hfsEntry
	fileCount  uint32
	dirCount   uint32 // excludes root folder, per TN1150
}

func newHFSBuilder(volumeName string, volumeTime time.Time) (*hfsBuilder, error) {
	u16, err := hfsEncodeName(volumeName)
	if err != nil {
		return nil, fmt.Errorf("volume name %q: %w", volumeName, err)
	}
	if len(u16) == 0 {
		return nil, errors.New("volume name must not be empty")
	}
	mt := toMacTime(volumeTime)
	root := &hfsEntry{
		cnid:       hfsRootFolderID,
		parentID:   hfsRootParentID,
		name:       volumeName,
		nameUTF16:  u16,
		kind:       hfsKindDir,
		mode:       hfsModeIFDIR | 0o755,
		createDate: mt,
		modDate:    mt,
	}
	return &hfsBuilder{
		volumeName: volumeName,
		volumeTime: mt,
		root:       root,
		nextCNID:   hfsFirstUserCNID,
		nodes:      []*hfsEntry{root},
	}, nil
}

func (b *hfsBuilder) addChild(parent *hfsEntry, e *hfsEntry) (*hfsEntry, error) {
	if parent.kind != hfsKindDir {
		return nil, fmt.Errorf("cannot add %q under non-directory %q", e.name, parent.name)
	}
	u16, err := hfsEncodeName(e.name)
	if err != nil {
		return nil, fmt.Errorf("entry %q: %w", e.name, err)
	}
	if len(u16) == 0 {
		return nil, errors.New("entry name must not be empty")
	}
	e.cnid = b.nextCNID
	b.nextCNID++
	e.parentID = parent.cnid
	e.nameUTF16 = u16
	parent.children = append(parent.children, e)
	b.nodes = append(b.nodes, e)
	if e.kind == hfsKindDir {
		b.dirCount++
	} else {
		b.fileCount++
	}
	return e, nil
}

func (b *hfsBuilder) addDir(parent *hfsEntry, name string, perm uint16, modTime time.Time, finderFlags uint16) (*hfsEntry, error) {
	mt := toMacTime(modTime)
	return b.addChild(parent, &hfsEntry{
		name:        name,
		kind:        hfsKindDir,
		mode:        hfsModeIFDIR | (perm & 0o7777),
		finderFlags: finderFlags,
		createDate:  mt,
		modDate:     mt,
	})
}

func (b *hfsBuilder) addMemoryFile(parent *hfsEntry, name string, data []byte, perm uint16, modTime time.Time, finderFlags uint16) (*hfsEntry, error) {
	mt := toMacTime(modTime)
	return b.addChild(parent, &hfsEntry{
		name:        name,
		kind:        hfsKindFile,
		mode:        hfsModeIFREG | (perm & 0o7777),
		finderFlags: finderFlags,
		createDate:  mt,
		modDate:     mt,
		size:        uint64(len(data)),
		data:        data,
	})
}

func (b *hfsBuilder) addDiskFile(parent *hfsEntry, name, srcPath string, size uint64, perm uint16, modTime time.Time, finderFlags uint16) (*hfsEntry, error) {
	mt := toMacTime(modTime)
	return b.addChild(parent, &hfsEntry{
		name:        name,
		kind:        hfsKindFile,
		mode:        hfsModeIFREG | (perm & 0o7777),
		finderFlags: finderFlags,
		createDate:  mt,
		modDate:     mt,
		size:        size,
		srcPath:     srcPath,
	})
}

func (b *hfsBuilder) addSymlink(parent *hfsEntry, name, target string, modTime time.Time) (*hfsEntry, error) {
	mt := toMacTime(modTime)
	data := []byte(target)
	return b.addChild(parent, &hfsEntry{
		name:       name,
		kind:       hfsKindSymlink,
		mode:       hfsModeIFLNK | 0o777,
		createDate: mt,
		modDate:    mt,
		size:       uint64(len(data)),
		data:       data,
	})
}

// hfsDataSegment maps a contiguous run of allocation blocks to either an
// in-memory buffer or a regular file on disk.
type hfsDataSegment struct {
	startBlock uint32
	blockCount uint32
	data       []byte
	srcPath    string
	fileSize   uint64
}

// hfsVolume is a compiled, read-only HFS+ volume ready to be streamed sector by
// sector into a disk image.
type hfsVolume struct {
	totalBlocks uint32
	segments    []hfsDataSegment
}

func (v *hfsVolume) totalBytes() uint64 {
	return uint64(v.totalBlocks) * hfsBlockSize
}

func (v *hfsVolume) totalSectors() uint64 {
	return v.totalBytes() / hfsSectorSize
}

// build compiles the tree into a valid read-only HFS+ volume layout.
func (b *hfsBuilder) build() (*hfsVolume, error) {
	// Check for case-insensitive filename collisions within each folder.
	for _, n := range b.nodes {
		if n.kind != hfsKindDir || len(n.children) < 2 {
			continue
		}
		sorted := slices.Clone(n.children)
		slices.SortFunc(sorted, func(x, y *hfsEntry) int {
			return hfsCompareUTF16(x.nameUTF16, y.nameUTF16)
		})
		for i := 1; i < len(sorted); i++ {
			if hfsCompareUTF16(sorted[i-1].nameUTF16, sorted[i].nameUTF16) == 0 {
				return nil, fmt.Errorf("case-insensitive filename collision in %q: %q and %q", n.name, sorted[i-1].name, sorted[i].name)
			}
		}
	}

	// Build empty Extents Overflow B-tree (1 node = 4096 bytes = 1 allocation block).
	extentsData := buildEmptyExtentsBTree()
	extentsBlocks := uint32(len(extentsData) / hfsBlockSize)

	// Count total data blocks needed by all non-empty files and symlinks.
	var dataBlocks uint32
	for _, n := range b.nodes {
		if n.kind == hfsKindDir || n.size == 0 {
			continue
		}
		bc := (n.size + hfsBlockSize - 1) / hfsBlockSize
		if uint64(dataBlocks)+bc > math.MaxUint32-1024 {
			return nil, errors.New("HFS+ volume exceeds maximum 4 KiB block count")
		}
		dataBlocks += uint32(bc)
	}

	// Build the Catalog B-tree once with provisional block numbers (0) to learn
	// its exact size, since catalog record sizes do not depend on block numbers.
	provisionalCatalog, err := b.buildCatalogBTree()
	if err != nil {
		return nil, err
	}
	catalogBlocks := uint32(len(provisionalCatalog) / hfsBlockSize)

	// Solve for allocation bitmap block count and total volume blocks:
	// Layout: [block 0: boot+VH] [alloc] [extents] [catalog] [file data...] [last block: alt VH]
	baseBlocks := uint32(1) + extentsBlocks + catalogBlocks + dataBlocks + 1
	allocBlocks := uint32(1)
	var totalBlocks uint32
	for {
		totalBlocks = baseBlocks + allocBlocks
		neededBytes := (uint64(totalBlocks) + 7) / 8
		needed := uint32((neededBytes + hfsBlockSize - 1) / hfsBlockSize)
		if needed == allocBlocks {
			break
		}
		allocBlocks = needed
	}

	allocStart := uint32(1)
	extentsStart := allocStart + allocBlocks
	catalogStart := extentsStart + extentsBlocks
	dataStart := catalogStart + catalogBlocks
	altVHBlock := totalBlocks - 1

	// Assign final contiguous block extents to every non-empty file/symlink.
	cursor := dataStart
	var dataSegs []hfsDataSegment
	for _, n := range b.nodes {
		if n.kind == hfsKindDir || n.size == 0 {
			continue
		}
		bc := uint32((n.size + hfsBlockSize - 1) / hfsBlockSize)
		n.startBlock = cursor
		n.blockCount = bc
		dataSegs = append(dataSegs, hfsDataSegment{
			startBlock: cursor,
			blockCount: bc,
			data:       n.data,
			srcPath:    n.srcPath,
			fileSize:   n.size,
		})
		cursor += bc
	}
	if cursor != altVHBlock {
		return nil, fmt.Errorf("internal HFS+ layout mismatch: cursor %d != altVH %d", cursor, altVHBlock)
	}

	// Build final Catalog B-tree with actual startBlock/blockCount values.
	catalogData, err := b.buildCatalogBTree()
	if err != nil {
		return nil, err
	}
	if uint32(len(catalogData)/hfsBlockSize) != catalogBlocks {
		return nil, errors.New("internal HFS+ catalog size changed after block assignment")
	}

	// Build Allocation Bitmap: all blocks [0..totalBlocks-1] are used.
	allocData := make([]byte, uint64(allocBlocks)*hfsBlockSize)
	for blk := uint32(0); blk < totalBlocks; blk++ {
		allocData[blk/8] |= 1 << (7 - (blk % 8))
	}

	// Build Primary & Alternate Volume Headers.
	vh := b.encodeVolumeHeader(totalBlocks, 0, allocStart, allocBlocks, extentsStart, extentsBlocks, catalogStart, catalogBlocks)
	block0 := make([]byte, hfsBlockSize)
	copy(block0[1024:1536], vh)
	lastBlock := make([]byte, hfsBlockSize)
	copy(lastBlock[hfsBlockSize-1024:hfsBlockSize-512], vh)

	segments := make([]hfsDataSegment, 0, 5+len(dataSegs))
	segments = append(segments,
		hfsDataSegment{startBlock: 0, blockCount: 1, data: block0},
		hfsDataSegment{startBlock: allocStart, blockCount: allocBlocks, data: allocData},
		hfsDataSegment{startBlock: extentsStart, blockCount: extentsBlocks, data: extentsData},
		hfsDataSegment{startBlock: catalogStart, blockCount: catalogBlocks, data: catalogData},
	)
	segments = append(segments, dataSegs...)
	segments = append(segments, hfsDataSegment{startBlock: altVHBlock, blockCount: 1, data: lastBlock})

	return &hfsVolume{
		totalBlocks: totalBlocks,
		segments:    segments,
	}, nil
}

func (b *hfsBuilder) encodeVolumeHeader(
	totalBlocks, freeBlocks uint32,
	allocStart, allocBlocks uint32,
	extentsStart, extentsBlocks uint32,
	catalogStart, catalogBlocks uint32,
) []byte {
	be := binary.BigEndian
	vh := make([]byte, 512)
	copy(vh[0:2], "H+")
	be.PutUint16(vh[2:4], 4)                  // version
	be.PutUint32(vh[4:8], hfsVolumeUnmounted) // attributes
	copy(vh[8:12], "10.0")                    // lastMountedVersion
	be.PutUint32(vh[12:16], 0)                // journalInfoBlock
	be.PutUint32(vh[16:20], b.volumeTime)     // createDate
	be.PutUint32(vh[20:24], b.volumeTime)     // modifyDate
	be.PutUint32(vh[24:28], 0)                // backupDate
	be.PutUint32(vh[28:32], b.volumeTime)     // checkedDate
	be.PutUint32(vh[32:36], b.fileCount)      // fileCount
	be.PutUint32(vh[36:40], b.dirCount)       // folderCount (excludes root)
	be.PutUint32(vh[40:44], hfsBlockSize)     // blockSize
	be.PutUint32(vh[44:48], totalBlocks)      // totalBlocks
	be.PutUint32(vh[48:52], freeBlocks)       // freeBlocks
	be.PutUint32(vh[52:56], 0)                // nextAllocation
	be.PutUint32(vh[56:60], 4*hfsBlockSize)   // rsrcClumpSize
	be.PutUint32(vh[60:64], 4*hfsBlockSize)   // dataClumpSize
	be.PutUint32(vh[64:68], b.nextCNID)       // nextCatalogID
	be.PutUint32(vh[68:72], 1)                // writeCount
	be.PutUint64(vh[72:80], 1)                // encodingsBitmap (MacRoman)

	// Deterministic non-zero 64-bit volume ID in finderInfo[6..7] (bytes 104..111).
	sum := sha256.Sum256([]byte(fmt.Sprintf("nsgo-hfs:%s:%d:%d", b.volumeName, b.volumeTime, totalBlocks)))
	vid := be.Uint64(sum[:8])
	if vid == 0 {
		vid = 1
	}
	be.PutUint64(vh[104:112], vid)

	putForkData(vh[112:192], uint64(allocBlocks)*hfsBlockSize, allocBlocks*hfsBlockSize, allocStart, allocBlocks)
	putForkData(vh[192:272], uint64(extentsBlocks)*hfsBlockSize, extentsBlocks*hfsBlockSize, extentsStart, extentsBlocks)
	putForkData(vh[272:352], uint64(catalogBlocks)*hfsBlockSize, catalogBlocks*hfsBlockSize, catalogStart, catalogBlocks)
	// attributesFile [352:432] and startupFile [432:512] remain all zeros.
	return vh
}

func putForkData(dst []byte, logicalSize uint64, clumpSize, startBlock, blockCount uint32) {
	be := binary.BigEndian
	be.PutUint64(dst[0:8], logicalSize)
	be.PutUint32(dst[8:12], clumpSize)
	be.PutUint32(dst[12:16], blockCount)
	if blockCount > 0 {
		be.PutUint32(dst[16:20], startBlock)
		be.PutUint32(dst[20:24], blockCount)
	}
}

// openReader returns a sequential reader that yields the exact volume bytes
// from byte 0 to totalBytes() without buffering disk file contents in memory.
func (v *hfsVolume) openReader() io.ReadCloser {
	return &hfsVolumeReader{vol: v}
}

type hfsVolumeReader struct {
	vol        *hfsVolume
	segIdx     int
	segPos     uint64
	curFile    *os.File
	curFileIdx int
}

func (r *hfsVolumeReader) Close() error {
	if r.curFile != nil {
		err := r.curFile.Close()
		r.curFile = nil
		return err
	}
	return nil
}

func (r *hfsVolumeReader) Read(p []byte) (int, error) {
	totalRead := 0
	for len(p) > 0 {
		if r.segIdx >= len(r.vol.segments) {
			if totalRead > 0 {
				return totalRead, nil
			}
			return 0, io.EOF
		}
		seg := &r.vol.segments[r.segIdx]
		segLen := uint64(seg.blockCount) * hfsBlockSize
		if r.segPos >= segLen {
			r.closeCurFile()
			r.segIdx++
			r.segPos = 0
			continue
		}
		avail := segLen - r.segPos
		want := min(uint64(len(p)), avail)
		if seg.srcPath == "" {
			// In-memory data followed by zero padding to the block boundary.
			dataLen := uint64(len(seg.data))
			if r.segPos < dataLen {
				n := min(dataLen-r.segPos, want)
				copy(p[:n], seg.data[r.segPos:r.segPos+n])
				r.segPos += n
				p = p[n:]
				totalRead += int(n)
			} else {
				clear(p[:want])
				r.segPos += want
				p = p[want:]
				totalRead += int(want)
			}
		} else {
			// Disk-backed file followed by zero padding to the block boundary.
			if r.segPos < seg.fileSize {
				if r.curFile == nil || r.curFileIdx != r.segIdx {
					r.closeCurFile()
					f, err := os.Open(seg.srcPath)
					if err != nil {
						return totalRead, err
					}
					r.curFile = f
					r.curFileIdx = r.segIdx
				}
				n := min(seg.fileSize-r.segPos, want)
				got, err := io.ReadFull(r.curFile, p[:n])
				r.segPos += uint64(got)
				p = p[got:]
				totalRead += got
				if err != nil {
					if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
						return totalRead, fmt.Errorf("file %q shrank during DMG creation", seg.srcPath)
					}
					return totalRead, err
				}
			} else {
				r.closeCurFile()
				clear(p[:want])
				r.segPos += want
				p = p[want:]
				totalRead += int(want)
			}
		}
	}
	return totalRead, nil
}

func (r *hfsVolumeReader) closeCurFile() {
	if r.curFile != nil {
		_ = r.curFile.Close()
		r.curFile = nil
	}
}

// --- Catalog & Extents B-Tree construction ---

type catalogRecord struct {
	parentID  uint32
	nameUTF16 []uint16
	keyBytes  []byte
	dataBytes []byte
}

func (b *hfsBuilder) buildCatalogBTree() ([]byte, error) {
	records := make([]catalogRecord, 0, len(b.nodes)*2)
	for _, n := range b.nodes {
		if n.kind == hfsKindDir {
			records = append(records,
				catalogRecord{
					parentID:  n.parentID,
					nameUTF16: n.nameUTF16,
					keyBytes:  encodeCatalogKey(n.parentID, n.nameUTF16),
					dataBytes: encodeCatalogFolder(n),
				},
				catalogRecord{
					parentID:  n.cnid,
					nameUTF16: nil,
					keyBytes:  encodeCatalogKey(n.cnid, nil),
					dataBytes: encodeCatalogThread(hfsFolderThread, n.parentID, n.nameUTF16),
				},
			)
		} else {
			records = append(records,
				catalogRecord{
					parentID:  n.parentID,
					nameUTF16: n.nameUTF16,
					keyBytes:  encodeCatalogKey(n.parentID, n.nameUTF16),
					dataBytes: encodeCatalogFile(n),
				},
				catalogRecord{
					parentID:  n.cnid,
					nameUTF16: nil,
					keyBytes:  encodeCatalogKey(n.cnid, nil),
					dataBytes: encodeCatalogThread(hfsFileThread, n.parentID, n.nameUTF16),
				},
			)
		}
	}

	slices.SortFunc(records, func(a, b catalogRecord) int {
		if a.parentID != b.parentID {
			if a.parentID < b.parentID {
				return -1
			}
			return 1
		}
		return hfsCompareUTF16(a.nameUTF16, b.nameUTF16)
	})

	const nodeSize = hfsCatalogNodeSize
	type packedNode struct {
		nodeNum  uint32
		firstKey []byte
		data     []byte
	}

	packLevel := func(recs [][]byte, firstKeys [][]byte, kind int8, height uint8, baseNodeNum uint32) ([]packedNode, error) {
		var nodes []packedNode
		var curRecs [][]byte
		var curFirstKey []byte
		curBytes := 14 // BTNodeDescriptor

		flush := func() {
			nodeNum := baseNodeNum + uint32(len(nodes))
			nodes = append(nodes, packedNode{
				nodeNum:  nodeNum,
				firstKey: curFirstKey,
				data:     encodeBTNode(nodeSize, kind, height, curRecs),
			})
			curRecs = nil
			curFirstKey = nil
			curBytes = 14
		}

		for i, r := range recs {
			if len(r)%2 != 0 {
				return nil, fmt.Errorf("internal: unaligned B-tree record (%d bytes)", len(r))
			}
			// Need room for record bytes plus (len(curRecs)+2) 2-byte offsets at end.
			if len(curRecs) > 0 && curBytes+len(r)+2*(len(curRecs)+2) > nodeSize {
				flush()
			}
			if curBytes+len(r)+2*(len(curRecs)+2) > nodeSize {
				return nil, fmt.Errorf("B-tree record of %d bytes exceeds node size %d", len(r), nodeSize)
			}
			if len(curRecs) == 0 {
				curFirstKey = firstKeys[i]
			}
			curRecs = append(curRecs, r)
			curBytes += len(r)
		}
		if len(curRecs) > 0 {
			flush()
		}

		// Link siblings via fLink / bLink.
		be := binary.BigEndian
		for i := range nodes {
			if i > 0 {
				be.PutUint32(nodes[i].data[4:8], nodes[i-1].nodeNum)
			}
			if i+1 < len(nodes) {
				be.PutUint32(nodes[i].data[0:4], nodes[i+1].nodeNum)
			}
		}
		return nodes, nil
	}

	leafRecs := make([][]byte, len(records))
	leafKeys := make([][]byte, len(records))
	for i, r := range records {
		rec := make([]byte, len(r.keyBytes)+len(r.dataBytes))
		copy(rec, r.keyBytes)
		copy(rec[len(r.keyBytes):], r.dataBytes)
		leafRecs[i] = rec
		leafKeys[i] = r.keyBytes
	}

	// Node 0 is the Header Node; leaves start at node 1.
	nextNode := uint32(1)
	leaves, err := packLevel(leafRecs, leafKeys, hfsBTLeafNode, 1, nextNode)
	if err != nil {
		return nil, err
	}
	nextNode += uint32(len(leaves))

	allNodes := append([][]byte(nil), make([]byte, nodeSize)) // placeholder for header node 0
	for _, n := range leaves {
		allNodes = append(allNodes, n.data)
	}

	firstLeaf := leaves[0].nodeNum
	lastLeaf := leaves[len(leaves)-1].nodeNum
	curLevel := leaves
	depth := uint16(1)

	for len(curLevel) > 1 {
		depth++
		idxRecs := make([][]byte, len(curLevel))
		idxKeys := make([][]byte, len(curLevel))
		for i, child := range curLevel {
			rec := make([]byte, len(child.firstKey)+4)
			copy(rec, child.firstKey)
			binary.BigEndian.PutUint32(rec[len(child.firstKey):], child.nodeNum)
			idxRecs[i] = rec
			idxKeys[i] = child.firstKey
		}
		levelNodes, err := packLevel(idxRecs, idxKeys, hfsBTIndexNode, uint8(depth), nextNode)
		if err != nil {
			return nil, err
		}
		nextNode += uint32(len(levelNodes))
		for _, n := range levelNodes {
			allNodes = append(allNodes, n.data)
		}
		curLevel = levelNodes
	}
	rootNode := curLevel[0].nodeNum

	// If totalNodes exceeds the map bits in Header Node 0, append chained Map Nodes.
	headerMapBytes := nodeSize - 256
	mapNodeBytes := nodeSize - 18 // 14 header + 4 offsets (record 0 + free offset)
	totalNodes := uint32(len(allNodes))
	var mapNodeNums []uint32
	for {
		capacity := uint64(headerMapBytes)*8 + uint64(len(mapNodeNums))*uint64(mapNodeBytes)*8
		if uint64(totalNodes) <= capacity {
			break
		}
		mapNodeNums = append(mapNodeNums, totalNodes)
		totalNodes++
		allNodes = append(allNodes, make([]byte, nodeSize))
	}

	// Populate Header Node 0 and any chained Map Nodes.
	allNodes[0] = encodeBTHeaderNode(
		nodeSize,
		depth,
		rootNode,
		uint32(len(records)),
		firstLeaf,
		lastLeaf,
		hfsCatalogMaxKeyLen,
		totalNodes,
		hfsCaseFolding,
		hfsBTBigKeys|hfsBTVarIndexKeys,
		mapNodeNums,
	)
	for i, num := range mapNodeNums {
		var nextMap uint32
		if i+1 < len(mapNodeNums) {
			nextMap = mapNodeNums[i+1]
		}
		bitStart := uint32(headerMapBytes*8) + uint32(i)*uint32(mapNodeBytes*8)
		allNodes[num] = encodeBTMapNode(nodeSize, nextMap, bitStart, totalNodes)
	}

	out := make([]byte, 0, int(totalNodes)*nodeSize)
	for _, n := range allNodes {
		out = append(out, n...)
	}
	return out, nil
}

func buildEmptyExtentsBTree() []byte {
	return encodeBTHeaderNode(
		hfsExtentsNodeSize,
		0, 0, 0, 0, 0,
		hfsExtentsMaxKeyLen,
		1,
		0,
		hfsBTBigKeys,
		nil,
	)
}

func encodeBTNode(nodeSize int, kind int8, height uint8, records [][]byte) []byte {
	be := binary.BigEndian
	node := make([]byte, nodeSize)
	node[8] = byte(kind)
	node[9] = height
	be.PutUint16(node[10:12], uint16(len(records)))

	off := 14
	for i, r := range records {
		be.PutUint16(node[nodeSize-2*(i+1):], uint16(off))
		copy(node[off:], r)
		off += len(r)
	}
	// Free-space offset slot.
	be.PutUint16(node[nodeSize-2*(len(records)+1):], uint16(off))
	return node
}

func encodeBTHeaderNode(
	nodeSize int,
	treeDepth uint16,
	rootNode, leafRecords, firstLeaf, lastLeaf uint32,
	maxKeyLen uint16,
	totalNodes uint32,
	keyCompareType uint8,
	attributes uint32,
	mapNodeNums []uint32,
) []byte {
	be := binary.BigEndian
	headerRec := make([]byte, 106)
	be.PutUint16(headerRec[0:2], treeDepth)
	be.PutUint32(headerRec[2:6], rootNode)
	be.PutUint32(headerRec[6:10], leafRecords)
	be.PutUint32(headerRec[10:14], firstLeaf)
	be.PutUint32(headerRec[14:18], lastLeaf)
	be.PutUint16(headerRec[18:20], uint16(nodeSize))
	be.PutUint16(headerRec[20:22], maxKeyLen)
	be.PutUint32(headerRec[22:26], totalNodes)
	be.PutUint32(headerRec[26:30], 0) // freeNodes
	be.PutUint32(headerRec[32:36], uint32(nodeSize)*4)
	headerRec[36] = 0 // kHFSBTreeType
	headerRec[37] = keyCompareType
	be.PutUint32(headerRec[38:42], attributes)

	userDataRec := make([]byte, 128)
	mapRec := make([]byte, nodeSize-256)
	limit := min(totalNodes, uint32(len(mapRec)*8))
	for i := range limit {
		mapRec[i/8] |= 1 << (7 - (i % 8))
	}

	node := encodeBTNode(nodeSize, hfsBTHeaderNode, 0, [][]byte{headerRec, userDataRec, mapRec})
	if len(mapNodeNums) > 0 {
		be.PutUint32(node[0:4], mapNodeNums[0])
	}
	return node
}

func encodeBTMapNode(nodeSize int, nextMap, bitStart, totalNodes uint32) []byte {
	mapRec := make([]byte, nodeSize-18)
	for i := uint32(0); i < uint32(len(mapRec)*8) && bitStart+i < totalNodes; i++ {
		mapRec[i/8] |= 1 << (7 - (i % 8))
	}
	node := encodeBTNode(nodeSize, hfsBTMapNode, 0, [][]byte{mapRec})
	binary.BigEndian.PutUint32(node[0:4], nextMap)
	return node
}

func encodeCatalogKey(parentID uint32, name []uint16) []byte {
	be := binary.BigEndian
	keyLen := 6 + 2*len(name)
	buf := make([]byte, 2+keyLen)
	be.PutUint16(buf[0:2], uint16(keyLen))
	be.PutUint32(buf[2:6], parentID)
	be.PutUint16(buf[6:8], uint16(len(name)))
	for i, u := range name {
		be.PutUint16(buf[8+2*i:], u)
	}
	return buf
}

func encodeCatalogFolder(n *hfsEntry) []byte {
	be := binary.BigEndian
	rec := make([]byte, 88)
	be.PutUint16(rec[0:2], hfsFolderRecord)
	be.PutUint16(rec[2:4], 0)
	be.PutUint32(rec[4:8], uint32(len(n.children))) // valence
	be.PutUint32(rec[8:12], n.cnid)
	be.PutUint32(rec[12:16], n.createDate)
	be.PutUint32(rec[16:20], n.modDate)
	be.PutUint32(rec[20:24], n.modDate)
	be.PutUint32(rec[24:28], n.modDate)
	// HFSPlusBSDInfo at [32:48]: owner=0, group=0, adminFlags=0, ownerFlags=0, fileMode, special=0.
	be.PutUint16(rec[42:44], n.mode)
	// FolderInfo at [48:64]: finderFlags at offset 8 -> rec[56:58].
	be.PutUint16(rec[56:58], n.finderFlags)
	return rec
}

func encodeCatalogFile(n *hfsEntry) []byte {
	be := binary.BigEndian
	rec := make([]byte, 248)
	be.PutUint16(rec[0:2], hfsFileRecord)
	be.PutUint16(rec[2:4], hfsThreadExistsMask)
	be.PutUint32(rec[8:12], n.cnid)
	be.PutUint32(rec[12:16], n.createDate)
	be.PutUint32(rec[16:20], n.modDate)
	be.PutUint32(rec[20:24], n.modDate)
	be.PutUint32(rec[24:28], n.modDate)
	// HFSPlusBSDInfo at [32:48].
	be.PutUint16(rec[42:44], n.mode)
	// FileInfo at [48:64]: fileType [48:52], fileCreator [52:56], finderFlags [56:58].
	if n.kind == hfsKindSymlink {
		copy(rec[48:52], hfsSymLinkFileType)
		copy(rec[52:56], hfsSymLinkCreator)
	}
	be.PutUint16(rec[56:58], n.finderFlags)
	// Data fork at [88:168]; resource fork [168:248] stays zero.
	putForkData(rec[88:168], n.size, 0, n.startBlock, n.blockCount)
	return rec
}

func encodeCatalogThread(recordType uint16, parentID uint32, name []uint16) []byte {
	be := binary.BigEndian
	rec := make([]byte, 10+2*len(name))
	be.PutUint16(rec[0:2], recordType)
	be.PutUint32(rec[4:8], parentID)
	be.PutUint16(rec[8:10], uint16(len(name)))
	for i, u := range name {
		be.PutUint16(rec[10+2*i:], u)
	}
	return rec
}

// --- HFS+ Unicode NFD and FastUnicodeCompare ---

// hfsEncodeName converts a POSIX filename component to HFS+ NFD UTF-16 code
// units. Per TN1150, POSIX ':' maps to '/' on disk, and code points in
// 0x2000..0x2FFF, 0xF900..0xFAFF, and 0x2F800..0x2FAFF are not decomposed.
func hfsEncodeName(name string) ([]uint16, error) {
	if strings.ContainsRune(name, 0) {
		return nil, errors.New("contains NUL byte")
	}
	// Translate POSIX ':' to HFS+ '/'.
	name = strings.ReplaceAll(name, ":", "/")

	var out strings.Builder
	var chunk strings.Builder
	flushChunk := func() {
		if chunk.Len() > 0 {
			out.WriteString(norm.NFD.String(chunk.String()))
			chunk.Reset()
		}
	}
	for _, r := range name {
		if isHFSNonDecomposed(r) {
			flushChunk()
			out.WriteRune(r)
		} else {
			chunk.WriteRune(r)
		}
	}
	flushChunk()

	u16 := utf16.Encode([]rune(out.String()))
	if len(u16) > hfsMaxNameUTF16 {
		return nil, fmt.Errorf("exceeds HFS+ 255 UTF-16 code unit limit (%d)", len(u16))
	}
	return u16, nil
}

func isHFSNonDecomposed(r rune) bool {
	return (r >= 0x2000 && r <= 0x2FFF) ||
		(r >= 0xF900 && r <= 0xFAFF) ||
		(r >= 0x2F800 && r <= 0x2FAFF)
}

// hfsCompareUTF16 orders two HFS+ NFD UTF-16 names using Apple's case-folding
// FastUnicodeCompare rules (kHFSCaseFolding = 0xCF).
func hfsCompareUTF16(a, b []uint16) int {
	ia, ib := 0, 0
	for {
		var ca, cb uint16
		for ia < len(a) {
			ca = hfsLowerUTF16(a[ia])
			ia++
			if ca != 0 {
				break
			}
		}
		for ib < len(b) {
			cb = hfsLowerUTF16(b[ib])
			ib++
			if cb != 0 {
				break
			}
		}
		if ca == 0 && cb == 0 {
			return 0
		}
		if ca != cb {
			if ca < cb {
				return -1
			}
			return 1
		}
	}
}

// hfsLowerUTF16 maps a UTF-16 code unit according to HFS+ FastUnicodeCompare:
// default-ignorable characters return 0 (skipped), ASCII and BMP uppercase
// letters fold to lowercase, and all other code units stay as-is.
func hfsLowerUTF16(c uint16) uint16 {
	if c < 0x80 {
		if c >= 'A' && c <= 'Z' {
			return c + ('a' - 'A')
		}
		return c
	}
	// TN1150 default-ignorable code units mapped to 0 in gLowerCaseTable.
	switch {
	case c == 0x00AD,
		c >= 0x200C && c <= 0x200F,
		c >= 0x202A && c <= 0x202E,
		c >= 0x206A && c <= 0x206F,
		c == 0xFEFF:
		return 0
	}
	// Surrogates are not case-folded by BMP FastUnicodeCompare.
	if c >= 0xD800 && c <= 0xDFFF {
		return c
	}
	if low := unicode.ToLower(rune(c)); low <= 0xFFFF {
		return uint16(low)
	}
	return c
}

func toMacTime(t time.Time) uint32 {
	if t.IsZero() {
		return 0
	}
	sec := t.Unix() + macEpoch
	if sec < 0 {
		return 0
	}
	if sec > math.MaxUint32 {
		return math.MaxUint32
	}
	return uint32(sec)
}

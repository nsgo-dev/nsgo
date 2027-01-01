package macpkg

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"io"
	"os"
	"slices"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/bom"
)

var be = binary.BigEndian

// posixSum is the checksum of POSIX's cksum, which bills of materials hold.
type posixSum struct {
	crc uint32
	n   int64
}

var posixTable = func() (t [256]uint32) {
	for i := range t {
		c := uint32(i) << 24
		for range 8 {
			if c&(1<<31) != 0 {
				c = c<<1 ^ 0x04c11db7
			} else {
				c <<= 1
			}
		}
		t[i] = c
	}
	return t
}()

func (s *posixSum) Write(p []byte) (int, error) {
	for _, b := range p {
		s.crc = s.crc<<8 ^ posixTable[byte(s.crc>>24)^b]
	}
	s.n += int64(len(p))
	return len(p), nil
}

func (s *posixSum) sum() uint32 {
	crc := s.crc
	for n := s.n; n != 0; n >>= 8 {
		crc = crc<<8 ^ posixTable[byte(crc>>24)^byte(n)]
	}
	return ^crc
}

// slice is a Mach-O file's code for one architecture.
type slice struct{ cpu, subtype, size, sum uint32 }

const (
	magic64   = 0xfeedfacf
	magicFat  = 0xcafebabe
	cpuX86    = 0x01000007
	cpuARM    = 0x0100000c
	cpuLibBit = 0x80000000
)

// readSlices are file's architectures none when it is no Mach-O file.
func readSlices(file string) ([]slice, error) {
	var slices []slice
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	head := make([]byte, 4096)
	n, err := io.ReadFull(f, head)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return nil, err
	}
	head = head[:n]
	add := func(offset, size int64) error {
		var h [12]byte
		if _, err := f.ReadAt(h[:], offset); err != nil || binary.LittleEndian.Uint32(h[:]) != magic64 {
			return nil
		}
		var sum posixSum
		if _, err := io.Copy(&sum, io.NewSectionReader(f, offset, size)); err != nil {
			return err
		}
		le := binary.LittleEndian
		slices = append(slices, slice{le.Uint32(h[4:]), le.Uint32(h[8:]) &^ cpuLibBit, uint32(size), sum.sum()})
		return nil
	}
	if len(head) >= 8 && be.Uint32(head) == magicFat {
		// A Java class starts with the same bytes, and a version above any count of architectures.
		count := int(be.Uint32(head[4:]))
		for i := 0; count <= 8 && i < count && 28+20*i <= len(head); i++ {
			arch := head[8+20*i:]
			if err := add(int64(be.Uint32(arch[8:])), int64(be.Uint32(arch[12:]))); err != nil {
				return nil, err
			}
		}
		return slices, nil
	}
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	err = add(0, info.Size())
	return slices, err
}

// billOfMaterials is the package's list of what it installs, entries, which start with the folder they go to.
func billOfMaterials(entries []*entry) []byte {
	s := &bom.Store{}
	info := s.Add(nil)
	s.Name("BomInfo", info)

	type path struct {
		*entry
		pair   bom.Entry
		record uint32
	}
	paths := make([]path, len(entries))
	totals := map[uint32]uint64{}
	for i, e := range entries {
		record := s.Add(e.record())
		paths[i] = path{entry: e, record: record, pair: bom.Entry{
			Key:   s.Add(append(append(be.AppendUint32(nil, uint32(e.parent)), e.name...), 0)),
			Value: s.Add(be.AppendUint32(be.AppendUint32(nil, uint32(e.id)), record)),
		}}
		if len(e.slices) == 0 {
			totals[0] += uint64(e.size)
		}
		for _, a := range e.slices {
			totals[a.cpu] += uint64(a.size)
		}
	}
	data := be.AppendUint32(nil, 1)
	data = be.AppendUint32(data, uint32(len(entries)+1))
	var cpus []uint32
	for _, cpu := range []uint32{0, cpuX86, cpuARM} {
		if cpu == 0 || totals[cpu] > 0 {
			cpus = append(cpus, cpu)
		}
	}
	data = be.AppendUint32(data, uint32(len(cpus)))
	for _, cpu := range cpus {
		for _, v := range []uint32{cpu, 0, uint32(totals[cpu]), 0} {
			data = be.AppendUint32(data, v)
		}
	}
	s.Set(info, data)

	slices.SortFunc(paths, func(a, b path) int {
		return cmp.Or(cmp.Compare(a.parent, b.parent), cmp.Compare(a.name, b.name))
	})
	pairs := make([]bom.Entry, len(paths))
	for i, p := range paths {
		pairs[i] = p.pair
	}
	s.Name("Paths", s.Tree(4096, pairs))

	// The other paths of each file that has several, which is none: a tree without entries for each.
	links := make([]bom.Entry, len(entries))
	slices.SortFunc(paths, func(a, b path) int { return cmp.Compare(a.record, b.record) })
	for i, p := range paths {
		links[i] = bom.Entry{
			Key:   s.Add(be.AppendUint32(nil, p.record)),
			Value: s.Add(be.AppendUint32(nil, s.Tree(64, nil))),
		}
	}
	s.Name("HLIndex", s.Tree(4096, links))
	views := be.AppendUint32(nil, 1)
	views = be.AppendUint32(views, s.Tree(128, nil))
	s.Name("VIndex", s.Add(append(views, 0, 0, 0, 0, 0)))
	s.Name("Size64", s.Tree(4096, nil))
	return s.Bytes()
}

// record is what the bill says of e.
func (e *entry) record() []byte {
	const (
		anyArch = 0x000f
		thin    = 0x1000
		fat     = 0x2000
	)
	var b bytes.Buffer
	put := func(values ...any) {
		for _, v := range values {
			binary.Write(&b, be, v)
		}
	}
	if e.id == 1 {
		put(uint8(2), uint8(1), uint16(0), uint16(0), uint32(0), uint32(0), uint32(0), uint32(0), uint8(1), uint32(0), uint32(0))
		return b.Bytes()
	}
	kind, arch := uint8(1), uint16(anyArch)
	switch {
	case e.mode&typeMask == typeDir:
		kind = 2
	case e.mode&typeMask == typeLink:
		kind = 3
	case len(e.slices) == 1:
		arch = thin | anyArch
	case len(e.slices) > 1:
		arch = fat | anyArch
	}
	put(kind, uint8(1), arch, uint16(e.mode), uint32(0), uint32(0), uint32(e.modified), uint32(e.size), uint8(1), e.sum)
	switch {
	case kind == 2:
		put(uint32(0))
		return b.Bytes()
	case kind == 3:
		put(uint32(len(e.link)+1), []byte(e.link), uint8(0))
	case len(e.slices) > 0:
		put(uint8(1), uint32(len(e.slices)), e.slices)
	}
	put(uint64(0))
	return b.Bytes()
}

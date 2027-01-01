package codesign

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"slices"
)

const (
	loadSegment64     = 0x19
	loadCodeSignature = 0x1d
	loadVersionMin    = 0x24 // LC_VERSION_MIN_MACOSX, what older linkers write
	loadBuildVersion  = 0x32
	fileTypeExecute   = 2

	flagAdhoc   = 0x2
	flagRuntime = 0x10000

	execMainBinary    = 0x1
	execAllowUnsigned = 0x10
	execJIT           = 0x40

	// signatureAlignment is what the loader wants a signature to start at.
	signatureAlignment = 16
	// cmsReserve is the room a certificate's signature takes, its chain and timestamp included, which the code directory must know before the signature exists. codesign reserves as much.
	cmsReserve = 18000
)

// image is what signing reads from a Mach-O file's load commands.
type image struct {
	data              []byte
	linkedit          int // the offset of __LINKEDIT's load command
	signature         int // the offset of LC_CODE_SIGNATURE, or 0
	commandsEnd       int
	firstSection      uint64
	textOff, textSize uint64
	sdk               uint32
	infoPlist         []byte // __TEXT,__info_plist, which programs without a bundle carry
}

func parseImage(data []byte) (*image, error) {
	le := binary.LittleEndian
	if len(data) < 32 || le.Uint32(data) != machoMagic64 {
		return nil, errNotMachO
	}
	m := &image{data: data, firstSection: uint64(len(data))}
	damaged := errors.New("a damaged Mach-O load command")
	count, size := int(le.Uint32(data[16:])), int(le.Uint32(data[20:]))
	m.commandsEnd = 32 + size
	if size < 0 || m.commandsEnd > len(data) {
		return nil, damaged
	}
	p := 32
	for range count {
		if p+8 > m.commandsEnd {
			return nil, damaged
		}
		cmd, n := le.Uint32(data[p:]), int(le.Uint32(data[p+4:]))
		if n < 8 || p+n > m.commandsEnd {
			return nil, damaged
		}
		c := data[p : p+n]
		switch cmd {
		case loadSegment64:
			if n < 72 || 72+80*int(le.Uint32(c[64:])) > n {
				return nil, damaged
			}
			name := string(bytes.TrimRight(c[8:24], "\x00"))
			switch name {
			case "__LINKEDIT":
				m.linkedit = p
			case "__TEXT":
				m.textOff, m.textSize = le.Uint64(c[40:]), le.Uint64(c[48:])
			}
			for i := range int(le.Uint32(c[64:])) {
				s := c[72+80*i:]
				off, size := uint64(le.Uint32(s[48:])), le.Uint64(s[40:])
				if off == 0 || size == 0 {
					continue
				}
				m.firstSection = min(m.firstSection, off)
				if name == "__TEXT" && string(bytes.TrimRight(s[:16], "\x00")) == "__info_plist" {
					if off+size > uint64(len(data)) {
						return nil, damaged
					}
					m.infoPlist = data[off : off+size]
				}
			}
		case loadCodeSignature:
			if n < 16 {
				return nil, damaged
			}
			m.signature = p
		case loadVersionMin:
			if n < 16 {
				return nil, damaged
			}
			m.sdk = le.Uint32(c[12:])
		case loadBuildVersion:
			if n < 20 {
				return nil, damaged
			}
			m.sdk = le.Uint32(c[16:])
		}
		p += n
	}
	if m.linkedit == 0 {
		return nil, errors.New("a Mach-O file without __LINKEDIT cannot be signed")
	}
	return m, nil
}

// embedded is the signature m carries, or nil.
func (m *image) embedded() []byte {
	if m.signature == 0 {
		return nil
	}
	off, size := uint64(binary.LittleEndian.Uint32(m.data[m.signature+8:])), uint64(binary.LittleEndian.Uint32(m.data[m.signature+12:]))
	if off+size > uint64(len(m.data)) {
		return nil
	}
	return m.data[off : off+size]
}

// signImage returns the Mach-O file data signed with s, replacing a signature it carries.
func signImage(data []byte, s *seal) ([]byte, error) {
	m, err := parseImage(data)
	if err != nil {
		return nil, err
	}
	le := binary.LittleEndian
	linkeditOff := le.Uint64(data[m.linkedit+40:])
	linkeditEnd := linkeditOff + le.Uint64(data[m.linkedit+48:])
	if linkeditEnd > uint64(len(data)) {
		return nil, errors.New("a Mach-O file's __LINKEDIT lies outside it")
	}
	end := linkeditEnd
	if m.signature != 0 {
		end = uint64(le.Uint32(data[m.signature+8:]))
		if end < linkeditOff || end > linkeditEnd {
			return nil, errors.New("a Mach-O file's signature lies outside __LINKEDIT")
		}
	}
	limit := alignUp(end, signatureAlignment)
	if limit > math.MaxUint32 {
		return nil, errors.New("a Mach-O file over 4 GB cannot be signed")
	}
	out := make([]byte, limit)
	copy(out, data[:end])
	command := m.signature
	if command == 0 {
		command = m.commandsEnd
		if uint64(command+16) > m.firstSection {
			return nil, errors.New("no room for a signature's load command: link with more header padding")
		}
		le.PutUint32(out[command:], loadCodeSignature)
		le.PutUint32(out[command+4:], 16)
		le.PutUint32(out[16:], le.Uint32(out[16:])+1)
		le.PutUint32(out[20:], le.Uint32(out[20:])+16)
	}

	d := directory{seal: s, limit: limit, pageShift: 12, sdk: m.sdk, execOff: m.textOff, execSize: m.textSize}
	if le.Uint32(data[4:]) == cpuARM64 {
		d.pageShift = 14
	}
	if le.Uint32(data[12:]) == fileTypeExecute {
		d.execFlags = s.execFlags()
	}
	if s.infoPlist == nil {
		d.infoPlist = m.infoPlist
	}
	// The directory covers the load commands, which hold the signature's size, so that is settled first.
	// codesign sets aside eight bytes more than it fills, and its hashes cover that size.
	size := uint64(len(superBlob(s.blobs(make([]byte, d.size()), nil)))) + 8
	if s.identity != nil {
		size += cmsReserve
	}
	size = alignUp(size, signatureAlignment)
	le.PutUint32(out[command+8:], uint32(limit))
	le.PutUint32(out[command+12:], uint32(size))
	fileSize := limit + size - linkeditOff
	le.PutUint64(out[m.linkedit+48:], fileSize)
	le.PutUint64(out[m.linkedit+32:], alignUp(fileSize, 1<<sliceAlignment))

	cd := d.encode(out)
	signature, err := s.sign(cd)
	if err != nil {
		return nil, err
	}
	if uint64(len(signature)) > size {
		return nil, fmt.Errorf("the signature takes %d bytes, more than the %d set aside", len(signature), size)
	}
	out = append(out, signature...)
	return append(out, make([]byte, limit+size-uint64(len(out)))...), nil
}

// directory is a CodeDirectory: the hashes of a file's pages and of what its signature seals beside them.
type directory struct {
	*seal
	limit             uint64
	pageShift         uint8 // 0 hashes the whole file at once
	sdk               uint32
	execOff, execSize uint64
	execFlags         uint64
	infoPlist         []byte
	diskImage         []byte // a disk image's trailer, the slot only its signature has
}

// version is the oldest CodeDirectory version that holds what d has: 0x20400 added the executable segment, and 0x20500 the hardened runtime's version.
func (d *directory) version() (version uint32, header int) {
	switch {
	case d.diskImage != nil && d.team() == "":
		return 0x20100, 48
	case d.diskImage != nil:
		return 0x20200, 52
	case d.runtime:
		return 0x20500, 96
	}
	return 0x20400, 88
}

// special are the hashes of what the signature seals beside the file, the highest slot first.
func (d *directory) special() [][]byte {
	info := d.seal.infoPlist
	if info == nil {
		info = d.infoPlist
	}
	slots := [][]byte{info, d.requirements(), d.resources, nil, d.entitlementsBlob(), d.diskImage, d.entitlementsDERBlob()}
	for len(slots) > 0 && slots[len(slots)-1] == nil {
		slots = slots[:len(slots)-1]
	}
	out := make([][]byte, 0, len(slots))
	for _, slot := range slices.Backward(slots) {
		sum := make([]byte, sha256.Size)
		if slot != nil {
			h := sha256.Sum256(slot)
			copy(sum, h[:])
		}
		out = append(out, sum)
	}
	return out
}

func (d *directory) pages() int {
	if d.pageShift == 0 {
		return 1
	}
	return int(alignUp(d.limit, 1<<d.pageShift) >> d.pageShift)
}

func (d *directory) size() int {
	_, header := d.version()
	n := header + len(d.identifier) + 1 + sha256.Size*(len(d.special())+d.pages())
	if team := d.team(); team != "" {
		n += len(team) + 1
	}
	return n
}

func (d *directory) encode(file []byte) []byte {
	version, header := d.version()
	special, team := d.special(), d.team()
	identOff := header
	teamOff, hashOff := 0, identOff+len(d.identifier)+1
	if team != "" {
		teamOff = hashOff
		hashOff += len(team) + 1
	}
	hashOff += sha256.Size * len(special)
	var flags uint32
	if d.identity == nil {
		flags |= flagAdhoc
	}
	if d.runtime {
		flags |= flagRuntime
	}
	be := binary.BigEndian
	b := make([]byte, 0, d.size())
	for _, v := range []uint32{magicCodeDirectory, uint32(d.size()), version, flags, uint32(hashOff), uint32(identOff), uint32(len(special)), uint32(d.pages()), uint32(d.limit)} {
		b = be.AppendUint32(b, v)
	}
	b = append(b, sha256.Size, 2 /* SHA-256 */, 0, d.pageShift)
	b = be.AppendUint32(b, 0)
	b = be.AppendUint32(b, 0) // no scatter
	if version >= 0x20200 {
		b = be.AppendUint32(b, uint32(teamOff))
	}
	if version >= 0x20400 {
		b = be.AppendUint32(b, 0)
		b = be.AppendUint64(b, 0) // a 64-bit limit, for files over 4 GB
		b = be.AppendUint64(b, d.execOff)
		b = be.AppendUint64(b, d.execSize)
		b = be.AppendUint64(b, d.execFlags)
	}
	if version >= 0x20500 {
		b = be.AppendUint32(b, d.sdk)
		b = be.AppendUint32(b, 0)
	}
	b = append(append(b, d.identifier...), 0)
	if team != "" {
		b = append(append(b, team...), 0)
	}
	for _, h := range special {
		b = append(b, h...)
	}
	file = file[:d.limit]
	page := len(file)
	if d.pageShift != 0 {
		page = 1 << d.pageShift
	}
	for range d.pages() {
		n := min(page, len(file))
		h := sha256.Sum256(file[:n])
		b = append(b, h[:]...)
		file = file[n:]
	}
	return b
}

package codesign

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
)

const (
	fatMagic       = 0xcafebabe
	machoMagic64   = 0xfeedfacf
	cpuAMD64       = 0x01000007
	cpuARM64       = 0x0100000c
	sliceAlignment = 14 // 16 KiB, Apple silicon's page, which suits Intel's 4 KiB too
)

// slice is one architecture of a Mach-O file.
type slice struct {
	cpu, subtype uint32
	data         []byte
}

// readSlices splits a 64-bit Mach-O file, universal or not, into its architectures.
func readSlices(data []byte) ([]slice, error) {
	if len(data) < 32 {
		return nil, errNotMachO
	}
	if binary.LittleEndian.Uint32(data) == machoMagic64 {
		return []slice{{binary.LittleEndian.Uint32(data[4:]), binary.LittleEndian.Uint32(data[8:]), data}}, nil
	}
	if binary.BigEndian.Uint32(data) != fatMagic {
		return nil, errNotMachO
	}
	count := uint64(binary.BigEndian.Uint32(data[4:]))
	// A Java class file starts with the same magic, and its version reads as an impossible count.
	if count == 0 || count > 32 || 8+20*count > uint64(len(data)) {
		return nil, errNotMachO
	}
	var out []slice
	for i := range count {
		arch := data[8+20*i:]
		offset, size := uint64(binary.BigEndian.Uint32(arch[8:])), uint64(binary.BigEndian.Uint32(arch[12:]))
		if offset+size > uint64(len(data)) || size < 32 {
			return nil, errors.New("a universal file's architecture lies outside it")
		}
		s := data[offset : offset+size]
		if binary.LittleEndian.Uint32(s) != machoMagic64 {
			return nil, errors.New("a universal file holds something other than 64-bit Mach-O")
		}
		out = append(out, slice{binary.BigEndian.Uint32(arch), binary.BigEndian.Uint32(arch[4:]), s})
	}
	return out, nil
}

var errNotMachO = errors.New("not a 64-bit Mach-O file")

// joinSlices writes one architecture as it is, and several as a universal file, the arm64 ones last, as lipo orders them.
func joinSlices(slices_ []slice) ([]byte, error) {
	if len(slices_) == 1 {
		return slices_[0].data, nil
	}
	sorted := slices.Clone(slices_)
	slices.SortStableFunc(sorted, func(a, b slice) int { return cmp.Compare(a.cpu, b.cpu) })
	const align = 1 << sliceAlignment
	var out bytes.Buffer
	header := binary.BigEndian.AppendUint32(nil, fatMagic)
	header = binary.BigEndian.AppendUint32(header, uint32(len(sorted)))
	offset := uint64(align)
	for i, s := range sorted {
		if i > 0 && sorted[i-1].cpu == s.cpu && sorted[i-1].subtype == s.subtype {
			return nil, errors.New("two of the files have the same architecture")
		}
		if offset+uint64(len(s.data)) > math.MaxUint32 {
			return nil, errors.New("the universal file would exceed 4 GB")
		}
		for _, v := range []uint32{s.cpu, s.subtype, uint32(offset), uint32(len(s.data)), sliceAlignment} {
			header = binary.BigEndian.AppendUint32(header, v)
		}
		offset = alignUp(offset+uint64(len(s.data)), align)
	}
	out.Write(header)
	for _, s := range sorted {
		out.Write(make([]byte, alignUp(uint64(out.Len()), align)-uint64(out.Len())))
		out.Write(s.data)
	}
	return out.Bytes(), nil
}

func alignUp(n, align uint64) uint64 { return (n + align - 1) / align * align }

// Join writes the architectures of files to out as one universal file, as lipo -create does.
func Join(out string, files ...string) error {
	var all []slice
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		s, err := readSlices(data)
		if err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		all = append(all, s...)
	}
	if len(all) == 0 {
		return errors.New("no files to join")
	}
	data, err := joinSlices(all)
	if err != nil {
		return fmt.Errorf("%s: %w", out, err)
	}
	return replaceFile(out, data)
}

// Thin writes file's architecture arch, arm64 or x86_64, to out alone, as lipo -thin does.
func Thin(out, file, arch string) error {
	cpu, ok := map[string]uint32{"arm64": cpuARM64, "x86_64": cpuAMD64}[arch]
	if !ok {
		return fmt.Errorf("unknown architecture %q", arch)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	all, err := readSlices(data)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	for _, s := range all {
		// arm64e, subtype 2, is a different architecture to lipo and to the loader.
		if s.cpu == cpu && (cpu != cpuARM64 || s.subtype&0xff != 2) {
			return replaceFile(out, s.data)
		}
	}
	return fmt.Errorf("%s has no %s architecture", file, arch)
}

// replaceFile writes data over path through a new file, keeping its permissions: macOS caches a signature by inode and kills a program whose file changed in place.
func replaceFile(path string, data []byte) error {
	mode := os.FileMode(0o755)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".nsgo-sign-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

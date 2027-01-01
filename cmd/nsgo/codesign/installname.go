package codesign

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
)

// SetInstallName gives the library in file the name programs load it by, as install_name_tool -id does. Its signature no longer holds.
func SetInstallName(file, name string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	slices, err := readSlices(data)
	if err != nil {
		return err
	}
	for _, s := range slices {
		if err := setInstallName(s.data, name); err != nil {
			return err
		}
	}
	return replaceFile(file, data)
}

// setInstallName changes one architecture in place: its load commands may grow into the room the linker left before the first section.
func setInstallName(data []byte, name string) error {
	const (
		header    = 32
		lcSegment = 0x19
		lcIDDylib = 0x0d
	)
	le := binary.LittleEndian
	size := int(le.Uint32(data[20:]))
	if header+size > len(data) {
		return errNotMachO
	}
	room := len(data) - header
	at := -1
	for i, offset := uint32(0), header; i < le.Uint32(data[16:]); i++ {
		if offset+8 > header+size {
			return errNotMachO
		}
		length := int(le.Uint32(data[offset+4:]))
		if length < 8 || offset+length > header+size {
			return errNotMachO
		}
		command := data[offset : offset+length]
		switch le.Uint32(command) {
		case lcIDDylib:
			at = offset
		case lcSegment:
			if length < 72 {
				return errNotMachO
			}
			for section := 72; section+80 <= length; section += 80 {
				if start := int(le.Uint32(command[section+48:])); start > 0 {
					room = min(room, start-header)
				}
			}
		}
		offset += length
	}
	if at < 0 {
		return errors.New("it is no library")
	}
	old := int(le.Uint32(data[at+4:]))
	if old < 24 {
		return errNotMachO
	}
	length := (24 + len(name) + 1 + 7) &^ 7
	if size+length-old > room {
		return errors.New("its header has no room for the name")
	}
	rest := bytes.Clone(data[at+old : header+size])
	clear(data[at+24 : header+max(size, size+length-old)])
	copy(data[at+24:], name)
	copy(data[at+length:], rest)
	le.PutUint32(data[at+4:], uint32(length))
	le.PutUint32(data[at+8:], 24)
	le.PutUint32(data[20:], uint32(size+length-old))
	return nil
}

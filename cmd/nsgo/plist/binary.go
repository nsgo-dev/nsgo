package plist

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"time"
	"unicode/utf16"
)

const binaryMagic = "bplist00"

var errBinary = errors.New("a damaged binary property list")

// binaryReader reads the form of property list Xcode compiles Info.plist into: numbered objects, a table of their offsets and a trailer that says where the table is.
type binaryReader struct {
	data             []byte
	offsets          []byte
	offsetSize, refs int
	left             int // objects it may still read, against lists that hold themselves
}

func decodeBinary(data []byte) (any, error) {
	const trailer = 32
	if len(data) < len(binaryMagic)+trailer {
		return nil, errBinary
	}
	t := data[len(data)-trailer:]
	count, top, table := binary.BigEndian.Uint64(t[8:]), binary.BigEndian.Uint64(t[16:]), binary.BigEndian.Uint64(t[24:])
	r := &binaryReader{data: data[:len(data)-trailer], offsetSize: int(t[6]), refs: int(t[7]), left: 1 << 20}
	size := uint64(len(r.data))
	if r.offsetSize < 1 || r.offsetSize > 8 || r.refs < 1 || r.refs > 8 || table > size || count > (size-table)/uint64(r.offsetSize) {
		return nil, errBinary
	}
	r.offsets = r.data[table : table+count*uint64(r.offsetSize)]
	return r.object(top, 0)
}

func number(b []byte) (n uint64) {
	for _, c := range b {
		n = n<<8 | uint64(c)
	}
	return n
}

func (r *binaryReader) object(ref uint64, depth int) (any, error) {
	if r.left--; r.left < 0 || depth > 64 || ref >= uint64(len(r.offsets)/r.offsetSize) {
		return nil, errBinary
	}
	at := number(r.offsets[int(ref)*r.offsetSize:][:r.offsetSize])
	if at >= uint64(len(r.data)) {
		return nil, errBinary
	}
	marker, rest := r.data[at], r.data[at+1:]
	take := func(n uint64) ([]byte, error) {
		if n > uint64(len(rest)) {
			return nil, errBinary
		}
		b := rest[:n]
		rest = rest[n:]
		return b, nil
	}
	kind, low := marker>>4, uint64(marker&0x0f)
	switch kind {
	case 0x0:
		switch marker {
		case 0x08, 0x09:
			return marker == 0x09, nil
		}
		return nil, errBinary
	case 0x1, 0x2, 0x3:
		if low > 4 {
			return nil, errBinary
		}
		b, err := take(1 << low)
		if err != nil {
			return nil, err
		}
		n := number(b)
		switch {
		case kind == 0x1:
			return int64(n), nil
		case kind == 0x2 && len(b) == 4:
			return float64(math.Float32frombits(uint32(n))), nil
		case len(b) != 8:
			return nil, errBinary
		case kind == 0x2:
			return math.Float64frombits(n), nil
		}
		// A date, which Decode gives as an XML list writes it.
		seconds := math.Float64frombits(n)
		return time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC).Add(time.Duration(seconds * float64(time.Second))).Format(time.RFC3339), nil
	}
	if low == 0x0f {
		size, err := take(1)
		if err != nil || size[0]>>4 != 0x1 || size[0]&0x0f > 3 {
			return nil, errBinary
		}
		b, err := take(1 << (size[0] & 0x0f))
		if err != nil {
			return nil, err
		}
		if low = number(b); low > uint64(len(r.data)) {
			return nil, errBinary
		}
	}
	switch kind {
	case 0x4:
		b, err := take(low)
		return bytes.Clone(b), err
	case 0x5:
		b, err := take(low)
		return string(b), err
	case 0x6:
		b, err := take(2 * low)
		if err != nil {
			return nil, err
		}
		units := make([]uint16, low)
		for i := range units {
			units[i] = binary.BigEndian.Uint16(b[2*i:])
		}
		return string(utf16.Decode(units)), nil
	case 0xa:
		b, err := take(low * uint64(r.refs))
		if err != nil {
			return nil, err
		}
		var a []any
		for ; len(b) > 0; b = b[r.refs:] {
			v, err := r.object(number(b[:r.refs]), depth+1)
			if err != nil {
				return nil, err
			}
			a = append(a, v)
		}
		return a, nil
	case 0xd:
		keys, err := take(low * uint64(r.refs))
		if err != nil {
			return nil, err
		}
		values, err := take(low * uint64(r.refs))
		if err != nil {
			return nil, err
		}
		m := make(map[string]any, low)
		for ; len(keys) > 0; keys, values = keys[r.refs:], values[r.refs:] {
			k, err := r.object(number(keys[:r.refs]), depth+1)
			if err != nil {
				return nil, err
			}
			name, ok := k.(string)
			if !ok {
				return nil, errBinary
			}
			if m[name], err = r.object(number(values[:r.refs]), depth+1); err != nil {
				return nil, err
			}
		}
		return m, nil
	}
	return nil, errBinary
}

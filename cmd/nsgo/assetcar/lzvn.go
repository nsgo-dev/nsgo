package assetcar

import "encoding/binary"

// compress packs data as an LZFSE stream, in one block of its simpler coder, LZVN. Apple's decoder refuses a stream of several such blocks, so data stays within a few megabytes.
func compress(data []byte) []byte {
	var out []byte
	if packed := lzvn(data); len(packed) < len(data) {
		out = append(out, "bvxn"...)
		out = binary.LittleEndian.AppendUint32(out, uint32(len(data)))
		out = binary.LittleEndian.AppendUint32(out, uint32(len(packed)))
		out = append(out, packed...)
	} else if len(data) > 0 {
		out = append(out, "bvx-"...)
		out = binary.LittleEndian.AppendUint32(out, uint32(len(data)))
		out = append(out, data...)
	}
	return append(out, "bvx$"...)
}

// lzvn codes data as literals and copies of what came up to 64 KiB before.
//
// An operation is up to 3 literals and a copy of 3 or more bytes, whose distance is that of the copy before, or under 1536, 16384 or 65536, each form with room for fewer copied bytes the more literals it has; others hold literals alone or lengthen a copy.
func lzvn(data []byte) []byte {
	const (
		bits    = 15
		longest = 1<<16 - 1
	)
	var table [1 << bits]int32
	for i := range table {
		table[i] = -1
	}
	word := func(i int) uint32 { return binary.LittleEndian.Uint32(data[i:]) }
	hash := func(i int) uint32 { return word(i) * 2654435761 >> (32 - bits) }
	out := make([]byte, 0, len(data)/4)
	pending, last := 0, 0 // the first literal not written, and the last copy's distance
	match := func(i, from int) int {
		n := 4
		for i+n < len(data) && data[i+n] == data[from+n] {
			n++
		}
		return n
	}
	for i := 0; i+4 <= len(data); {
		from := -1
		if last > 0 && i >= last && word(i-last) == word(i) {
			from = i - last
		}
		h := hash(i)
		if c := int(table[h]); from < 0 && c >= 0 && i-c <= longest && word(c) == word(i) {
			from = c
		}
		table[h] = int32(i)
		if from < 0 {
			i++
			continue
		}
		n := match(i, from)
		out = appendCopy(out, data[pending:i], i-from, n, last)
		last = i - from
		for at := i + 1; at < i+n && at+4 <= len(data); at += 1 + n/64 {
			table[hash(at)] = int32(at)
		}
		i += n
		pending = i
	}
	out = appendLiterals(out, data[pending:])
	return append(out, 6, 0, 0, 0, 0, 0, 0, 0)
}

// appendLiterals writes all of literals.
func appendLiterals(out, literals []byte) []byte {
	for len(literals) > 0 {
		n := min(len(literals), 271)
		if n >= 16 {
			out = append(out, 0xe0, byte(n-16))
		} else {
			out = append(out, 0xe0|byte(n))
		}
		out = append(out, literals[:n]...)
		literals = literals[n:]
	}
	return out
}

// appendCopy writes literals and a copy of n bytes, 4 or more, from distance before, where the copy before went last.
func appendCopy(out, literals []byte, distance, n, last int) []byte {
	short := len(literals) % 4
	if len(literals) < 4 {
		short = len(literals)
	}
	out = appendLiterals(out, literals[:len(literals)-short])
	literals = literals[len(literals)-short:]
	// The opcodes of 3 literals or a few with long copies mean something else.
	first := min(n, 10-2*short)
	op := byte(short<<6 | (first-3)<<3)
	switch {
	case distance == last && short == 0:
		first = 0
	case distance == last:
		out = append(out, op|6)
	case distance < 1536:
		out = append(out, op|byte(distance>>8), byte(distance))
	case distance < 1<<14:
		first = min(n, 34)
		out = append(out, 0xa0|byte(short<<3)|byte((first-3)>>2), byte(distance<<2)|byte((first-3)&3), byte(distance>>6))
	default:
		out = append(out, op|7, byte(distance), byte(distance>>8))
	}
	out = append(out, literals...)
	for n -= first; n > 0; {
		m := min(n, 271)
		if m >= 16 {
			out = append(out, 0xf0, byte(m-16))
		} else {
			out = append(out, 0xf0|byte(m))
		}
		n -= m
	}
	return out
}

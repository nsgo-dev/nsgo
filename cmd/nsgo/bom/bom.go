// Package bom reads and writes BOMStore files, the numbered blocks, named variables and trees in which Apple's tools keep an installer package's bill of materials and a compiled asset catalog.
package bom

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	magic      = "BOMStore"
	headerSize = 512
	treeMagic  = "tree"
)

var be = binary.BigEndian

// Store is a file's blocks, numbered from 1, and the variables that name some of them.
type Store struct {
	blocks [][]byte
	vars   []variable
}

type variable struct {
	name  string
	block uint32
}

// Entry is a tree's pair: the blocks of a key and of its value.
type Entry struct{ Key, Value uint32 }

// Add appends a block and returns its number.
func (s *Store) Add(data []byte) uint32 {
	s.blocks = append(s.blocks, data)
	return uint32(len(s.blocks))
}

// Set replaces the block n, which Add returned.
func (s *Store) Set(n uint32, data []byte) { s.blocks[n-1] = data }

// Name gives a block a variable's name.
func (s *Store) Name(name string, block uint32) { s.vars = append(s.vars, variable{name, block}) }

// Tree adds a tree whose pairs are in the order of their keys, in nodes of nodeSize bytes, and returns its block.
func (s *Store) Tree(nodeSize int, entries []Entry) uint32 {
	node := func(leaf bool, pairs []Entry) uint32 {
		data := make([]byte, nodeSize)
		count := len(pairs)
		if leaf {
			be.PutUint16(data, 1)
		} else {
			count-- // an inner node counts the keys between its children
		}
		be.PutUint16(data[2:], uint16(count))
		for i, e := range pairs {
			be.PutUint32(data[12+8*i:], e.Value)
			key := e.Key
			if !leaf && i == len(pairs)-1 {
				key = 0
			}
			be.PutUint32(data[16+8*i:], key)
		}
		return s.Add(data)
	}
	// Apple's trees are about half full, as splitting nodes leaves them.
	limit := max(4, (nodeSize-12)/8/2)
	leaf, level := true, entries
	for {
		var parents []Entry
		for rest := level; ; {
			n := min(limit, len(rest))
			// An inner node of one child would hold no key.
			if !leaf && len(rest)-n == 1 {
				n--
			}
			block := node(leaf, rest[:n])
			if len(parents) > 0 {
				previous := parents[len(parents)-1].Value
				be.PutUint32(s.blocks[previous-1][4:], block)
				be.PutUint32(s.blocks[block-1][8:], previous)
			}
			parent := Entry{Value: block}
			if n > 0 {
				parent.Key = rest[n-1].Key
			}
			parents = append(parents, parent)
			if rest = rest[n:]; len(rest) == 0 {
				break
			}
		}
		if len(parents) == 1 {
			tree := []byte(treeMagic)
			tree = be.AppendUint32(tree, 1)
			tree = be.AppendUint32(tree, parents[0].Value)
			tree = be.AppendUint32(tree, uint32(nodeSize))
			tree = be.AppendUint32(tree, uint32(len(entries)))
			return s.Add(append(tree, 0))
		}
		leaf, level = false, parents
	}
}

// Bytes is the file.
func (s *Store) Bytes() []byte {
	out := make([]byte, headerSize)
	index := be.AppendUint32(nil, uint32(len(s.blocks)+1))
	index = append(index, make([]byte, 8)...) // no block has the number 0
	for _, b := range s.blocks {
		for len(out)%4 != 0 {
			out = append(out, 0)
		}
		index = be.AppendUint32(index, uint32(len(out)))
		index = be.AppendUint32(index, uint32(len(b)))
		out = append(out, b...)
	}
	// The list of free space: two empty places.
	index = be.AppendUint32(index, 2)
	index = append(index, make([]byte, 16)...)
	vars := be.AppendUint32(nil, uint32(len(s.vars)))
	for _, v := range s.vars {
		vars = be.AppendUint32(vars, v.block)
		vars = append(vars, byte(len(v.name)))
		vars = append(vars, v.name...)
	}
	for len(out)%16 != 0 {
		out = append(out, 0)
	}
	copy(out, magic)
	be.PutUint32(out[8:], 1)
	be.PutUint32(out[12:], uint32(len(s.blocks)))
	be.PutUint32(out[16:], uint32(len(out)))
	be.PutUint32(out[20:], uint32(len(index)))
	be.PutUint32(out[24:], uint32(len(out)+len(index)))
	be.PutUint32(out[28:], uint32(len(vars)))
	return append(append(out, index...), vars...)
}

var errCorrupt = errors.New("not a whole BOMStore file")

func part(data []byte, offset, length uint32) ([]byte, error) {
	if uint64(offset)+uint64(length) > uint64(len(data)) {
		return nil, errCorrupt
	}
	return data[offset : offset+length], nil
}

// Parse reads a file, whose bytes the blocks go on pointing into.
func Parse(data []byte) (*Store, error) {
	if len(data) < 32 || string(data[:8]) != magic {
		return nil, errCorrupt
	}
	index, err := part(data, be.Uint32(data[16:]), be.Uint32(data[20:]))
	if err != nil || len(index) < 4 {
		return nil, errCorrupt
	}
	vars, err := part(data, be.Uint32(data[24:]), be.Uint32(data[28:]))
	if err != nil || len(vars) < 4 {
		return nil, errCorrupt
	}
	n := be.Uint32(index)
	if uint64(n)*8+4 > uint64(len(index)) {
		return nil, errCorrupt
	}
	s := &Store{}
	for i := uint32(1); i < n; i++ {
		b, err := part(data, be.Uint32(index[4+8*i:]), be.Uint32(index[8+8*i:]))
		if err != nil {
			return nil, err
		}
		s.blocks = append(s.blocks, b)
	}
	count := be.Uint32(vars)
	for vars = vars[4:]; count > 0; count-- {
		if len(vars) < 5 || len(vars) < 5+int(vars[4]) {
			return nil, errCorrupt
		}
		end := 5 + int(vars[4])
		s.Name(string(vars[5:end]), be.Uint32(vars))
		vars = vars[end:]
	}
	return s, nil
}

// Block is the block n, or nil when the file has none.
func (s *Store) Block(n uint32) []byte {
	if n == 0 || uint64(n) > uint64(len(s.blocks)) {
		return nil
	}
	return s.blocks[n-1]
}

// Var is the block a variable names, or 0.
func (s *Store) Var(name string) uint32 {
	for _, v := range s.vars {
		if v.name == name {
			return v.block
		}
	}
	return 0
}

// Entries are the pairs of the tree in block n, in the order of their keys.
func (s *Store) Entries(n uint32) ([]Entry, error) {
	tree := s.Block(n)
	if len(tree) < 20 || string(tree[:4]) != treeMagic {
		return nil, fmt.Errorf("block %d holds no tree", n)
	}
	node := be.Uint32(tree[8:])
	for depth := 0; ; depth++ {
		b := s.Block(node)
		if len(b) < 12 || depth > 32 {
			return nil, errCorrupt
		}
		if be.Uint16(b) != 0 {
			break
		}
		if len(b) < 20 {
			return nil, errCorrupt
		}
		node = be.Uint32(b[12:])
	}
	var entries []Entry
	for seen := 0; node != 0; seen++ {
		b := s.Block(node)
		if len(b) < 12 || seen > len(s.blocks) {
			return nil, errCorrupt
		}
		count := int(be.Uint16(b[2:]))
		if 12+8*count > len(b) {
			return nil, errCorrupt
		}
		for i := range count {
			entries = append(entries, Entry{Value: be.Uint32(b[12+8*i:]), Key: be.Uint32(b[16+8*i:])})
		}
		node = be.Uint32(b[4:])
	}
	return entries, nil
}

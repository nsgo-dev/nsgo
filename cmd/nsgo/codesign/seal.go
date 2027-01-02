package codesign

import (
	"bytes"
	"crypto/sha256"
	"encoding/asn1"
	"encoding/binary"
	"errors"
	"fmt"
	"maps"
	"math/big"
	"slices"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/authenticode"
	"github.com/nsgo-dev/nsgo/cmd/nsgo/plist"
)

// The blobs of an embedded signature, as xnu's cs_blobs.h names them.
const (
	magicRequirement     = 0xfade0c00
	magicRequirements    = 0xfade0c01
	magicCodeDirectory   = 0xfade0c02
	magicSuperBlob       = 0xfade0cc0
	magicEntitlements    = 0xfade7171
	magicEntitlementsDER = 0xfade7172
	magicCMS             = 0xfade0b01

	slotDirectory       = 0
	slotRequirements    = 2
	slotEntitlements    = 5
	slotEntitlementsDER = 7
	slotCMS             = 0x10000
)

// seal is what a signature says beside the hashes of the file it is in.
type seal struct {
	identifier      string
	identity        *authenticode.Key // nil signs ad hoc
	stamp           authenticode.Stamper
	runtime         bool
	entitlements    []byte         // the XML property list
	entitlementsDER []byte         // the same in DER, which newer systems read
	claims          map[string]any // the same, decoded
	infoPlist       []byte         // the bundle's Info.plist
	resources       []byte         // the bundle's CodeResources
}

func blob(magic uint32, content []byte) []byte {
	b := binary.BigEndian.AppendUint32(nil, magic)
	b = binary.BigEndian.AppendUint32(b, uint32(8+len(content)))
	return append(b, content...)
}

type typedBlob struct {
	slot uint32
	data []byte
}

func superBlob(blobs []typedBlob) []byte { return indexedBlob(magicSuperBlob, blobs) }

// indexedBlob is a SuperBlob: an index of blobs by their type, then the blobs.
func indexedBlob(magic uint32, blobs []typedBlob) []byte {
	be := binary.BigEndian
	content := be.AppendUint32(nil, uint32(len(blobs)))
	offset := 12 + 8*len(blobs)
	for _, b := range blobs {
		content = be.AppendUint32(content, b.slot)
		content = be.AppendUint32(content, uint32(offset))
		offset += len(b.data)
	}
	for _, b := range blobs {
		content = append(content, b.data...)
	}
	return blob(magic, content)
}

// setEntitlements takes the entitlements of an XML property list.
func (s *seal) setEntitlements(data []byte) error {
	v, err := plist.Decode(data)
	if err != nil {
		return fmt.Errorf("the entitlements: %w", err)
	}
	claims, ok := v.(map[string]any)
	if !ok {
		return fmt.Errorf("the entitlements are no dictionary")
	}
	content, err := derValue(claims)
	if err != nil {
		return fmt.Errorf("the entitlements: %w", err)
	}
	s.entitlements, s.claims = data, claims
	// [APPLICATION 16] { version 1, the dictionary }
	s.entitlementsDER = derTLV(0x70, append([]byte{0x02, 0x01, 0x01}, content...))
	return nil
}

func derTLV(tag byte, content []byte) []byte {
	b := []byte{tag}
	switch n := len(content); {
	case n < 0x80:
		b = append(b, byte(n))
	case n <= 0xff:
		b = append(b, 0x81, byte(n))
	case n <= 0xffff:
		b = append(b, 0x82, byte(n>>8), byte(n))
	default:
		b = append(b, 0x83, byte(n>>16), byte(n>>8), byte(n))
	}
	return append(b, content...)
}

// derValue encodes an entitlement's value as Apple's CoreEntitlements reads it: a dictionary is [CONTEXT 16] of key and value pairs in the keys' order.
func derValue(v any) ([]byte, error) {
	switch v := v.(type) {
	case map[string]any:
		var content []byte
		for _, k := range slices.Sorted(maps.Keys(v)) {
			value, err := derValue(v[k])
			if err != nil {
				return nil, fmt.Errorf("%s: %w", k, err)
			}
			content = append(content, derTLV(0x30, append(derTLV(0x0c, []byte(k)), value...))...)
		}
		return derTLV(0xb0, content), nil
	case []any:
		var content []byte
		for _, e := range v {
			value, err := derValue(e)
			if err != nil {
				return nil, err
			}
			content = append(content, value...)
		}
		return derTLV(0x30, content), nil
	case string:
		return derTLV(0x0c, []byte(v)), nil
	case bool:
		if v {
			return []byte{0x01, 0x01, 0xff}, nil
		}
		return []byte{0x01, 0x01, 0x00}, nil
	case int64:
		return asn1.Marshal(big.NewInt(v))
	}
	return nil, fmt.Errorf("a %T cannot be an entitlement's value", v)
}

func (s *seal) entitlementsBlob() []byte {
	if s.entitlements == nil {
		return nil
	}
	return blob(magicEntitlements, s.entitlements)
}

func (s *seal) entitlementsDERBlob() []byte {
	if s.entitlements == nil {
		return nil
	}
	return blob(magicEntitlementsDER, s.entitlementsDER)
}

// execFlags are the executable segment's flags of a program, which let the kernel treat one that is debugged or generates code accordingly.
func (s *seal) execFlags() uint64 {
	flags := uint64(execMainBinary)
	if on, _ := s.claims["get-task-allow"].(bool); on {
		flags |= execAllowUnsigned
	}
	if on, _ := s.claims["dynamic-codesigning"].(bool); on {
		flags |= execJIT
	}
	return flags
}

// blobs are the signature's, with the code directory cd and the CMS signature over it.
func (s *seal) blobs(cd, cms []byte) []typedBlob {
	out := []typedBlob{{slotDirectory, cd}, {slotRequirements, s.requirements()}}
	if s.entitlements != nil {
		out = append(out, typedBlob{slotEntitlements, s.entitlementsBlob()}, typedBlob{slotEntitlementsDER, s.entitlementsDERBlob()})
	}
	return append(out, typedBlob{slotCMS, blob(magicCMS, cms)})
}

// sign returns the whole signature around the code directory cd, signed with the identity when there is one.
func (s *seal) sign(cd []byte) ([]byte, error) {
	if s.identity == nil {
		return superBlob(s.blobs(cd, nil)), nil
	}
	// Apple's two attributes repeat the directory's hash: as a property list cut to a cdhash's 20 bytes, and whole beside its algorithm.
	sum := sha256.Sum256(cd)
	list := plist.Encode(map[string]any{"cdhashes": []any{sum[:20]}})
	type attribute struct {
		ID     asn1.ObjectIdentifier
		Values []asn1.RawValue `asn1:"set"`
	}
	listValue, err := asn1.Marshal(list)
	if err != nil {
		return nil, err
	}
	hashValue, err := asn1.Marshal(struct {
		Algorithm asn1.ObjectIdentifier
		Hash      []byte
	}{asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 2, 1}, sum[:]})
	if err != nil {
		return nil, err
	}
	var extra [][]byte
	for i, value := range [][]byte{listValue, hashValue} {
		a, err := asn1.Marshal(attribute{asn1.ObjectIdentifier{1, 2, 840, 113635, 100, 9, 1 + i}, []asn1.RawValue{{FullBytes: value}}})
		if err != nil {
			return nil, err
		}
		extra = append(extra, a)
	}
	cms, err := authenticode.Detached(cd, extra, s.identity, s.stamp)
	if err != nil {
		return nil, err
	}
	return superBlob(s.blobs(cd, cms)), nil
}

// signature is what nested code's signature tells the code that seals it.
type signature struct {
	cdhash      []byte
	adhoc       bool
	requirement []byte // the designated requirement's blob, or nil
}

// signatureBlobs lists the blobs of an indexed blob, as a signature and a requirement set are.
func signatureBlobs(data []byte) ([]typedBlob, error) {
	be := binary.BigEndian
	damaged := errors.New("a damaged code signature")
	if len(data) < 12 {
		return nil, damaged
	}
	count := uint64(be.Uint32(data[8:]))
	if 12+8*count > uint64(len(data)) {
		return nil, damaged
	}
	out := make([]typedBlob, 0, count)
	for i := range count {
		slot, offset := be.Uint32(data[12+8*i:]), uint64(be.Uint32(data[16+8*i:]))
		if offset+8 > uint64(len(data)) {
			return nil, damaged
		}
		size := uint64(be.Uint32(data[offset+4:]))
		if size < 8 || offset+size > uint64(len(data)) {
			return nil, damaged
		}
		out = append(out, typedBlob{slot, data[offset : offset+size]})
	}
	return out, nil
}

func findBlob(blobs []typedBlob, slot uint32) []byte {
	for _, b := range blobs {
		if b.slot == slot {
			return b.data
		}
	}
	return nil
}

func readSignature(data []byte) (*signature, error) {
	be := binary.BigEndian
	if len(data) < 12 || be.Uint32(data) != magicSuperBlob {
		return nil, errors.New("a damaged code signature")
	}
	blobs, err := signatureBlobs(data)
	if err != nil {
		return nil, err
	}
	cd := findBlob(blobs, slotDirectory)
	// An older signature has SHA-1 first and the SHA-256 directory, which newer systems choose, as an alternate.
	if alternate := findBlob(blobs, 0x1000); alternate != nil {
		cd = alternate
	}
	if len(cd) < 44 || cd[37] != 2 {
		return nil, fmt.Errorf("a code signature without SHA-256: sign it again")
	}
	sum := sha256.Sum256(cd)
	s := &signature{cdhash: sum[:20], adhoc: be.Uint32(cd[12:])&flagAdhoc != 0}
	if set := findBlob(blobs, slotRequirements); set != nil {
		requirements, err := signatureBlobs(set)
		if err != nil {
			return nil, err
		}
		s.requirement = bytes.Clone(findBlob(requirements, requirementDesignated))
	}
	return s, nil
}

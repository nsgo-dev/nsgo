package codesign

import (
	"bytes"
	"crypto/sha1"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/binary"
	"fmt"
	"slices"
	"strings"
)

// The code requirement language's operators, as Apple's Security framework numbers them in requirement.h.
const (
	requirementDesignated = 3

	opIdentifier   = 2
	opAppleAnchor  = 3
	opAnchorHash   = 4
	opAnd          = 6
	opOr           = 7
	opCDHash       = 8
	opCertField    = 11
	opCertGeneric  = 14
	opAppleGeneric = 15

	matchExists = 0
	matchEqual  = 1

	slotLeaf         = 0
	slotIntermediate = 1
)

// Apple's markers of its certificates, extensions under 1.2.840.113635.100.6.
var (
	oidAppleExtensions           = asn1.ObjectIdentifier{1, 2, 840, 113635, 100, 6}
	oidDeveloperIDLeaf           = asn1.ObjectIdentifier{1, 2, 840, 113635, 100, 6, 1, 13}
	oidDeveloperIDIntermediate   = asn1.ObjectIdentifier{1, 2, 840, 113635, 100, 6, 2, 6}
	oidDeveloperWWDRIntermediate = asn1.ObjectIdentifier{1, 2, 840, 113635, 100, 6, 2, 1}
)

func hasExtension(c *x509.Certificate, id asn1.ObjectIdentifier) bool {
	return slices.ContainsFunc(c.Extensions, func(e pkix.Extension) bool { return e.Id.Equal(id) })
}

// fromApple reports whether Apple issued c, as its marker extensions tell.
func fromApple(c *x509.Certificate) bool {
	return slices.ContainsFunc(c.Extensions, func(e pkix.Extension) bool {
		return len(e.Id) > len(oidAppleExtensions) && e.Id[:len(oidAppleExtensions)].Equal(oidAppleExtensions)
	})
}

// team is the developer team an Apple certificate names, its subject's organizational unit.
func (s *seal) team() string {
	if s.identity == nil || !fromApple(s.identity.Cert) || len(s.identity.Cert.Subject.OrganizationalUnit) == 0 {
		return ""
	}
	return s.identity.Cert.Subject.OrganizationalUnit[0]
}

func words(v ...uint32) []byte {
	var b []byte
	for _, w := range v {
		b = binary.BigEndian.AppendUint32(b, w)
	}
	return b
}

// padded is data after its length, filled up to whole words.
func padded(data []byte) []byte {
	b := append(words(uint32(len(data))), data...)
	return append(b, make([]byte, alignUp(uint64(len(b)), 4)-uint64(len(b)))...)
}

func allOf(terms ...[]byte) []byte {
	out := terms[0]
	for _, t := range terms[1:] {
		out = slices.Concat(words(opAnd), out, t)
	}
	return out
}

// requirements is the signature's requirement set. It holds the designated requirement, which names later versions of the app as the same app, as codesign words it for each kind of certificate; an ad hoc signature has none, and the system takes its hash.
func (s *seal) requirements() []byte {
	if s.identity == nil {
		return indexedBlob(magicRequirements, nil)
	}
	leaf := s.identity.Cert
	id := append(words(opIdentifier), padded([]byte(s.identifier))...)
	marker := func(slot uint32, oid asn1.ObjectIdentifier) []byte {
		der, _ := asn1.Marshal(oid)
		return slices.Concat(words(opCertGeneric, slot), padded(der[2:]), words(matchExists))
	}
	subject := func(field, value string) []byte {
		return slices.Concat(words(opCertField, slotLeaf), padded([]byte(field)), words(matchEqual), padded([]byte(value)))
	}
	var expr []byte
	switch {
	case hasExtension(leaf, oidDeveloperIDLeaf):
		expr = allOf(id, words(opAppleGeneric), marker(slotIntermediate, oidDeveloperIDIntermediate), marker(slotLeaf, oidDeveloperIDLeaf), subject("subject.OU", s.team()))
	case fromApple(leaf):
		expr = allOf(id, words(opAppleGeneric), subject("subject.CN", leaf.Subject.CommonName), marker(slotIntermediate, oidDeveloperWWDRIntermediate))
	default:
		sum := sha1.Sum(leaf.Raw)
		expr = allOf(id, append(words(opAnchorHash, slotLeaf), padded(sum[:])...))
	}
	return indexedBlob(magicRequirements, []typedBlob{{requirementDesignated, blob(magicRequirement, append(words(1), expr...))}})
}

// requirementText writes a requirement's blob in the requirement language, as a seal names nested code.
func requirementText(data []byte) (string, error) {
	if len(data) < 12 || binary.BigEndian.Uint32(data) != magicRequirement || binary.BigEndian.Uint32(data[8:]) != 1 {
		return "", fmt.Errorf("a requirement in an unknown form")
	}
	r := &requirementReader{rest: data[12:]}
	text := r.expression(0)
	if r.err != nil {
		return "", r.err
	}
	return text, nil
}

type requirementReader struct {
	rest []byte
	err  error
}

func (r *requirementReader) word() uint32 {
	if len(r.rest) < 4 {
		r.fail("it ends early")
		return 0
	}
	v := binary.BigEndian.Uint32(r.rest)
	r.rest = r.rest[4:]
	return v
}

func (r *requirementReader) bytes() []byte {
	n := uint64(r.word())
	if alignUp(n, 4) > uint64(len(r.rest)) {
		r.fail("it ends early")
		return nil
	}
	b := r.rest[:n]
	r.rest = r.rest[alignUp(n, 4):]
	return b
}

func (r *requirementReader) fail(why string) {
	if r.err == nil {
		r.err = fmt.Errorf("a designated requirement cannot be read: %s", why)
	}
}

func quoted(b []byte) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(string(b)) + `"`
}

func (r *requirementReader) slot() string {
	switch slot := int32(r.word()); slot {
	case 0:
		return "leaf"
	case -1:
		return "root"
	default:
		return fmt.Sprint(slot)
	}
}

func (r *requirementReader) match() string {
	switch op := r.word(); op {
	case matchExists:
		return " exists"
	case matchEqual:
		return " = " + quoted(r.bytes())
	default:
		r.fail(fmt.Sprintf("unknown comparison %d", op))
		return ""
	}
}

func (r *requirementReader) expression(depth int) string {
	if r.err != nil || depth > 64 {
		r.fail("it nests too deep")
		return ""
	}
	switch op := r.word(); op {
	case opIdentifier:
		return "identifier " + quoted(r.bytes())
	case opAppleAnchor:
		return "anchor apple"
	case opAppleGeneric:
		return "anchor apple generic"
	case opAnchorHash:
		slot := r.slot()
		return fmt.Sprintf(`certificate %s = H"%x"`, slot, r.bytes())
	case opCDHash:
		return fmt.Sprintf(`cdhash H"%x"`, r.bytes())
	case opAnd, opOr:
		a, b := r.expression(depth+1), r.expression(depth+1)
		if op == opOr {
			return "(" + a + " or " + b + ")"
		}
		return a + " and " + b
	case opCertField:
		slot, field := r.slot(), string(r.bytes())
		return "certificate " + slot + "[" + field + "]" + r.match()
	case opCertGeneric:
		slot := r.slot()
		var id asn1.ObjectIdentifier
		if _, err := asn1.Unmarshal(derTLV(0x06, bytes.Clone(r.bytes())), &id); err != nil {
			r.fail("a damaged object identifier")
		}
		return "certificate " + slot + "[field." + id.String() + "]" + r.match()
	default:
		r.fail(fmt.Sprintf("unknown operator %d", op))
		return ""
	}
}

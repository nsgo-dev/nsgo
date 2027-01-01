package codesign

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// slotTicket is where a disk image's signature holds its notarization ticket.
const slotTicket = 0x10002

// CDHash is the hash of the code directory of the signed bundle, Mach-O file or disk image at file, by which Apple names what it notarized. A universal program's is Apple silicon's; the ticket covers the others too.
func CDHash(file string) ([]byte, error) {
	s, err := signatureOf(file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return s.cdhash, nil
}

func signatureOf(file string) (*signature, error) {
	info, err := os.Stat(file)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		b, err := openBundle(file)
		if err != nil {
			return nil, err
		}
		file = filepath.Join(b.root, filepath.FromSlash(b.executable))
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	if trailer, ok := diskImageTrailer(data); ok {
		_, signature, err := diskImageSignature(data, trailer)
		if err != nil {
			return nil, err
		}
		return readSignature(signature)
	}
	all, err := readSlices(data)
	if err != nil {
		return nil, err
	}
	m, err := parseImage(all[len(all)-1].data)
	if err != nil {
		return nil, err
	}
	if m.embedded() == nil {
		return nil, errors.New("it has no signature")
	}
	return readSignature(m.embedded())
}

// diskImageSignature returns a signed disk image's contents and its signature.
func diskImageSignature(data, trailer []byte) (contents, signature []byte, err error) {
	offset, size := binary.BigEndian.Uint64(trailer[trailerSignatureOffset:]), binary.BigEndian.Uint64(trailer[trailerSignatureSize:])
	limit := uint64(len(data) - trailerSize)
	if offset == 0 || size == 0 {
		return nil, nil, errors.New("the disk image has no signature")
	}
	if offset > limit || size > limit-offset {
		return nil, nil, errors.New("the disk image's signature lies outside it")
	}
	return data[:offset], data[offset : offset+size], nil
}

// Staple attaches a notarization ticket to the signed bundle or disk image at file, so that Gatekeeper accepts it without a connection. It changes nothing the signature covers.
func Staple(file string, ticket []byte) error {
	if err := staple(file, ticket); err != nil {
		return fmt.Errorf("stapling %s: %w", file, err)
	}
	return nil
}

func staple(file string, ticket []byte) error {
	info, err := os.Stat(file)
	if err != nil {
		return err
	}
	if info.IsDir() {
		b, err := openBundle(file)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(b.root, "CodeResources"), ticket, 0o644)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	trailer, ok := diskImageTrailer(data)
	if !ok {
		return errors.New("only a bundle or a disk image holds a ticket")
	}
	contents, signature, err := diskImageSignature(data, trailer)
	if err != nil {
		return err
	}
	blobs, err := signatureBlobs(signature)
	if err != nil {
		return err
	}
	kept := blobs[:0]
	for _, b := range blobs {
		if b.slot != slotTicket {
			kept = append(kept, b)
		}
	}
	signature = superBlob(append(kept, typedBlob{slotTicket, blob(magicCMS, ticket)}))
	trailer = bytes.Clone(trailer)
	binary.BigEndian.PutUint64(trailer[trailerSignatureSize:], uint64(len(signature)))
	return replaceFile(file, bytes.Join([][]byte{contents, signature, trailer}, nil))
}

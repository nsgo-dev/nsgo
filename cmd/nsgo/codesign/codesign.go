// Package codesign signs Apple code without Apple's tools, on any host: Mach-O programs and libraries, the bundles around them and disk images, ad hoc or with a certificate. What it writes for an ad hoc signature is what Apple's codesign writes, byte for byte. It also joins and thins universal files, as lipo does.
package codesign

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/authenticode"
	"github.com/nsgo-dev/nsgo/cmd/nsgo/plist"
)

// Options say how Sign signs. The zero value signs ad hoc.
type Options struct {
	// Identity is the certificate and key to sign with; nil signs ad hoc.
	Identity *authenticode.Key
	// Stamp timestamps the signature, which notarization requires; nil leaves the time to the signer's word.
	Stamp authenticode.Stamper
	// Identifier names the code, by default its bundle's identifier or its file's name without extension.
	Identifier string
	// Entitlements is the XML property list of what the code claims.
	Entitlements []byte
	// Runtime turns the hardened runtime on, which notarization requires.
	Runtime bool
}

// Sign signs the bundle, Mach-O file or disk image at file, replacing its signature. Code nested in a bundle must be signed first.
func Sign(file string, o Options) error {
	if err := sign(file, o); err != nil {
		return fmt.Errorf("signing %s: %w", file, err)
	}
	return nil
}

func sign(file string, o Options) error {
	s := &seal{identifier: o.Identifier, identity: o.Identity, stamp: o.Stamp, runtime: o.Runtime}
	if len(o.Entitlements) > 0 {
		if err := s.setEntitlements(o.Entitlements); err != nil {
			return err
		}
	}
	info, err := os.Stat(file)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return signBundle(file, s)
	}
	if s.identifier == "" {
		s.identifier = strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if trailer, ok := diskImageTrailer(data); ok {
		signed, err := signDiskImage(data, trailer, s)
		if err != nil {
			return err
		}
		return replaceFile(file, signed)
	}
	return signProgram(file, data, s)
}

func signProgram(file string, data []byte, s *seal) error {
	all, err := readSlices(data)
	if err != nil {
		return err
	}
	for i := range all {
		if all[i].data, err = signImage(all[i].data, s); err != nil {
			return err
		}
	}
	out, err := joinSlices(all)
	if err != nil {
		return err
	}
	return replaceFile(file, out)
}

// bundle is where a bundle keeps what its signature is about.
type bundle struct {
	root       string // what the seal's names are relative to
	prefix     string // the resources' directory in root
	infoPlist  string // its Info.plist, relative to root
	executable string // the main executable, relative to root
	identifier string
	info       []byte
}

// openBundle reads the bundle in dir: an app or extension of macOS, whose root is Contents, a macOS framework, whose root is its current version, or a flat bundle of the other systems.
func openBundle(dir string) (*bundle, error) {
	b := &bundle{root: dir, infoPlist: "Info.plist"}
	programs := ""
	if st, err := os.Stat(filepath.Join(dir, "Contents")); err == nil && st.IsDir() {
		b.root, b.prefix, programs = filepath.Join(dir, "Contents"), "Resources/", "MacOS"
	} else if current, err := filepath.EvalSymlinks(filepath.Join(dir, "Versions", "Current")); err == nil {
		b.root, b.prefix, b.infoPlist = current, "Resources/", "Resources/Info.plist"
	}
	var err error
	if b.info, err = os.ReadFile(filepath.Join(b.root, filepath.FromSlash(b.infoPlist))); err != nil {
		return nil, fmt.Errorf("%s is no bundle: %w", dir, err)
	}
	v, err := plist.Decode(b.info)
	if err != nil {
		return nil, fmt.Errorf("%s's Info.plist: %w", dir, err)
	}
	info, _ := v.(map[string]any)
	b.identifier, _ = info["CFBundleIdentifier"].(string)
	name, _ := info["CFBundleExecutable"].(string)
	if name == "" || name != filepath.Base(name) {
		return nil, fmt.Errorf("%s's Info.plist names no executable", dir)
	}
	b.executable = path.Join(programs, name)
	return b, nil
}

func signBundle(dir string, s *seal) error {
	b, err := openBundle(dir)
	if err != nil {
		return err
	}
	if s.identifier == "" {
		s.identifier = b.identifier
	}
	if s.identifier == "" {
		return errors.New("the Info.plist has no CFBundleIdentifier")
	}
	if s.resources, err = sealResources(b.root, b.prefix, b.executable); err != nil {
		return err
	}
	s.infoPlist = b.info
	signatures := filepath.Join(b.root, "_CodeSignature")
	if err := os.RemoveAll(signatures); err != nil {
		return err
	}
	if err := os.Mkdir(signatures, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(signatures, "CodeResources"), s.resources, 0o644); err != nil {
		return err
	}
	program := filepath.Join(b.root, filepath.FromSlash(b.executable))
	data, err := os.ReadFile(program)
	if err != nil {
		return err
	}
	return signProgram(program, data, s)
}

// A disk image ends in a trailer of 512 bytes, which gives the offset and size of the signature before it.
const (
	trailerSize            = 512
	trailerSignatureOffset = 296
	trailerSignatureSize   = 304
)

// diskImageTrailer finds the trailer of a UDIF disk image.
func diskImageTrailer(data []byte) ([]byte, bool) {
	if len(data) < trailerSize {
		return nil, false
	}
	trailer := data[len(data)-trailerSize:]
	return trailer, bytes.HasPrefix(trailer, []byte("koly"))
}

// signDiskImage puts a signature between a disk image's contents and its trailer. The signature covers the trailer as it stands before the signature's size is in it.
func signDiskImage(data, trailer []byte, s *seal) ([]byte, error) {
	be := binary.BigEndian
	limit := uint64(len(data) - trailerSize)
	if old := be.Uint64(trailer[trailerSignatureOffset:]); old != 0 {
		if old > limit {
			return nil, errors.New("the disk image's signature lies outside it")
		}
		limit = old
	}
	if limit >= 1<<32 {
		return nil, errors.New("a disk image over 4 GB cannot be signed")
	}
	trailer = bytes.Clone(trailer)
	be.PutUint64(trailer[trailerSignatureOffset:], limit)
	be.PutUint64(trailer[trailerSignatureSize:], 0)
	d := directory{seal: s, limit: limit, diskImage: bytes.Clone(trailer)}
	signature, err := s.sign(d.encode(data))
	if err != nil {
		return nil, err
	}
	be.PutUint64(trailer[trailerSignatureSize:], uint64(len(signature)))
	return bytes.Join([][]byte{data[:limit], signature, trailer}, nil), nil
}

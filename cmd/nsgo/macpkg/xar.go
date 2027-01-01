package macpkg

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/authenticode"
)

// A xar archive is a header, a compressed XML table of contents and a heap, which starts with the table's SHA-1 checksum and the two signatures over that, RSA's own and a CMS one that holds the trusted time.

const (
	xarMagic      = "xar!"
	xarHeaderSize = 28
	xarSHA1       = 1
	// cmsSize is what the table sets aside for the CMS signature, whose size is known only once the table is written: the certificates' and the time's sizes fit several times over.
	cmsSize = 20 << 10
)

// file is a part of a package, whose bytes are data or from's.
type file struct {
	path string
	data []byte
	from *os.File
}

func (f *file) reader() io.Reader {
	if f.from == nil {
		return bytes.NewReader(f.data)
	}
	return io.NewSectionReader(f.from, 0, 1<<62)
}

func writeArchive(out string, files []file, o Options) error {
	heap := int64(sha1.Size)
	var signatures strings.Builder
	if o.Identity != nil {
		var certs strings.Builder
		for _, c := range append([][]byte{o.Identity.Cert.Raw}, chain(o.Identity)...) {
			certs.WriteString("<X509Certificate>" + base64.StdEncoding.EncodeToString(c) + "</X509Certificate>")
		}
		add := func(element, style string, size int) {
			fmt.Fprintf(&signatures, `<%s style="%s"><offset>%d</offset><size>%d</size><KeyInfo xmlns="http://www.w3.org/2000/09/xmldsig#"><X509Data>%s</X509Data></KeyInfo></%[1]s>`,
				element, style, heap, size, certs.String())
			heap += int64(size)
		}
		add("signature", "RSA", o.Identity.Private.Size())
		add("x-signature", "CMS", cmsSize)
	}
	var toc strings.Builder
	fmt.Fprintf(&toc, `<?xml version="1.0" encoding="UTF-8"?>
<xar><toc><checksum style="sha1"><offset>0</offset><size>%d</size></checksum><creation-time>%s</creation-time>%s`,
		sha1.Size, time.Now().UTC().Format("2006-01-02T15:04:05"), signatures.String())
	id, folder := 0, ""
	closeFolder := func() {
		if folder != "" {
			toc.WriteString("</file>")
		}
	}
	for _, f := range files {
		dir, name, ok := strings.Cut(f.path, "/")
		if !ok {
			dir, name = "", f.path
		}
		if dir != folder {
			closeFolder()
			if folder = dir; dir != "" {
				id++
				fmt.Fprintf(&toc, `<file id="%d"><name>%s</name><type>directory</type><mode>0755</mode><uid>0</uid><gid>0</gid>`, id, attr(dir))
			}
		}
		sum := sha1.New()
		size, err := io.Copy(sum, f.reader())
		if err != nil {
			return err
		}
		id++
		fmt.Fprintf(&toc, `<file id="%d"><name>%s</name><type>file</type><mode>0644</mode><uid>0</uid><gid>0</gid><data><archived-checksum style="sha1">%x</archived-checksum><extracted-checksum style="sha1">%[3]x</extracted-checksum><encoding style="application/octet-stream"/><size>%d</size><offset>%d</offset><length>%[4]d</length></data></file>`,
			id, attr(name), sum.Sum(nil), size, heap)
		heap += size
	}
	closeFolder()
	toc.WriteString("</toc></xar>\n")

	var table bytes.Buffer
	z := zlib.NewWriter(&table)
	io.WriteString(z, toc.String())
	if err := z.Close(); err != nil {
		return err
	}
	head := append([]byte(xarMagic), 0, xarHeaderSize, 0, 1)
	head = be.AppendUint64(head, uint64(table.Len()))
	head = be.AppendUint64(head, uint64(toc.Len()))
	head = be.AppendUint32(head, xarSHA1)
	sum := sha1.Sum(table.Bytes())
	head = append(append(head, table.Bytes()...), sum[:]...)
	if o.Identity != nil {
		signature, err := rsa.SignPKCS1v15(rand.Reader, o.Identity.Private, crypto.SHA1, sum[:])
		if err != nil {
			return err
		}
		cms, err := authenticode.Detached(sum[:], nil, o.Identity, o.Stamp)
		if err != nil {
			return err
		}
		if len(cms) > cmsSize {
			return errors.New("the certificates are larger than a package's signature holds")
		}
		head = append(append(head, signature...), cms...)
		head = append(head, make([]byte, cmsSize-len(cms))...)
	}

	w, err := os.CreateTemp(filepath.Dir(out), ".pkg-*")
	if err != nil {
		return err
	}
	defer os.Remove(w.Name())
	defer w.Close()
	if _, err := w.Write(head); err != nil {
		return err
	}
	for _, f := range files {
		if _, err := io.Copy(w, f.reader()); err != nil {
			return err
		}
	}
	if err := errors.Join(w.Chmod(0o644), w.Close()); err != nil {
		return err
	}
	return os.Rename(w.Name(), out)
}

func chain(k *authenticode.Key) (raw [][]byte) {
	for _, c := range k.Chain {
		raw = append(raw, c.Raw)
	}
	return raw
}

type xarFile struct {
	Name  string    `xml:"name"`
	Files []xarFile `xml:"file"`
	Data  struct {
		Offset   int64 `xml:"offset"`
		Length   int64 `xml:"length"`
		Encoding struct {
			Style string `xml:"style,attr"`
		} `xml:"encoding"`
	} `xml:"data"`
}

const maxTable = 16 << 20

// openPayloads calls visit with the cpio archive of every component in the package name.
func openPayloads(name string, visit func(io.Reader) error) error {
	f, err := os.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	var head [xarHeaderSize]byte
	if _, err := io.ReadFull(f, head[:]); err != nil || string(head[:4]) != xarMagic {
		return errors.New("not an installer package")
	}
	size, packed := int64(be.Uint16(head[4:])), be.Uint64(head[8:])
	if packed > maxTable {
		return errors.New("the package's table of contents is too large")
	}
	z, err := zlib.NewReader(io.NewSectionReader(f, size, int64(packed)))
	if err != nil {
		return fmt.Errorf("reading the package's table of contents: %w", err)
	}
	var toc struct {
		Files []xarFile `xml:"toc>file"`
	}
	if err := xml.NewDecoder(io.LimitReader(z, maxTable)).Decode(&toc); err != nil {
		return fmt.Errorf("reading the package's table of contents: %w", err)
	}
	heap := size + int64(packed)
	var walk func([]xarFile) error
	walk = func(files []xarFile) error {
		for _, x := range files {
			if err := walk(x.Files); err != nil {
				return err
			}
			if x.Name != "Payload" || x.Data.Length == 0 {
				continue
			}
			if x.Data.Offset < 0 || x.Data.Length < 0 {
				return errors.New("the package's table of contents is damaged")
			}
			if s := x.Data.Encoding.Style; s != "application/octet-stream" && s != "" {
				return fmt.Errorf("the package's payload is stored as %s, which NSGo does not read", s)
			}
			g, err := gzip.NewReader(io.NewSectionReader(f, heap+x.Data.Offset, x.Data.Length))
			if err != nil {
				return errors.New("the package's payload is no gzip archive, the form productbuild and NSGo write")
			}
			if err := visit(g); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(toc.Files)
}

// AppInfo is the Info.plist of the one app the package installs.
func AppInfo(name string) ([]byte, error) {
	const maxInfo = 1 << 20
	var app string
	var info []byte
	err := openPayloads(name, func(r io.Reader) error {
		for {
			var head [76]byte
			if _, err := io.ReadFull(r, head[:]); err != nil {
				return fmt.Errorf("reading the package's payload: %w", err)
			}
			nameSize, err1 := strconv.ParseInt(string(head[59:65]), 8, 64)
			size, err2 := strconv.ParseInt(string(head[65:76]), 8, 64)
			if string(head[:6]) != "070707" || err1 != nil || err2 != nil || nameSize < 1 || nameSize > 1<<12 {
				return errors.New("the package's payload is no cpio archive")
			}
			path := make([]byte, nameSize)
			if _, err := io.ReadFull(r, path); err != nil {
				return err
			}
			file := strings.TrimPrefix(string(path[:nameSize-1]), "./")
			if file == "TRAILER!!!" {
				return nil
			}
			if i := strings.Index(file+"/", ".app/"); i >= 0 {
				if found := file[:i+len(".app")]; app == "" {
					app = found
				} else if found != app {
					return errors.New("PKG contains multiple app bundles")
				}
			}
			if app != "" && file == app+"/Contents/Info.plist" {
				if size > maxInfo {
					return errors.New("app Info.plist exceeds 1 MiB")
				}
				info = make([]byte, size)
				if _, err := io.ReadFull(r, info); err != nil {
					return err
				}
				continue
			}
			if _, err := io.CopyN(io.Discard, r, size); err != nil {
				return err
			}
		}
	})
	if err != nil {
		return nil, err
	}
	if info == nil {
		return nil, errors.New("PKG contains no macOS app bundle")
	}
	return info, nil
}

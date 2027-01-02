package codesign

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"debug/macho"
	"encoding/binary"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/authenticode"
	"github.com/nsgo-dev/nsgo/cmd/nsgo/plist"
)

// program is the smallest Mach-O executable a signature fits: a __TEXT page with the load commands, and __LINKEDIT after it.
func program(cpu uint32) []byte {
	const page = 16384
	le := binary.LittleEndian
	data := make([]byte, page+100)
	subtype := uint32(0)
	if cpu == cpuAMD64 {
		subtype = 3
	}
	for i, v := range []uint32{machoMagic64, cpu, subtype, fileTypeExecute, 3, 72 + 72 + 24, 0x85, 0} {
		le.PutUint32(data[4*i:], v)
	}
	segment := func(at int, name string, address, offset, size uint64) {
		le.PutUint32(data[at:], loadSegment64)
		le.PutUint32(data[at+4:], 72)
		copy(data[at+8:], name)
		for i, v := range []uint64{address, page, offset, size} {
			le.PutUint64(data[at+24+8*i:], v)
		}
	}
	segment(32, "__TEXT", 1<<32, 0, page)
	segment(104, "__LINKEDIT", 1<<32+page, page, 100)
	for i, v := range []uint32{loadBuildVersion, 24, 1, 13 << 16, 26 << 16, 0} {
		le.PutUint32(data[176+4*i:], v)
	}
	for i := range 100 {
		data[page+i] = byte(i + 1)
	}
	return data
}

func write(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func info(id, executable string) string {
	return string(plist.Encode(map[string]any{"CFBundleIdentifier": id, "CFBundleExecutable": executable, "CFBundlePackageType": "APPL"}))
}

const entitlements = `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict><key>b</key><true/><key>a</key><integer>300</integer><key>list</key><array><string>x</string></array></dict></plist>
`

// fixtureApp is a macOS app with what a seal treats apart: nested code, localized and symlinked resources, and a file it leaves out.
func fixtureApp(t *testing.T) string {
	app := filepath.Join(t.TempDir(), "Fixture.app")
	universal, err := joinSlices([]slice{{cpuARM64, 0, program(cpuARM64)}, {cpuAMD64, 3, program(cpuAMD64)}})
	if err != nil {
		t.Fatal(err)
	}
	write(t, app, map[string]string{
		"Contents/Info.plist":                             info("dev.example.fixture", "Fixture"),
		"Contents/PkgInfo":                                "APPL????",
		"Contents/MacOS/Fixture":                          string(universal),
		"Contents/MacOS/helper":                           string(program(cpuARM64)),
		"Contents/PlugIns/More.appex/Contents/Info.plist": info("dev.example.fixture.more", "More"),
		"Contents/PlugIns/More.appex/Contents/MacOS/More": string(program(cpuARM64)),
		"Contents/Resources/a & b.txt":                    "text",
		"Contents/Resources/en.lproj/InfoPlist.strings":   "strings",
		"Contents/Resources/.DS_Store":                    "junk",
	})
	if err := os.Symlink("a & b.txt", filepath.Join(app, "Contents/Resources/link")); err != nil {
		t.Skip("no symbolic links here:", err)
	}
	return app
}

func signFixture(t *testing.T, app string, sign func(file string, o Options)) {
	sign(filepath.Join(app, "Contents/MacOS/helper"), Options{Identifier: "dev.example.fixture.helper"})
	sign(filepath.Join(app, "Contents/PlugIns/More.appex"), Options{})
	sign(app, Options{Entitlements: []byte(entitlements), Runtime: true})
}

// What Sign writes ad hoc is what Apple's codesign writes for the same bundle: the seal byte for byte, and the code directory of each architecture, which covers everything else.
func TestSignMatchesApple(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("needs Apple's codesign")
	}
	ours, theirs := fixtureApp(t), fixtureApp(t)
	signFixture(t, ours, func(file string, o Options) {
		if err := Sign(file, o); err != nil {
			t.Fatal(err)
		}
	})
	ents := filepath.Join(t.TempDir(), "entitlements.plist")
	if err := os.WriteFile(ents, []byte(entitlements), 0o644); err != nil {
		t.Fatal(err)
	}
	signFixture(t, theirs, func(file string, o Options) {
		args := []string{"--force", "--sign", "-"}
		if o.Identifier != "" {
			args = append(args, "--identifier", o.Identifier)
		}
		if o.Runtime {
			args = append(args, "--options", "runtime", "--entitlements", ents)
		}
		if out, err := exec.CommandContext(t.Context(), "/usr/bin/codesign", append(args, file)...).CombinedOutput(); err != nil {
			t.Fatalf("codesign: %v\n%s", err, out)
		}
	})
	if out, err := exec.CommandContext(t.Context(), "/usr/bin/codesign", "--verify", "--deep", "--strict", ours).CombinedOutput(); err != nil {
		t.Fatalf("codesign refuses the signature: %v\n%s", err, out)
	}
	read := func(app, name string) []byte {
		data, err := os.ReadFile(filepath.Join(app, name))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	// The size set aside is part of what is hashed, so it must match at every alignment.
	for n := range 16 {
		a, b := filepath.Join(t.TempDir(), "a"), filepath.Join(t.TempDir(), "b")
		id := "dev.example." + strings.Repeat("x", n+1)
		for _, file := range []string{a, b} {
			if err := os.WriteFile(file, program(cpuARM64), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		if err := Sign(a, Options{Identifier: id}); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.CommandContext(t.Context(), "/usr/bin/codesign", "--sign", "-", "--identifier", id, b).CombinedOutput(); err != nil {
			t.Fatalf("codesign: %v\n%s", err, out)
		}
		if x, y := hashes(t, read("", a)), hashes(t, read("", b)); x[0] != y[0] {
			t.Errorf("with the identifier %s the code directory's hash is %s, want codesign's %s", id, x[0], y[0])
		}
	}
	const seal = "Contents/_CodeSignature/CodeResources"
	if a, b := read(ours, seal), read(theirs, seal); !bytes.Equal(a, b) {
		t.Errorf("the seal differs from codesign's:\n%s\nwant\n%s", a, b)
	}
	for _, name := range []string{"Contents/MacOS/Fixture", "Contents/MacOS/helper", "Contents/PlugIns/More.appex/Contents/MacOS/More"} {
		a, b := hashes(t, read(ours, name)), hashes(t, read(theirs, name))
		if strings.Join(a, " ") != strings.Join(b, " ") {
			t.Errorf("%s has the code directory hashes %q, want codesign's %q", name, a, b)
		}
	}
}

// hashes are the cdhashes of a Mach-O file's architectures.
func hashes(t *testing.T, data []byte) []string {
	t.Helper()
	all, err := readSlices(data)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, a := range all {
		m, err := parseImage(a.data)
		if err != nil {
			t.Fatal(err)
		}
		s, err := readSignature(m.embedded())
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, fmt.Sprintf("%x", s.cdhash))
	}
	return out
}

func TestSignBundle(t *testing.T) {
	app := fixtureApp(t)
	if err := Sign(app, Options{}); err == nil || !strings.Contains(err.Error(), "sign nested code before") {
		t.Fatalf("signed around unsigned code: %v", err)
	}
	sign := func(file string, o Options) {
		t.Helper()
		if err := Sign(file, o); err != nil {
			t.Fatal(err)
		}
	}
	signFixture(t, app, sign)
	executable := filepath.Join(app, "Contents/MacOS/Fixture")
	first, err := os.ReadFile(executable)
	if err != nil {
		t.Fatal(err)
	}
	// Signing again replaces the signature rather than growing the file.
	signFixture(t, app, sign)
	if second, err := os.ReadFile(executable); err != nil || !bytes.Equal(first, second) {
		t.Fatalf("signing twice changes the program: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(app, "Contents/_CodeSignature/CodeResources"))
	if err != nil {
		t.Fatal(err)
	}
	v, err := plist.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	files := v.(map[string]any)["files2"].(map[string]any)
	for name, want := range map[string]string{
		"MacOS/helper": "requirement", "PlugIns/More.appex": "requirement", "Resources/a & b.txt": "hash2",
		"Resources/en.lproj/InfoPlist.strings": "optional", "Resources/link": "symlink",
	} {
		if entry, _ := files[name].(map[string]any); entry[want] == nil {
			t.Errorf("the seal has %v for %s, want a %s", entry, name, want)
		}
	}
	if len(files) != 5 {
		t.Errorf("the seal names %d files, want 5: %v", len(files), files)
	}
}

func testKey(t *testing.T, extensions ...pkix.Extension) *authenticode.Key {
	t.Helper()
	private, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Developer ID Application: Example", OrganizationalUnit: []string{"TEAM123456"}},
		NotBefore: time.Now(), NotAfter: time.Now().Add(time.Hour), ExtraExtensions: extensions,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &private.PublicKey, private)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return &authenticode.Key{Private: private, Cert: cert}
}

// A certificate's signature names its team and a designated requirement that the next version meets too, which a seal around it repeats.
func TestSignWithCertificate(t *testing.T) {
	key := testKey(t, pkix.Extension{Id: oidDeveloperIDLeaf, Value: []byte{5, 0}})
	file := filepath.Join(t.TempDir(), "tool")
	if err := os.WriteFile(file, program(cpuARM64), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Sign(file, Options{Identity: key, Identifier: "dev.example.tool", Runtime: true}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	m, err := parseImage(data)
	if err != nil {
		t.Fatal(err)
	}
	s, err := readSignature(m.embedded())
	if err != nil {
		t.Fatal(err)
	}
	if s.adhoc || !bytes.Contains(m.embedded(), []byte("\x00TEAM123456\x00")) {
		t.Error("the code directory does not name the certificate's team")
	}
	got, err := requirementText(s.requirement)
	want := `identifier "dev.example.tool" and anchor apple generic and certificate 1[field.1.2.840.113635.100.6.2.6] exists and certificate leaf[field.1.2.840.113635.100.6.1.13] exists and certificate leaf[subject.OU] = "TEAM123456"`
	if err != nil || got != want {
		t.Errorf("the designated requirement is %s, %v, want %s", got, err, want)
	}
	if _, err := macho.Open(file); err != nil {
		t.Error(err)
	}
}

// The chain above each of Apple's issuing authorities ends at a root, as a signature must carry it.
func TestChain(t *testing.T) {
	for _, c := range authorities() {
		if bytes.Equal(c.RawSubject, c.RawIssuer) {
			continue
		}
		if chain := Chain(c); len(chain) != 1 || !bytes.Equal(chain[0].RawSubject, chain[0].RawIssuer) {
			t.Errorf("%s %v has a chain of %d", c.Subject.CommonName, c.Subject.OrganizationalUnit, len(chain))
		}
	}
	if chain := Chain(testKey(t).Cert); chain != nil {
		t.Errorf("a certificate Apple did not issue has a chain of %d", len(chain))
	}
}

// A disk image's signature lies before its trailer, which points to it, and signing again replaces it.
func TestSignDiskImage(t *testing.T) {
	content := bytes.Repeat([]byte("image"), 1000)
	trailer := make([]byte, trailerSize)
	copy(trailer, "koly")
	file := filepath.Join(t.TempDir(), "image.dmg")
	if err := os.WriteFile(file, append(bytes.Clone(content), trailer...), 0o644); err != nil {
		t.Fatal(err)
	}
	var first []byte
	for range 2 {
		if err := Sign(file, Options{}); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if first == nil {
			first = data
		} else if !bytes.Equal(first, data) {
			t.Error("signing twice changes the image")
		}
		end, ok := diskImageTrailer(data)
		if !ok {
			t.Fatal("the image lost its trailer")
		}
		offset, size := binary.BigEndian.Uint64(end[trailerSignatureOffset:]), binary.BigEndian.Uint64(end[trailerSignatureSize:])
		if offset != uint64(len(content)) || offset+size != uint64(len(data)-trailerSize) {
			t.Fatalf("the trailer gives a signature of %d bytes at %d", size, offset)
		}
		if _, err := readSignature(data[offset : offset+size]); err != nil {
			t.Error(err)
		}
		if sum := sha256.Sum256(data[:offset]); !bytes.Contains(data[offset:], sum[:]) {
			t.Error("the signature does not cover the image")
		}
	}
}

// A ticket joins a disk image's signature and a bundle's contents without changing what either signature covers, and a second one replaces it.
func TestStaple(t *testing.T) {
	app := fixtureApp(t)
	signFixture(t, app, func(file string, o Options) {
		if err := Sign(file, o); err != nil {
			t.Fatal(err)
		}
	})
	image := filepath.Join(t.TempDir(), "image.dmg")
	if err := os.WriteFile(image, append([]byte("image"), append([]byte("koly"), make([]byte, trailerSize-4)...)...), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Staple(image, []byte("ticket")); err == nil {
		t.Error("stapled an unsigned disk image")
	}
	if err := Sign(image, Options{}); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{app, image} {
		before, err := CDHash(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, ticket := range []string{"old", "ticket"} {
			if err := Staple(file, []byte(ticket)); err != nil {
				t.Fatal(err)
			}
		}
		if after, err := CDHash(file); err != nil || !bytes.Equal(before, after) {
			t.Errorf("stapling changed the signature of %s: %v", file, err)
		}
	}
	if got, err := os.ReadFile(filepath.Join(app, "Contents/CodeResources")); err != nil || string(got) != "ticket" {
		t.Errorf("the app holds the ticket %q, %v", got, err)
	}
	data, err := os.ReadFile(image)
	if err != nil {
		t.Fatal(err)
	}
	trailer, _ := diskImageTrailer(data)
	_, signature, err := diskImageSignature(data, trailer)
	if err != nil {
		t.Fatal(err)
	}
	blobs, err := signatureBlobs(signature)
	if err != nil {
		t.Fatal(err)
	}
	if got := findBlob(blobs, slotTicket); len(blobs) != 4 || string(got[8:]) != "ticket" {
		t.Errorf("the image's signature has %d parts and the ticket %q", len(blobs), got)
	}
}

func TestThin(t *testing.T) {
	dir := t.TempDir()
	arm, intel, both := filepath.Join(dir, "arm"), filepath.Join(dir, "intel"), filepath.Join(dir, "both")
	write(t, dir, map[string]string{"arm": string(program(cpuARM64)), "intel": string(program(cpuAMD64))})
	if err := Join(both, arm, intel); err != nil {
		t.Fatal(err)
	}
	f, err := macho.OpenFat(both)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	for arch, file := range map[string]string{"arm64": arm, "x86_64": intel} {
		out := filepath.Join(dir, "thin")
		if err := Thin(out, both, arch); err != nil {
			t.Fatal(err)
		}
		got, _ := os.ReadFile(out)
		if want, _ := os.ReadFile(file); !bytes.Equal(got, want) {
			t.Errorf("the %s architecture changed on its way through a universal file", arch)
		}
	}
	if err := Join(both, arm, arm); err == nil {
		t.Error("joined two files of one architecture")
	}
}

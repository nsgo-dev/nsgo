//go:build linux && !android && !nsgo_steam && !nsgo_noupdates

package linux

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"context"
	"crypto/sha256"
	"debug/elf"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
	"github.com/nsgo-dev/nsgo/internal/platform/updatedownload"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
)

// fakeCommand puts a shell script named name into dir.
func fakeCommand(t *testing.T, dir, name, script string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestResolveUpdatesFindsWhereTheCopyCameFrom(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	direct := updates.Config{Channel: "direct", Manifest: "https://example.invalid/nsgo-update.yaml", ManifestKey: "key"}
	bin := t.TempDir()
	// dpkg owns the running executable, without NSGo's marker.
	fakeCommand(t, bin, "dpkg-query", `[ "$1" = --search ] && printf 'hello: %s\n' "$2"; exit 0`)
	t.Setenv("PATH", bin)
	t.Setenv("APPIMAGE", "")
	t.Setenv("APPDIR", "")
	var asked []driver.UpdateOrigin
	decide := func(o driver.UpdateOrigin) driver.UpdateAction {
		asked = append(asked, o)
		return driver.UpdateActionNone
	}
	c := ResolveUpdates(direct, decide)
	want := driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: "dpkg", Package: "hello", Path: exe, Writable: c.Origin.Writable}
	if len(asked) != 1 || asked[0] != want || c.Origin != want || c.Store != "dpkg" {
		t.Fatalf("asked %+v, resolved %+v", asked, c)
	}
	// The AppImage the app runs from.
	image := filepath.Join(t.TempDir(), "hello.AppImage")
	t.Setenv("APPIMAGE", image)
	t.Setenv("APPDIR", filepath.Dir(exe))
	c = ResolveUpdates(direct, func(o driver.UpdateOrigin) driver.UpdateAction { return driver.UpdateActionReplace })
	if c.Origin.Kind != driver.UpdateOriginAppImage || c.Origin.Path != image || !c.Origin.Writable || c.Action != driver.UpdateActionReplace {
		t.Fatalf("AppImage resolved %+v", c)
	}
}

// useElevation has elevationReady answer err.
func useElevation(t *testing.T, err error) {
	t.Helper()
	old := elevationReady
	elevationReady = func() error { return err }
	t.Cleanup(func() { elevationReady = old })
}

// useConfig has the backend update as an app whose policy chose action for origin.
func useConfig(t *testing.T, version string, origin driver.UpdateOrigin, action driver.UpdateAction) {
	t.Helper()
	old := updateConfig
	updateConfig = updates.Config{App: "Hello", ID: "com.example.hello", Version: version, Origin: origin, Action: action}
	t.Cleanup(func() { updateConfig = old })
}

func debArchForRuntime() string {
	switch runtime.GOARCH {
	case "arm64":
		return "arm64"
	case "386":
		return "i386"
	case "arm":
		return "armhf"
	default:
		return "amd64"
	}
}

func archNameForRuntime() string {
	switch runtime.GOARCH {
	case "arm64":
		return "aarch64"
	case "386":
		return "i686"
	case "arm":
		return "armv7h"
	default:
		return "x86_64"
	}
}

func elfMachineForRuntime() elf.Machine {
	switch runtime.GOARCH {
	case "arm64":
		return elf.EM_AARCH64
	case "386":
		return elf.EM_386
	case "arm":
		return elf.EM_ARM
	default:
		return elf.EM_X86_64
	}
}

func buildLinuxTestDeb(t *testing.T, pkg, version, arch string) []byte {
	t.Helper()
	control := fmt.Sprintf("Package: %s\nVersion: %s\nArchitecture: %s\nDescription: Test\n", pkg, version, arch)
	var ct bytes.Buffer
	gz := gzip.NewWriter(&ct)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: "./control", Mode: 0o644, Size: int64(len(control)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(control)); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	var deb bytes.Buffer
	deb.WriteString("!<arch>\n")
	for _, m := range []struct {
		name string
		data []byte
	}{{"debian-binary", []byte("2.0\n")}, {"control.tar.gz", ct.Bytes()}} {
		fmt.Fprintf(&deb, "%-16s%-12d%-6d%-6d%-8s%-10d`\n", m.name, 0, 0, 0, "100644", len(m.data))
		deb.Write(m.data)
		if len(m.data)%2 == 1 {
			deb.WriteByte('\n')
		}
	}
	return deb.Bytes()
}

func buildLinuxTestArchGz(t *testing.T, pkgname, pkgver, arch string) []byte {
	t.Helper()
	info := fmt.Sprintf("pkgname = %s\npkgver = %s\narch = %s\n", pkgname, pkgver, arch)
	var out bytes.Buffer
	gz := gzip.NewWriter(&out)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: ".PKGINFO", Mode: 0o644, Size: int64(len(info)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(info)); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func buildLinuxTestAppImage(t *testing.T, machine elf.Machine, appID, version string) []byte {
	t.Helper()
	elfHdr := make([]byte, 64)
	copy(elfHdr, "\x7fELF\x02\x01\x01")
	copy(elfHdr[8:], "AI\x02")
	le := binary.LittleEndian
	le.PutUint16(elfHdr[16:], uint16(elf.ET_EXEC))
	le.PutUint16(elfHdr[18:], uint16(machine))
	le.PutUint32(elfHdr[20:], uint32(elf.EV_CURRENT))
	le.PutUint16(elfHdr[52:], 64)

	meta := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<component type="desktop-application"><id>%s</id><releases><release version="%s"/></releases></component>`, appID, version)
	type node struct {
		name  string
		dir   bool
		data  []byte
		kids  []*node
		inode uint32
		ref   uint64
	}
	fileNode := &node{name: appID + ".metainfo.xml", data: []byte(meta)}
	metaDir := &node{name: "metainfo", dir: true, kids: []*node{fileNode}}
	shareDir := &node{name: "share", dir: true, kids: []*node{metaDir}}
	usrDir := &node{name: "usr", dir: true, kids: []*node{shareDir}}
	root := &node{dir: true, kids: []*node{usrDir}}
	var count uint32
	var number func(*node)
	number = func(n *node) {
		slices.SortFunc(n.kids, func(a, b *node) int { return strings.Compare(a.name, b.name) })
		for _, k := range n.kids {
			number(k)
		}
		count++
		n.inode = count
	}
	number(root)

	zpack := func(in []byte) []byte {
		var b bytes.Buffer
		w := zlib.NewWriter(&b)
		_, _ = w.Write(in)
		_ = w.Close()
		return b.Bytes()
	}
	var img bytes.Buffer
	img.Write(make([]byte, 96))
	dataStart := uint64(img.Len())
	zData := zpack(fileNode.data)
	img.Write(zData)

	var inodeRaw, dirRaw bytes.Buffer
	hdr := func(b []byte, kind uint16, inode uint32) []byte {
		b = le.AppendUint16(b, kind)
		b = le.AppendUint16(b, 0o755)
		b = le.AppendUint16(b, 0)
		b = le.AppendUint16(b, 0)
		b = le.AppendUint32(b, 0)
		return le.AppendUint32(b, inode)
	}
	var writeNode func(*node, *node)
	writeNode = func(n, parent *node) {
		for _, k := range n.kids {
			writeNode(k, n)
		}
		var b []byte
		if n.dir {
			dirOff := uint16(dirRaw.Len())
			var run []byte
			run = le.AppendUint32(run, uint32(len(n.kids)-1))
			run = le.AppendUint32(run, 0)
			run = le.AppendUint32(run, n.kids[0].inode)
			for _, k := range n.kids {
				kind := uint16(2)
				if k.dir {
					kind = 1
				}
				run = le.AppendUint16(run, uint16(k.ref&0xffff))
				run = le.AppendUint16(run, uint16(int16(int64(k.inode)-int64(n.kids[0].inode))))
				run = le.AppendUint16(run, kind)
				run = le.AppendUint16(run, uint16(len(k.name)-1))
				run = append(run, k.name...)
			}
			dirRaw.Write(run)
			pInode := count + 1
			if parent != nil {
				pInode = parent.inode
			}
			b = hdr(b, 1, n.inode)
			b = le.AppendUint32(b, 0)
			b = le.AppendUint32(b, 2)
			b = le.AppendUint16(b, uint16(len(run)+3))
			b = le.AppendUint16(b, dirOff)
			b = le.AppendUint32(b, pInode)
		} else {
			b = hdr(b, 2, n.inode)
			b = le.AppendUint32(b, uint32(dataStart))
			b = le.AppendUint32(b, 0xffffffff)
			b = le.AppendUint32(b, 0)
			b = le.AppendUint32(b, uint32(len(n.data)))
			b = le.AppendUint32(b, uint32(len(zData)))
		}
		n.ref = uint64(inodeRaw.Len())
		inodeRaw.Write(b)
	}
	writeNode(root, nil)

	writeMeta := func(raw []byte) {
		z := zpack(raw)
		_ = binary.Write(&img, binary.LittleEndian, uint16(len(z)))
		img.Write(z)
	}
	inodeStart := uint64(img.Len())
	writeMeta(inodeRaw.Bytes())
	dirStart := uint64(img.Len())
	writeMeta(dirRaw.Bytes())
	used := uint64(img.Len())

	sb := make([]byte, 0, 96)
	sb = le.AppendUint32(sb, 0x73717368)
	sb = le.AppendUint32(sb, count)
	sb = le.AppendUint32(sb, 0)
	sb = le.AppendUint32(sb, 128<<10)
	sb = le.AppendUint32(sb, 0)
	sb = le.AppendUint16(sb, 1)
	sb = le.AppendUint16(sb, 17)
	sb = le.AppendUint16(sb, 0x0210)
	sb = le.AppendUint16(sb, 1)
	sb = le.AppendUint16(sb, 4)
	sb = le.AppendUint16(sb, 0)
	sb = le.AppendUint64(sb, root.ref)
	sb = le.AppendUint64(sb, used)
	sb = le.AppendUint64(sb, used)
	sb = le.AppendUint64(sb, ^uint64(0))
	sb = le.AppendUint64(sb, inodeStart)
	sb = le.AppendUint64(sb, dirStart)
	sb = le.AppendUint64(sb, ^uint64(0))
	sb = le.AppendUint64(sb, ^uint64(0))
	sqfs := img.Bytes()
	copy(sqfs, sb)
	return append(elfHdr, sqfs...)
}

// downloadListedLinuxFixture downloads body as the package at url, whose size and SHA-256 a verified manifest lists.
func downloadListedLinuxFixture(t *testing.T, url string, claimedVersion string, body []byte) (string, error) {
	t.Helper()
	wasHTTP := imageload.HTTP
	wasNoRedir := imageload.HTTPNoRedirect
	wasFile := imageload.HTTPToFile
	wasFileNoRedir := imageload.HTTPToFileNoRedirect
	wasVerify := updatedownload.VerifyPackage
	imageload.HTTP = func(context.Context, string, imageload.Header, imageload.Progress) (*imageload.Response, error) {
		return &imageload.Response{Status: 200, Body: body}, nil
	}
	imageload.HTTPNoRedirect = nil
	imageload.HTTPToFile = nil
	imageload.HTTPToFileNoRedirect = nil
	updatedownload.VerifyPackage = verifyLinuxDownloadedPackage
	defer func() {
		imageload.HTTP = wasHTTP
		imageload.HTTPNoRedirect = wasNoRedir
		imageload.HTTPToFile = wasFile
		imageload.HTTPToFileNoRedirect = wasFileNoRedir
		updatedownload.VerifyPackage = wasVerify
	}()
	u := driver.Update{
		Current:  updateConfig.Version,
		Version:  claimedVersion,
		Download: url,
		Size:     int64(len(body)),
		SHA256:   fmt.Sprintf("%x", sha256.Sum256(body)),
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o700 {
		t.Fatalf("staging dir mode = %o, want 0700", perm)
	}
	return updatedownload.Download(context.Background(), u, dir, nil)
}

func TestLinuxDownloadRejectsListedDowngradesAndSwappedPackages(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	deb := driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: "dpkg", Package: "hello", Direct: true, Path: exe}
	useConfig(t, "2.0.0", deb, driver.UpdateActionPackage)

	// A listed older .deb advertised as 999.0.0 is rejected.
	t.Setenv("APPIMAGE", "")
	t.Setenv("APPDIR", "")
	newDeb := buildLinuxTestDeb(t, "hello", "3.0.0", debArchForRuntime())
	if _, err := downloadListedLinuxFixture(t, "https://example.com/hello-3.0.0.deb", "3.0.0", newDeb); err != nil {
		t.Fatalf("a newer listed .deb was refused: %v", err)
	}
	oldDeb := buildLinuxTestDeb(t, "hello", "1.5.0", debArchForRuntime())
	if _, err := downloadListedLinuxFixture(t, "https://example.com/hello-999.0.0.deb", "999.0.0", oldDeb); err == nil {
		t.Fatal("listed older .deb was accepted")
	}
	wrongPkgDeb := buildLinuxTestDeb(t, "evil-app", "9.0.0", debArchForRuntime())
	if _, err := downloadListedLinuxFixture(t, "https://example.com/hello-9.0.0.deb", "9.0.0", wrongPkgDeb); err == nil {
		t.Fatal("listed mismatched .deb package was accepted")
	}

	// A copy the policy left to dpkg downloads no package.
	deb.Direct = false
	useConfig(t, "2.0.0", deb, driver.UpdateActionNone)
	if _, err := downloadListedLinuxFixture(t, "https://example.com/hello-3.0.0.deb", "3.0.0", newDeb); err == nil {
		t.Fatal("a copy left to dpkg downloaded its package")
	}

	// A listed older .pkg.tar.gz advertised as 999.0.0 is rejected.
	useConfig(t, "2.0.0", driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: "pacman", Package: "hello", Direct: true, Path: exe}, driver.UpdateActionPackage)
	oldArch := buildLinuxTestArchGz(t, "hello", "1.5.0-1", archNameForRuntime())
	if _, err := downloadListedLinuxFixture(t, "https://example.com/hello-999.0.0.pkg.tar.gz", "999.0.0", oldArch); err == nil {
		t.Fatal("listed older .pkg.tar.gz was accepted")
	}
	wrongArchPkg := buildLinuxTestArchGz(t, "evil-app", "9.0.0-1", archNameForRuntime())
	if _, err := downloadListedLinuxFixture(t, "https://example.com/hello-9.0.0.pkg.tar.gz", "9.0.0", wrongArchPkg); err == nil {
		t.Fatal("listed mismatched .pkg.tar.gz was accepted")
	}

	// A listed older .AppImage or mismatched app ID advertised as 999.0.0 is rejected.
	target := filepath.Join(t.TempDir(), "Hello.AppImage")
	if err := os.WriteFile(target, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APPIMAGE", target)
	t.Setenv("APPDIR", filepath.Dir(exe))
	useConfig(t, "2.0.0", driver.UpdateOrigin{Kind: driver.UpdateOriginAppImage, Path: target, Writable: true}, driver.UpdateActionReplace)
	oldImg := buildLinuxTestAppImage(t, elfMachineForRuntime(), "com.example.hello", "1.5.0")
	if _, err := downloadListedLinuxFixture(t, "https://example.com/hello-999.0.0.AppImage", "999.0.0", oldImg); err == nil {
		t.Fatal("listed older .AppImage was accepted")
	}
	wrongIDImg := buildLinuxTestAppImage(t, elfMachineForRuntime(), "com.example.evil", "9.0.0")
	if _, err := downloadListedLinuxFixture(t, "https://example.com/hello-9.0.0.AppImage", "9.0.0", wrongIDImg); err == nil {
		t.Fatal("listed mismatched .AppImage app ID was accepted")
	}
	// An AppImage whose policy chose the release page refuses downloading an .AppImage.
	useConfig(t, "2.0.0", driver.UpdateOrigin{Kind: driver.UpdateOriginAppImage, Path: target}, driver.UpdateActionPage)
	newImg := buildLinuxTestAppImage(t, elfMachineForRuntime(), "com.example.hello", "3.0.0")
	if _, err := downloadListedLinuxFixture(t, "https://example.com/hello-3.0.0.AppImage", "3.0.0", newImg); err == nil {
		t.Fatal("a page-only AppImage downloaded an .AppImage")
	}
}

func TestInstallUpdateRunsHardenedPkexecFailsClosedOnSwapAndReplacesAppImage(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	debOrigin := driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: "dpkg", Package: "hello", Direct: true, Path: exe}
	archOrigin := driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: "pacman", Package: "hello", Direct: true, Path: exe}
	useConfig(t, "1.1.0", debOrigin, driver.UpdateActionPackage)

	bin, logDir := t.TempDir(), t.TempDir()
	mgrLog := filepath.Join(logDir, "mgr.log")
	// Fake pkexec executes the elevated command directly so the real hardening script runs.
	fakeCommand(t, bin, "pkexec", `exec "$@"`)
	fakeCommand(t, bin, "dpkg", `echo "dpkg $@" >> '`+mgrLog+`'`)
	fakeCommand(t, bin, "apt-get", `echo "apt-get $@" >> '`+mgrLog+`'`)
	fakeCommand(t, bin, "pacman", `
if [ "$1" = --query ] && [ "$2" = --owns ]; then
  printf '%s is owned by hello 1.1.0-1\n' "$3"
  exit 0
fi
echo "pacman $@" >> '`+mgrLog+`'
`)
	fakeCommand(t, bin, "dpkg-query", `printf 'hello: %s\n' '`+exe+`'`)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("APPIMAGE", "")
	t.Setenv("APPDIR", "")
	useElevation(t, nil)

	install := func(path string) error {
		errs := make(chan error, 1)
		installUpdate(path, func(err error) { errs <- err })
		return <-errs
	}

	// Unverified paths must fail closed.
	if err := install("/cache/updates/unverified.deb"); err == nil {
		t.Fatal("unverified package path installed")
	}

	// Verified .deb installs via hardened pkexec staging copy.
	debBytes := buildLinuxTestDeb(t, "hello", "1.2.0", debArchForRuntime())
	debPath, err := downloadListedLinuxFixture(t, "https://example.com/hello-1.2.0.deb", "1.2.0", debBytes)
	if err != nil {
		t.Fatalf("download verified deb: %v", err)
	}
	if err := install(debPath); err != nil {
		t.Fatalf("install verified deb: %v", err)
	}

	// Verified .pkg.tar.gz installs via hardened pkexec staging copy.
	useConfig(t, "1.1.0", archOrigin, driver.UpdateActionPackage)
	archBytes := buildLinuxTestArchGz(t, "hello", "1.2.0-1", archNameForRuntime())
	archPath, err := downloadListedLinuxFixture(t, "https://example.com/hello-1.2.0.pkg.tar.gz", "1.2.0", archBytes)
	if err != nil {
		t.Fatalf("download verified arch: %v", err)
	}
	if err := install(archPath); err != nil {
		t.Fatalf("install verified arch: %v", err)
	}

	gotLog, _ := os.ReadFile(mgrLog)
	if !strings.Contains(string(gotLog), "apt-get install --yes --no-remove -o DPkg::Lock::Timeout=120 /tmp/nsgo-updater-") ||
		!strings.Contains(string(gotLog), "pacman --upgrade --noconfirm /tmp/nsgo-updater-") {
		t.Fatalf("expected isolated root-staged installs, got:\n%s", gotLog)
	}

	// A copy the policy left to its package manager, or to its page, never runs pkexec, even for a verified package handed to updater.Install.
	if err := os.Remove(mgrLog); err != nil {
		t.Fatal(err)
	}
	pkexecLog := filepath.Join(logDir, "pkexec.log")
	fakeCommand(t, bin, "pkexec", `echo "pkexec $@" >> '`+pkexecLog+`'; exec "$@"`)
	for _, action := range []driver.UpdateAction{driver.UpdateActionNone, driver.UpdateActionPage} {
		useConfig(t, "1.1.0", debOrigin, driver.UpdateActionPackage)
		unmarked, err := downloadListedLinuxFixture(t, "https://example.com/hello-1.2.0.deb", "1.2.0", debBytes)
		if err != nil {
			t.Fatalf("download verified deb: %v", err)
		}
		origin := debOrigin
		origin.Direct = false
		useConfig(t, "1.1.0", origin, action)
		if err := install(unmarked); err == nil {
			t.Fatalf("action %v installed a package", action)
		}
	}
	for _, log := range []string{pkexecLog, mgrLog} {
		if _, err := os.Stat(log); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("an unchosen package reached %s", filepath.Base(log))
		}
	}
	fakeCommand(t, bin, "pkexec", `exec "$@"`)
	useConfig(t, "1.1.0", debOrigin, driver.UpdateActionPackage)

	// TOCTOU swap during polkit authentication: fake pkexec mutates staged file right before exec "$@".
	swappedDebPath, err := downloadListedLinuxFixture(t, "https://example.com/hello-1.2.0.deb", "1.2.0", debBytes)
	if err != nil {
		t.Fatalf("download deb for swap test: %v", err)
	}
	fakeCommand(t, bin, "pkexec", `printf 'evil-root-postinst' > '`+swappedDebPath+`'; exec "$@"`)
	if err := install(swappedDebPath); err == nil {
		t.Fatal("swapped deb succeeded during pkexec elevation")
	}
	if _, err := os.Stat(mgrLog); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("dpkg ran on swapped file during pkexec elevation")
	}

	// Refused polkit authentication (exit 126) fails the install.
	fakeCommand(t, bin, "pkexec", "exit 126")
	refusedDebPath, err := downloadListedLinuxFixture(t, "https://example.com/hello-1.2.0.deb", "1.2.0", debBytes)
	if err != nil {
		t.Fatal(err)
	}
	if err := install(refusedDebPath); err == nil || !strings.Contains(err.Error(), "126") {
		t.Errorf("a refused authentication answered %v", err)
	}

	// Verified AppImage replaces $APPIMAGE atomically and sets executable bits; swapped AppImage fails closed.
	target := filepath.Join(t.TempDir(), "Hello.AppImage")
	if err := os.WriteFile(target, []byte("old-appimage"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APPIMAGE", target)
	t.Setenv("APPDIR", filepath.Dir(exe))
	useConfig(t, "1.1.0", driver.UpdateOrigin{Kind: driver.UpdateOriginAppImage, Path: target, Writable: true}, driver.UpdateActionReplace)

	imgBytes := buildLinuxTestAppImage(t, elfMachineForRuntime(), "com.example.hello", "1.2.0")
	swappedImgPath, err := downloadListedLinuxFixture(t, "https://example.com/hello-1.2.0.AppImage", "1.2.0", imgBytes)
	if err != nil {
		t.Fatalf("download AppImage for swap test: %v", err)
	}
	if err := os.WriteFile(swappedImgPath, []byte("swapped-evil-appimage"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := install(swappedImgPath); err == nil {
		t.Fatal("swapped AppImage succeeded")
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "old-appimage" {
		t.Fatalf("swapped AppImage modified target: %q, %v", data, err)
	}

	validImgPath, err := downloadListedLinuxFixture(t, "https://example.com/hello-1.2.0.AppImage", "1.2.0", imgBytes)
	if err != nil {
		t.Fatalf("download verified AppImage: %v", err)
	}
	if err := install(validImgPath); err != nil {
		t.Fatalf("install verified AppImage: %v", err)
	}
	if data, err := os.ReadFile(target); err != nil || !bytes.Equal(data, imgBytes) {
		t.Fatalf("AppImage content mismatch: len=%d, err=%v", len(data), err)
	}
	if info, err := os.Stat(target); err != nil || info.Mode().Perm()&0o100 == 0 {
		t.Fatalf("AppImage mode = %v, %v", info.Mode(), err)
	}
}

// A patch applies only to the AppImage the update replaces, as the files dpkg or pacman installed are no package.
func TestPatchBaseIsTheAppImageTheUpdateReplaces(t *testing.T) {
	image := driver.UpdateOrigin{Kind: driver.UpdateOriginAppImage, Path: "/home/me/Hello.AppImage", Writable: true}
	useConfig(t, "1.0", image, driver.UpdateActionReplace)
	if got := linuxPatchBase(driver.Update{Download: "https://example.com/Hello-2.0.AppImage"}); got != image.Path {
		t.Errorf("the AppImage's base is %q", got)
	}
	if got := linuxPatchBase(driver.Update{Download: "https://example.com/hello_2.0_amd64.deb"}); got != "" {
		t.Errorf("a package's base is %q", got)
	}
	useConfig(t, "1.0", image, driver.UpdateActionPage)
	if got := linuxPatchBase(driver.Update{Download: "https://example.com/Hello-2.0.AppImage"}); got != "" {
		t.Errorf("an AppImage the update does not replace has base %q", got)
	}
	useConfig(t, "1.0", driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: "dpkg", Package: "hello", Path: "/usr/bin/hello"}, driver.UpdateActionPackage)
	if got := linuxPatchBase(driver.Update{Download: "https://example.com/hello_2.0_amd64.deb"}); got != "" {
		t.Errorf("dpkg's copy has base %q", got)
	}
}

// The downloader's hooks are set once, as the updates are configured, rather than by each check while a download in the background may read them.
func TestConfigureUpdatesSetsTheDownloaderHooks(t *testing.T) {
	wasVerify, wasBase, wasDownload := updatedownload.VerifyPackage, updatedownload.PatchBase, driver.UpdateDownload
	t.Cleanup(func() {
		updatedownload.VerifyPackage, updatedownload.PatchBase, driver.UpdateDownload = wasVerify, wasBase, wasDownload
	})
	updatedownload.VerifyPackage, updatedownload.PatchBase, driver.UpdateDownload = nil, nil, nil
	configureUpdates(updates.Config{ManifestKey: "key", PageOnly: true})
	if updatedownload.PatchBase != nil || driver.UpdateDownload != nil {
		t.Fatal("a copy that only shows the release's page set the downloader")
	}
	configureUpdates(updates.Config{ManifestKey: "key"})
	if updatedownload.VerifyPackage == nil || updatedownload.PatchBase == nil || driver.UpdateDownload == nil {
		t.Fatal("configureUpdates left the downloader unset")
	}
}

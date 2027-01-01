// Package macpkg writes and reads macOS installer packages, as productbuild makes them from one app: a xar archive of a description for the Installer and a component, whose payload is a compressed cpio archive with a bill of materials.
package macpkg

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/authenticode"
	"github.com/nsgo-dev/nsgo/cmd/nsgo/plist"
)

// Options says how a package is signed.
type Options struct {
	// Identity signs the package, which stays unsigned without one.
	Identity *authenticode.Key
	// Stamp, when set, adds a trusted time to the signature.
	Stamp authenticode.Stamper
}

const (
	typeMask = 0o170000
	typeDir  = 0o040000
	typeFile = 0o100000
	typeLink = 0o120000
)

// entry is a file, folder or link a package installs, all of them root's.
type entry struct {
	id, parent int
	name, path string // path starts with "./"
	source     string
	mode       uint32
	modified   int64
	size       int64
	sum        uint32
	link       string
	slices     []slice
}

// component is what the package's descriptions say of the app.
type component struct {
	bundle                    string
	id, version, build, title string
	minimum                   string
	architectures             []string
	files                     int
	kilobytes                 int64
}

// Write makes the package out, which installs the app bundle app into /Applications.
func Write(out, app string, o Options) error {
	if err := write(out, app, o); err != nil {
		return fmt.Errorf("packaging %s: %w", filepath.Base(app), err)
	}
	return nil
}

func write(out, app string, o Options) (err error) {
	entries, err := readEntries(app)
	if err != nil {
		return err
	}
	c, err := describe(app, entries)
	if err != nil {
		return err
	}
	payload, err := os.CreateTemp(filepath.Dir(out), ".payload-*")
	if err != nil {
		return err
	}
	defer os.Remove(payload.Name())
	defer payload.Close()
	if err := writePayload(payload, entries); err != nil {
		return err
	}
	name := c.id + ".pkg"
	return writeArchive(out, []file{
		{path: name + "/Bom", data: billOfMaterials(entries)},
		{path: name + "/Payload", from: payload},
		{path: name + "/PackageInfo", data: c.packageInfo()},
		{path: "Distribution", data: c.distribution()},
	}, o)
}

// readEntries lists the folder the app goes to, then the app, each folder before what it holds.
func readEntries(app string) ([]*entry, error) {
	entries := []*entry{{id: 1, name: ".", path: ".", mode: typeDir | 0o755}}
	var walk func(source string, parent *entry) error
	walk = func(source string, parent *entry) error {
		info, err := os.Lstat(source)
		if err != nil {
			return err
		}
		e := &entry{id: len(entries) + 1, parent: parent.id, name: info.Name(), source: source, modified: info.ModTime().Unix()}
		e.path = parent.path + "/" + e.name
		entries = append(entries, e)
		switch info.Mode().Type() {
		case fs.ModeDir:
			children, err := os.ReadDir(source)
			if err != nil {
				return err
			}
			e.mode = typeDir | 0o755
			e.size = int64(32 * (len(children) + 2)) // as APFS counts a folder's
			for _, child := range children {
				if err := walk(filepath.Join(source, child.Name()), e); err != nil {
					return err
				}
			}
			return nil
		case fs.ModeSymlink:
			if e.link, err = os.Readlink(source); err != nil {
				return err
			}
			e.link = filepath.ToSlash(e.link)
			e.mode, e.size = typeLink|0o755, int64(len(e.link))
			var sum posixSum
			io.WriteString(&sum, e.link)
			e.sum = sum.sum()
			return nil
		case 0:
			if e.slices, err = readSlices(source); err != nil {
				return err
			}
			e.mode, e.size = typeFile|0o644, info.Size()
			// Windows keeps no such mode, and all code may have it.
			if info.Mode()&0o111 != 0 || runtime.GOOS == "windows" && len(e.slices) > 0 {
				e.mode |= 0o111
			}
			f, err := os.Open(source)
			if err != nil {
				return err
			}
			defer f.Close()
			var sum posixSum
			_, err = io.Copy(&sum, f)
			e.sum = sum.sum()
			return err
		}
		return fmt.Errorf("%s is no file, folder or link", source)
	}
	err := walk(app, entries[0])
	return entries, err
}

// describe reads the app's Info.plist, and its program's architectures from entries.
func describe(app string, entries []*entry) (*component, error) {
	data, err := os.ReadFile(filepath.Join(app, "Contents", "Info.plist"))
	if err != nil {
		return nil, err
	}
	v, err := plist.Decode(data)
	if err != nil {
		return nil, err
	}
	info, _ := v.(map[string]any)
	text := func(key string) string {
		s, _ := info[key].(string)
		return s
	}
	c := &component{
		bundle: filepath.Base(app), id: text("CFBundleIdentifier"), build: text("CFBundleVersion"),
		minimum: text("LSMinimumSystemVersion"), files: len(entries) - 1,
	}
	c.version = cmp.Or(text("CFBundleShortVersionString"), c.build)
	c.title = cmp.Or(text("CFBundleDisplayName"), text("CFBundleName"), strings.TrimSuffix(c.bundle, ".app"))
	if c.id == "" || c.version == "" || strings.ContainsAny(c.id, `/\`) {
		return nil, errors.New("its Info.plist needs a CFBundleIdentifier and a version")
	}
	program := "./" + c.bundle + "/Contents/MacOS/" + text("CFBundleExecutable")
	var size int64
	for _, e := range entries {
		size += e.size
		if e.path != program {
			continue
		}
		for _, a := range e.slices {
			switch a.cpu {
			case cpuX86:
				c.architectures = append(c.architectures, "x86_64")
			case cpuARM:
				c.architectures = append(c.architectures, "arm64")
			}
		}
	}
	slices.Sort(c.architectures)
	c.kilobytes = size / 1024
	return c, nil
}

// writePayload writes what entries name as a compressed cpio archive, in cpio's portable form.
func writePayload(w io.Writer, entries []*entry) error {
	z := gzip.NewWriter(w)
	header := func(inode int, mode uint32, modified int64, name string, size int64) error {
		if size >= 1<<33 {
			return fmt.Errorf("%s is larger than a package holds", name)
		}
		links := 1
		if mode&typeMask == typeDir {
			links = 2
		}
		// 18 bits hold an inode's number, which only tells links to one file apart.
		_, err := fmt.Fprintf(z, "070707%06o%06o%06o%06o%06o%06o%06o%011o%06o%011o%s\x00",
			inode>>18&0o777777, inode&0o777777, mode, 0, 0, links, 0, modified, len(name)+1, size, name)
		return err
	}
	for _, e := range entries {
		switch e.mode & typeMask {
		case typeDir:
			if err := header(e.id, e.mode, e.modified, e.path, 0); err != nil {
				return err
			}
		case typeLink:
			if err := header(e.id, e.mode, e.modified, e.path, e.size); err != nil {
				return err
			}
			if _, err := io.WriteString(z, e.link); err != nil {
				return err
			}
		default:
			if err := header(e.id, e.mode, e.modified, e.path, e.size); err != nil {
				return err
			}
			f, err := os.Open(e.source)
			if err != nil {
				return err
			}
			n, err := io.Copy(z, f)
			f.Close()
			if err != nil {
				return err
			}
			if n != e.size {
				return fmt.Errorf("%s changed while it was read", e.path)
			}
		}
	}
	if err := header(0, 0, 0, "TRAILER!!!", 0); err != nil {
		return err
	}
	return z.Close()
}

func attr(s string) string {
	var b bytes.Buffer
	xml.EscapeText(&b, []byte(s))
	return b.String()
}

// packageInfo describes the component to the Installer.
func (c *component) packageInfo() []byte {
	id, version, build, bundle := attr(c.id), attr(c.version), attr(c.build), attr(c.bundle)
	return fmt.Appendf(nil, `<?xml version="1.0" encoding="utf-8"?>
<pkg-info overwrite-permissions="true" relocatable="false" identifier="%[1]s" postinstall-action="none" version="%[2]s" format-version="2" generator-version="nsgo" install-location="/Applications" auth="root">
    <payload numberOfFiles="%[5]d" installKBytes="%[6]d"/>
    <bundle path="./%[4]s" id="%[1]s" CFBundleShortVersionString="%[2]s" CFBundleVersion="%[3]s"/>
    <bundle-version>
        <bundle id="%[1]s"/>
    </bundle-version>
    <upgrade-bundle>
        <bundle id="%[1]s"/>
    </upgrade-bundle>
    <update-bundle/>
    <atomic-update-bundle/>
    <strict-identifier>
        <bundle id="%[1]s"/>
    </strict-identifier>
    <relocate/>
</pkg-info>
`, id, version, build, bundle, c.files, c.kilobytes)
}

// distribution describes the whole package, its one component and what it needs to install.
func (c *component) distribution() []byte {
	id, version, build, bundle, title := attr(c.id), attr(c.version), attr(c.build), attr(c.bundle), attr(c.title)
	architectures, check := "", ""
	if len(c.architectures) > 0 {
		architectures = ` hostArchitectures="` + strings.Join(c.architectures, ",") + `"`
	}
	if c.minimum != "" {
		check = `    <volume-check>
        <allowed-os-versions>
            <os-version min="` + attr(c.minimum) + `"/>
        </allowed-os-versions>
    </volume-check>
`
	}
	return fmt.Appendf(nil, `<?xml version="1.0" encoding="utf-8"?>
<installer-gui-script minSpecVersion="2">
    <pkg-ref id="%[1]s">
        <bundle-version>
            <bundle CFBundleShortVersionString="%[2]s" CFBundleVersion="%[3]s" id="%[1]s" path="%[4]s"/>
        </bundle-version>
    </pkg-ref>
    <product id="%[1]s" version="%[2]s"/>
    <title>%[5]s</title>
    <options customize="never" require-scripts="false"%[6]s/>
%[7]s    <choices-outline>
        <line choice="default">
            <line choice="%[1]s"/>
        </line>
    </choices-outline>
    <choice id="default" title="%[5]s" versStr="%[2]s"/>
    <choice id="%[1]s" title="%[5]s" visible="false" customLocation="/Applications">
        <pkg-ref id="%[1]s"/>
    </choice>
    <pkg-ref id="%[1]s" version="%[2]s" onConclusion="none" installKBytes="%[8]d" updateKBytes="0">#%[1]s.pkg</pkg-ref>
</installer-gui-script>
`, id, version, build, bundle, title, architectures, check, c.kilobytes)
}

// Package updatemanifest reads, writes, signs and verifies nsgo-update.yaml, the one manifest of a release that lists every target's update packages ([updates]). nsgo build and nsgo sign updates write it; the apps that update from it will read it, so it links no YAML library: the manifest is a strict subset of YAML this package reads itself.
//
// The manifest is signed, not each package: its signatures, the last top-level key, cover the exact bytes before their line, and each names its algorithm and its key's ID ([updatekey]). The packages it lists are checked by their size and SHA-256.
//
// [updates]: https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/updates.md
package updatemanifest

import (
	"encoding/base64"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/updater/updatekey"
)

// FileName is the manifest's name, beside the packages it lists.
const FileName = "nsgo-update.yaml"

// Format is the version of the manifest's layout this package reads and writes. A reader refuses a manifest of a newer one, and ignores keys it does not know in one of its own, which later fields of this format add.
const Format = 1

// MaxSize bounds a manifest, whose notes are its largest part.
const MaxSize = 1 << 20

// Kind is how a package installs.
type Kind string

// The kinds a manifest lists.
const (
	// DMG is a macOS disk image holding the app.
	DMG Kind = "dmg"
	// Zip is a zip archive holding the macOS app.
	Zip Kind = "zip"
	// Setup is a Windows installer that runs quietly with /S and starts the app again with /RELAUNCH.
	Setup Kind = "setup"
	// Exe is a portable Windows executable that replaces the running one.
	Exe Kind = "exe"
	// Deb is a Debian package for dpkg.
	Deb Kind = "deb"
	// Pacman is an Arch package for pacman.
	Pacman Kind = "pacman"
	// AppImage is an AppImage that replaces the running one.
	AppImage Kind = "appimage"
	// APK is an Android package for its package installer.
	APK Kind = "apk"
)

// kindSystems are the systems each kind installs on.
var kindSystems = map[Kind]string{DMG: "macos", Zip: "macos", Setup: "windows", Exe: "windows", Deb: "linux", Pacman: "linux", AppImage: "linux", APK: "android"}

// System is the system the kind installs on, "" for a kind this package does not know, which a reader skips.
func (k Kind) System() string { return kindSystems[k] }

// Manifest is one release's update.
type Manifest struct {
	// Name is the app's name as users see it; "" for none.
	Name string
	// Version is the release's version, as users see it, and Build its build number, which orders releases.
	Version, Build string
	// Published is when the release was made, which a phased rollout counts from.
	Published time.Time
	// Page is the release's page, "" for none.
	Page string
	// Channel is the release channel it is offered on, "" for the default stream.
	Channel string
	// PhasedRollout is the interval, in whole seconds, between a phased rollout's seven groups; 0 offers it to everyone at once.
	PhasedRollout time.Duration
	// Notes are the release's notes in Markdown; "" for none.
	Notes string
	// Targets lists each target's packages, such as linux_x64's, in the order a reader prefers them.
	Targets map[string][]Package
}

// Package is an update package of a target.
type Package struct {
	// URL is where it downloads from: a path relative to the manifest, so that a mirror serving the release's directory serves it all, or an absolute https URL.
	URL string
	// Size is its length in bytes and SHA256 its digest in lowercase hex.
	Size   int64
	SHA256 string
	Kind   Kind
}

// Signature is a signature of the manifest.
type Signature struct {
	Algorithm updatekey.Algorithm
	// Key is the ID of the key that made it (updatekey.PublicKey.ID).
	Key   string
	Value []byte
}

// File is a manifest as read.
type File struct {
	Manifest
	// Signed is the bytes the signatures cover: everything before them.
	Signed     []byte
	Signatures []Signature
}

var (
	targetName  = regexp.MustCompile(`^[a-z0-9]+_[a-z0-9]+$`)
	channelName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	kindName    = regexp.MustCompile(`^[a-z0-9]+$`)
	algName     = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	keyID       = regexp.MustCompile(`^[0-9a-f]{16}$`)
	sha256Hex   = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// Marshal writes the manifest, unsigned: Sign appends its signatures. It writes the same manifest as the same bytes.
func (m *Manifest) Marshal() ([]byte, error) {
	if err := m.validate(); err != nil {
		return nil, err
	}
	var w writer
	w.int("", "format", Format)
	if m.Name != "" {
		w.value("", "name", m.Name)
	}
	w.value("", "version", m.Version)
	w.value("", "build", m.Build)
	w.value("", "published", m.Published.UTC().Format(time.RFC3339))
	if m.Page != "" {
		w.value("", "page", m.Page)
	}
	if m.Channel != "" {
		w.value("", "channel", m.Channel)
	}
	if m.PhasedRollout > 0 {
		w.int("", "phased_rollout", int64(m.PhasedRollout/time.Second))
	}
	if m.Notes != "" {
		w.value("", "notes", m.Notes)
	}
	w.open("", "targets")
	for _, target := range slices.Sorted(maps.Keys(m.Targets)) {
		w.open("  ", target)
		for _, pkg := range m.Targets[target] {
			w.value("    - ", "url", pkg.URL)
			w.int("      ", "size", pkg.Size)
			w.value("      ", "sha256", pkg.SHA256)
			w.value("      ", "kind", string(pkg.Kind))
		}
	}
	return []byte(w.b.String()), nil
}

// validate checks what Marshal writes, as Parse would read it.
func (m *Manifest) validate() error {
	for _, s := range []string{m.Name, m.Version, m.Build, m.Page, m.Channel, m.Notes} {
		if !utf8.ValidString(s) {
			return errors.New("text that is not UTF-8")
		}
	}
	if m.Version == "" || m.Build == "" {
		return errors.New("no version or build")
	}
	if m.Published.IsZero() {
		return errors.New("no publication date")
	}
	if m.Page != "" && !httpsURL(m.Page) {
		return fmt.Errorf("page %q is not an https URL", m.Page)
	}
	if m.Channel != "" && !channelName.MatchString(m.Channel) {
		return fmt.Errorf("release channel %q: use letters, digits, periods, hyphens and underscores", m.Channel)
	}
	if m.PhasedRollout < 0 || m.PhasedRollout%time.Second != 0 {
		return fmt.Errorf("phased rollout %v is not a whole number of seconds", m.PhasedRollout)
	}
	if len(m.Targets) == 0 {
		return errors.New("no targets")
	}
	for target, pkgs := range m.Targets {
		if !targetName.MatchString(target) {
			return fmt.Errorf("target %q", target)
		}
		if len(pkgs) == 0 {
			return fmt.Errorf("%s: no packages", target)
		}
		for _, pkg := range pkgs {
			if err := pkg.validate(); err != nil {
				return fmt.Errorf("%s: %w", target, err)
			}
		}
	}
	return nil
}

func (pkg Package) validate() error {
	if !validURL(pkg.URL) {
		return fmt.Errorf("package URL %q is neither a relative path nor an https URL", pkg.URL)
	}
	if pkg.Size <= 0 {
		return fmt.Errorf("%s: size %d", pkg.URL, pkg.Size)
	}
	if !sha256Hex.MatchString(pkg.SHA256) {
		return fmt.Errorf("%s: SHA-256 %q is not 64 lowercase hex digits", pkg.URL, pkg.SHA256)
	}
	if !kindName.MatchString(string(pkg.Kind)) {
		return fmt.Errorf("%s: kind %q", pkg.URL, pkg.Kind)
	}
	return nil
}

func httpsURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Scheme == "https" && u.Host != "" && u.User == nil
}

// validURL reports whether s is an https URL, or a relative path within the manifest's directory: no scheme, host, query, fragment, leading slash, backslash, or "." or ".." segment.
func validURL(s string) bool {
	if strings.HasPrefix(s, "https:") {
		return httpsURL(s)
	}
	u, err := url.Parse(s)
	if err != nil || s == "" || u.Scheme != "" || u.Host != "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || strings.ContainsAny(s, "\\?#") || strings.HasPrefix(u.Path, "/") {
		return false
	}
	for seg := range strings.SplitSeq(u.Path, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return false
		}
	}
	return true
}

// Resolve is pkg's URL against base, the manifest's own.
func (pkg Package) Resolve(base *url.URL) (*url.URL, error) {
	ref, err := url.Parse(pkg.URL)
	if err != nil {
		return nil, err
	}
	return base.ResolveReference(ref), nil
}

// Parse reads a manifest and its signatures, without verifying them.
func Parse(data []byte) (*File, error) {
	if len(data) > MaxSize {
		return nil, fmt.Errorf("%s is larger than %d bytes", FileName, MaxSize)
	}
	root, err := parseYAML(data)
	if err != nil {
		return nil, err
	}
	f := &File{Signed: data}
	d := decoder{}
	if format := d.int(root, "format", true); d.err == nil && format != Format {
		if format > Format {
			return nil, fmt.Errorf("format %d is newer than %d, which this reads", format, Format)
		}
		return nil, fmt.Errorf("format %d", format)
	}
	m := &f.Manifest
	m.Name = d.str(root, "name", false)
	m.Version = d.str(root, "version", true)
	m.Build = d.str(root, "build", true)
	if published := d.str(root, "published", true); d.err == nil {
		m.Published, err = time.Parse(time.RFC3339, published)
		if err != nil {
			d.fail(root.get("published"), "published %q is not an RFC 3339 time", published)
		}
	}
	m.Page = d.str(root, "page", false)
	m.Channel = d.str(root, "channel", false)
	if seconds := d.int(root, "phased_rollout", false); seconds > 0 && seconds <= int64(1<<63-1)/int64(time.Second) {
		m.PhasedRollout = time.Duration(seconds) * time.Second
	} else if d.err == nil && root.get("phased_rollout") != nil {
		d.fail(root.get("phased_rollout"), "phased_rollout %d is not a positive number of seconds", seconds)
	}
	m.Notes = d.str(root, "notes", false)
	if targets := d.mapping(root, "targets"); targets != nil {
		m.Targets = map[string][]Package{}
		for i, target := range targets.keys {
			pkgs := d.sequence(targets.values[i], target)
			for _, item := range pkgs {
				if item.kind != mappingNode {
					d.fail(item, "%s: expected a package's mapping", target)
					break
				}
				m.Targets[target] = append(m.Targets[target], Package{
					URL: d.str(item, "url", true), Size: d.int(item, "size", true), SHA256: d.str(item, "sha256", true), Kind: Kind(d.str(item, "kind", true)),
				})
			}
		}
	}
	if d.err != nil {
		return nil, d.err
	}
	if i := slices.Index(root.keys, "signatures"); i >= 0 {
		if i != len(root.keys)-1 {
			return nil, &syntaxError{root.values[i].line - 1, "signatures must be the last key"}
		}
		f.Signed = data[:root.starts[i]]
		for _, item := range d.sequence(root.values[i], "signatures") {
			if item.kind != mappingNode {
				d.fail(item, "expected a signature's mapping")
				break
			}
			sig := Signature{Algorithm: updatekey.Algorithm(d.str(item, "algorithm", true)), Key: d.str(item, "key", true)}
			value := d.str(item, "signature", true)
			if d.err != nil {
				break
			}
			if !algName.MatchString(string(sig.Algorithm)) || !keyID.MatchString(sig.Key) {
				d.fail(item, "signature of algorithm %q by key %q", sig.Algorithm, sig.Key)
				break
			}
			if sig.Value, err = base64.StdEncoding.Strict().DecodeString(value); err != nil || len(sig.Value) == 0 {
				d.fail(item, "signature by key %s is not base64", sig.Key)
				break
			}
			f.Signatures = append(f.Signatures, sig)
		}
		if d.err != nil {
			return nil, d.err
		}
	}
	if err := m.validate(); err != nil {
		return nil, err
	}
	return f, nil
}

// decoder reads typed values from the nodes, keeping its first error.
type decoder struct{ err error }

func (d *decoder) fail(n *node, format string, args ...any) {
	if d.err == nil {
		d.err = &syntaxError{n.line, fmt.Sprintf(format, args...)}
	}
}

func (d *decoder) field(m *node, key string, required bool) *node {
	v := m.get(key)
	if v == nil && required {
		d.fail(m, "no %s", key)
	}
	return v
}

func (d *decoder) str(m *node, key string, required bool) string {
	v := d.field(m, key, required)
	if v == nil {
		return ""
	}
	if v.kind != scalarNode || (v.plain && plainInt(v.text)) {
		d.fail(v, "%s: expected a string", key)
		return ""
	}
	return v.text
}

func (d *decoder) int(m *node, key string, required bool) int64 {
	v := d.field(m, key, required)
	if v == nil {
		return 0
	}
	if v.kind != scalarNode || !v.plain || !plainInt(v.text) {
		d.fail(v, "%s: expected an integer", key)
		return 0
	}
	n, _ := strconv.ParseInt(v.text, 10, 64)
	return n
}

func (d *decoder) mapping(m *node, key string) *node {
	v := d.field(m, key, true)
	if v != nil && v.kind != mappingNode {
		d.fail(v, "%s: expected a mapping", key)
		return nil
	}
	return v
}

func (d *decoder) sequence(v *node, key string) []*node {
	if v.kind != sequenceNode {
		d.fail(v, "%s: expected a list", key)
		return nil
	}
	return v.values
}

// Sign appends signatures of signed, a manifest Marshal wrote, by each key to those it already has, replacing one a key made before.
func Sign(signed []byte, have []Signature, keys ...updatekey.SecretKey) ([]byte, error) {
	sigs := slices.Clone(have)
	for _, key := range keys {
		value, err := key.Sign(signed)
		if err != nil {
			return nil, err
		}
		pub := key.Public()
		sig := Signature{Algorithm: pub.Algorithm(), Key: pub.ID(), Value: value}
		if i := slices.IndexFunc(sigs, func(s Signature) bool { return s.Key == sig.Key }); i >= 0 {
			sigs[i] = sig
		} else {
			sigs = append(sigs, sig)
		}
	}
	if len(sigs) == 0 {
		return slices.Clone(signed), nil
	}
	var w writer
	w.b.Write(signed)
	w.open("", "signatures")
	for _, sig := range sigs {
		w.value("  - ", "algorithm", string(sig.Algorithm))
		w.value("    ", "key", sig.Key)
		w.value("    ", "signature", base64.StdEncoding.EncodeToString(sig.Value))
	}
	return []byte(w.b.String()), nil
}

// Errors Verify returns.
var (
	ErrUnsigned  = errors.New("the manifest is unsigned")
	ErrUntrusted = errors.New("no signature by a trusted key")
)

// Verify checks the manifest's signatures against the trusted keys: each signature by one of them must verify, and at least one must be there. Signatures by other keys, or of algorithms this does not know, are left alone, so that a manifest can carry signatures for clients that trust other keys.
func (f *File) Verify(keys ...updatekey.PublicKey) error {
	if len(f.Signatures) == 0 {
		return ErrUnsigned
	}
	verified := false
	for _, sig := range f.Signatures {
		i := slices.IndexFunc(keys, func(k updatekey.PublicKey) bool { return k.ID() == sig.Key })
		if i < 0 {
			continue
		}
		key := keys[i]
		if sig.Algorithm != key.Algorithm() {
			return fmt.Errorf("the signature by key %s is %s, but the key is %s", sig.Key, sig.Algorithm, key.Algorithm())
		}
		if !key.Verify(f.Signed, sig.Value) {
			return fmt.Errorf("the %s signature by key %s does not verify", sig.Algorithm, sig.Key)
		}
		verified = true
	}
	if !verified {
		return ErrUntrusted
	}
	return nil
}

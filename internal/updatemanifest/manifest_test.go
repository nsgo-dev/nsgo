package updatemanifest

import (
	"bytes"
	"errors"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/nsgo-dev/nsgo/updater/updatekey"
)

func sampleManifest() Manifest {
	return Manifest{Name: "Hello World", App: "dev.example.hello", Releases: []Release{sampleRelease()}}
}

func sampleRelease() Release {
	return Release{
		Version: "1.2.0", Build: "12",
		Published: time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC),
		Page:      "https://github.com/example/hello/releases/tag/v1.2.0",
		Channel:   "beta", PhasedRollout: 24 * time.Hour,
		Notes: map[string]Notes{
			"":        {Text: "Faster `sync`, and:\n\n- A dark theme\n- \"Quotes\" and: colons"},
			"zh-Hans": {Text: "更快的同步：\n\n- 深色主题"},
			"ja":      {File: NotesFile{URL: "nsgo-update-notes-1.2.0.ja.md", Size: 120, SHA256: strings.Repeat("ef", 32)}},
		},
		Targets: map[string][]Package{
			"macos_universal": {{URL: "hello-1.2.0-macos-universal.dmg", Size: 9, SHA256: strings.Repeat("ab", 32), Kind: DMG}},
			"linux_x64": {
				{URL: "hello_1.2.0_amd64.deb", Size: 3, SHA256: strings.Repeat("01", 32), Kind: Deb},
				{URL: "https://mirror.example.com/hello-1.2.0-linux-x64.AppImage", Size: 4, SHA256: strings.Repeat("02", 32), Kind: AppImage, Patches: []Patch{
					{URL: "hello-1.1.0-to-1.2.0-linux-x64.AppImage.patch", Size: 2, SHA256: strings.Repeat("03", 32), BaseSize: 5, BaseSHA256: strings.Repeat("04", 32)},
				}},
			},
		},
	}
}

const sampleYAML = `format: 1
name: "Hello World"
app: dev.example.hello
version: "1.2.0"
build: "12"
published: "2026-12-15T10:00:00Z"
page: "https://github.com/example/hello/releases/tag/v1.2.0"
channel: beta
phased_rollout: 86400
notes: |-
  Faster ` + "`sync`" + `, and:

  - A dark theme
  - "Quotes" and: colons
localized_notes:
  ja:
    url: nsgo-update-notes-1.2.0.ja.md
    size: 120
    sha256: efefefefefefefefefefefefefefefefefefefefefefefefefefefefefefefef
  zh-Hans: |-
    更快的同步：

    - 深色主题
targets:
  linux_x64:
    - url: hello_1.2.0_amd64.deb
      size: 3
      sha256: "0101010101010101010101010101010101010101010101010101010101010101"
      kind: deb
    - url: "https://mirror.example.com/hello-1.2.0-linux-x64.AppImage"
      size: 4
      sha256: "0202020202020202020202020202020202020202020202020202020202020202"
      kind: appimage
      patches:
        - url: hello-1.1.0-to-1.2.0-linux-x64.AppImage.patch
          size: 2
          sha256: "0303030303030303030303030303030303030303030303030303030303030303"
          base_size: 5
          base_sha256: "0404040404040404040404040404040404040404040404040404040404040404"
  macos_universal:
    - url: hello-1.2.0-macos-universal.dmg
      size: 9
      sha256: abababababababababababababababababababababababababababababababab
      kind: dmg
`

func TestMarshal(t *testing.T) {
	m := sampleManifest()
	data, err := m.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != sampleYAML {
		t.Fatalf("Marshal wrote\n%s", data)
	}
	f, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(f.Manifest, m) || !bytes.Equal(f.Signed, data) || f.Signatures != nil {
		t.Fatalf("Parse read %+v", f)
	}
}

// The tool round-trips the manifest through YAML: what it writes YAML reads as the same manifest, as a YAML reader of another language would.
func TestYAMLReadsTheManifest(t *testing.T) {
	m := sampleManifest()
	body, _ := m.Marshal()
	key, _ := updatekey.Generate(updatekey.MLDSA65Ed25519)
	data, err := Sign(body, nil, key)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Format        int            `yaml:"format"`
		Name          string         `yaml:"name"`
		App           string         `yaml:"app"`
		Version       string         `yaml:"version"`
		Build         string         `yaml:"build"`
		Published     string         `yaml:"published"`
		Page          string         `yaml:"page"`
		Channel       string         `yaml:"channel"`
		PhasedRollout int64          `yaml:"phased_rollout"`
		Notes         string         `yaml:"notes"`
		Localized     map[string]any `yaml:"localized_notes"`
		Targets       map[string][]struct {
			URL     string `yaml:"url"`
			Size    int64  `yaml:"size"`
			SHA256  string `yaml:"sha256"`
			Kind    string `yaml:"kind"`
			Patches []struct {
				URL        string `yaml:"url"`
				Size       int64  `yaml:"size"`
				SHA256     string `yaml:"sha256"`
				BaseSize   int64  `yaml:"base_size"`
				BaseSHA256 string `yaml:"base_sha256"`
			} `yaml:"patches"`
		} `yaml:"targets"`
		Signatures []struct {
			Algorithm string `yaml:"algorithm"`
			Key       string `yaml:"key"`
			Signature string `yaml:"signature"`
		} `yaml:"signatures"`
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&doc); err != nil {
		t.Fatal(err)
	}
	r := m.Releases[0]
	if doc.Format != Format || doc.Name != m.Name || doc.App != m.App || doc.Version != r.Version || doc.Build != r.Build || doc.Published != "2026-12-15T10:00:00Z" ||
		doc.Page != r.Page || doc.Channel != r.Channel || doc.PhasedRollout != 86400 || doc.Notes != r.Notes[""].Text || len(doc.Targets) != 2 {
		t.Fatalf("YAML read %+v", doc)
	}
	ja, _ := doc.Localized["ja"].(map[string]any)
	if doc.Localized["zh-Hans"] != r.Notes["zh-Hans"].Text || ja["url"] != r.Notes["ja"].File.URL || ja["size"] != 120 || ja["sha256"] != r.Notes["ja"].File.SHA256 {
		t.Errorf("YAML read localized notes %+v", doc.Localized)
	}
	for target, pkgs := range r.Targets {
		for i, pkg := range pkgs {
			got := doc.Targets[target][i]
			if got.URL != pkg.URL || got.Size != pkg.Size || got.SHA256 != pkg.SHA256 || got.Kind != string(pkg.Kind) || len(got.Patches) != len(pkg.Patches) {
				t.Errorf("%s: YAML read %+v, want %+v", target, got, pkg)
				continue
			}
			for j, p := range pkg.Patches {
				if g := got.Patches[j]; g.URL != p.URL || g.Size != p.Size || g.SHA256 != p.SHA256 || g.BaseSize != p.BaseSize || g.BaseSHA256 != p.BaseSHA256 {
					t.Errorf("%s: YAML read patch %+v, want %+v", target, g, p)
				}
			}
		}
	}
	if len(doc.Signatures) != 1 || doc.Signatures[0].Algorithm != "mldsa65-ed25519" || doc.Signatures[0].Key != key.Public().ID() {
		t.Errorf("YAML read signatures %+v", doc.Signatures)
	}
	sameAsYAML(t, data)
}

func TestSignAndVerify(t *testing.T) {
	m := sampleManifest()
	body, _ := m.Marshal()
	ed, _ := updatekey.Generate(updatekey.Ed25519)
	hybrid, _ := updatekey.Generate(updatekey.MLDSA65Ed25519)
	other, _ := updatekey.Generate(updatekey.Ed25519)
	data, err := Sign(body, nil, ed, hybrid)
	if err != nil {
		t.Fatal(err)
	}
	f, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(f.Signed, body) || len(f.Signatures) != 2 {
		t.Fatalf("signed %d bytes of %d, %d signatures", len(f.Signed), len(body), len(f.Signatures))
	}
	for _, keys := range [][]updatekey.PublicKey{{ed.Public()}, {hybrid.Public()}, {other.Public(), hybrid.Public()}, {ed.Public(), hybrid.Public()}} {
		if err := f.Verify(keys...); err != nil {
			t.Errorf("Verify(%v): %v", keys, err)
		}
	}
	if err := f.Verify(other.Public()); !errors.Is(err, ErrUntrusted) {
		t.Errorf("another key: %v", err)
	}
	if err := f.Verify(); !errors.Is(err, ErrUntrusted) {
		t.Errorf("no keys: %v", err)
	}

	// Signing again with a key replaces its signature; another key's stays.
	again, err := Sign(f.Signed, f.Signatures, ed)
	if err != nil {
		t.Fatal(err)
	}
	if f2, err := Parse(again); err != nil || len(f2.Signatures) != 2 || f2.Verify(ed.Public(), hybrid.Public()) != nil {
		t.Errorf("re-signed: %v", err)
	}

	unsigned, _ := Parse(body)
	if err := unsigned.Verify(ed.Public()); !errors.Is(err, ErrUnsigned) {
		t.Errorf("unsigned: %v", err)
	}
}

func TestVerifyRejects(t *testing.T) {
	m := sampleManifest()
	body, _ := m.Marshal()
	ed, _ := updatekey.Generate(updatekey.Ed25519)
	hybrid, _ := updatekey.Generate(updatekey.MLDSA65Ed25519)
	for _, key := range []updatekey.SecretKey{ed, hybrid} {
		data, _ := Sign(body, nil, key)
		pub := key.Public()
		// Any change to the signed bytes, such as another version or package digest, breaks the signature.
		for _, edit := range [][2]string{{`version: "1.2.0"`, `version: "1.3.0"`}, {"abababab", "abababac"}, {"size: 9", "size: 8"}, {"- A dark theme", "- A light theme"}} {
			tampered := bytes.Replace(data, []byte(edit[0]), []byte(edit[1]), 1)
			f, err := Parse(tampered)
			if err != nil {
				t.Fatalf("%s: %v", edit[1], err)
			}
			if err := f.Verify(pub); err == nil || errors.Is(err, ErrUntrusted) {
				t.Errorf("%s: tampered %q verified: %v", pub.Algorithm(), edit[1], err)
			}
		}
		// A signature relabeled to another algorithm is refused.
		f, _ := Parse(data)
		f.Signatures[0].Algorithm = "ed448"
		if err := f.Verify(pub); err == nil {
			t.Errorf("%s: relabeled signature verified", pub.Algorithm())
		}
		// So is a signature of an algorithm nobody knows, from an unknown key, alone.
		f.Signatures[0].Key = "0000000000000000"
		if err := f.Verify(pub); !errors.Is(err, ErrUntrusted) {
			t.Errorf("%s: unknown algorithm: %v", pub.Algorithm(), err)
		}
	}
	// An unknown algorithm beside a known signature is left alone.
	data, _ := Sign(body, []Signature{{Algorithm: "slh-dsa", Key: "0123456789abcdef", Value: []byte{1}}}, ed)
	f, err := Parse(data)
	if err != nil || f.Verify(ed.Public()) != nil {
		t.Errorf("an unknown algorithm beside Ed25519: %v", err)
	}
	// Bytes after the signatures, or a key after them, are refused.
	if _, err := Parse(append(bytes.Clone(data), "extra: 1\n"...)); err == nil {
		t.Error("read a key after the signatures")
	}
}

func TestParseRejects(t *testing.T) {
	good := sampleYAML
	for _, tc := range []struct{ old, new string }{
		{"format: 1", "format: 2"},
		{"format: 1", "format: \"1\""},
		{`version: "1.2.0"`, `version: ""`},
		{`build: "12"`, `build: 12`},
		{`published: "2026-12-15T10:00:00Z"`, `published: "yesterday"`},
		{"channel: beta", "channel: \"no spaces\""},
		{"phased_rollout: 86400", "phased_rollout: 0"},
		{"size: 3", "size: 0"},
		{"size: 3", "size: \"3\""},
		{"kind: deb", "kind: \"Deb\""},
		{"url: hello_1.2.0_amd64.deb", "url: ../hello_1.2.0_amd64.deb"},
		{"url: hello_1.2.0_amd64.deb", "url: \"//evil.example/hello_1.2.0_amd64.deb\""},
		{"url: hello_1.2.0_amd64.deb", "url: \"/../hello_1.2.0_amd64.deb\""},
		{"url: hello_1.2.0_amd64.deb", "url: \"/\""},
		{"url: hello_1.2.0_amd64.deb", "url: \"?x=1\""},
		{"url: hello_1.2.0_amd64.deb", "url: \"a.deb#frag\""},
		{"url: hello_1.2.0_amd64.deb", "url: \"/a\\\\b.deb\""},
		{"url: hello_1.2.0_amd64.deb", "url: \"http://example.com/a.deb\""},
		{"url: hello_1.2.0_amd64.deb", "url: \"file:///a.deb\""},
		{"  linux_x64:", "  linux:"},
		{"0101010101", "0X01010101"},
		{"url: hello-1.1.0-to-1.2.0-linux-x64.AppImage.patch", "url: ../a.patch"},
		{"size: 2", "size: 0"},
		{"base_size: 5", "base_size: 0"},
		{"base_sha256: \"" + strings.Repeat("04", 32), "base_sha256: \"" + strings.Repeat("02", 32)},
		{"base_sha256: \"0404040404040404040404040404040404040404040404040404040404040404\"", "base_sha256: \"04\""},
		{"          base_sha256", "          other: 1"},
		{"      patches:\n", "      patches: 1\n"},
		{"targets:\n", "other: 1\ntargets:\n"},
	} {
		data := strings.Replace(good, tc.old, tc.new, 1)
		if data == good {
			t.Fatalf("%q is not in the sample", tc.old)
		}
		if _, err := Parse([]byte(data)); err == nil && tc.new != "other: 1\ntargets:\n" {
			t.Errorf("Parse read %q", tc.new)
		} else if err != nil && tc.new == "other: 1\ntargets:\n" {
			t.Errorf("an unknown key: %v", err)
		}
	}
	if _, err := Parse(bytes.Repeat([]byte("a"), MaxSize+1)); err == nil {
		t.Error("read a manifest over MaxSize")
	}
}

func TestKinds(t *testing.T) {
	for kind, system := range map[Kind]string{DMG: "macos", Zip: "macos", Setup: "windows", Exe: "windows", Deb: "linux", Pacman: "linux", AppImage: "linux", APK: "android", "msix": ""} {
		if kind.System() != system {
			t.Errorf("%s.System() = %q, want %q", kind, kind.System(), system)
		}
	}
}

func TestResolve(t *testing.T) {
	base, _ := url.Parse("https://example.com/app/nsgo-update.yaml?x=1")
	for rel, want := range map[string]string{
		"hello.dmg":                                 "https://example.com/app/hello.dmg",
		"sub/hello%20world.dmg":                     "https://example.com/app/sub/hello%20world.dmg",
		"https://mirror.example.com/x":              "https://mirror.example.com/x",
		"https://mirror.example.com/x?token=abc":    "https://mirror.example.com/x?token=abc",
		"/dl/app.tar":                               "https://example.com/dl/app.tar",
		"/dl/app.tar?token=1&channel=beta":          "https://example.com/dl/app.tar?token=1&channel=beta",
		"app.tar?from=https://mirror.example.com/a": "https://example.com/app/app.tar?from=https://mirror.example.com/a",
		"/dl/app.tar?from=https://mirror.example/a": "https://example.com/dl/app.tar?from=https://mirror.example/a",
	} {
		got, err := Package{URL: rel}.Resolve(base)
		if err != nil || got.String() != want {
			t.Errorf("Package.Resolve(%q) = %v, %v; want %s", rel, got, err, want)
		}
		gotPatch, err := Patch{URL: rel}.Resolve(base)
		if err != nil || gotPatch.String() != want {
			t.Errorf("Patch.Resolve(%q) = %v, %v; want %s", rel, gotPatch, err, want)
		}
		gotNotes, err := NotesFile{URL: rel}.Resolve(base)
		if err != nil || gotNotes.String() != want {
			t.Errorf("NotesFile.Resolve(%q) = %v, %v; want %s", rel, gotNotes, err, want)
		}
	}
	originOnly, _ := url.Parse("https://example.com")
	for rel, want := range map[string]string{
		"/dl/app.tar": "https://example.com/dl/app.tar",
		"app.tar":     "https://example.com/app.tar",
	} {
		got, err := Package{URL: rel}.Resolve(originOnly)
		if err != nil || got.String() != want {
			t.Errorf("Resolve(%q against %s) = %v, %v; want %s", rel, originOnly, got, err, want)
		}
	}
	for _, bad := range []string{"", "//evil.example/a.tar", "http://evil.example/a.tar", "file:///a.tar", "../a.tar", "/../a.tar", "a.tar#frag"} {
		if got, err := (Package{URL: bad}).Resolve(base); err == nil {
			t.Errorf("Resolve(%q) succeeded with %v, want error", bad, got)
		}
	}
}

func TestParseAcceptsAbsolutePathAndQueryURLs(t *testing.T) {
	m := sampleManifest()
	r := &m.Releases[0]
	r.Targets["linux_x64"] = []Package{
		{
			URL: "/releases/hello_1.2.0_amd64.deb?token=abc", Size: 3, SHA256: strings.Repeat("01", 32), Kind: Deb,
			Patches: []Patch{
				{URL: "hello.patch?from=https://mirror.example.com/a", Size: 2, SHA256: strings.Repeat("03", 32), BaseSize: 5, BaseSHA256: strings.Repeat("04", 32)},
			},
		},
		{URL: "hello.AppImage?channel=beta&v=1", Size: 4, SHA256: strings.Repeat("02", 32), Kind: AppImage},
	}
	r.Notes["ja"] = Notes{File: NotesFile{URL: "/notes/1.2.0.ja.md?v=1", Size: 120, SHA256: strings.Repeat("ef", 32)}}

	data, err := m.Marshal()
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	f, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !reflect.DeepEqual(f.Manifest, m) {
		t.Fatalf("round-trip mismatch:\ngot  %+v\nwant %+v", f.Manifest, m)
	}
	sameAsYAML(t, data)
}

// sampleFeed lists a release of the default stream and a beta, which a feed of both channels does.
func sampleFeed() Manifest {
	beta := sampleRelease()
	stable := Release{
		Version: "1.1.0", Build: "11", Published: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		Notes:   map[string]Notes{"": {Text: "Fixes.\n\n- One"}},
		Targets: map[string][]Package{"windows_x64": {{URL: "hello-1.1.0-windows-x64-setup.exe", Size: 5, SHA256: strings.Repeat("cd", 32), Kind: Setup}}},
	}
	return Manifest{Name: "Hello World", Releases: []Release{stable, beta}}
}

const sampleFeedYAML = `format: 1
name: "Hello World"
releases:
  - version: "1.1.0"
    build: "11"
    published: "2026-12-01T00:00:00Z"
    notes: |-
      Fixes.

      - One
    targets:
      windows_x64:
        - url: hello-1.1.0-windows-x64-setup.exe
          size: 5
          sha256: cdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcd
          kind: setup
  - version: "1.2.0"
    build: "12"
    published: "2026-12-15T10:00:00Z"
    page: "https://github.com/example/hello/releases/tag/v1.2.0"
    channel: beta
    phased_rollout: 86400
    notes: |-
      Faster ` + "`sync`" + `, and:

      - A dark theme
      - "Quotes" and: colons
    localized_notes:
      ja:
        url: nsgo-update-notes-1.2.0.ja.md
        size: 120
        sha256: efefefefefefefefefefefefefefefefefefefefefefefefefefefefefefefef
      zh-Hans: |-
        更快的同步：

        - 深色主题
    targets:
      linux_x64:
        - url: hello_1.2.0_amd64.deb
          size: 3
          sha256: "0101010101010101010101010101010101010101010101010101010101010101"
          kind: deb
        - url: "https://mirror.example.com/hello-1.2.0-linux-x64.AppImage"
          size: 4
          sha256: "0202020202020202020202020202020202020202020202020202020202020202"
          kind: appimage
          patches:
            - url: hello-1.1.0-to-1.2.0-linux-x64.AppImage.patch
              size: 2
              sha256: "0303030303030303030303030303030303030303030303030303030303030303"
              base_size: 5
              base_sha256: "0404040404040404040404040404040404040404040404040404040404040404"
      macos_universal:
        - url: hello-1.2.0-macos-universal.dmg
          size: 9
          sha256: abababababababababababababababababababababababababababababababab
          kind: dmg
`

// A manifest of several releases lists them under releases, which YAML reads as the parser does, and signs and verifies as one of a release does.
func TestMarshalReleases(t *testing.T) {
	m := sampleFeed()
	body, err := m.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != sampleFeedYAML {
		t.Fatalf("Marshal wrote\n%s", body)
	}
	key, _ := updatekey.Generate(updatekey.MLDSA65Ed25519)
	data, err := Sign(body, nil, key)
	if err != nil {
		t.Fatal(err)
	}
	f, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(f.Manifest, m) || !bytes.Equal(f.Signed, body) || f.Verify(key.Public()) != nil {
		t.Fatalf("Parse read %+v", f)
	}
	sameAsYAML(t, data)
	tampered, _ := Parse(bytes.Replace(data, []byte("channel: beta"), []byte("channel: betb"), 1))
	if tampered == nil || tampered.Verify(key.Public()) == nil {
		t.Error("a release moved to another channel verified")
	}

	// A list of one release is the manifest of that release.
	head, release, _ := strings.Cut(sampleYAML, "version:")
	lines := strings.Split("version:"+release, "\n")
	for i, line := range lines {
		switch {
		case i == 0:
			lines[i] = "  - " + line
		case line != "":
			lines[i] = "    " + line
		}
	}
	listed, err := Parse([]byte(head + "releases:\n" + strings.Join(lines, "\n")))
	if err != nil {
		t.Fatal(err)
	}
	if want := sampleManifest(); !reflect.DeepEqual(listed.Manifest, want) {
		t.Errorf("a list of one read %+v", listed.Manifest)
	}
}

func TestParseRejectsReleases(t *testing.T) {
	for _, tc := range []struct{ old, new string }{
		// A release's fields beside the list.
		{"releases:\n", "version: \"1.0.0\"\nreleases:\n"},
		// Two releases of one build on one channel.
		{"build: \"12\"", "build: \"11\""},
		{"releases:\n", "releases: 1\n"},
		{"    published: \"2026-12-01T00:00:00Z\"\n", ""},
	} {
		data := strings.Replace(sampleFeedYAML, tc.old, tc.new, 1)
		if data == sampleFeedYAML {
			t.Fatalf("%q is not in the sample", tc.old)
		}
		if tc.new == "build: \"11\"" {
			data = strings.Replace(data, "channel: beta\n", "", 1)
		}
		if _, err := Parse([]byte(data)); err == nil {
			t.Errorf("Parse read %q", tc.new)
		}
	}
	m := sampleFeed()
	m.Releases[1].Channel, m.Releases[1].Build = "", "11"
	if _, err := m.Marshal(); err == nil {
		t.Error("Marshal wrote two releases of one build on one channel")
	}
	m.Releases[1].Build = "011"
	if _, err := m.Marshal(); err == nil {
		t.Error("Marshal wrote two releases of equivalent build on one channel")
	}
	if _, err := (&Manifest{Name: "x"}).Marshal(); err == nil {
		t.Error("Marshal wrote no releases")
	}
}

// Later fields of format 1 join as new keys at any level, which a reader of today ignores, mappings and lists included.
func TestParseIgnoresUnknownKeys(t *testing.T) {
	data := strings.Replace(sampleFeedYAML, "name: \"Hello World\"\n", "name: \"Hello World\"\nfuture:\n  - a: 1\n", 1)
	data = strings.Replace(data, "    notes: |-\n      Fixes.", "    notes_audio:\n      zh-Hans: \"修复。\"\n      de:\n        url: notes-de.md\n        size: 10\n    notes: |-\n      Fixes.", 1)
	data = strings.Replace(data, "          kind: setup\n", "          kind: setup\n          delta:\n            from: \"10\"\n", 1)
	if data == sampleFeedYAML || !strings.Contains(data, "notes_audio") || !strings.Contains(data, "delta:") {
		t.Fatal("the sample changed")
	}
	f, err := Parse([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(f.Manifest, sampleFeed()) {
		t.Errorf("read %+v", f.Manifest)
	}
	sameAsYAML(t, []byte(data))
}

// The hand-written checks of names take what their regular expressions took.
func TestNames(t *testing.T) {
	for _, tc := range []struct {
		name  string
		match matcher
		ok    []string
		not   []string
	}{
		{"target", targetName, []string{"linux_x64", "macos_universal", "a1_b2"}, []string{"", "linux", "linux_", "_x64", "Linux_x64", "linux_x64_v2", "linux-x64"}},
		{"channel", channelName, []string{"beta", "Beta.1", "rc_2-x", "9"}, []string{"", ".beta", "-x", "be ta", "béta"}},
		{"kind", kindName, []string{"deb", "apk", "x86"}, []string{"", "Deb", "app-image"}},
		{"algorithm", algName, []string{"ed25519", "mldsa65-ed25519"}, []string{"", "-ed", "Ed25519", "ed_25519"}},
		{"key", keyID, []string{"0123456789abcdef"}, []string{"0123456789abcde", "0123456789ABCDEF", "0123456789abcdeg"}},
		{"digest", sha256Hex, []string{strings.Repeat("0a", 32)}, []string{strings.Repeat("0a", 31), strings.Repeat("0A", 32)}},
	} {
		for _, s := range tc.ok {
			if !tc.match.MatchString(s) {
				t.Errorf("%s %q refused", tc.name, s)
			}
		}
		for _, s := range tc.not {
			if tc.match.MatchString(s) {
				t.Errorf("%s %q taken", tc.name, s)
			}
		}
	}
}

// Notes name their language with a BCP 47 tag, hold text or a pinned file, never both, and stay within MaxNotes.
func TestNotesRules(t *testing.T) {
	file := NotesFile{URL: "notes.md", Size: 10, SHA256: strings.Repeat("ab", 32)}
	for _, tc := range []struct {
		notes map[string]Notes
		ok    bool
	}{
		{map[string]Notes{"": {Text: "x"}, "zh-Hans": {Text: "y"}, "pt-BR": {File: file}, "sr-Latn-RS": {Text: "z"}}, true},
		{map[string]Notes{"": {File: file}}, true},
		{map[string]Notes{"": {Text: strings.Repeat("a", MaxNotes)}}, true},
		{map[string]Notes{"": {Text: strings.Repeat("a", MaxNotes+1)}}, false},
		{map[string]Notes{"": {Text: "x", File: file}}, false},
		{map[string]Notes{"": {}}, false},
		{map[string]Notes{"no": {Text: "x"}}, false},
		{map[string]Notes{"zh_Hans": {Text: "x"}}, false},
		{map[string]Notes{"z": {Text: "x"}}, false},
		{map[string]Notes{"en-": {Text: "x"}}, false},
		{map[string]Notes{"en-toolongsubtag": {Text: "x"}}, false},
		{map[string]Notes{"1en": {Text: "x"}}, false},
		{map[string]Notes{"ja": {File: NotesFile{URL: "../notes.md", Size: 10, SHA256: file.SHA256}}}, false},
		{map[string]Notes{"ja": {File: NotesFile{URL: "notes.md", Size: MaxNotes + 1, SHA256: file.SHA256}}}, false},
		{map[string]Notes{"ja": {File: NotesFile{URL: "notes.md", SHA256: file.SHA256}}}, false},
		{map[string]Notes{"ja": {File: NotesFile{URL: "notes.md", Size: 10, SHA256: "AB"}}}, false},
	} {
		m := sampleManifest()
		m.Releases[0].Notes = tc.notes
		data, err := m.Marshal()
		if (err == nil) != tc.ok {
			t.Errorf("Marshal of notes %v: %v", tc.notes, err)
			continue
		}
		if tc.ok {
			f, err := Parse(data)
			if err != nil || !reflect.DeepEqual(f.Releases[0].Notes, tc.notes) {
				t.Errorf("Parse of notes %v: %+v, %v", tc.notes, f, err)
			}
			sameAsYAML(t, data)
		}
	}
	for _, tc := range []struct{ old, new string }{
		// The default notes twice.
		{"localized_notes:\n", "notes_file:\n  url: notes.md\n  size: 10\n  sha256: " + file.SHA256 + "\nlocalized_notes:\n"},
		{"localized_notes:\n  ja:\n", "localized_notes: 1\nfuture:\n  ja:\n"},
		{"    size: 120\n", ""},
		{"  zh-Hans: |-\n", "  no: |-\n"},
		{"  zh-Hans: |-\n", "  zh-Hans: 12\n  ko: |-\n"},
	} {
		data := strings.Replace(sampleYAML, tc.old, tc.new, 1)
		if data == sampleYAML {
			t.Fatalf("%q is not in the sample", tc.old)
		}
		if _, err := Parse([]byte(data)); err == nil {
			t.Errorf("Parse read %q", tc.new)
		}
	}
}

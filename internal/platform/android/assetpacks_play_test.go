package android

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestPlayAssetPacks reads a fast-follow pack from the directory the runtime reports, asks Play once for a pack it has not downloaded until Play ends that download without it, and forgets packs a later report leaves out.
func TestPlayAssetPacks(t *testing.T) {
	var p playAssetPacks
	assets := t.TempDir()
	pack := filepath.Join(assets, "nsgo_asset_packs", "voices")
	if err := os.MkdirAll(filepath.Join(pack, "en"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pack, "en", "hello.ogg"), []byte("ogg"), 0o644); err != nil {
		t.Fatal(err)
	}
	ended := func(name string, pairs ...string) []byte {
		var w writer
		w.u32(uint32(len(pairs) / 2))
		for _, s := range pairs {
			w.str(s)
		}
		w.str(name)
		return w.buf
	}
	report := func(pairs ...string) []byte { return ended("", pairs...) }

	if _, err := p.open("voices", "en/hello.ogg"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("before a report: %v", err)
	}
	var fetched []string
	p.connect(func(name string) { fetched = append(fetched, name) })
	p.report(report("voices", assets, "relative", "not/absolute", "", "/nameless"))

	f, err := p.open("voices", "en/hello.ogg")
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(f)
	f.Close()
	if err != nil || string(data) != "ogg" {
		t.Fatalf("read %q, %v", data, err)
	}
	if _, err := p.open("voices", "en"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a directory opened: %v", err)
	}
	if _, err := p.open("voices", "missing"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a missing file: %v", err)
	}
	if _, err := p.open("relative", "x"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a relative directory was kept: %v", err)
	}
	for range 2 {
		if _, err := p.open("levels", "a"); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("a pack not downloaded: %v", err)
		}
	}
	if !slices.Equal(fetched, []string{"relative", "levels"}) {
		t.Fatalf("fetched %q, want each pack not downloaded once", fetched)
	}

	// A report about other packs leaves a fetch in flight alone; one naming the pack whose download Play failed or canceled lets it be asked for again, once.
	p.report(report("voices", assets, "music", assets))
	p.open("levels", "a")
	if !slices.Equal(fetched, []string{"relative", "levels"}) {
		t.Fatalf("fetched %q, want a fetch in flight not asked for again", fetched)
	}
	p.report(ended("levels", "voices", assets))
	for range 2 {
		p.open("levels", "a")
	}
	if !slices.Equal(fetched, []string{"relative", "levels", "levels"}) {
		t.Fatalf("fetched %q, want a pack whose download ended asked for again once", fetched)
	}

	p.report(report())
	if _, err := p.open("voices", "en/hello.ogg"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("after the pack left the report: %v", err)
	}
	if !slices.Equal(fetched, []string{"relative", "levels", "levels", "voices"}) {
		t.Fatalf("fetched %q", fetched)
	}
	p.report([]byte{0, 0, 0, 9}) // a count with nothing after it
	if len(p.dirs) != 0 {
		t.Fatalf("a truncated report kept %v", p.dirs)
	}
}

// TestAssetPacksJava runs AssetPacks.java against a stub of Play's Asset Delivery SDK: watching reports the packs stored as files once and again when one completes, fetching passes the name on, and without the SDK nothing is reported.
func TestAssetPacksJava(t *testing.T) {
	javac, java := androidJDK(t)
	dir := t.TempDir()
	sources := []string{"java/dev/oneo/nsgo/AssetPacks.java", "java/dev/oneo/nsgo/Protocol.java"}
	err := filepath.WalkDir("testdata/assetpacks", func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && filepath.Ext(path) == ".java" {
			sources = append(sources, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(t.Context(), javac, append([]string{"-d", dir}, sources...)...).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}
	if out, err := exec.CommandContext(t.Context(), java, "-cp", dir, "dev.oneo.nsgo.AssetPacksCheck").CombinedOutput(); err != nil || strings.TrimSpace(string(out)) != "ok" {
		t.Fatalf("asset packs: %v\n%s", err, out)
	}
}

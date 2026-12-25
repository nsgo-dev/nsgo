package driver

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestParseAssetURIAndValidAssetPath(t *testing.T) {
	for uri, want := range map[string]string{
		"asset:maps/level.bin":      "maps/level.bin",
		"asset:/data/file%20a.txt":  "data/file a.txt",
		"ASSET:/data/en.json?v=1#x": "data/en.json",
		"asset:data/literal%25.txt": "data/literal%.txt",
		"asset:logo@2x.png":         "logo@2x.png",
	} {
		got, err := ParseAssetURI(uri)
		if err != nil || got != want {
			t.Errorf("ParseAssetURI(%q) = %q, %v; want %q, nil", uri, got, err, want)
		}
		if !ValidAssetPath(got) {
			t.Errorf("ValidAssetPath(%q) = false, want true", got)
		}
	}

	for _, bad := range []string{
		"", "asset:", "asset:/", "asset:.", "asset:/.",
		"file:/data.txt", "asset://host/data.txt", "asset:///data.txt",
		"asset:../secret", "asset:/../../secret", "asset:sub/../../secret",
		"asset:/maps/%2e%2e/data.txt", "asset:maps/%2e%2e/data.txt",
		"asset:maps//data.txt", `asset:..\secret`, "asset:C:%5Cdata.txt",
		"asset:C:/Windows/win.ini", "asset:folder/%00name", "asset:folder/%xx",
		"ASSET:../secret",
	} {
		if got, err := ParseAssetURI(bad); err == nil {
			t.Errorf("ParseAssetURI(%q) = %q, nil; want error", bad, got)
		}
	}

	for _, badPath := range []string{
		"", ".", "..", "../secret", "/etc/passwd", "a/../b", "a/./b",
		"a//b", "a/", `..\secret`, "C:foo", "a\x00b",
	} {
		if ValidAssetPath(badPath) {
			t.Errorf("ValidAssetPath(%q) = true, want false", badPath)
		}
	}
}

func TestReadAssetFileAndResolveAssetPathConfinement(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("no local filesystem on js")
	}
	base := t.TempDir()
	root := filepath.Join(base, "resources")
	outside := filepath.Join(base, "outside")
	if err := os.MkdirAll(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "ok.txt"), []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "secret"), []byte("parent-secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	outsideFile := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(outsideFile, []byte("outside-secret"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := ReadAssetFile(context.Background(), root, "ok.txt")
	if err != nil || string(got) != "ok" {
		t.Fatalf("ReadAssetFile(ok.txt) = %q, %v; want ok", got, err)
	}
	if _, err := ReadAssetFile(context.Background(), root, "missing.txt"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("ReadAssetFile(missing.txt) = %v, want fs.ErrNotExist", err)
	}
	if _, err := ReadAssetFile(context.Background(), root, "sub"); err == nil {
		t.Fatal("ReadAssetFile(directory) succeeded, want error")
	}

	for _, bad := range []string{"../secret", "/etc/passwd", "sub/../../secret", `..\secret`} {
		if data, err := ReadAssetFile(context.Background(), root, bad); err == nil {
			t.Errorf("ReadAssetFile(%q) = %q, nil; want error", bad, data)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ReadAssetFile(ctx, root, "ok.txt"); !errors.Is(err, context.Canceled) {
		t.Fatalf("ReadAssetFile(cancelled) = %v, want context.Canceled", err)
	}

	inRootLink := filepath.Join(root, "inroot.txt")
	escapeLink := filepath.Join(root, "escape.txt")
	escapeDir := filepath.Join(root, "escape_dir")
	if err := os.Symlink("ok.txt", inRootLink); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := os.Symlink(outsideFile, escapeLink); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, escapeDir); err != nil {
		t.Fatal(err)
	}

	if got, err := ReadAssetFile(context.Background(), root, "inroot.txt"); err != nil || string(got) != "ok" {
		t.Fatalf("ReadAssetFile(inroot.txt) = %q, %v; want ok", got, err)
	}
	for _, escape := range []string{"escape.txt", "escape_dir/secret.txt"} {
		if data, err := ReadAssetFile(context.Background(), root, escape); err == nil {
			t.Errorf("ReadAssetFile(%q) = %q, nil; want symlink escape error", escape, data)
		}
		if p, err := ResolveAssetPath(root, "asset:"+escape); err == nil {
			t.Errorf("ResolveAssetPath(asset:%s) = %q, nil; want symlink escape error", escape, p)
		}
	}
	if p, err := ResolveAssetPath(root, "asset:/ok.txt"); err != nil || p != filepath.Join(root, "ok.txt") {
		t.Fatalf("ResolveAssetPath(asset:/ok.txt) = %q, %v", p, err)
	}
	for _, badURI := range []string{"asset:../secret", "asset:/../../secret", "asset://host/ok.txt"} {
		if p, err := ResolveAssetPath(root, badURI); err == nil {
			t.Errorf("ResolveAssetPath(%q) = %q, nil; want error", badURI, p)
		}
	}
}

func TestReadAssetFileProgress(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("no local filesystem on js")
	}
	root := t.TempDir()
	bigSize := assetReadChunk*2 + 1234
	big := bytes.Repeat([]byte("a"), bigSize)
	if err := os.WriteFile(filepath.Join(root, "big.bin"), big, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "small.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "empty.bin"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	type sample struct{ loaded, total int64 }

	// Multi-chunk file reports monotonic incremental progress ending at (bigSize, bigSize).
	var got []sample
	data, err := ReadAssetFileProgress(context.Background(), root, "big.bin", func(loaded, total int64) {
		got = append(got, sample{loaded, total})
	})
	if err != nil || len(data) != bigSize {
		t.Fatalf("ReadAssetFileProgress(big.bin) len=%d, err=%v", len(data), err)
	}
	if len(got) < 3 {
		t.Fatalf("big.bin reported %d progress updates, want >= 3: %v", len(got), got)
	}
	var prev int64
	for _, s := range got {
		if s.loaded <= prev || s.total != int64(bigSize) {
			t.Fatalf("non-monotonic or wrong total in %v", got)
		}
		prev = s.loaded
	}
	if last := got[len(got)-1]; last.loaded != int64(bigSize) || last.total != int64(bigSize) {
		t.Fatalf("last progress = %v, want (%d, %d)", last, bigSize, bigSize)
	}

	// Small file reports once with loaded == total.
	got = nil
	data, err = ReadAssetFileProgress(context.Background(), root, "small.txt", func(loaded, total int64) {
		got = append(got, sample{loaded, total})
	})
	if err != nil || string(data) != "hello" {
		t.Fatalf("small.txt = %q, %v", data, err)
	}
	if len(got) != 1 || got[0] != (sample{5, 5}) {
		t.Fatalf("small.txt progress = %v, want [{5 5}]", got)
	}

	// Empty 0-byte file reports (0, 0) once.
	got = nil
	data, err = ReadAssetFileProgress(context.Background(), root, "empty.bin", func(loaded, total int64) {
		got = append(got, sample{loaded, total})
	})
	if err != nil || len(data) != 0 {
		t.Fatalf("empty.bin = %q, %v", data, err)
	}
	if len(got) != 1 || got[0] != (sample{0, 0}) {
		t.Fatalf("empty.bin progress = %v, want [{0 0}]", got)
	}

	// Missing file reports no progress.
	got = nil
	if _, err := ReadAssetFileProgress(context.Background(), root, "nope.bin", func(loaded, total int64) {
		got = append(got, sample{loaded, total})
	}); !errors.Is(err, fs.ErrNotExist) || len(got) != 0 {
		t.Fatalf("nope.bin err=%v, progress=%v", err, got)
	}

	// Unknown total stream reports (loaded, 0) then final (len, len).
	got = nil
	data, err = readAssetContext(context.Background(), bytes.NewReader([]byte("stream")), 0, func(loaded, total int64) {
		got = append(got, sample{loaded, total})
	})
	if err != nil || string(data) != "stream" {
		t.Fatalf("readAssetContext = %q, %v", data, err)
	}
	if len(got) != 2 || got[0] != (sample{6, 0}) || got[1] != (sample{6, 6}) {
		t.Fatalf("unknown total progress = %v, want [{6 0} {6 6}]", got)
	}
}

package main

import (
	"archive/tar"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractSourceLinks(t *testing.T) {
	type entry struct{ name, link string }
	for _, c := range []struct {
		name    string
		entries []entry
		err     string
	}{
		{"local link", []entry{{"src/a.zig", ""}, {"src/b.zig", "a.zig"}}, ""},
		{"escaping link", []entry{{"src/b.zig", "../../x"}}, "non-local source link"},
		{"absolute link", []entry{{"b", "/etc/passwd"}}, "non-local source link"},
		{"link beneath a link", []entry{{"a", "."}, {"a/l", ".."}}, "beneath a link"},
		{"file beneath a link", []entry{{"a", "src"}, {"a/f", ""}}, "beneath a link"},
		{"escaping path", []entry{{"../f", ""}}, "non-local source path"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var buf bytes.Buffer
			w := tar.NewWriter(&buf)
			for _, e := range c.entries {
				h := &tar.Header{Name: e.name, Mode: 0o644, Typeflag: tar.TypeReg}
				if e.link != "" {
					h.Typeflag, h.Linkname = tar.TypeSymlink, e.link
				}
				if err := w.WriteHeader(h); err != nil {
					t.Fatal(err)
				}
			}
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			root, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			err = extractSource(root, tar.NewReader(&buf))
			if c.err == "" {
				if err != nil {
					t.Fatal(err)
				}
				if target, err := os.Readlink(filepath.Join(dir, "src", "b.zig")); err != nil || target != "a.zig" {
					t.Fatalf("link = %q, %v", target, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), c.err) {
				t.Fatalf("err = %v, want %q", err, c.err)
			}
		})
	}
}

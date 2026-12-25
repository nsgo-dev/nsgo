package ios

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDropTypeIdentifier(t *testing.T) {
	tests := []struct {
		name string
		utis []string
		want string
	}{
		{
			name: "plain text selection is rejected",
			utis: []string{"public.utf8-plain-text", "public.plain-text", "public.rtf"},
			want: "",
		},
		{
			name: "web link without file or image is rejected",
			utis: []string{"public.url", "public.utf8-plain-text", "public.url-name"},
			want: "",
		},
		{
			name: "internal nsgo view drag is rejected",
			utis: []string{"nsgo.view", "public.plain-text"},
			want: "",
		},
		{
			name: "text file from Files app carries public.file-url",
			utis: []string{"public.plain-text", "public.file-url"},
			want: "public.file-url",
		},
		{
			name: "photo from Photos app carries jpeg",
			utis: []string{"public.jpeg"},
			want: "public.jpeg",
		},
		{
			name: "image dragged from Safari with URL selects image",
			utis: []string{"public.url", "public.png"},
			want: "public.png",
		},
		{
			name: "pdf document from Files app",
			utis: []string{"com.adobe.pdf"},
			want: "com.adobe.pdf",
		},
		{
			name: "prefers public.file-url over other types",
			utis: []string{"public.image", "public.file-url"},
			want: "public.file-url",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := dropTypeIdentifier(tc.utis); got != tc.want {
				t.Fatalf("dropTypeIdentifier(%v) = %q, want %q", tc.utis, got, tc.want)
			}
		})
	}
}

func TestSessionHasFileDropTypes(t *testing.T) {
	if sessionHasFileDropTypes([][]string{{"public.utf8-plain-text"}, {"public.url"}}) {
		t.Fatal("plain text and web link session should not match file drop")
	}
	if !sessionHasFileDropTypes([][]string{{"public.utf8-plain-text"}, {"public.heic"}}) {
		t.Fatal("mixed text + image session should match file drop")
	}
}

func TestStageDroppedFile(t *testing.T) {
	base := t.TempDir()
	batchDir, err := newDropBatchDir(base)
	if err != nil {
		t.Fatalf("newDropBatchDir: %v", err)
	}
	if !strings.HasPrefix(batchDir, filepath.Join(base, "nsgo-drop")+string(os.PathSeparator)) {
		t.Fatalf("batchDir = %q, want under %q", batchDir, filepath.Join(base, "nsgo-drop"))
	}

	srcDir := t.TempDir()
	src1 := filepath.Join(srcDir, "IMG_0001.HEIC")
	src2 := filepath.Join(srcDir, "IMG_0002.HEIC")
	if err := os.WriteFile(src1, []byte("first-photo"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(src2, []byte("second-photo"), 0o600); err != nil {
		t.Fatal(err)
	}

	used := map[string]bool{}
	// Suggested name without extension inherits source extension.
	uri1, err := stageDroppedFile(batchDir, src1, "vacation/photo", used)
	if err != nil {
		t.Fatalf("stageDroppedFile(1): %v", err)
	}
	// Duplicate suggested name gets deduplicated.
	uri2, err := stageDroppedFile(batchDir, src2, "vacation/photo", used)
	if err != nil {
		t.Fatalf("stageDroppedFile(2): %v", err)
	}

	u1, err := url.Parse(uri1)
	if err != nil || u1.Scheme != "file" {
		t.Fatalf("uri1 = %q, err = %v", uri1, err)
	}
	u2, err := url.Parse(uri2)
	if err != nil || u2.Scheme != "file" {
		t.Fatalf("uri2 = %q, err = %v", uri2, err)
	}
	if filepath.Base(u1.Path) != "vacation_photo.HEIC" {
		t.Fatalf("staged file 1 name = %q, want vacation_photo.HEIC", filepath.Base(u1.Path))
	}
	if filepath.Base(u2.Path) != "vacation_photo-2.HEIC" {
		t.Fatalf("staged file 2 name = %q, want vacation_photo-2.HEIC", filepath.Base(u2.Path))
	}

	got1, err := os.ReadFile(u1.Path)
	if err != nil || string(got1) != "first-photo" {
		t.Fatalf("staged file 1 content = %q, err = %v", got1, err)
	}
	got2, err := os.ReadFile(u2.Path)
	if err != nil || string(got2) != "second-photo" {
		t.Fatalf("staged file 2 content = %q, err = %v", got2, err)
	}
}

func TestStageDroppedFileDeduplicatesGeneratedCandidates(t *testing.T) {
	batchDir, err := newDropBatchDir(t.TempDir())
	if err != nil {
		t.Fatalf("newDropBatchDir: %v", err)
	}
	srcDir := t.TempDir()
	inputs := []struct {
		srcName   string
		suggested string
		body      string
		wantName  string
	}{
		{"a.mp4", "clip.mp4", "first", "clip.mp4"},
		{"b.mp4", "clip-2.mp4", "second", "clip-2.mp4"},
		{"c.mp4", "clip.mp4", "third", "clip-3.mp4"},
		{"d.mp4", "CLIP.MP4", "fourth", "CLIP-4.MP4"},
	}

	used := map[string]bool{}
	var paths []string
	for _, in := range inputs {
		src := filepath.Join(srcDir, in.srcName)
		if err := os.WriteFile(src, []byte(in.body), 0o600); err != nil {
			t.Fatal(err)
		}
		uri, err := stageDroppedFile(batchDir, src, in.suggested, used)
		if err != nil {
			t.Fatalf("stageDroppedFile(%q): %v", in.suggested, err)
		}
		u, err := url.Parse(uri)
		if err != nil || u.Scheme != "file" {
			t.Fatalf("uri = %q, err = %v", uri, err)
		}
		if got := filepath.Base(u.Path); got != in.wantName {
			t.Fatalf("staged name for %q = %q, want %q", in.suggested, got, in.wantName)
		}
		paths = append(paths, u.Path)
	}

	for i, in := range inputs {
		got, err := os.ReadFile(paths[i])
		if err != nil {
			t.Fatalf("read staged file %d (%s): %v", i, paths[i], err)
		}
		if string(got) != in.body {
			t.Fatalf("staged file %d (%s) content = %q, want %q", i, paths[i], got, in.body)
		}
	}
}

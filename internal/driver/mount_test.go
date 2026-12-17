package driver

import (
	"math"
	"strings"
	"testing"
)

func TestDetachBatchCompactsEachParentOnce(t *testing.T) {
	type row struct{ parent *row }
	var batch DetachBatch[row]
	var roots [3]row
	for i := range 12000 {
		child := row{parent: &roots[i%len(roots)]}
		batch.Detach(&child.parent)
		if child.parent != nil {
			t.Fatal("child retained a detached parent")
		}
	}
	visits := map[*row]int{}
	batch.Flush(func(p *row) { visits[p]++ })
	batch.Flush(func(*row) { t.Fatal("empty flush revisited a parent") })
	for i := range roots {
		if visits[&roots[i]] != 1 {
			t.Errorf("parent %d compacted %d times", i, visits[&roots[i]])
		}
	}
}

// TestImageSourceKeyNamesDataByItsBytes keys inline data by its bytes, not its address: a collected buffer's address can come back in a new buffer of the same length, whose other bytes must not name the cached image of the old ones (#738).
func TestImageSourceKeyNamesDataByItsBytes(t *testing.T) {
	data := []byte{1, 2, 3}
	before := ImageSource{Data: data}.Key()
	if again := (ImageSource{Data: append([]byte(nil), data...)}).Key(); again != before {
		t.Fatalf("the same bytes in another buffer have another key: %q, not %q", again, before)
	}
	data[0]++
	if after := (ImageSource{Data: data}).Key(); after == before {
		t.Fatalf("other bytes at the same address keep the key %q", after)
	}
}

// TestImageSourceSameAndKeyCoverVariants: sources differing only in
// their per-scale variant URIs load different images at those scales,
// so Same must say false and Key must differ, in both directions
// against a variant-less source.
func TestImageSourceSameAndKeyCoverVariants(t *testing.T) {
	a := ImageSource{URI: "bundle:cover", Variants: map[float32]string{2: "data:image/png;base64,AA"}}
	same := ImageSource{URI: "bundle:cover", Variants: map[float32]string{2: "data:image/png;base64,AA"}}
	diff := ImageSource{URI: "bundle:cover", Variants: map[float32]string{2: "data:image/png;base64,BB"}}
	none := ImageSource{URI: "bundle:cover"}
	emptyMap := ImageSource{URI: "bundle:cover", Variants: map[float32]string{}}
	if !a.Same(same) {
		t.Error("identical variants are not Same")
	}
	if a.Same(diff) {
		t.Error("different 2x variant is Same")
	}
	if a.Same(none) || none.Same(a) {
		t.Error("variant against no variant is Same")
	}
	if !none.Same(emptyMap) || !emptyMap.Same(none) {
		t.Error("nil and empty Variants maps are not Same")
	}
	if a.Key() != same.Key() {
		t.Error("identical variants have different keys")
	}
	if a.Key() == diff.Key() || a.Key() == none.Key() {
		t.Error("different variants share a key")
	}
	if none.Key() != emptyMap.Key() {
		t.Errorf("nil and empty Variants maps have different keys: %q vs %q", none.Key(), emptyMap.Key())
	}

	// -0.0 and +0.0 are equal map keys in Go (Same == true), so Key must agree.
	negZero := float32(math.Copysign(0, -1))
	posZeroSrc := ImageSource{URI: "bundle:cover", Variants: map[float32]string{0: "data:image/png;base64,AA"}}
	negZeroSrc := ImageSource{URI: "bundle:cover", Variants: map[float32]string{negZero: "data:image/png;base64,AA"}}
	if !posZeroSrc.Same(negZeroSrc) {
		t.Error("+0 and -0 variant scales are not Same")
	}
	if posZeroSrc.Key() != negZeroSrc.Key() {
		t.Errorf("+0 and -0 variant scales have different keys: %q vs %q", posZeroSrc.Key(), negZeroSrc.Key())
	}

	// NaN variant keys must keep their URI digests rather than dropping values on map lookup.
	nan := float32(math.NaN())
	nanA := ImageSource{URI: "bundle:cover", Variants: map[float32]string{nan: "data:image/png;base64,AA"}}
	nanB := ImageSource{URI: "bundle:cover", Variants: map[float32]string{nan: "data:image/png;base64,BB"}}
	if nanA.Key() == nanB.Key() {
		t.Errorf("NaN variant entries with different URIs share a key: %q", nanA.Key())
	}

	// Delimiter characters and null bytes inside variant URIs must not collide across entries.
	delimA := ImageSource{URI: "bundle:cover", Variants: map[float32]string{2: "a;3=b\x00|v:"}}
	delimB := ImageSource{URI: "bundle:cover", Variants: map[float32]string{2: "a", 3: "b\x00|v:"}}
	if delimA.Same(delimB) || delimA.Key() == delimB.Key() {
		t.Errorf("delimiter-bearing variant URIs collided: %q vs %q", delimA.Key(), delimB.Key())
	}

	// Empty base sources keep an empty key even when Variants is populated.
	if empty := (ImageSource{Variants: map[float32]string{2: "data:image/png;base64,AA"}}); empty.Key() != "" {
		t.Errorf("empty source with variants key = %q, want empty", empty.Key())
	}
}

// TestClipBoxIsThePaddingBox checks that a view clips its children inside its border: the box less each side's width, and each corner less the widths of the sides it joins, elliptical where they differ, fitted to the box first, as CSS clips overflow.
func TestClipBoxIsThePaddingBox(t *testing.T) {
	type radii = [4][2]float64
	for _, c := range []struct {
		name       string
		vs         ViewStyle
		x, y, w, h float64
		radii      radii
	}{
		{"no border", ViewStyle{CornerRadius: 16}, 0, 0, 100, 60, radii{{16, 16}, {16, 16}, {16, 16}, {16, 16}}},
		{"one width", ViewStyle{CornerRadius: 20, BorderWidth: 3}, 3, 3, 94, 54, radii{{17, 17}, {17, 17}, {17, 17}, {17, 17}}},
		{"sides", ViewStyle{CornerRadius: 12, Borders: Edges{Top: 4, Right: 1, Bottom: 1, Left: 2}}, 2, 4, 97, 55,
			radii{{10, 8}, {11, 8}, {11, 11}, {10, 11}}},
		{"wider than the corner", ViewStyle{CornerRadius: 2, BorderWidth: 5}, 5, 5, 90, 50, radii{}},
		{"fitted", ViewStyle{CornerRadius: 100, BorderWidth: 10}, 10, 10, 80, 40, radii{{20, 20}, {20, 20}, {20, 20}, {20, 20}}},
	} {
		x, y, w, h, r := c.vs.ClipBox(Size{Width: 100, Height: 60})
		near := x == c.x && y == c.y && w == c.w && h == c.h
		for i := range r {
			for j := range r[i] {
				near = near && math.Abs(r[i][j]-c.radii[i][j]) < 1e-4
			}
		}
		if !near {
			t.Errorf("%s: ClipBox = (%v, %v, %v, %v) %v, want (%v, %v, %v, %v) %v", c.name, x, y, w, h, r, c.x, c.y, c.w, c.h, c.radii)
		}
	}
}

func TestImageSourceHeadersNormalizationSameAndKey(t *testing.T) {
	raw := map[string]string{
		" authorization ":     "\tBearer secret-123 ",
		"x-custom-id":         "alpha",
		"Connection":          "keep-alive",
		"Host":                "evil.invalid",
		"Proxy-Authorization": "Basic eHl6",
		"Accept-Encoding":     "gzip",
		"Range":               "bytes=0-1",
		"Invalid Header":      "ignored",
		"Bad:Name":            "ignored",
		"":                    "ignored",
		"X-Newline":           "bad\r\nInjected: 1",
		"X-Nul":               "bad\x00val",
		"X-Empty":             " \t ",
	}
	norm := NormalizeImageHeaders(raw)
	if len(norm) != 2 || norm["Authorization"] != "Bearer secret-123" || norm["X-Custom-Id"] != "alpha" {
		t.Fatalf("NormalizeImageHeaders = %+v, want canonical Authorization and X-Custom-Id only", norm)
	}
	raw["authorization"] = "mutated"
	if norm["Authorization"] != "Bearer secret-123" {
		t.Fatalf("NormalizeImageHeaders aliased caller map: %+v", norm)
	}
	if empty := NormalizeImageHeaders(map[string]string{"Host": "x", "Bad\nKey": "y", "X-Blank": ""}); empty != nil {
		t.Fatalf("expected nil when only dropped headers exist, got %+v", empty)
	}

	// Same treats case-folded equivalent headers and dropped-only maps accurately.
	a := ImageSource{URI: "https://cdn.example/img.png", Headers: map[string]string{"authorization": "Bearer s1", "Host": "ignored"}}
	b := ImageSource{URI: "https://cdn.example/img.png", Headers: map[string]string{"Authorization": " Bearer s1 "}}
	c := ImageSource{URI: "https://cdn.example/img.png", Headers: map[string]string{"Authorization": "Bearer s2"}}
	d := ImageSource{URI: "https://cdn.example/img.png", Headers: map[string]string{"Host": "ignored"}}
	e := ImageSource{URI: "https://cdn.example/img.png"}
	if !a.Same(b) {
		t.Fatal("Same treated equivalent header casing/whitespace as distinct")
	}
	if a.Same(c) || a.Same(e) {
		t.Fatal("Same ignored different or missing headers")
	}
	if !d.Same(e) {
		t.Fatal("Same treated stripped-only headers as distinct from none")
	}

	// Key isolates by header digest on http(s), never exposes raw values, and ignores non-HTTP sources.
	ka, kb, kc, kd, ke := a.Key(), b.Key(), c.Key(), d.Key(), e.Key()
	if ka != kb {
		t.Fatalf("normalized header keys differ: %q vs %q", ka, kb)
	}
	if ka == kc || ka == ke {
		t.Fatalf("distinct header keys collided: ka=%q kc=%q ke=%q", ka, kc, ke)
	}
	if kd != ke {
		t.Fatalf("stripped-only headers changed Key: kd=%q ke=%q", kd, ke)
	}
	if strings.Contains(ka, "s1") || strings.Contains(ka, "Bearer") {
		t.Fatalf("ImageSource.Key exposed raw secret header value: %q", ka)
	}
	if !strings.HasPrefix(ka, "https://cdn.example/img.png|hdr:") {
		t.Fatalf("ImageSource.Key = %q, want |hdr: suffix", ka)
	}
	p3 := a
	p3.ColorSpace = ImageColorSpaceDisplayP3
	if !strings.Contains(p3.Key(), "|hdr:") || !strings.HasSuffix(p3.Key(), "|cs:1") {
		t.Fatalf("DisplayP3 key = %q, want |hdr:... followed by |cs:1", p3.Key())
	}

	for _, nonHTTP := range []ImageSource{
		{URI: "asset:pic.png", Headers: map[string]string{"Authorization": "secret"}},
		{URI: "file:///tmp/pic.png", Headers: map[string]string{"Authorization": "secret"}},
		{Data: []byte{1, 2, 3}, Headers: map[string]string{"Authorization": "secret"}},
	} {
		plain := nonHTTP
		plain.Headers = nil
		if nonHTTP.Key() != plain.Key() {
			t.Fatalf("non-HTTP key changed with Headers: %q vs %q", nonHTTP.Key(), plain.Key())
		}
	}

	// Drawing, MenuIcon, NowPlaying and CustomCursor clone and compare Headers.
	var draw Drawing
	h1 := map[string]string{"authorization": "Bearer d1"}
	i1 := draw.addImage(ImageSource{URI: "https://cdn.example/1.png", Headers: h1})
	h1["authorization"] = "mutated"
	if draw.Images[0].Headers["Authorization"] != "Bearer d1" {
		t.Fatalf("Drawing.addImage aliased caller Headers: %+v", draw.Images[0].Headers)
	}
	i2 := draw.addImage(ImageSource{URI: "https://cdn.example/1.png", Headers: map[string]string{"Authorization": "Bearer d1"}})
	i3 := draw.addImage(ImageSource{URI: "https://cdn.example/1.png", Headers: map[string]string{"Authorization": "Bearer d2"}})
	if i1 != i2 || i3 == i1 {
		t.Fatalf("addImage dedup indices = (%d, %d, %d), want i1==i2 != i3", i1, i2, i3)
	}

	mi := MenuIcon{Source: ImageSource{URI: "https://cdn.example/m.png", Headers: map[string]string{"x-k": "v"}}}
	miClone := mi.Clone()
	mi.Source.Headers["x-k"] = "mutated"
	if miClone.Source.Headers["X-K"] != "v" {
		t.Fatalf("MenuIcon.Clone aliased Headers: %+v", miClone.Source.Headers)
	}

	np := CloneNowPlaying(NowPlaying{Artwork: &ImageSource{URI: "https://cdn.example/np.png", Headers: map[string]string{"cookie": "a=b"}}})
	if np.Artwork.Headers["Cookie"] != "a=b" {
		t.Fatalf("CloneNowPlaying did not normalize Headers: %+v", np.Artwork.Headers)
	}

	rawSrc := ImageSource{URI: "https://cdn.example/notif.png", Headers: map[string]string{"authorization": "Bearer n1", "Host": "ignored"}}
	clonedSrc := CloneImageSource(rawSrc)
	rawSrc.Headers["authorization"] = "mutated"
	if clonedSrc.Headers["Authorization"] != "Bearer n1" || clonedSrc.Headers["Host"] != "" {
		t.Fatalf("CloneImageSource did not isolate normalized Headers: %+v", clonedSrc.Headers)
	}

	cc1 := &CustomCursor{Image: ImageSource{URI: "https://cdn.example/c.png", Headers: map[string]string{"x-c": "1"}}}
	cc2 := &CustomCursor{Image: ImageSource{URI: "https://cdn.example/c.png", Headers: map[string]string{"X-C": "2"}}}
	if cc1.Equal(cc2) {
		t.Fatal("CustomCursor.Equal ignored image Headers difference")
	}
}

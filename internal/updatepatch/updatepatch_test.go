package updatepatch

import (
	"bytes"
	"errors"
	"math/rand/v2"
	"testing"
)

func random(r *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.Uint32())
	}
	return b
}

// edit is base changed as a new version of a package changes: blocks moved, a block inserted, a block removed, bytes changed here and there, as addresses in a rebuilt binary are.
func edit(r *rand.Rand, base []byte) []byte {
	n := len(base)
	var out []byte
	out = append(out, base[n/2:3*n/4]...)
	out = append(out, random(r, 4096)...)
	out = append(out, base[:n/2]...)
	out = append(out, base[3*n/4+8192:]...)
	for range len(out) / 2000 {
		out[r.IntN(len(out))]++
	}
	return out
}

func roundTrip(t *testing.T, base, result []byte) []byte {
	t.Helper()
	var patch bytes.Buffer
	if err := Make(base, result, &patch); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	n, err := Apply(bytes.NewReader(base), int64(len(base)), bytes.NewReader(patch.Bytes()), &out)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if n != int64(len(result)) || !bytes.Equal(out.Bytes(), result) {
		t.Fatalf("apply made %d bytes, which differ from the %d of the result", n, len(result))
	}
	return patch.Bytes()
}

func TestAPatchRemakesTheNewVersionAndIsSmall(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	base := random(r, 1<<20)
	result := edit(r, base)
	patch := roundTrip(t, base, result)
	// The edit inserts 4 KiB of new bytes and changes one byte in 2000: the patch must stay near that, far below the result's megabyte.
	if len(patch) > 40<<10 {
		t.Fatalf("patch of %d bytes for a %d-byte result", len(patch), len(result))
	}
}

func TestPatchesOfEdgeCases(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	big := random(r, 100<<10)
	for _, c := range []struct {
		name         string
		base, result []byte
	}{
		{"both empty", nil, nil},
		{"empty base", nil, big},
		{"empty result", big, nil},
		{"same", big, big},
		{"shorter than a window", []byte("abc"), []byte("abd")},
		{"unrelated", big[:5000], random(r, 7000)},
		{"appended", big[:50000], big},
		{"truncated", big, big[:50000]},
		{"repeated", big[:1000], bytes.Repeat(big[:1000], 20)},
	} {
		t.Run(c.name, func(t *testing.T) { roundTrip(t, c.base, c.result) })
	}
}

func TestApplyRefusesAnotherBaseOrACorruptPatch(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	base := random(r, 64<<10)
	result := edit(r, base)
	var patch bytes.Buffer
	if err := Make(base, result, &patch); err != nil {
		t.Fatal(err)
	}
	var sink bytes.Buffer
	if _, err := Apply(bytes.NewReader(base[1:]), int64(len(base)-1), bytes.NewReader(patch.Bytes()), &sink); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("a base of another size: %v, want ErrCorrupt", err)
	}
	if _, err := Apply(bytes.NewReader(base), int64(len(base)), bytes.NewReader([]byte("not a patch")), &sink); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("not a patch: %v, want ErrCorrupt", err)
	}
	cut := patch.Bytes()[:patch.Len()/2]
	if _, err := Apply(bytes.NewReader(base), int64(len(base)), bytes.NewReader(cut), &sink); err == nil {
		t.Fatal("a truncated patch applied")
	}
	// Another base of the same size applies, but makes other bytes, which the caller's digest refuses.
	other := random(r, len(base))
	var out bytes.Buffer
	if _, err := Apply(bytes.NewReader(other), int64(len(other)), bytes.NewReader(patch.Bytes()), &out); err == nil && bytes.Equal(out.Bytes(), result) {
		t.Fatal("another base made the result")
	}
}

func FuzzApply(f *testing.F) {
	var patch bytes.Buffer
	_ = Make([]byte("the base of a patch, long enough to hold a window or two of bytes"), []byte("the result of a patch, long enough to hold a window or two of bytes"), &patch)
	f.Add(patch.Bytes())
	f.Fuzz(func(t *testing.T, p []byte) {
		base := []byte("the base of a patch, long enough to hold a window or two of bytes")
		var out bytes.Buffer
		n, err := Apply(bytes.NewReader(base), int64(len(base)), bytes.NewReader(p), &out)
		if err == nil && n != int64(out.Len()) {
			t.Fatalf("Apply reported %d bytes and wrote %d", n, out.Len())
		}
	})
}

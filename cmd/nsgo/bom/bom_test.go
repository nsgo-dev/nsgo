package bom

import (
	"fmt"
	"slices"
	"testing"
)

func TestTreeRoundTrip(t *testing.T) {
	for _, n := range []int{0, 1, 3, 4, 5, 9, 200} {
		s := &Store{}
		var want []Entry
		for i := range n {
			want = append(want, Entry{Key: s.Add(fmt.Appendf(nil, "k%d", i)), Value: s.Add([]byte{byte(i)})})
		}
		s.Name("Tree", s.Tree(64, want))
		got, err := Parse(s.Bytes())
		if err != nil {
			t.Fatalf("%d entries: %v", n, err)
		}
		entries, err := got.Entries(got.Var("Tree"))
		if err != nil || !slices.Equal(entries, want) {
			t.Fatalf("%d entries: read %v, %v", n, entries, err)
		}
		for i, e := range entries {
			if string(got.Block(e.Key)) != fmt.Sprint("k", i) {
				t.Fatalf("key %d = %q", i, got.Block(e.Key))
			}
		}
	}
}

func TestParseRejectsDamage(t *testing.T) {
	s := &Store{}
	s.Name("Tree", s.Tree(64, []Entry{{1, 1}}))
	data := s.Bytes()
	for n := range len(data) {
		if got, err := Parse(data[:n]); err == nil {
			if _, err := got.Entries(got.Var("Tree")); err == nil {
				t.Fatalf("read a file cut at %d", n)
			}
		}
	}
}

package cldr

import (
	"compress/flate"
	"io"
	"maps"
	"strings"
	"sync"
)

// packedTable is one of the tables packed as packedLocales is, which
// tables.go holds apart from the dates' so an app links only those it
// formats with: each is reached from the functions that read it alone.
type packedTable struct {
	src      string
	once     sync.Once
	records  []string
	resolved sync.Map // int → localeData
}

var (
	unitTable     = packedTable{src: packedUnits}
	relativeTable = packedTable{src: packedRelative}
	listTable     = packedTable{src: packedLists}
)

// at returns the entries of the locale at index i of localeNames, its
// parents' included.
func (t *packedTable) at(i int) localeData {
	if d, ok := t.resolved.Load(i); ok {
		return d.(localeData)
	}
	t.once.Do(func() {
		data, err := io.ReadAll(flate.NewReader(strings.NewReader(t.src)))
		if err != nil {
			panic("cldr: a table does not inflate: " + err.Error())
		}
		t.records = strings.Split(string(data), "\x1d")
	})
	d := localeData{}
	if p := localeParents[i]; p >= 0 {
		maps.Copy(d, t.at(int(p)))
	}
	if rec := t.records[i]; rec != "" {
		for f := range strings.SplitSeq(rec, "\x1e") {
			k, v, _ := strings.Cut(f, "\x1f")
			d[k] = v
		}
	}
	t.resolved.Store(i, d)
	return d
}

// Width is how long units, relative times and the joints of lists are
// written, as Intl's long, short and narrow styles.
type Width uint8

const (
	// LongWidth writes words: "3 hours", "in 3 hours", "a, b, and c".
	LongWidth Width = iota
	// ShortWidth abbreviates: "3 hr", "in 3 hr.", "a, b, & c".
	ShortWidth
	// NarrowWidth is shortest: "3h", "in 3h", "a, b, c".
	NarrowWidth
)

// keys returns the width's letter in the tables' keys, then those of the
// wider ones it falls back to.
func (w Width) keys() string {
	switch w {
	case ShortWidth:
		return "sl"
	case NarrowWidth:
		return "nsl"
	}
	return "l"
}

// lookup returns d's entry under key prefixed by w's letter, else by a
// wider width's.
func lookup(d localeData, w Width, key string) (string, bool) {
	return counted(d, w, key, "")
}

// counted returns d's entry under key and the plural category given, or
// under key and other, of w, else of the nearest wider width that has
// either: German's short hours have no "one" of their own, and take
// their other, not the long one.
func counted(d localeData, w Width, key, category string) (string, bool) {
	for _, c := range w.keys() {
		if category == "" {
			if v, ok := d[string(c)+key]; ok {
				return v, true
			}
			continue
		}
		if v, ok := d[string(c)+key+category]; ok {
			return v, true
		}
		if v, ok := d[string(c)+key+"other"]; ok {
			return v, true
		}
	}
	return "", false
}

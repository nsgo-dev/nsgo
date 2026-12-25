// Package appcast shares Sparkle's feed format and build ordering between
// the release tool and the app without linking a platform backend.
package appcast

import (
	"strconv"
	"strings"
	"time"
)

// Item is a release before channel selection or a phased rollout. The
// client reads one enclosure as before. Preflight collects all of them
// separately so a second download cannot overwrite the first.
type Item struct {
	Link         string `xml:"link"`
	Description  string `xml:"description"`
	PubDate      string `xml:"pubDate"`
	Version      string `xml:"http://www.andymatuschak.org/xml-namespaces/sparkle version"`
	ShortVersion string `xml:"http://www.andymatuschak.org/xml-namespaces/sparkle shortVersionString"`
	Channel      string `xml:"http://www.andymatuschak.org/xml-namespaces/sparkle channel"`
	Rollout      string `xml:"http://www.andymatuschak.org/xml-namespaces/sparkle phasedRolloutInterval"`
}

// Enclosure describes an installer. Older readers take both versions from
// its attributes, newer ones from the item's elements.
type Enclosure struct {
	OS           string `xml:"http://www.andymatuschak.org/xml-namespaces/sparkle os,attr"`
	URL          string `xml:"url,attr"`
	Length       int64  `xml:"length,attr"`
	Signature    string `xml:"http://www.andymatuschak.org/xml-namespaces/sparkle edSignature,attr"`
	SHA256       string `xml:"http://www.andymatuschak.org/xml-namespaces/sparkle sha256,attr"`
	Version      string `xml:"http://www.andymatuschak.org/xml-namespaces/sparkle version,attr"`
	ShortVersion string `xml:"http://www.andymatuschak.org/xml-namespaces/sparkle shortVersionString,attr"`
}

// RolloutSeconds reads a positive interval between rollout groups.
func RolloutSeconds(interval string) (int64, bool) {
	seconds, err := strconv.ParseInt(strings.TrimSpace(interval), 10, 64)
	return seconds, err == nil && seconds > 0
}

// pubDateLayouts are the RFC 822 forms an appcast's pubDate takes, nsgo build's first. net/mail would parse them too, but it links package net into every app with an updater.
var pubDateLayouts = []string{time.RFC1123Z, time.RFC1123, "Mon, 2 Jan 2006 15:04:05 -0700", "Mon, 2 Jan 2006 15:04:05 MST", "2 Jan 2006 15:04:05 -0700", "2 Jan 2006 15:04:05 MST"}

// PubDate reads an appcast item's pubDate.
func PubDate(date string) (time.Time, bool) {
	date = strings.TrimSpace(date)
	for _, layout := range pubDateLayouts {
		if t, err := time.Parse(layout, date); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// stripBuildMetadata removes SemVer 2.0.0 §10 build metadata ("+...") so it
// does not affect version precedence while keeping pre-release identifiers.
func stripBuildMetadata(v string) string {
	if i := strings.IndexByte(v, '+'); i > 0 {
		return v[:i]
	}
	return v
}

// Compare orders versions a and b: -1, 0 or 1.
// SemVer build metadata ("+...") is ignored per SemVer 2.0.0 §10.
func Compare(a, b string) int {
	ra, rb := runs(stripBuildMetadata(a)), runs(stripBuildMetadata(b))
	for i := 0; i < len(ra) && i < len(rb); i++ {
		x, y := ra[i], rb[i]
		if x.kind == y.kind {
			c := strings.Compare(x.text, y.text)
			if x.kind == runNumber {
				c = compareNumbers(x.text, y.text)
			}
			if c != 0 {
				return c
			}
			continue
		}
		switch {
		case y.kind == runText:
			return 1
		case x.kind == runText:
			return -1
		case x.kind == runNumber:
			return 1
		default:
			return -1
		}
	}
	switch {
	case len(ra) > len(rb):
		if ra[len(rb)].kind == runText {
			return -1
		}
		return 1
	case len(rb) > len(ra):
		if rb[len(ra)].kind == runText {
			return 1
		}
		return -1
	}
	return 0
}

// compareNumbers orders runs of digits by their values, however long.
func compareNumbers(a, b string) int {
	a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	if len(a) != len(b) {
		if len(a) > len(b) {
			return 1
		}
		return -1
	}
	return strings.Compare(a, b)
}

type runKind uint8

const (
	runNumber runKind = iota
	runPeriod
	runText
)

type run struct {
	kind runKind
	text string
}

// runs splits a version into its runs; spaces separate them and are
// dropped.
func runs(v string) []run {
	var out []run
	kindOf := func(r rune) (runKind, bool) {
		switch {
		case r >= '0' && r <= '9':
			return runNumber, true
		case r == '.':
			return runPeriod, true
		case r == ' ' || r == '\t' || r == '\n' || r == '\r':
			return 0, false
		}
		return runText, true
	}
	start, last, open := 0, runKind(0), false
	for i, r := range v {
		k, ok := kindOf(r)
		// Each period is a run of its own, as Sparkle's.
		if open && (!ok || k != last || k == runPeriod) {
			out = append(out, run{last, v[start:i]})
			open = false
		}
		if ok && !open {
			start, last, open = i, k, true
		}
	}
	if open {
		out = append(out, run{last, v[start:]})
	}
	return out
}

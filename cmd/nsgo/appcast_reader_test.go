package main

import (
	"encoding/xml"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html"

	"github.com/nsgo-dev/nsgo/internal/appcast"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// The reader of v0.6's Linux and Android updater, kept as it was so the tests check the legacy appcasts nsgo build writes read as those clients, and Sparkle and WinSparkle, which take the same fields, read them.

// webURL returns link when it is an https URL with a host, else "".
func webURL(link string) string {
	u, err := url.Parse(strings.TrimSpace(link))
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return ""
	}
	return u.String()
}

// legacyItem is a release an appcast lists.
type legacyItem struct {
	// Version is what users see (sparkle:shortVersionString, else
	// sparkle:version) and Build what is compared (sparkle:version).
	Version, Build string
	// Link is the release's page, else its download.
	Link string
	// Notes are the release's notes as plain text, "" without any.
	Notes string
	// Download and its integrity metadata name the package itself.
	Download, Signature, SHA256 string
	Size                        int64
}

// parseAppcast reads an appcast's newest release on the default stream: its first item of the highest build that names one and a page or download.
func parseAppcast(data []byte) (legacyItem, error) {
	items, err := parseAppcastItems(data, driver.UpdateRequest{}, time.Time{})
	if err != nil {
		return legacyItem{}, err
	}
	if len(items) == 0 {
		return legacyItem{}, errors.New("the appcast lists no release on the default stream")
	}
	return items[0], nil
}

// rolloutGroups is how many groups phased rollouts split installations into, as Sparkle's: an installation's group is its rollout ID modulo rolloutGroups.
const rolloutGroups = 7

// parseAppcastItems reads all items of the newest release r allows at now: every item of the highest build that names a build and a page or download, in feed order. Linux appcasts list one item per package format for the same build. As Sparkle does, an item whose sparkle:channel is not r's is skipped, and, for a phased check, so is one whose sparkle:phasedRolloutInterval has not reached r's group: group g takes it g intervals after its pubDate. It returns no items and no error when it skipped every release for r, and an error when the appcast lists none at all.
func parseAppcastItems(data []byte, r driver.UpdateRequest, now time.Time) ([]legacyItem, error) {
	var feed struct {
		Items []struct {
			appcast.Item
			Enclosure appcast.Enclosure `xml:"enclosure"`
		} `xml:"channel>item"`
	}
	if err := xml.Unmarshal(data, &feed); err != nil {
		return nil, fmt.Errorf("the appcast: %w", err)
	}
	var newest []legacyItem
	withheld := false
	for _, it := range feed.Items {
		item := legacyItem{
			Build:    firstOf(it.Version, it.Enclosure.Version),
			Download: webURL(it.Enclosure.URL), Signature: strings.TrimSpace(it.Enclosure.Signature),
			SHA256: strings.TrimSpace(it.Enclosure.SHA256), Size: it.Enclosure.Length,
		}
		item.Version = firstOf(it.ShortVersion, it.Enclosure.ShortVersion, item.Build)
		item.Link = firstOf(webURL(it.Link), webURL(it.Enclosure.URL))
		item.Notes = notesText(it.Description)
		if item.Build == "" || item.Link == "" {
			continue
		}
		if channel := strings.TrimSpace(it.Channel); channel != "" && channel != r.Channel {
			withheld = true
			continue
		}
		if r.Phased && !rolledOut(it.PubDate, it.Rollout, r.RolloutID, now) {
			withheld = true
			continue
		}
		if len(newest) == 0 || appcast.Compare(item.Build, newest[0].Build) > 0 {
			newest = []legacyItem{item}
		} else if appcast.Compare(item.Build, newest[0].Build) == 0 {
			newest = append(newest, item)
		}
	}
	if len(newest) == 0 && !withheld {
		return nil, errors.New("the appcast lists no release")
	}
	return newest, nil
}

// rolledOut reports whether a phased rollout released on date, an RFC 822 time, every interval seconds a group, has reached the group of the installation id identifies by now. An item without a valid interval or date is released to every group, as Sparkle's.
func rolledOut(date, interval string, id uint32, now time.Time) bool {
	seconds, ok := appcast.RolloutSeconds(interval)
	if !ok {
		return true
	}
	released, ok := appcast.PubDate(date)
	if !ok {
		return true
	}
	return now.Sub(released).Seconds() >= float64(id%rolloutGroups)*float64(seconds)
}

// firstOf returns the first of values that is not blank, trimmed.
func firstOf(values ...string) string {
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}

// channelFeed is release channel name's appcast beside feed, for an updater that reads no sparkle:channel and so a feed of each channel's own (WinSparkle): appcast-windows_x64.xml's beta channel is appcast-windows_x64-beta.xml. The default stream, "", reads feed itself.
func channelFeed(feed, name string) string {
	u, err := url.Parse(feed)
	if name == "" || err != nil {
		return feed
	}
	u.Path = strings.TrimSuffix(u.Path, ".xml") + "-" + name + ".xml"
	u.RawPath = ""
	return u.String()
}

// notesText is an appcast item's description, HTML as nsgo build writes it from -release-notes' Markdown, as the plain text the updater's prompt shows: a line for each paragraph, heading and list item, list items behind "• ", runs of spaces made one and blank lines between blocks dropped.
func notesText(description string) string {
	z := html.NewTokenizer(strings.NewReader(description))
	var lines []string
	var line strings.Builder
	end := func() {
		s := strings.Join(strings.Fields(line.String()), " ")
		if s == "•" {
			// A list item's bullet waits for its text, which a paragraph inside the item starts.
			return
		}
		if s != "" {
			lines = append(lines, s)
		}
		line.Reset()
	}
	// A feed another tool wrote may describe the release with a whole page, whose script, style and title are no text of the notes.
	skip := 0
	for {
		tt := z.Next()
		switch tt {
		case html.ErrorToken:
			end()
			return strings.Join(lines, "\n")
		case html.TextToken:
			if skip == 0 {
				line.Write(z.Text())
			}
		case html.StartTagToken, html.EndTagToken, html.SelfClosingTagToken:
			name, _ := z.TagName()
			switch string(name) {
			case "script", "style", "title", "head":
				if tt == html.StartTagToken {
					skip++
				} else if tt == html.EndTagToken && skip > 0 {
					skip--
				}
				continue
			}
			switch string(name) {
			case "p", "div", "br", "h1", "h2", "h3", "h4", "h5", "h6", "ul", "ol", "pre", "blockquote", "hr", "tr":
				end()
			case "li":
				end()
				if tt == html.StartTagToken {
					line.WriteString("• ")
				}
			}
		}
	}
}

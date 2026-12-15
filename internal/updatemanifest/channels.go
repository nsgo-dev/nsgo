package updatemanifest

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo/internal/appcast"
	"github.com/nsgo-dev/nsgo/updater/updatekey"
)

// Release channels are a mechanism: NSGo names none but the default stream, "", and fixes neither which channels a release may be on nor where their manifests are. An app says which channels a channel takes (Channels) and where each one's manifest is (Feed); a check reads those manifests (Find) and takes the newest release they allow (Select); and a release tool keeps a feed of several channels' releases (Merge).

// RolloutGroups is how many groups a phased rollout splits installations into, as Sparkle's: group g takes a release g intervals after its publication.
const RolloutGroups = 7

// Channels maps a release channel to the others whose releases it takes besides its own, such as beta to the default stream "", followed transitively. The app says which channels exist and which take which; a channel it does not name takes its own releases and the default stream's, as Sparkle's channels do, so a nil Channels is that default.
type Channels map[string][]string

// Allowed lists the release channels an installation that chose channel takes: channel itself first, then what Channels says it takes, transitively.
func (c Channels) Allowed(channel string) []string {
	allowed := []string{channel}
	for i := 0; i < len(allowed); i++ {
		takes, ok := c[allowed[i]]
		if !ok && allowed[i] != "" {
			takes = []string{""}
		}
		for _, other := range takes {
			if !slices.Contains(allowed, other) {
				allowed = append(allowed, other)
			}
		}
	}
	return allowed
}

// Query is what an installation takes from a manifest.
type Query struct {
	// Target is the installation's target, such as linux_x64: a release must list packages for it. "" takes a release of any target.
	Target string
	// Build is the running build: a release must be newer. "" takes any.
	Build string
	// Channels lists the release channels it takes, such as Channels.Allowed gives; nil takes the default stream alone.
	Channels []string
	// Group is the installation's phased rollout group, 0 to RolloutGroups-1, which a background check gives; a manual check gives 0, which takes a phased release at once.
	Group int
	// Now is the time a phased rollout is measured at.
	Now time.Time
}

// takes reports whether q takes r, newer or not.
func (q *Query) takes(r *Release) bool {
	channels := q.Channels
	if channels == nil {
		channels = []string{""}
	}
	if !slices.Contains(channels, r.Channel) {
		return false
	}
	if q.Target != "" && len(r.Targets[q.Target]) == 0 {
		return false
	}
	return r.RolledOut(q.Group, q.Now)
}

// RolledOut reports whether the release has reached rollout group by now: group g takes a phased release g intervals after its publication, group 0 takes it at once, and every group takes one without a rollout.
func (r *Release) RolledOut(group int, now time.Time) bool {
	if r.PhasedRollout <= 0 {
		return true
	}
	group = ((group % RolloutGroups) + RolloutGroups) % RolloutGroups
	if group == 0 {
		return true
	}
	if r.PhasedRollout > math.MaxInt64/time.Duration(group) {
		return false
	}
	return !now.Before(r.Published.Add(time.Duration(group) * r.PhasedRollout))
}

// Select is the index of the newest release q takes that is newer than its build, -1 for none. When two allowed channels list the same build, the channel listed earlier in q.Channels wins. Each release's phased rollout applies to it alone, so a group a channel's newest release has not reached yet may take another channel's.
func (m *Manifest) Select(q Query) int {
	channels := q.Channels
	if channels == nil {
		channels = []string{""}
	}
	best := -1
	for i := range m.Releases {
		r := &m.Releases[i]
		if !q.takes(r) || (q.Build != "" && appcast.Compare(r.Build, q.Build) <= 0) {
			continue
		}
		if best < 0 {
			best = i
			continue
		}
		c := appcast.Compare(r.Build, m.Releases[best].Build)
		if c > 0 || (c == 0 && slices.Index(channels, r.Channel) < slices.Index(channels, m.Releases[best].Channel)) {
			best = i
		}
	}
	return best
}

// Feed says where each release channel's manifest is: one feed of every channel, a manifest per channel, or both.
type Feed struct {
	// URL is the manifest of the default stream, and of each channel Channels does not name.
	URL string
	// Channels maps a release channel to its own manifest's URL.
	Channels map[string]string
}

// URLs lists the manifests that hold the releases of channels, each once, in the order of the channels that name them first.
func (f Feed) URLs(channels []string) []string {
	if channels == nil {
		channels = []string{""}
	}
	var urls []string
	for _, channel := range channels {
		u, ok := f.Channels[channel]
		if !ok {
			u = f.URL
		}
		if u != "" && !slices.Contains(urls, u) {
			urls = append(urls, u)
		}
	}
	return urls
}

// Sources lists where to read rawURL from, in order: each mirror, an https URL prefix put before the full URL, then rawURL itself.
func Sources(rawURL string, mirrors []string) []string {
	sources := make([]string, 0, len(mirrors)+1)
	for _, mirror := range mirrors {
		if mirror != "" {
			sources = append(sources, mirror+rawURL)
		}
	}
	return append(sources, rawURL)
}

// Getter reads a URL, through the app's HTTP client or a test's.
type Getter func(ctx context.Context, url string) ([]byte, error)

// Found is a release Find selected.
type Found struct {
	Release
	// Manifest is the URL of the manifest that listed it, at its origin rather than a mirror: its packages' relative URLs resolve against it (Package.Resolve), and mirrors then apply to them as to the manifest.
	Manifest string
}

// Find reads the manifest of each URL feed gives for q's channels, from its Sources in order, keeping the first that parses and verifies with keys, and selects the newest release they list together (Select). It returns nil when none is newer, and an error naming each manifest no source served, beside the release another manifest gave if there is one.
func Find(ctx context.Context, feed Feed, mirrors []string, get Getter, keys []updatekey.PublicKey, q Query) (*Found, error) {
	var all Manifest
	var from []string
	var errs []error
	for _, u := range feed.URLs(q.Channels) {
		f, err := read(ctx, Sources(u, mirrors), get, keys)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", u, err))
			continue
		}
		for _, r := range f.Releases {
			all.Releases = append(all.Releases, r)
			from = append(from, u)
		}
	}
	var found *Found
	if i := all.Select(q); i >= 0 {
		found = &Found{Release: all.Releases[i], Manifest: from[i]}
	}
	return found, errors.Join(errs...)
}

// read reads the first of sources that serves a manifest signed by keys.
func read(ctx context.Context, sources []string, get Getter, keys []updatekey.PublicKey) (*File, error) {
	var errs []error
	for _, source := range sources {
		data, err := get(ctx, source)
		if err == nil {
			var f *File
			if f, err = Parse(data); err == nil {
				if err = f.Verify(keys...); err == nil {
					return f, nil
				}
			}
		}
		errs = append(errs, err)
		if ctx.Err() != nil {
			break
		}
	}
	return nil, errors.Join(errs...)
}

// Merge adds releases to a feed's: one of the same channel and build replaces the feed's, and each channel keeps its keep newest releases, dropping the older ones they supersede. The result lists the default stream first, then the channels by name, each newest first.
func Merge(feed []Release, keep int, releases ...Release) []Release {
	merged := slices.Clone(feed)
	for _, r := range releases {
		if i := slices.IndexFunc(merged, func(o Release) bool { return o.Channel == r.Channel && appcast.Compare(o.Build, r.Build) == 0 }); i >= 0 {
			merged[i] = r
		} else {
			merged = append(merged, r)
		}
	}
	slices.SortStableFunc(merged, func(a, b Release) int {
		return cmp.Or(cmp.Compare(a.Channel, b.Channel), appcast.Compare(b.Build, a.Build))
	})
	keep = max(keep, 1)
	var kept []Release
	for i, r := range merged {
		if i >= keep && merged[i-keep].Channel == r.Channel {
			continue
		}
		kept = append(kept, r)
	}
	return kept
}

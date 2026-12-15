package updatemanifest

import (
	"context"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/updater/updatekey"
)

var published = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

// release is a release of channel and build for targets, published days after published.
func release(channel, build string, days int, targets ...string) Release {
	r := Release{Version: build + ".0", Build: build, Channel: channel, Published: published.AddDate(0, 0, days), Targets: map[string][]Package{}}
	for _, target := range targets {
		r.Targets[target] = []Package{{URL: target + "-" + build + ".pkg", Size: 1, SHA256: strings.Repeat("0", 64), Kind: Deb}}
	}
	return r
}

func TestChannelsAllowed(t *testing.T) {
	for _, tc := range []struct {
		channels Channels
		chosen   string
		want     []string
	}{
		// By default, as Sparkle: the default stream alone, or a channel and the default stream.
		{nil, "", []string{""}},
		{nil, "beta", []string{"beta", ""}},
		// The app says which channels take which, transitively.
		{Channels{"nightly": {"beta"}}, "nightly", []string{"nightly", "beta", ""}},
		{Channels{"nightly": {"beta"}, "beta": {"stable"}, "stable": nil}, "nightly", []string{"nightly", "beta", "stable"}},
		// A channel the app names takes only what it lists, so it may leave the default stream out.
		{Channels{"lts": nil}, "lts", []string{"lts"}},
		{Channels{"a": {"b"}, "b": {"a"}}, "a", []string{"a", "b"}},
		{Channels{"": {"beta"}}, "", []string{"", "beta"}},
	} {
		if got := tc.channels.Allowed(tc.chosen); !slices.Equal(got, tc.want) {
			t.Errorf("%v.Allowed(%q) = %q, want %q", tc.channels, tc.chosen, got, tc.want)
		}
	}
}

func TestSelect(t *testing.T) {
	m := Manifest{Releases: []Release{
		release("", "10", 0, "linux_x64", "windows_x64"),
		release("beta", "12", 0, "linux_x64"),
		release("nightly", "13", 0, "linux_x64"),
	}}
	now := published.AddDate(0, 0, 30)
	build := func(q Query) string {
		t.Helper()
		if q.Now.IsZero() {
			q.Now = now
		}
		if i := m.Select(q); i >= 0 {
			return m.Releases[i].Build
		}
		return ""
	}
	for _, tc := range []struct {
		q    Query
		want string
	}{
		{Query{Target: "linux_x64"}, "10"},
		{Query{Target: "linux_x64", Channels: []string{""}}, "10"},
		{Query{Target: "linux_x64", Channels: Channels(nil).Allowed("beta")}, "12"},
		{Query{Target: "linux_x64", Channels: Channels{"nightly": {"beta"}}.Allowed("nightly")}, "13"},
		// A channel that leaves the default stream out takes none of its releases.
		{Query{Target: "windows_x64", Channels: Channels{"beta": nil}.Allowed("beta")}, ""},
		// A release that lists no package for the target is skipped for an older one that does.
		{Query{Target: "windows_x64", Channels: Channels(nil).Allowed("beta")}, "10"},
		{Query{Target: "macos_arm64", Channels: Channels(nil).Allowed("beta")}, ""},
		// Only a release newer than the running build.
		{Query{Target: "linux_x64", Build: "10"}, ""},
		{Query{Target: "linux_x64", Build: "9"}, "10"},
		{Query{Target: "linux_x64", Build: "12", Channels: []string{"beta", ""}}, ""},
		{Query{Build: "11", Channels: []string{"", "beta"}}, "12"},
	} {
		if got := build(tc.q); got != tc.want {
			t.Errorf("Select(%+v) = %q, want %q", tc.q, got, tc.want)
		}
	}
}

// A phased rollout applies to each release alone: a group the beta has not reached takes the default stream's release instead.
func TestSelectRollsOutEachRelease(t *testing.T) {
	stable := release("", "10", 0, "linux_x64")
	stable.PhasedRollout = 24 * time.Hour
	beta := release("beta", "12", 0, "linux_x64")
	beta.PhasedRollout = 48 * time.Hour
	m := Manifest{Releases: []Release{stable, beta}}
	q := Query{Target: "linux_x64", Channels: []string{"beta", ""}}
	for _, tc := range []struct {
		group int
		after time.Duration
		want  string
	}{
		{0, 0, "12"},
		{3, 0, ""},
		{3, 72 * time.Hour, "10"},
		{3, 144 * time.Hour, "12"},
		{6, 143 * time.Hour, ""},
		{6, 144 * time.Hour, "10"},
		{6, 288 * time.Hour, "12"},
		// A rollout ID's group is taken modulo the groups.
		{10, 72 * time.Hour, "10"},
		// Group 0 (manual check) takes a phased release even with clock skew or zero Now.
		{0, -time.Hour, "12"},
	} {
		q.Group, q.Now = tc.group, published.Add(tc.after)
		got := ""
		if i := m.Select(q); i >= 0 {
			got = m.Releases[i].Build
		}
		if got != tc.want {
			t.Errorf("group %d after %v: %q, want %q", tc.group, tc.after, got, tc.want)
		}
	}
	// Group 0 with zero Now takes a phased release at once.
	if i := m.Select(Query{Target: "linux_x64", Channels: []string{"beta", ""}}); i < 0 || m.Releases[i].Build != "12" {
		t.Errorf("zero Now with group 0: %d", i)
	}
	// A maximum-size phased rollout interval must not overflow int64 for groups 1..6.
	huge := release("", "20", 0, "linux_x64")
	huge.PhasedRollout = time.Duration(math.MaxInt64/int64(time.Second)) * time.Second
	for group := 1; group < RolloutGroups; group++ {
		if huge.RolledOut(group, published.Add(24*time.Hour)) {
			t.Errorf("huge rollout overflowed for group %d", group)
		}
	}
	if !huge.RolledOut(0, published.Add(-time.Hour)) {
		t.Error("group 0 did not take huge rollout")
	}
}

// When two allowed channels list the same build, the channel listed earlier in Query.Channels wins regardless of manifest order.
func TestSelectTieBreaksByChannelOrder(t *testing.T) {
	stable := release("", "12", 0, "linux_x64")
	beta := release("beta", "12", 0, "linux_x64")
	for _, releases := range [][]Release{{stable, beta}, {beta, stable}} {
		m := Manifest{Releases: releases}
		i := m.Select(Query{Target: "linux_x64", Channels: Channels(nil).Allowed("beta")})
		if i < 0 || m.Releases[i].Channel != "beta" {
			t.Errorf("order %+v: selected %d", releases, i)
		}
	}
}

func TestFeedURLs(t *testing.T) {
	merged := Feed{URL: "https://example.com/nsgo-update.yaml"}
	perChannel := Feed{URL: "https://example.com/stable.yaml", Channels: map[string]string{"beta": "https://example.com/beta.yaml"}}
	for _, tc := range []struct {
		feed     Feed
		channels []string
		want     []string
	}{
		{merged, nil, []string{"https://example.com/nsgo-update.yaml"}},
		{merged, []string{"beta", ""}, []string{"https://example.com/nsgo-update.yaml"}},
		{perChannel, []string{"beta", ""}, []string{"https://example.com/beta.yaml", "https://example.com/stable.yaml"}},
		{perChannel, []string{"nightly", ""}, []string{"https://example.com/stable.yaml"}},
		{Feed{Channels: map[string]string{"beta": "https://example.com/beta.yaml"}}, []string{"beta", ""}, []string{"https://example.com/beta.yaml"}},
	} {
		if got := tc.feed.URLs(tc.channels); !slices.Equal(got, tc.want) {
			t.Errorf("%+v.URLs(%q) = %q, want %q", tc.feed, tc.channels, got, tc.want)
		}
	}
	if got := Sources("https://example.com/a.yaml", []string{"https://m1.example/", "", "https://m2.example/p/"}); !slices.Equal(got, []string{"https://m1.example/https://example.com/a.yaml", "https://m2.example/p/https://example.com/a.yaml", "https://example.com/a.yaml"}) {
		t.Errorf("Sources = %q", got)
	}
}

// server serves manifests by URL, recording what was asked.
type server struct {
	files map[string][]byte
	asked []string
}

func (s *server) get(_ context.Context, u string) ([]byte, error) {
	s.asked = append(s.asked, u)
	if data, ok := s.files[u]; ok {
		return data, nil
	}
	return nil, errors.New("404")
}

func signed(t *testing.T, key updatekey.SecretKey, releases ...Release) []byte {
	t.Helper()
	m := Manifest{Name: "Hello", Releases: releases}
	body, err := m.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	data, err := Sign(body, nil, key)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// One feed of every channel, or a manifest per channel, read through mirrors before the origin.
func TestFind(t *testing.T) {
	key, _ := updatekey.Generate(updatekey.MLDSA65Ed25519)
	other, _ := updatekey.Generate(updatekey.Ed25519)
	keys := []updatekey.PublicKey{key.Public()}
	stable, beta := release("", "10", 0, "linux_x64"), release("beta", "12", 0, "linux_x64")
	mirrors := []string{"https://m1.example/", "https://m2.example/"}
	q := Query{Target: "linux_x64", Build: "9", Channels: Channels(nil).Allowed("beta"), Now: published.AddDate(0, 0, 1)}
	ctx := context.Background()

	t.Run("merged", func(t *testing.T) {
		feed := Feed{URL: "https://example.com/latest/nsgo-update.yaml"}
		s := &server{files: map[string][]byte{
			// The first mirror serves a manifest signed by another key, which is passed over.
			"https://m1.example/" + feed.URL: signed(t, other, release("beta", "99", 0, "linux_x64")),
			"https://m2.example/" + feed.URL: signed(t, key, stable, beta),
		}}
		found, err := Find(ctx, feed, mirrors, s.get, keys, q)
		if err != nil || found == nil || found.Build != "12" || found.Manifest != feed.URL {
			t.Fatalf("Find = %+v, %v", found, err)
		}
		if !slices.Equal(s.asked, Sources(feed.URL, mirrors)[:2]) {
			t.Errorf("asked %q", s.asked)
		}
		// On the default stream alone, the beta in the same feed is not taken.
		found, err = Find(ctx, feed, mirrors, s.get, keys, Query{Target: "linux_x64", Build: "9", Now: q.Now})
		if err != nil || found == nil || found.Build != "10" {
			t.Errorf("default stream: %+v, %v", found, err)
		}
	})

	t.Run("per channel", func(t *testing.T) {
		feed := Feed{URL: "https://example.com/stable.yaml", Channels: map[string]string{"beta": "https://example.com/beta.yaml"}}
		s := &server{files: map[string][]byte{
			// The origin serves the beta's and a mirror the default stream's.
			"https://example.com/beta.yaml":  signed(t, key, beta),
			"https://m2.example/" + feed.URL: signed(t, key, stable),
		}}
		found, err := Find(ctx, feed, mirrors, s.get, keys, q)
		if err != nil || found == nil || found.Build != "12" || found.Manifest != "https://example.com/beta.yaml" {
			t.Fatalf("Find = %+v, %v", found, err)
		}
		want := append(Sources("https://example.com/beta.yaml", mirrors), Sources(feed.URL, mirrors)[:2]...)
		if !slices.Equal(s.asked, want) {
			t.Errorf("asked %q, want %q", s.asked, want)
		}
		// A channel's manifest no source serves is reported, beside what the others give.
		delete(s.files, "https://example.com/beta.yaml")
		found, err = Find(ctx, feed, mirrors, s.get, keys, q)
		if found == nil || found.Build != "10" || err == nil || !strings.Contains(err.Error(), "beta.yaml") {
			t.Errorf("without the beta's manifest: %+v, %v", found, err)
		}
		// Nothing newer is no release and no error.
		found, err = Find(ctx, feed, mirrors, s.get, keys, Query{Target: "linux_x64", Build: "10", Now: q.Now})
		if found != nil || err != nil {
			t.Errorf("up to date: %+v, %v", found, err)
		}
	})

	t.Run("unsigned", func(t *testing.T) {
		feed := Feed{URL: "https://example.com/nsgo-update.yaml"}
		m := Manifest{Releases: []Release{stable}}
		body, _ := m.Marshal()
		s := &server{files: map[string][]byte{feed.URL: body}}
		if found, err := Find(ctx, feed, nil, s.get, keys, q); found != nil || !errors.Is(err, ErrUnsigned) {
			t.Errorf("an unsigned manifest: %+v, %v", found, err)
		}
	})
}

func TestMerge(t *testing.T) {
	builds := func(rs []Release) []string {
		var s []string
		for _, r := range rs {
			s = append(s, r.Channel+":"+r.Build)
		}
		return s
	}
	feed := []Release{release("beta", "11", 0, "linux_x64"), release("", "10", 0, "linux_x64")}
	// A new beta supersedes the old; the default stream stays.
	got := Merge(feed, 1, release("beta", "12", 1, "linux_x64"))
	if want := []string{":10", "beta:12"}; !slices.Equal(builds(got), want) {
		t.Errorf("Merge = %q, want %q", builds(got), want)
	}
	// An older release adds nothing to a channel that keeps one.
	if got := Merge(got, 1, release("beta", "9", 0, "linux_x64")); !slices.Equal(builds(got), []string{":10", "beta:12"}) {
		t.Errorf("an older beta: %q", builds(got))
	}
	// A release of the same channel and build replaces the feed's, such as one with another target.
	again := release("beta", "12", 1, "linux_x64", "windows_x64")
	got = Merge(got, 1, again)
	if len(got) != 2 || len(got[1].Targets) != 2 {
		t.Errorf("replaced: %+v", got)
	}
	// A channel keeps as many as it is told, newest first, and a new channel joins in name order.
	got = Merge(feed, 2, release("beta", "12", 1), release("beta", "13", 2), release("alpha", "14", 2), release("", "9", 0))
	if want := []string{":10", ":9", "alpha:14", "beta:13", "beta:12"}; !slices.Equal(builds(got), want) {
		t.Errorf("keep 2: %q, want %q", builds(got), want)
	}
	// An equivalent build number on the same channel replaces it rather than duplicating.
	equiv := Merge([]Release{release("beta", "12", 1, "linux_x64")}, 2, release("beta", "012", 2, "linux_x64"))
	if want := []string{"beta:012"}; !slices.Equal(builds(equiv), want) {
		t.Errorf("equivalent build: %q, want %q", builds(equiv), want)
	}
	// The feed is not changed.
	if !slices.Equal(builds(feed), []string{"beta:11", ":10"}) {
		t.Errorf("feed changed to %q", builds(feed))
	}
}

// A feed that keeps earlier releases of a channel, for the notes of the versions between an installation's and the newest (-keep N), still offers the newest alone.
func TestSelectKeptReleases(t *testing.T) {
	m := Manifest{Releases: Merge(nil, 3,
		release("", "10", 0, "linux_x64"), release("", "11", 1, "linux_x64"), release("", "12", 2, "linux_x64"), release("", "9", 0, "linux_x64"))}
	if len(m.Releases) != 3 || m.Releases[0].Build != "12" || m.Releases[2].Build != "10" {
		t.Fatalf("kept %+v", m.Releases)
	}
	for _, running := range []string{"9", "10", "11"} {
		if i := m.Select(Query{Target: "linux_x64", Build: running, Now: published.AddDate(0, 0, 3)}); i < 0 || m.Releases[i].Build != "12" {
			t.Errorf("running %s: offered %d", running, i)
		}
	}
}

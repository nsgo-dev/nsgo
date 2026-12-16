//go:build !nsgo_noupdates

// Package updates holds how the app updates (Config), finds out where the running copy came from and installs packages on each desktop, and finds a newer version of the app in the App Store on iOS and the Mac App Store. Direct builds read the release manifest (package updatefeed).
package updates

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/internal/appcast"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

// timeout bounds one check.
const timeout = 30 * time.Second

// Answer runs find off the main thread and dispatches what it found as
// the EventUpdate answering request id.
func Answer(id uint32, find func(context.Context) driver.Update, dispatch func(driver.Event)) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		u := find(ctx)
		dispatch(driver.Event{Kind: driver.EventUpdate, Count: id, Data: &u})
	}()
}

// FindInAppStore asks the App Store of country, an ISO 3166 code or ""
// for the United States', for the app by its bundle ID, and answers with
// its version there when that is newer than the running one. An app the
// store does not list there has none newer.
func FindInAppStore(ctx context.Context, c Config, country string) driver.Update {
	return findInAppStore(ctx, c, country, "")
}

// FindInMacAppStore asks Apple's lookup API for a Mac app, whose entity
// differs from the iPhone and iPad software returned by the default lookup.
func FindInMacAppStore(ctx context.Context, c Config, country string) driver.Update {
	update := findInAppStore(ctx, c, country, "desktopSoftware")
	if page, err := url.Parse(update.URL); err == nil && (page.Hostname() == "apps.apple.com" || page.Hostname() == "itunes.apple.com") {
		page.Scheme = "macappstore"
		update.URL = page.String()
	}
	return update
}

func findInAppStore(ctx context.Context, c Config, country, entity string) driver.Update {
	u := c.Reply(true)
	if !c.Checks(true) {
		return u
	}
	if c.ID == "" {
		u.Err = "updates: the app has no bundle ID"
		return u
	}
	q := url.Values{"bundleId": {c.ID}}
	if entity != "" {
		q.Set("entity", entity)
	}
	if country != "" {
		q.Set("country", strings.ToLower(country))
	}
	body, err := get(ctx, "https://itunes.apple.com/lookup?"+q.Encode())
	if err != nil {
		u.Err = err.Error()
		return u
	}
	version, link, err := parseLookup(body)
	if err != nil {
		u.Err = err.Error()
	} else if version != "" && Newer(version, c.Version) {
		u.Version, u.URL = version, link
	}
	return u
}

// parseLookup reads the App Store's lookup answer: the first result's
// version and page, none when it lists no app.
func parseLookup(body []byte) (version, link string, err error) {
	var r struct {
		Results []struct {
			Version string `json:"version"`
			URL     string `json:"trackViewUrl"`
			ID      int64  `json:"trackId"`
		} `json:"results"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return "", "", fmt.Errorf("updates: the App Store's answer: %w", err)
	}
	if len(r.Results) == 0 {
		return "", "", nil
	}
	app := r.Results[0]
	// The page the answer names, else the app's by its ID in the store.
	link = webURL(app.URL)
	if link == "" && app.ID > 0 {
		link = fmt.Sprintf("https://apps.apple.com/app/id%d", app.ID)
	}
	return strings.TrimSpace(app.Version), link, nil
}

// get downloads rawURL with the backend's HTTP client, enforcing HTTPS and
// rejecting redirects that downgrade from HTTPS to HTTP.
func get(ctx context.Context, rawURL string) ([]byte, error) {
	if imageload.HTTPNoRedirect == nil && imageload.HTTP == nil {
		return nil, errors.New("updates: no HTTP client")
	}
	start, err := imageload.ParseHTTPSURL(rawURL, false)
	if err != nil {
		return nil, fmt.Errorf("updates: %w", err)
	}
	headers := imageload.Header{"Cache-Control": {"no-cache"}}
	resp, finalURL, err := imageload.FollowHTTPSRedirects(ctx, start, func(ctx context.Context, cur *url.URL) (*imageload.Response, error) {
		if imageload.HTTPNoRedirect != nil {
			return imageload.HTTPNoRedirect(ctx, cur.String(), headers, func(int64, int64) {})
		}
		return imageload.HTTP(ctx, cur.String(), headers, func(int64, int64) {})
	})
	if err != nil {
		return nil, fmt.Errorf("updates: %w", err)
	}
	if resp.Status != 200 {
		return nil, fmt.Errorf("updates: %s answered %d", finalURL.String(), resp.Status)
	}
	return resp.Body, nil
}

// webURL returns link as a browser or a store opens it when it is an https
// URL with a host, else "".
func webURL(link string) string {
	u, err := imageload.ParseHTTPSURL(strings.TrimSpace(link), false)
	if err != nil {
		return ""
	}
	return u.String()
}

// Newer reports whether version a is newer than b, as Sparkle compares
// them: run by run, of digits, compared as numbers, of periods and of
// anything else, compared as text. A number is newer than text and a
// period. Where one version has more runs, the next one makes it older
// when it is text (1.0b1 before 1.0) and newer otherwise (1.0.1 after
// 1.0).
func Newer(a, b string) bool { return appcast.Compare(a, b) > 0 }

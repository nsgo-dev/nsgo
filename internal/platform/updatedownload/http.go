package updatedownload

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

// getToFile is one hop of get, the app's own HTTP client (driver.UpdateHTTP), writing a 200 or 206 answer's body to dst.
func getToFile(ctx context.Context, get driver.UpdateGet, rawURL string, header imageload.Header, dst string, report imageload.Progress) (*imageload.Response, error) {
	f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, err
	}
	status, h, err := get(ctx, rawURL, header, f, report)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return &imageload.Response{Status: status, Header: canonical(h)}, err
}

// canonical is h with its keys canonical, as imageload.Header's methods read them.
func canonical(h map[string][]string) imageload.Header {
	out := make(imageload.Header, len(h))
	for k, v := range h {
		out[imageload.CanonicalKey(k)] = append(out[imageload.CanonicalKey(k)], v...)
	}
	return out
}

// limitWriter fails once more than n bytes reach it.
type limitWriter struct {
	b bytes.Buffer
	n int64
}

func (w *limitWriter) Write(p []byte) (int, error) {
	if int64(w.b.Len()+len(p)) > w.n {
		return 0, imageload.ErrResponseTooLarge
	}
	return w.b.Write(p)
}

// Get reads rawURL, an https URL, into memory through the app's own HTTP client when it handed the updater one (updater/updatehttp), else the platform's, asking caches for a fresh copy, following redirects only to https URLs, and failing on an answer other than 200 or one longer than limit bytes.
func Get(ctx context.Context, rawURL string, limit int64) ([]byte, error) {
	get := driver.UpdateHTTP()
	if get == nil && imageload.HTTPNoRedirect == nil && imageload.HTTP == nil {
		return nil, errors.New("updater: no HTTP client")
	}
	start, err := imageload.ParseHTTPSURL(rawURL, false)
	if err != nil {
		return nil, fmt.Errorf("updater: %w", err)
	}
	headers := imageload.Header{"Cache-Control": {"no-cache"}}
	var body []byte
	resp, finalURL, err := imageload.FollowHTTPSRedirects(ctx, start, func(ctx context.Context, cur *url.URL) (*imageload.Response, error) {
		switch {
		case get != nil:
			w := &limitWriter{n: limit}
			status, h, err := get(ctx, cur.String(), headers, w, nil)
			body = w.b.Bytes()
			return &imageload.Response{Status: status, Header: canonical(h), Body: body}, err
		case imageload.HTTPNoRedirect != nil:
			return imageload.HTTPNoRedirect(ctx, cur.String(), headers, nil)
		default:
			return imageload.HTTP(ctx, cur.String(), headers, nil)
		}
	})
	if err != nil {
		return nil, fmt.Errorf("updater: %w", err)
	}
	if resp.Status != 200 {
		return nil, fmt.Errorf("updater: %s answered %d", finalURL.String(), resp.Status)
	}
	if int64(len(resp.Body)) > limit {
		return nil, fmt.Errorf("updater: %s: %w", finalURL.String(), imageload.ErrResponseTooLarge)
	}
	return resp.Body, nil
}

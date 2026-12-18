// Command v060updater is NSGo v0.6.0's own updater, the code an installed v0.6 app runs on Linux and Android, driven from the command line: it reads an appcast, picks the signed package of a kind, downloads and verifies it, and can replace an AppImage with it. TestUpgradeFromV060 runs it against the legacy appcasts the current tool writes. It is a module of its own, pinned to v0.6.0, so it compiles that release's code, not this checkout's.
package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
	"github.com/nsgo-dev/nsgo/internal/platform/updatedownload"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
)

// result is what the command prints as JSON.
type result struct {
	Version, Notes, Download, SHA256, Path string
	Size                                   int64
	Err                                    string
}

func main() {
	feed := flag.String("feed", "", "the appcast the app was built with")
	key := flag.String("key", "", "the app's public EdDSA key, in base64")
	version := flag.String("version", "", "the running version")
	build := flag.String("build", "", "the running build number")
	channel := flag.String("channel", "", "the release channel the user chose")
	winsparkle := flag.Bool("winsparkle", false, "read the channel's own appcast, as WinSparkle does, instead of sparkle:channel")
	suffix := flag.String("suffix", "", "the package's file name suffix the installation takes, such as .AppImage")
	roots := flag.String("roots", "", "PEM file of the roots the feed's certificate chains to")
	dir := flag.String("dir", "", "the download directory")
	replace := flag.String("replace", "", "the AppImage to replace with the download")
	flag.Parse()
	r := run(*feed, *key, *version, *build, *channel, *winsparkle, *suffix, *roots, *dir, *replace)
	_ = json.NewEncoder(os.Stdout).Encode(r)
	if r.Err != "" {
		os.Exit(1)
	}
}

func run(feed, key, version, build, channel string, winsparkle bool, suffix, roots, dir, replace string) result {
	pem, err := os.ReadFile(roots)
	if err != nil {
		return result{Err: err.Error()}
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		return result{Err: "no roots in " + roots}
	}
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool}}}
	// The backends' clients (libsoup, WinHTTP, HttpURLConnection) stand behind these hooks; Go's client takes their place.
	imageload.HTTP = func(ctx context.Context, url string, header imageload.Header, progress imageload.Progress) (*imageload.Response, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		maps.Copy(req.Header, http.Header(header))
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}
		return &imageload.Response{Status: resp.StatusCode, Header: imageload.Header(resp.Header), Body: body}, nil
	}
	// WinSparkle reads no sparkle:channel and so takes every item of the channel's own appcast, as reading it on that channel does.
	request := driver.UpdateRequest{Channel: channel}
	if winsparkle {
		feed = updates.ChannelFeed(feed, channel)
	}
	c := updates.Config{App: "Hello", ID: "dev.example.hello", Version: version, Build: build, Feed: feed, Key: key, Channel: "direct"}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	u := updates.FindMatching(ctx, c, request, func(it updates.Item) bool { return strings.HasSuffix(it.Download, suffix) })
	r := result{Version: u.Version, Notes: u.Notes, Download: u.Download, SHA256: u.SHA256, Size: u.Size, Err: u.Err}
	if r.Err != "" {
		return r
	}
	if u.Download == "" {
		r.Err = fmt.Sprintf("%s offers no signed %s package newer than %s", feed, suffix, build)
		return r
	}
	if r.Path, err = updatedownload.Download(ctx, u, dir, nil); err != nil {
		r.Err = err.Error()
		return r
	}
	if replace != "" {
		if updates.LinuxPackageFormat(r.Path) != updates.LinuxPackageAppImage {
			r.Err = errors.New("the download is no AppImage").Error()
			return r
		}
		if err := updates.ReplaceAppImage(r.Path, replace); err != nil {
			r.Err = err.Error()
		}
	}
	return r
}

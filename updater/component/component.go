// Package component verifies and stages standalone desktop executables signed with nsgo sign updates. The caller chooses a release and handles activation and rollback independently of the application's updater.
package component

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/updatedownload"
	"github.com/nsgo-dev/nsgo/internal/updatemanifest"
	"github.com/nsgo-dev/nsgo/updater/updatekey"
)

// Request identifies the exact release the caller expects. Give each component its own App ID, distinct from the application's and from other components signed by the same keys.
type Request struct {
	App, Version string
	// Target is a desktop target as written to the manifest, such as linux_x64.
	Target string
	// ManifestURL is the HTTPS location against which relative package URLs resolve.
	ManifestURL string
}

// Binary is a standalone executable selected from a verified manifest.
type Binary struct {
	update driver.Update
}

// Verify checks the signed manifest and selects exactly one binary matching the request. It does not make network requests or select a newer version.
func (r Request) Verify(data []byte, keys ...updatekey.PublicKey) (Binary, error) {
	base, err := url.Parse(r.ManifestURL)
	if err != nil || base.Scheme != "https" || base.Hostname() == "" || base.User != nil {
		return Binary{}, errors.New("component: expected an HTTPS manifest URL")
	}
	system, _, _ := strings.Cut(r.Target, "_")
	if r.App == "" || r.Version == "" || (system != "macos" && system != "windows" && system != "linux") {
		return Binary{}, errors.New("component: expected an app ID, version and desktop target")
	}
	f, err := updatemanifest.Parse(data)
	if err != nil {
		return Binary{}, fmt.Errorf("component: %w", err)
	}
	if err := f.Verify(keys...); err != nil {
		return Binary{}, fmt.Errorf("component: %w", err)
	}
	if f.App != r.App {
		return Binary{}, fmt.Errorf("component: expected %q, got %q", r.App, f.App)
	}
	var selected Binary
	for _, release := range f.Releases {
		if release.Version != r.Version {
			continue
		}
		for _, p := range release.Targets[r.Target] {
			if p.Kind != updatemanifest.Binary {
				continue
			}
			if selected.update.Download != "" {
				return Binary{}, fmt.Errorf("component: multiple binaries for %s %s", r.Version, r.Target)
			}
			u, err := p.Resolve(base)
			if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
				return Binary{}, errors.New("component: invalid binary URL")
			}
			selected.update = driver.Update{App: r.App, Version: r.Version, Download: u.String(), Size: p.Size, SHA256: p.SHA256}
		}
	}
	if selected.update.Download == "" {
		return Binary{}, fmt.Errorf("component: no binary for %s %s", r.Version, r.Target)
	}
	return selected, nil
}

// Size returns the signed size in bytes.
func (b Binary) Size() int64 { return b.update.Size }

// SHA256 returns the signed SHA-256 digest in lowercase hex.
func (b Binary) SHA256() string { return b.update.SHA256 }

// Download stages a file in the component's private directory and checks its size and SHA-256. The caller owns the returned file, including its permissions and removal. Nothing is run or scheduled for installation.
func (b Binary) Download(ctx context.Context, dir string) (string, error) {
	if dir == "" {
		return "", errors.New("component: expected a staging directory")
	}
	return updatedownload.DownloadBinary(ctx, b.update, dir)
}

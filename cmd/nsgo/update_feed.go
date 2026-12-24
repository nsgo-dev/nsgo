package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/appcast"
	"github.com/nsgo-dev/nsgo/internal/updatemanifest"
	"github.com/nsgo-dev/nsgo/updater/updatekey"
)

// nsgo sign feed merges release manifests into a feed, one manifest that
// lists the newest releases of several release channels, and signs it, so
// that an author keeps a feed of every channel on whatever host serves it.
// Which channels there are, and where their feeds and packages live, are the
// author's: the command neither uploads nor picks a layout.

// feedInput is a MANIFEST[=URL] argument of nsgo sign feed: a manifest,
// and the URL it is served at, against which its relative package URLs
// resolve once the feed is elsewhere; "" keeps them relative to the feed.
type feedInput struct{ path, url string }

func parseFeedInput(arg string) (feedInput, error) {
	before, _, ok := strings.Cut(arg, "://")
	if !ok {
		return feedInput{path: arg}, nil
	}
	i := strings.LastIndex(before, "=")
	if i < 0 {
		return feedInput{path: arg}, nil
	}
	if i == 0 {
		return feedInput{}, fmt.Errorf("%s: give a manifest path before =URL", arg)
	}
	in := feedInput{path: arg[:i], url: arg[i+1:]}
	u, err := url.Parse(in.url)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Fragment != "" {
		return in, fmt.Errorf("%s: give the https URL the manifest is served at, such as https://github.com/OWNER/REPO/releases/download/v1.3.0-beta.1/%s", arg, updatemanifest.FileName)
	}
	return in, nil
}

// signFeed is nsgo sign feed.
func signFeed(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("sign feed", flag.ContinueOnError)
	out := fs.String("o", updatemanifest.FileName, "the feed `file` to write; one already there is the feed the manifests join")
	keep := fs.Int("keep", 1, "how many of each release channel's newest releases the feed keeps")
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "usage: nsgo sign feed [-o FILE] [-keep N] MANIFEST[=URL] ...\n\nMerges update manifests into a feed of several release channels and signs it with NSGO_UPDATES_KEY's secret keys, separated by spaces.\nA release of the same channel and build replaces the feed's, and each channel keeps its newest releases, dropping older ones.\nEach manifest, and the feed already at -o, must be signed by one of the keys.\nURL is where MANIFEST is served: its packages' relative URLs resolve against it, for packages that are not beside the feed.\n\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *keep < 1 {
		return fmt.Errorf("-keep %d: keep at least one release of each channel", *keep)
	}
	if fs.NArg() == 0 {
		fs.Usage()
		return errors.New("sign feed: name the manifests to merge")
	}
	keys, err := envUpdatesKeys()
	if err != nil {
		return err
	}
	if len(keys) == 0 {
		return errors.New("sign feed: set NSGO_UPDATES_KEY to the secret keys that sign the feed, separated by spaces")
	}
	var trusted []updatekey.PublicKey
	for _, key := range keys {
		trusted = append(trusted, key.Public())
	}
	path, err := filepath.Abs(*out)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)

	base, err := readManifest(path)
	if err != nil {
		return err
	}
	var feed []updatemanifest.Release
	name, nameBuild := "", ""
	pickName := func(n string, rs []updatemanifest.Release) {
		if n == "" {
			return
		}
		newest := ""
		for _, r := range rs {
			if newest == "" || appcast.Compare(r.Build, newest) > 0 {
				newest = r.Build
			}
		}
		if name == "" || appcast.Compare(newest, nameBuild) >= 0 {
			name, nameBuild = n, newest
		}
	}
	// Every manifest that names its app must name the same one, which the feed names.
	app, appFrom := "", ""
	sameApp := func(f *updatemanifest.File, path string) error {
		if f.App == "" {
			return nil
		}
		if app != "" && f.App != app {
			return fmt.Errorf("%s is the manifest of %s, and %s of %s", path, f.App, appFrom, app)
		}
		app, appFrom = f.App, path
		return nil
	}
	if base != nil {
		if feed, err = feedReleases(base, *out, "", dir, dir, trusted); err != nil {
			return err
		}
		pickName(base.Name, feed)
		if err := sameApp(base, *out); err != nil {
			return err
		}
	}
	var added []updatemanifest.Release
	for _, arg := range fs.Args() {
		in, err := parseFeedInput(arg)
		if err != nil {
			return err
		}
		from, err := filepath.Abs(in.path)
		if err != nil {
			return err
		}
		if from == path && in.url == "" {
			continue
		}
		f, err := readManifest(from)
		if err != nil {
			return err
		}
		if f == nil {
			return fmt.Errorf("%s: no such manifest", in.path)
		}
		releases, err := feedReleases(f, in.path, in.url, filepath.Dir(from), dir, trusted)
		if err != nil {
			return err
		}
		added = append(added, releases...)
		pickName(f.Name, releases)
		if err := sameApp(f, in.path); err != nil {
			return err
		}
	}

	m := updatemanifest.Manifest{Name: name, App: app, Releases: updatemanifest.Merge(feed, *keep, added...)}
	body, err := m.Marshal()
	if err != nil {
		return err
	}
	var have []updatemanifest.Signature
	if base != nil && string(base.Signed) == string(body) {
		have = base.Signatures
	}
	data, err := updatemanifest.Sign(body, have, keys...)
	if err != nil {
		return err
	}
	if err := writeManifestFile(path, data); err != nil {
		return err
	}
	var listed []string
	for _, r := range m.Releases {
		channel := r.Channel
		if channel == "" {
			channel = "default stream"
		}
		listed = append(listed, fmt.Sprintf("%s %s (build %s)", channel, r.Version, r.Build))
	}
	_, err = fmt.Fprintf(stdout, "Signed %s: %s\n", *out, strings.Join(listed, ", "))
	return err
}

// feedReleases are the releases of f, the manifest at path in from, as a
// feed in dir lists them: f must verify with trusted, each package it lists
// by a relative path that is there must match it, and that path resolves
// against base when given, else becomes relative to dir.
func feedReleases(f *updatemanifest.File, path, base, from, dir string, trusted []updatekey.PublicKey) ([]updatemanifest.Release, error) {
	if err := f.Verify(trusted...); err != nil {
		return nil, fmt.Errorf("%s: %w by NSGO_UPDATES_KEY's keys: sign it with nsgo sign updates first", path, err)
	}
	var baseURL *url.URL
	if base != "" {
		var err error
		if baseURL, err = url.Parse(base); err != nil {
			return nil, err
		}
	}
	// place checks the file a manifest lists by ref, if it is there, against size and sum, and gives the ref the feed lists it by.
	place := func(what, ref string, size int64, sum string) (string, error) {
		file, err := localPackage(from, ref)
		if err != nil {
			return "", err
		}
		if file == "" {
			if strings.HasPrefix(ref, "/") && baseURL != nil {
				u, err := updatemanifest.Package{URL: ref}.Resolve(baseURL)
				if err != nil {
					return "", err
				}
				return u.String(), nil
			}
			return ref, nil
		}
		if _, err := os.Stat(file); err == nil {
			got, err := manifestPackage(file, ref, "")
			if err != nil {
				return "", err
			}
			if got.Size != size || got.SHA256 != sum {
				return "", fmt.Errorf("%s: %s: %s: size or SHA-256 differs from the manifest's", path, what, ref)
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		switch {
		case baseURL != nil:
			u, err := updatemanifest.Package{URL: ref}.Resolve(baseURL)
			if err != nil {
				return "", err
			}
			return u.String(), nil
		case from != dir:
			moved, err := relativeRef(dir, file)
			if err != nil {
				return "", fmt.Errorf("%s: %w, or give the URL %s is served at as %s=URL", path, err, path, path)
			}
			return moved, nil
		}
		return ref, nil
	}
	var releases []updatemanifest.Release
	for _, r := range f.Releases {
		r.Targets = cloneTargets(r.Targets)
		for target, pkgs := range r.Targets {
			for i, pkg := range pkgs {
				var err error
				if pkgs[i].URL, err = place(target, pkg.URL, pkg.Size, pkg.SHA256); err != nil {
					return nil, err
				}
				for j, p := range pkg.Patches {
					if pkgs[i].Patches[j].URL, err = place(target, p.URL, p.Size, p.SHA256); err != nil {
						return nil, err
					}
				}
			}
		}
		// The notes files of the releases a feed keeps move with them, so a client several releases behind reads each one's notes.
		r.Notes = maps.Clone(r.Notes)
		for lang, n := range r.Notes {
			if n.File.URL == "" {
				continue
			}
			var err error
			if n.File.URL, err = place("notes", n.File.URL, n.File.Size, n.File.SHA256); err != nil {
				return nil, err
			}
			r.Notes[lang] = n
		}
		releases = append(releases, r)
	}
	return releases, nil
}

func cloneTargets(targets map[string][]updatemanifest.Package) map[string][]updatemanifest.Package {
	clone := make(map[string][]updatemanifest.Package, len(targets))
	for target, pkgs := range targets {
		clone[target] = append([]updatemanifest.Package(nil), pkgs...)
		for i := range clone[target] {
			clone[target][i].Patches = slices.Clone(clone[target][i].Patches)
		}
	}
	return clone
}

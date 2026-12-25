package main

import (
	"context"
	"slices"
	"strings"
)

// warnFourthVersionNumber warns when the packages of targets leave out the fourth number of the app's version, so that builds which differ only there count as one version.
func warnFourthVersionNumber(ctx context.Context, p *project, targets []string) {
	if !hasFourthVersionNumber(p.Version) {
		return
	}
	if p.BuildNumber <= 0 && slices.ContainsFunc(targets, androidTarget) {
		warnIn(ctx, "Android's versionCode %d leaves out the fourth number of version %s: raise build_number for each release, or devices and Google Play take it for the same version", p.VersionCode(), p.Version)
	}
	if p.channel() == channelStore && slices.ContainsFunc(targets, func(t string) bool { return strings.HasPrefix(t, "windows_") }) {
		warnIn(ctx, "the MSIX version %s leaves out the fourth number of version %s, which the Microsoft Store reserves: raise one of the first three for each release", msixVersion(p.Version), p.Version)
	}
}

// hasFourthVersionNumber reports whether version has a fourth number other than 0, as 1.2.3.4 and 1.2.3.4-beta do and 1.2.3-beta.4 does not.
func hasFourthVersionNumber(version string) bool {
	version, _, _ = strings.Cut(strings.TrimPrefix(version, "v"), "-")
	version, _, _ = strings.Cut(version, "+")
	parts := strings.Split(version, ".")
	return len(parts) > 3 && strings.Trim(parts[3], "0") != ""
}

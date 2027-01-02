package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/applelink"
	"github.com/nsgo-dev/nsgo/cmd/nsgo/codesign"
)

// goCommandEnv names, in a build's environment, the go command that makes it in place of the one on PATH.
const goCommandEnv = "NSGO_GO_COMMAND"

// goCommand is the go command env's builds run with.
func goCommand(env []string) string {
	for _, e := range env {
		if name, ok := strings.CutPrefix(e, goCommandEnv+"="); ok {
			return name
		}
	}
	return "go"
}

// appleLinkEnv is iosEnv's environment where there is no Xcode: a go command that links devices' programs with Go's own linker, made from the Go installation that builds dir.
func appleLinkEnv(ctx context.Context, dir string, sys *appleOS) ([]string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	stage(ctx, "preparing Go's linker for %s", sys.name)
	tools, err := applelink.Build(ctx, dir, filepath.Join(cache, "nsgo", "applelink"))
	if err != nil {
		return nil, err
	}
	return append(tools.Env(appleLinkPlatform(sys)), goCommandEnv+"="+tools.Go), nil
}

func appleLinkPlatform(sys *appleOS) applelink.Platform {
	if sys.target == tvOS.target {
		return applelink.TVOS
	}
	return applelink.IOS
}

// linksWithoutXcode reports whether env's builds link Apple's programs with Go's own linker.
func linksWithoutXcode(env []string) bool { return goCommand(env) != "go" }

// extensionLdflags links an app extension that is a Go program of its own. Its entry point is Go's, which App Store Connect refuses, but it refuses any app built without Apple's SDK.
func extensionLdflags(p *project) string {
	return applelink.Ldflags(applelink.IOS, p.IOSMinimum())
}

// checkBuildsWithoutXcode refuses what of p's app for sys only Xcode builds, all of it at once.
func checkBuildsWithoutXcode(p *project, sys *appleOS, simulator bool) error {
	target := sys.target
	if simulator || sys == watchOS {
		if simulator {
			target += "_simulator"
		}
		return fmt.Errorf("%s builds only on a Mac with Xcode", target)
	}
	var needs []string
	add := func(needed bool, what string) {
		if needed {
			needs = append(needs, what)
		}
	}
	add(p.Build.Cgo.All || slices.Contains(p.Build.Cgo.Targets, target), "build.cgo")
	add(p.Apple.Purchases, "apple.purchases")
	if sys == iOS {
		add(p.IOS.DeclaredAgeRange, "ios.declared_age_range")
		add(len(p.WidgetsOn("ios")) > 0, "widgets")
		add(p.LiveActivities.Enabled, "live_activities")
		add(len(p.Intents) > 0, "intents")
		add(p.iosAssetPacks(), "mobile.asset_packs")
	}
	if len(needs) > 0 {
		return fmt.Errorf("%s needs a Mac with Xcode for %s", target, strings.Join(needs, ", "))
	}
	return nil
}

// setInstallName gives a library the name programs load it by.
func setInstallName(ctx context.Context, library, name string) error {
	if macHost || hasCustomRunner(ctx) {
		return run(ctx, "install_name_tool", "-id", name, library)
	}
	if err := codesign.SetInstallName(library, name); err != nil {
		return errors.Join(fmt.Errorf("naming %s", filepath.Base(library)), err)
	}
	return nil
}

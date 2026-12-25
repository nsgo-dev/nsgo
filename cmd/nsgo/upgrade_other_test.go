//go:build (!darwin || ios) && !nsgo_noupdates

package main

import (
	"context"
	"testing"
)

// Elsewhere hdiutil makes no disk image: the release carries stand-in bytes, which the updaters download and verify but stage nothing from.

func macDiskImage(t *testing.T, _ *project, _ string) { t.Fatal("disk images are made on macOS") }

type macInstall struct{}

func installMac(t *testing.T, _ string) *macInstall {
	t.Fatal("apps are installed from disk images on macOS")
	return nil
}

func (*macInstall) stage(*testing.T, context.Context, string, string, string) {}

//go:build !nsgodev && !ios && !android

package main

// Usage reporting is excluded from Android, iOS and development builds.
const statsBuild = true

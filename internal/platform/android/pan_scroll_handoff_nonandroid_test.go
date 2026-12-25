//go:build !android || !nsgotest

package android

import "testing"

func panScrollHandoffNative(t *testing.T) { t.Skip("requires the Android test host") }

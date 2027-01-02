//go:build ios || android

package main

import "github.com/nsgo-dev/nsgo/core"

// An upgrade must not retain the old analytics identifier. No reporting client is linked on Android or iOS.
func configureUsage(cx *core.Scope, _ *gallery) {
	if _, ok := cx.Storage().GetItem(installKey); ok {
		cx.Storage().RemoveItem(installKey)
	}
}

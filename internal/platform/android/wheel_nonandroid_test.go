//go:build !android || !nsgotest

package android

import "testing"

func wheelAndTouchpadMomentumNative(t *testing.T) {
	t.Skip("run with nsgo test -target android")
}

func touchpadSwipeNative(t *testing.T) {
	t.Skip("run with nsgo test -target android")
}

func touchpadPinchNative(t *testing.T) {
	t.Skip("run with nsgo test -target android")
}

func pinchPositionNative(t *testing.T) {
	t.Skip("run with nsgo test -target android")
}

func pinchStaysActiveBelowMinimumSpanNative(t *testing.T) {
	t.Skip("run with nsgo test -target android")
}

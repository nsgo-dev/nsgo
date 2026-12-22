package base

import "github.com/nsgo-dev/nsgo/core"

// directionOf returns whether the view carrying ref lays out right to left, tracked: the app's direction until that view is mounted.
func directionOf(cx *core.Scope, ref *core.Ref) func() bool {
	rtl := core.NewSignal(cx, core.Untracked(cx, cx.Env().RTL))
	cx.WatchDirection(func() *core.Ref { return ref }, rtl.Set)
	return rtl.Get
}

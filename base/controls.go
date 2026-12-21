package base

import "github.com/nsgo-dev/nsgo/core"

// The controls here are NSH's: each owns its presses, keyboard activation,
// disabled state, role and value for assistive technology, and holds no
// value of its own. The app passes the value and sets it from OnChange or
// OnPress, and styles every part, whose Checked, Indeterminate, Selected
// and Disabled styles follow the control.

// is reads an optional state.
func is(fn func() bool) bool { return fn != nil && fn() }

// withDisabled propagates disabled onto a slot node (such as Prefix or Suffix)
// without wrapping it in an extra view, combining with any Disabled already set.
func withDisabled(n core.Node, disabled func() bool) core.Node {
	if n == nil || disabled == nil {
		return n
	}
	combine := func(own func() bool) func() bool {
		if own == nil {
			return disabled
		}
		return func() bool { return own() || disabled() }
	}
	switch v := n.(type) {
	case core.View:
		v.Disabled = combine(v.Disabled)
		return v
	case *core.View:
		if v == nil {
			return nil
		}
		cp := *v
		cp.Disabled = combine(cp.Disabled)
		return cp
	case core.Input:
		v.Disabled = combine(v.Disabled)
		return v
	case *core.Input:
		if v == nil {
			return nil
		}
		cp := *v
		cp.Disabled = combine(cp.Disabled)
		return cp
	case Button:
		v.Disabled = combine(v.Disabled)
		return v
	case *Button:
		if v == nil {
			return nil
		}
		cp := *v
		cp.Disabled = combine(cp.Disabled)
		return cp
	case Toggle:
		v.Disabled = combine(v.Disabled)
		return v
	case *Toggle:
		if v == nil {
			return nil
		}
		cp := *v
		cp.Disabled = combine(cp.Disabled)
		return cp
	case Link:
		v.Disabled = combine(v.Disabled)
		return v
	case *Link:
		if v == nil {
			return nil
		}
		cp := *v
		cp.Disabled = combine(cp.Disabled)
		return cp
	case core.Group:
		out := make(core.Group, len(v))
		for i, child := range v {
			out[i] = withDisabled(child, disabled)
		}
		return out
	default:
		return n
	}
}

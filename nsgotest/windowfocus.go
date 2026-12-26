package nsgotest

import (
	"slices"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// takeKeyboard gives the keyboard to the window the step acts in, as the click or key it stands for does on a desktop.
func (a *App) takeKeyboard() {
	m := a
	if a.owner != nil {
		m = a.owner
	}
	if a.target == nil && m.appTree != nil && a.tree != m.appTree {
		m.focusWindow(a.tree)
	}
}

// takesFocus reports whether t is a window or panel that shows and can have the keyboard.
func (a *App) takesFocus(t *core.Tree) bool {
	c := a.surfaceConfig(t.ID())
	return (c.Kind == SurfaceWindow || c.Kind == SurfacePanel && !c.NoActivate) && core.Untracked(a.root, t.Window().Visible)
}

// focusWindow puts t in front of the other windows, with the keyboard while the app is active.
func (a *App) focusWindow(t *core.Tree) {
	if !a.takesFocus(t) {
		return
	}
	a.focusOrder = slices.Insert(slices.DeleteFunc(a.focusOrder, func(o *core.Tree) bool { return o == t }), 0, t)
	a.reportFocus()
}

// followFocus follows the window commands of t's batch b that show and hide it: a window brought to the front and a panel that shows take the keyboard, and a window only shown opens behind the one that has it.
func (a *App) followFocus(t *core.Tree, b *driver.MountBatch) {
	if a.appTree == nil || t == a.appTree {
		return
	}
	for _, it := range b.Items {
		if it.Kind != driver.ItemWindow {
			continue
		}
		switch it.Window().Action {
		case driver.WindowOrderFront:
			a.focusWindow(t)
		case driver.WindowShow:
			if a.surfaceConfig(t.ID()).Kind == SurfacePanel {
				a.focusWindow(t)
			} else if a.takesFocus(t) && !slices.Contains(a.focusOrder, t) {
				a.focusOrder = append(a.focusOrder, t)
			}
		case driver.WindowHide:
			a.focusOrder = slices.DeleteFunc(a.focusOrder, func(o *core.Tree) bool { return o == t })
		}
	}
}

// reportFocus reports to every window whether it has the keyboard (core.Window.Focused): the frontmost that shows does, a minimized one leaving it to the next, and none while the app is not active.
func (a *App) reportFocus() {
	if a.appTree == nil {
		return
	}
	a.focusOrder = slices.DeleteFunc(a.focusOrder, func(t *core.Tree) bool { return !a.takesFocus(t) })
	i := slices.IndexFunc(a.focusOrder, func(t *core.Tree) bool { return a.surfaceEnv(t, *a.env).Lifecycle == driver.LifecycleActive })
	// At once, so nothing sees two windows with it.
	a.root.Batch(func() {
		for _, t := range a.appTree.Surfaces() {
			if !t.Closed() {
				t.SetWindowFocused(i >= 0 && a.focusOrder[i] == t)
			}
		}
	})
}

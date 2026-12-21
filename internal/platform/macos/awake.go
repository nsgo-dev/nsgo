//go:build darwin && !ios

package macos

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

type awakeGroup struct {
	assertion uint32
	refs      int
}

type awakeState struct {
	loaded bool
	ids    map[uint32]bool
	groups [2]awakeGroup
}

func (a *awakeState) load() {
	if a.loaded {
		return
	}
	ffi.LoadIOKit()
	a.loaded = true
	a.ids = map[uint32]bool{}
}

func (a *awakeState) take(id uint32, req driver.KeepAwake) {
	a.load()
	group := &a.groups[0]
	if req.Display {
		group = &a.groups[1]
	}
	if group.refs == 0 && ffi.HasIOPMAssertionCreateWithName() {
		name := "PreventUserIdleSystemSleep"
		if req.Display {
			name = "PreventUserIdleDisplaySleep"
		}
		_ = ffi.IOPMAssertionCreateWithName(apple.NSString(name), 255, apple.NSString(req.Reason), &group.assertion)
	}
	group.refs++
	a.ids[id] = req.Display
}

func (a *awakeState) release(id uint32) {
	display, ok := a.ids[id]
	if !ok {
		return
	}
	delete(a.ids, id)
	group := &a.groups[0]
	if display {
		group = &a.groups[1]
	}
	group.refs--
	if group.refs == 0 && group.assertion != 0 && ffi.HasIOPMAssertionRelease() {
		_ = ffi.IOPMAssertionRelease(group.assertion)
		group.assertion = 0
	}
}

// releaseAll releases the surface's holds as it closes: its tree's last releases never reach it.
func (a *awakeState) releaseAll() {
	for id := range a.ids {
		a.release(id)
	}
}
